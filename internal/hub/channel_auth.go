package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/httpjson"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type DiscoveredChannel struct {
	ID               string            `json:"id"`
	Platform         string            `json:"platform"`
	Name             string            `json:"name"`
	Handle           string            `json:"handle,omitempty"`
	AvatarURL        string            `json:"avatarUrl,omitempty"`
	Followers        int64             `json:"followers,omitempty"`
	Category         string            `json:"category,omitempty"`
	AlreadyConnected bool              `json:"alreadyConnected"`
	DestinationID    string            `json:"destinationId,omitempty"`
	Credentials      map[string]string `json:"-"`
}

type ChannelConnectSession struct {
	SessionID  string              `json:"sessionId"`
	Platform   string              `json:"platform"`
	Mode       string              `json:"mode"`   // "oauth" | "browser" | "token"
	Stage      string              `json:"stage"`  // "launching" | "waiting_signin" | "discovering" | "selecting" | "connected" | "error"
	Status     string              `json:"status"` // "pending" | "selecting" | "connected" | "error"
	Message    string              `json:"message"`
	Error      string              `json:"error,omitempty"`
	AuthURL    string              `json:"authUrl,omitempty"`
	Discovered []DiscoveredChannel `json:"discovered,omitempty"`
	SavedIDs   []string            `json:"savedIds,omitempty"`
	StartedAt  string              `json:"startedAt"`
	EndedAt    string              `json:"endedAt,omitempty"`

	// Internal fields (never serialized)
	redirectURI  string
	clientID     string
	clientSecret string
	brokerURL    string
	cancel       context.CancelFunc
}

type ChannelAccountSummary struct {
	ID                 string `json:"id"`
	Platform           string `json:"platform"`
	Name               string `json:"name"`
	Handle             string `json:"handle"`
	AvatarURL          string `json:"avatarUrl,omitempty"`
	Status             string `json:"status"` // "connected" | "needs_reconnect" | "not_connected"
	FriendlyStatus     string `json:"friendlyStatus"`
	PermissionsSummary string `json:"permissionsSummary,omitempty"`
	LastCheckedAt      string `json:"lastCheckedAt,omitempty"`
	LastError          string `json:"lastError,omitempty"`
	Enabled            bool   `json:"enabled"`
}

type ChannelPlatformOverview struct {
	Platform            string                  `json:"platform"`
	Status              string                  `json:"status"` // "connected" | "needs_reconnect" | "not_connected"
	ConnectedCount      int                     `json:"connectedCount"`
	NeedsReconnectCount int                     `json:"needsReconnectCount"`
	HasOneClickReady    bool                    `json:"hasOneClickReady"`
	Accounts            []ChannelAccountSummary `json:"accounts"`
}

func newChannelSessionID(platform string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "ch-" + platform + "-" + hex.EncodeToString(b)
}

func (h *Handler) oauthBrokerURL() string {
	return strings.TrimRight(firstNonEmpty(h.cfg.OAuthBrokerURL, os.Getenv("OAUTH_BROKER_URL")), "/")
}

func (h *Handler) requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		host = h.cfg.Host + ":" + h.cfg.Port
	}
	return scheme + "://" + host
}

func (h *Handler) saveSession(s *ChannelConnectSession) {
	h.channelAuthMu.Lock()
	defer h.channelAuthMu.Unlock()
	if h.channelSessions == nil {
		h.channelSessions = make(map[string]*ChannelConnectSession)
	}
	h.channelSessions[s.SessionID] = s
}

func (h *Handler) getSessionCopy(sessionID string) *ChannelConnectSession {
	h.channelAuthMu.Lock()
	defer h.channelAuthMu.Unlock()
	s, ok := h.channelSessions[sessionID]
	if !ok {
		return nil
	}
	cp := *s
	cp.cancel = nil
	if len(s.Discovered) > 0 {
		cp.Discovered = make([]DiscoveredChannel, len(s.Discovered))
		copy(cp.Discovered, s.Discovered)
	}
	return &cp
}

func (h *Handler) updateSession(sessionID string, fn func(s *ChannelConnectSession)) {
	h.channelAuthMu.Lock()
	defer h.channelAuthMu.Unlock()
	if s, ok := h.channelSessions[sessionID]; ok {
		fn(s)
	}
}

func normalizeChannelStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "connected":
		return "connected"
	case "needs_reconnect", "error", "expired":
		return "needs_reconnect"
	default:
		return "not_connected"
	}
}

func friendlyChannelError(platform, raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == "" {
		return ""
	}
	switch {
	case strings.Contains(lower, "missing") || strings.Contains(lower, "empty"):
		return fmt.Sprintf("Your %s connection needs to be linked. Click Connect to set it up.", strings.Title(platform))
	case strings.Contains(lower, "invalid_grant") || strings.Contains(lower, "expired") || strings.Contains(lower, "401") || strings.Contains(lower, "190") || strings.Contains(lower, "token"):
		return fmt.Sprintf("Your %s sign-in expired. Click Reconnect to refresh access in 1 click.", strings.Title(platform))
	case strings.Contains(lower, "not found") || strings.Contains(lower, "chat not found"):
		return "Channel not found. Check the @channel_username and make sure your bot is added as an Admin."
	case strings.Contains(lower, "forbidden") || strings.Contains(lower, "permission") || strings.Contains(lower, "not enough rights") || strings.Contains(lower, "administrator"):
		return fmt.Sprintf("Permission needed on %s. Please re-approve posting permissions.", strings.Title(platform))
	default:
		return fmt.Sprintf("Could not verify %s connection right now. Click Reconnect to try again.", strings.Title(platform))
	}
}

func (h *Handler) resolveDestinationAvatarURL(d db.SocialDestination, creds map[string]string) string {
	if creds != nil {
		if u := strings.TrimSpace(creds["avatarUrl"]); u != "" {
			return u
		}
	}
	if d.Platform == "facebook" {
		pid := strings.TrimSpace(d.AccountIdentifier)
		if pid == "" && creds != nil {
			pid = strings.TrimSpace(creds["pageId"])
		}
		if pid != "" {
			graphBase := strings.TrimRight(firstNonEmpty(h.cfg.Facebook.GraphBaseURL, "https://graph.facebook.com"), "/")
			return fmt.Sprintf("%s/%s/picture?type=normal", graphBase, url.PathEscape(pid))
		}
	}
	return ""
}

// --- Unified Overview & Auto-Refresh ---

func (h *Handler) handleChannelsOverview(w http.ResponseWriter, r *http.Request) {
	dests, err := h.socialDB.ListDestinations()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	platforms := []string{"youtube", "facebook", "instagram", "tiktok", "telegram"}
	byPlatform := map[string][]ChannelAccountSummary{}
	for _, p := range platforms {
		byPlatform[p] = []ChannelAccountSummary{}
	}

	for _, d := range dests {
		var creds map[string]string
		if strings.TrimSpace(d.EncryptedCreds) != "" {
			if c, cErr := h.cipher.DecryptMap(d.EncryptedCreds); cErr == nil {
				creds = c
			}
		}
		avatar := h.resolveDestinationAvatarURL(d, creds)
		normStatus := normalizeChannelStatus(d.Status)
		friendly := d.PermissionsSummary
		if normStatus == "needs_reconnect" {
			friendly = friendlyChannelError(d.Platform, d.LastError)
		} else if normStatus == "connected" && friendly == "" {
			friendly = "Connected and ready to publish"
		}
		summary := ChannelAccountSummary{
			ID:                 d.ID,
			Platform:           d.Platform,
			Name:               d.Name,
			Handle:             d.Handle,
			AvatarURL:          avatar,
			Status:             normStatus,
			FriendlyStatus:     friendly,
			PermissionsSummary: d.PermissionsSummary,
			LastCheckedAt:      d.LastCheckedAt,
			LastError:          d.LastError,
			Enabled:            d.Enabled,
		}
		byPlatform[d.Platform] = append(byPlatform[d.Platform], summary)
	}

	brokerReady := h.oauthBrokerURL() != ""
	ytReady := brokerReady || (strings.TrimSpace(h.cfg.YouTube.ClientID) != "" && strings.TrimSpace(h.cfg.YouTube.ClientSecret) != "")
	metaReady := brokerReady ||
		(strings.TrimSpace(h.cfg.Facebook.AppID) != "" && strings.TrimSpace(h.cfg.Facebook.AppSecret) != "") ||
		strings.TrimSpace(h.cfg.Facebook.UserAccessToken) != ""
	browserReady := geminiauth.FindBrowserBinary(h.cfg.StudioRoot) != ""
	tiktokReady := (strings.TrimSpace(os.Getenv("TIKTOK_CLIENT_KEY")) != "" && strings.TrimSpace(os.Getenv("TIKTOK_CLIENT_SECRET")) != "") || browserReady

	readyMap := map[string]bool{
		"youtube":   ytReady,
		"facebook":  metaReady,
		"instagram": metaReady,
		"tiktok":    tiktokReady,
		"telegram":  true,
	}

	overviews := make([]ChannelPlatformOverview, 0, len(platforms))
	for _, p := range platforms {
		accs := byPlatform[p]
		connected := 0
		needsReconnect := 0
		for _, a := range accs {
			switch a.Status {
			case "connected":
				connected++
			case "needs_reconnect":
				needsReconnect++
			}
		}
		st := "not_connected"
		if connected > 0 {
			st = "connected"
		} else if needsReconnect > 0 {
			st = "needs_reconnect"
		}
		overviews = append(overviews, ChannelPlatformOverview{
			Platform:            p,
			Status:              st,
			ConnectedCount:      connected,
			NeedsReconnectCount: needsReconnect,
			HasOneClickReady:    readyMap[p],
			Accounts:            accs,
		})
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":                    true,
		"encryptionSource":      h.cipher.Source(),
		"browserInstalled":      browserReady,
		"oauthBrokerConfigured": brokerReady,
		"platforms":             overviews,
	})
}

func (h *Handler) handleChannelsRefreshAll(w http.ResponseWriter, r *http.Request) {
	dests, err := h.socialDB.ListDestinations()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	checked := 0
	connected := 0
	needsReconnect := 0
	for _, d := range dests {
		res := h.CheckDestinationConnection(r.Context(), d)
		checked++
		d.Status = res.Status
		if res.Handle != "" {
			d.Handle = res.Handle
		}
		if res.PermissionsSummary != "" {
			d.PermissionsSummary = res.PermissionsSummary
		}
		d.LastError = res.ErrorMessage
		d.LastCheckedAt = now
		_ = h.socialDB.UpsertDestination(d)
		if res.Status == "connected" {
			connected++
		} else {
			needsReconnect++
		}
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":             true,
		"checked":        checked,
		"connected":      connected,
		"needsReconnect": needsReconnect,
	})
}

func (h *Handler) handleChannelConnectStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("sessionId"))
	sess := h.getSessionCopy(id)
	if sess == nil {
		httpjson.Error(w, http.StatusNotFound, "Connect session not found")
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"session": sess,
	})
}

func (h *Handler) handleChannelConnectCancel(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("sessionId"))
	h.channelAuthMu.Lock()
	var cancelFn context.CancelFunc
	if s, ok := h.channelSessions[id]; ok {
		cancelFn = s.cancel
		s.Status = "error"
		s.Stage = "error"
		s.Error = "Sign-in was canceled."
		s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		s.cancel = nil
	}
	h.channelAuthMu.Unlock()
	if cancelFn != nil {
		cancelFn()
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

// --- Shared OAuth Completion Page ---

func writeOAuthResultHTML(w http.ResponseWriter, ok bool, title, detail string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	color := "#16A34A"
	icon := "✓"
	autoCloseJS := ""
	if ok {
		autoCloseJS = `<script>function tryClose(){try{window.open('','_self');window.close();}catch(e){}}tryClose();setTimeout(tryClose,350);setTimeout(tryClose,1000);</script>`
	} else {
		color = "#DC2626"
		icon = "!"
	}
	fmt.Fprintf(w, `<!doctype html>
<html><head><meta charset="utf-8"><title>%s</title>
<style>
body{font-family:'Kantumruy Pro',-apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:#F8FAFC;color:#0F172A;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0}
.card{background:#fff;border:1px solid #E2E8F0;border-radius:4px;padding:28px 32px;max-width:420px;text-align:center;box-shadow:0 4px 16px rgba(15,23,42,.06)}
.badge{width:44px;height:44px;border-radius:999px;background:%s;color:#fff;font-size:22px;font-weight:700;display:inline-flex;align-items:center;justify-content:center;margin-bottom:14px}
h1{font-size:18px;margin:0 0 8px}p{font-size:13px;color:#475569;margin:0;line-height:1.5}
</style></head>
<body><div class="card"><div class="badge">%s</div><h1>%s</h1><p>%s</p></div>%s</body></html>`,
		html.EscapeString(title), color, icon, html.EscapeString(title), html.EscapeString(detail), autoCloseJS)
}

// --- 1. YouTube 1-Click Connect & Auto-Discovery ---

func (h *Handler) handleStartYouTubeConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClientID     string `json:"clientId"`
		ClientSecret string `json:"clientSecret"`
		RefreshToken string `json:"refreshToken"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req)
	}

	clientID := firstNonEmpty(req.ClientID, h.cfg.YouTube.ClientID, os.Getenv("YOUTUBE_CLIENT_ID"))
	clientSecret := firstNonEmpty(req.ClientSecret, h.cfg.YouTube.ClientSecret, os.Getenv("YOUTUBE_CLIENT_SECRET"))
	refreshToken := firstNonEmpty(req.RefreshToken, h.cfg.YouTube.RefreshToken, os.Getenv("YOUTUBE_REFRESH_TOKEN"))

	sessionID := newChannelSessionID("youtube")
	now := time.Now().UTC().Format(time.RFC3339)

	// Fast path: if refresh token is already available, discover YouTube channels immediately.
	if clientID != "" && clientSecret != "" && refreshToken != "" {
		accessToken, err := h.exchangeYouTubeRefreshToken(r.Context(), clientID, clientSecret, refreshToken)
		if err == nil && accessToken != "" {
			channels, cErr := h.fetchYouTubeChannels(r.Context(), accessToken, clientID, clientSecret, refreshToken)
			if cErr == nil && len(channels) > 0 {
				sess := &ChannelConnectSession{
					SessionID:  sessionID,
					Platform:   "youtube",
					Mode:       "oauth",
					Stage:      "selecting",
					Status:     "selecting",
					Message:    fmt.Sprintf("Found %d YouTube channel(s). Pick the channel to connect.", len(channels)),
					Discovered: channels,
					StartedAt:  now,
				}
				h.saveSession(sess)
				httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
				return
			}
		}
	}

	redirectURI := h.requestBaseURL(r) + "/api/channels/connect/youtube/callback"
	brokerURL := h.oauthBrokerURL()

	// Zero-key 1-click path via Hosted OAuth Broker when no local Google client credentials are provided.
	if (clientID == "" || clientSecret == "") && brokerURL != "" {
		bParams := url.Values{}
		bParams.Set("state", sessionID)
		bParams.Set("callback", redirectURI)
		authURL := brokerURL + "/auth/youtube/start?" + bParams.Encode()
		sess := &ChannelConnectSession{
			SessionID:   sessionID,
			Platform:    "youtube",
			Mode:        "oauth",
			Stage:       "waiting_signin",
			Status:      "pending",
			Message:     "Browser opened — sign in to Google and choose your YouTube channel.",
			AuthURL:     authURL,
			StartedAt:   now,
			redirectURI: redirectURI,
			brokerURL:   brokerURL,
		}
		h.saveSession(sess)
		_ = geminiauth.OpenURLInDefaultBrowser(authURL)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	if clientID == "" || clientSecret == "" {
		sess := &ChannelConnectSession{
			SessionID: sessionID,
			Platform:  "youtube",
			Mode:      "oauth",
			Stage:     "error",
			Status:    "error",
			Message:   "YouTube 1-click sign-in needs Google app credentials in Advanced Setup first.",
			Error:     "Open Advanced / Manual Setup below to add your Google sign-in details, then click Connect YouTube.",
			StartedAt: now,
			EndedAt:   now,
		}
		h.saveSession(sess)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")
	params.Set("state", sessionID)
	params.Set("scope", "https://www.googleapis.com/auth/youtube.upload https://www.googleapis.com/auth/youtube.readonly https://www.googleapis.com/auth/youtube.force-ssl")

	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
	sess := &ChannelConnectSession{
		SessionID:    sessionID,
		Platform:     "youtube",
		Mode:         "oauth",
		Stage:        "waiting_signin",
		Status:       "pending",
		Message:      "Browser opened — sign in to Google and choose your YouTube channel.",
		AuthURL:      authURL,
		StartedAt:    now,
		redirectURI:  redirectURI,
		clientID:     clientID,
		clientSecret: clientSecret,
	}
	h.saveSession(sess)
	_ = geminiauth.OpenURLInDefaultBrowser(authURL)

	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
}

func (h *Handler) handleYouTubeOAuthCallback(w http.ResponseWriter, r *http.Request) {
	sessionID := strings.TrimSpace(r.URL.Query().Get("state"))
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	errParam := strings.TrimSpace(r.URL.Query().Get("error"))
	isBroker := strings.TrimSpace(r.URL.Query().Get("broker")) == "1"
	brokerAccessToken := strings.TrimSpace(r.URL.Query().Get("access_token"))
	brokerRefreshToken := strings.TrimSpace(r.URL.Query().Get("refresh_token"))

	h.channelAuthMu.Lock()
	sess, ok := h.channelSessions[sessionID]
	var clientID, clientSecret, redirectURI, brokerURL string
	if ok {
		clientID = sess.clientID
		clientSecret = sess.clientSecret
		redirectURI = sess.redirectURI
		brokerURL = sess.brokerURL
	}
	h.channelAuthMu.Unlock()

	if !ok {
		writeOAuthResultHTML(w, false, "Session Expired", "Please return to Khmer Reel Studio and click Connect YouTube again.")
		return
	}
	if errParam != "" || (!isBroker && code == "") || (isBroker && brokerAccessToken == "") {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "YouTube sign-in was canceled. Click Try Again whenever you're ready."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Sign-In Canceled", "You can close this tab and try again in Khmer Reel Studio.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "discovering"
		s.Message = "Loading your YouTube channels..."
	})

	accessToken := brokerAccessToken
	refreshToken := brokerRefreshToken
	if !isBroker {
		form := url.Values{}
		form.Set("code", code)
		form.Set("client_id", clientID)
		form.Set("client_secret", clientSecret)
		form.Set("redirect_uri", redirectURI)
		form.Set("grant_type", "authorization_code")

		tokenEndpoint := strings.TrimSpace(h.cfg.YouTube.OAuthTokenURL)
		if tokenEndpoint == "" {
			tokenEndpoint = "https://oauth2.googleapis.com/token"
		}
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, tokenEndpoint, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := h.httpClient.Do(req)
		if err != nil {
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Status = "error"
				s.Stage = "error"
				s.Error = "Could not finish Google sign-in. Please try again."
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			writeOAuthResultHTML(w, false, "Connection Error", "Could not reach Google. Return to Khmer Reel Studio and try again.")
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		var tokResp struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			Error        string `json:"error"`
		}
		_ = json.Unmarshal(raw, &tokResp)
		if resp.StatusCode >= 300 || tokResp.AccessToken == "" {
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Status = "error"
				s.Stage = "error"
				s.Error = "Google did not approve YouTube access. Click Try Again and allow access."
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			writeOAuthResultHTML(w, false, "Sign-In Failed", "Please return to Khmer Reel Studio and try again.")
			return
		}
		accessToken = tokResp.AccessToken
		refreshToken = tokResp.RefreshToken
	}

	channels, err := h.fetchYouTubeChannels(r.Context(), accessToken, clientID, clientSecret, refreshToken)
	if isBroker && brokerURL != "" {
		for i := range channels {
			channels[i].Credentials["authMode"] = "broker"
			channels[i].Credentials["brokerUrl"] = brokerURL
		}
	}
	if err != nil || len(channels) == 0 {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Signed in, but no YouTube channel was found on this Google account."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "No YouTube Channel Found", "Create a YouTube channel on this Google account first, then try again.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "selecting"
		s.Status = "selecting"
		s.Message = fmt.Sprintf("Found %d YouTube channel(s). Pick the channel to connect.", len(channels))
		s.Discovered = channels
	})
	writeOAuthResultHTML(w, true, "YouTube Connected!", "Return to Khmer Reel Studio to pick your channel. You can close this tab.")
}

func (h *Handler) fetchYouTubeChannels(ctx context.Context, accessToken, clientID, clientSecret, refreshToken string) ([]DiscoveredChannel, error) {
	base := strings.TrimRight(strings.TrimSpace(h.cfg.YouTube.APIBaseURL), "/")
	if base == "" {
		base = "https://www.googleapis.com"
	}
	endpoint := base + "/youtube/v3/channels?part=snippet,statistics&mine=true"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("YouTube API returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title      string `json:"title"`
				CustomURL  string `json:"customUrl"`
				Thumbnails struct {
					Default struct {
						URL string `json:"url"`
					} `json:"default"`
					Medium struct {
						URL string `json:"url"`
					} `json:"medium"`
				} `json:"thumbnails"`
			} `json:"snippet"`
			Statistics struct {
				SubscriberCount string `json:"subscriberCount"`
			} `json:"statistics"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	existing := h.existingDestinationMap("youtube")
	out := make([]DiscoveredChannel, 0, len(payload.Items))
	for _, item := range payload.Items {
		cid := strings.TrimSpace(item.ID)
		if cid == "" {
			continue
		}
		avatar := firstNonEmpty(item.Snippet.Thumbnails.Medium.URL, item.Snippet.Thumbnails.Default.URL)
		var subs int64
		_, _ = fmt.Sscanf(item.Statistics.SubscriberCount, "%d", &subs)
		ex, already := existing[cid]
		out = append(out, DiscoveredChannel{
			ID:               cid,
			Platform:         "youtube",
			Name:             firstNonEmpty(item.Snippet.Title, "YouTube Channel"),
			Handle:           firstNonEmpty(item.Snippet.CustomURL, item.Snippet.Title),
			AvatarURL:        avatar,
			Followers:        subs,
			AlreadyConnected: already,
			DestinationID:    ex.ID,
			Credentials: map[string]string{
				"channelId":    cid,
				"clientId":     clientID,
				"clientSecret": clientSecret,
				"refreshToken": refreshToken,
				"accessToken":  accessToken,
				"avatarUrl":    avatar,
			},
		})
	}
	return out, nil
}

// --- 2. Facebook Pages & Linked Instagram 1-Click Connect ---

func (h *Handler) handleStartMetaConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AppID           string `json:"appId"`
		AppSecret       string `json:"appSecret"`
		UserAccessToken string `json:"userAccessToken"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req)
	}

	appID := firstNonEmpty(req.AppID, h.cfg.Facebook.AppID, os.Getenv("FACEBOOK_APP_ID"))
	appSecret := firstNonEmpty(req.AppSecret, h.cfg.Facebook.AppSecret, os.Getenv("FACEBOOK_APP_SECRET"))
	userToken := firstNonEmpty(req.UserAccessToken, h.cfg.Facebook.UserAccessToken, os.Getenv("FACEBOOK_USER_ACCESS_TOKEN"))

	sessionID := newChannelSessionID("meta")
	now := time.Now().UTC().Format(time.RFC3339)

	// Fast path: if a user token is already configured/provided, exchange & discover Pages + Instagram immediately.
	if userToken != "" {
		discovered, err := h.discoverMetaPagesAndInstagram(r.Context(), appID, appSecret, userToken)
		if err != nil {
			sess := &ChannelConnectSession{
				SessionID: sessionID,
				Platform:  "facebook",
				Mode:      "token",
				Stage:     "error",
				Status:    "error",
				Error:     friendlyChannelError("facebook", err.Error()),
				StartedAt: now,
				EndedAt:   now,
			}
			h.saveSession(sess)
			httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
			return
		}
		sess := &ChannelConnectSession{
			SessionID:  sessionID,
			Platform:   "facebook",
			Mode:       "token",
			Stage:      "selecting",
			Status:     "selecting",
			Message:    fmt.Sprintf("Found %d Facebook Page(s) & Instagram account(s). Pick what you want to connect.", len(discovered)),
			Discovered: discovered,
			StartedAt:  now,
		}
		h.saveSession(sess)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	redirectURI := h.requestBaseURL(r) + "/api/channels/connect/meta/callback"
	brokerURL := h.oauthBrokerURL()

	// Zero-key 1-click path via Hosted OAuth Broker when no local Meta app credentials are provided.
	if (appID == "" || appSecret == "") && brokerURL != "" {
		bParams := url.Values{}
		bParams.Set("state", sessionID)
		bParams.Set("callback", redirectURI)
		authURL := brokerURL + "/auth/facebook/start?" + bParams.Encode()
		sess := &ChannelConnectSession{
			SessionID:   sessionID,
			Platform:    "facebook",
			Mode:        "oauth",
			Stage:       "waiting_signin",
			Status:      "pending",
			Message:     "Browser opened — sign in to Facebook and choose your Pages and Instagram accounts.",
			AuthURL:     authURL,
			StartedAt:   now,
			redirectURI: redirectURI,
			brokerURL:   brokerURL,
		}
		h.saveSession(sess)
		_ = geminiauth.OpenURLInDefaultBrowser(authURL)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	if appID == "" || appSecret == "" {
		sess := &ChannelConnectSession{
			SessionID: sessionID,
			Platform:  "facebook",
			Mode:      "oauth",
			Stage:     "error",
			Status:    "error",
			Message:   "Facebook & Instagram 1-click sign-in needs Meta app credentials in Advanced Setup first.",
			Error:     "Open Advanced / Manual Setup below to add your Facebook sign-in details, then click Connect Facebook / Instagram.",
			StartedAt: now,
			EndedAt:   now,
		}
		h.saveSession(sess)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	graphVer := firstNonEmpty(h.cfg.Facebook.GraphAPIVersion, "v21.0")
	params := url.Values{}
	params.Set("client_id", appID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", sessionID)
	params.Set("response_type", "code")
	params.Set("scope", "pages_show_list,pages_read_engagement,pages_manage_posts,instagram_basic,instagram_content_publish")

	authURL := fmt.Sprintf("https://www.facebook.com/%s/dialog/oauth?%s", graphVer, params.Encode())
	sess := &ChannelConnectSession{
		SessionID:    sessionID,
		Platform:     "facebook",
		Mode:         "oauth",
		Stage:        "waiting_signin",
		Status:       "pending",
		Message:      "Browser opened — sign in to Facebook and choose your Pages and Instagram accounts.",
		AuthURL:      authURL,
		StartedAt:    now,
		redirectURI:  redirectURI,
		clientID:     appID,
		clientSecret: appSecret,
	}
	h.saveSession(sess)
	_ = geminiauth.OpenURLInDefaultBrowser(authURL)

	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
}

func (h *Handler) handleMetaOAuthCallback(w http.ResponseWriter, r *http.Request) {
	sessionID := strings.TrimSpace(r.URL.Query().Get("state"))
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	errParam := strings.TrimSpace(r.URL.Query().Get("error"))
	isBroker := strings.TrimSpace(r.URL.Query().Get("broker")) == "1"
	brokerUserToken := strings.TrimSpace(r.URL.Query().Get("user_access_token"))

	h.channelAuthMu.Lock()
	sess, ok := h.channelSessions[sessionID]
	var appID, appSecret, redirectURI string
	if ok {
		appID = sess.clientID
		appSecret = sess.clientSecret
		redirectURI = sess.redirectURI
	}
	h.channelAuthMu.Unlock()

	if !ok {
		writeOAuthResultHTML(w, false, "Session Expired", "Return to Khmer Reel Studio and click Connect Facebook / Instagram again.")
		return
	}
	if errParam != "" || (!isBroker && code == "") || (isBroker && brokerUserToken == "") {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Facebook sign-in was canceled. Click Try Again whenever you're ready."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Sign-In Canceled", "You can close this tab and return to Khmer Reel Studio.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "discovering"
		s.Message = "Loading your Facebook Pages and linked Instagram accounts..."
	})

	userAccessToken := brokerUserToken
	if !isBroker {
		graphBase := strings.TrimRight(firstNonEmpty(h.cfg.Facebook.GraphBaseURL, "https://graph.facebook.com"), "/")
		graphVer := firstNonEmpty(h.cfg.Facebook.GraphAPIVersion, "v21.0")
		params := url.Values{}
		params.Set("client_id", appID)
		params.Set("client_secret", appSecret)
		params.Set("redirect_uri", redirectURI)
		params.Set("code", code)

		tokenURL := fmt.Sprintf("%s/%s/oauth/access_token?%s", graphBase, graphVer, params.Encode())
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, tokenURL, nil)
		resp, err := h.httpClient.Do(req)
		if err != nil {
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Status = "error"
				s.Stage = "error"
				s.Error = "Could not finish Facebook sign-in. Please try again."
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			writeOAuthResultHTML(w, false, "Connection Error", "Return to Khmer Reel Studio and try again.")
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		var tokResp struct {
			AccessToken string `json:"access_token"`
		}
		_ = json.Unmarshal(raw, &tokResp)
		if resp.StatusCode >= 300 || strings.TrimSpace(tokResp.AccessToken) == "" {
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Status = "error"
				s.Stage = "error"
				s.Error = "Facebook did not approve page access. Click Try Again and select your Pages."
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			writeOAuthResultHTML(w, false, "Sign-In Failed", "Please return to Khmer Reel Studio and try again.")
			return
		}
		userAccessToken = tokResp.AccessToken
	}

	discovered, err := h.discoverMetaPagesAndInstagram(r.Context(), appID, appSecret, userAccessToken)
	if err != nil || len(discovered) == 0 {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "No Facebook Pages found on this account. Make sure you selected at least one Page."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "No Pages Found", "Return to Khmer Reel Studio and make sure your Page is selected.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "selecting"
		s.Status = "selecting"
		s.Message = fmt.Sprintf("Found %d Facebook Page(s) & Instagram account(s). Pick what you want to connect.", len(discovered))
		s.Discovered = discovered
	})
	writeOAuthResultHTML(w, true, "Facebook & Instagram Ready!", "Return to Khmer Reel Studio to select your Pages. You can close this tab.")
}

func (h *Handler) discoverMetaPagesAndInstagram(ctx context.Context, appID, appSecret, userToken string) ([]DiscoveredChannel, error) {
	graphBase := strings.TrimRight(firstNonEmpty(h.cfg.Facebook.GraphBaseURL, "https://graph.facebook.com"), "/")
	graphVer := firstNonEmpty(h.cfg.Facebook.GraphAPIVersion, "v21.0")
	effectiveToken := strings.TrimSpace(userToken)

	// Automatically exchange for long-lived token when App ID & Secret are available.
	if appID != "" && appSecret != "" && effectiveToken != "" {
		exParams := url.Values{}
		exParams.Set("grant_type", "fb_exchange_token")
		exParams.Set("client_id", appID)
		exParams.Set("client_secret", appSecret)
		exParams.Set("fb_exchange_token", effectiveToken)
		exURL := fmt.Sprintf("%s/%s/oauth/access_token?%s", graphBase, graphVer, exParams.Encode())
		if req, err := http.NewRequestWithContext(ctx, http.MethodGet, exURL, nil); err == nil {
			if resp, err := h.httpClient.Do(req); err == nil {
				raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
				resp.Body.Close()
				var ex struct {
					AccessToken string `json:"access_token"`
				}
				if resp.StatusCode < 300 && json.Unmarshal(raw, &ex) == nil && strings.TrimSpace(ex.AccessToken) != "" {
					effectiveToken = strings.TrimSpace(ex.AccessToken)
				}
			}
		}
	}

	params := url.Values{}
	params.Set("fields", "id,name,username,category,access_token,fan_count,picture{url},instagram_business_account{id,username,name,profile_picture_url,followers_count}")
	params.Set("limit", "100")
	params.Set("access_token", effectiveToken)

	endpoint := fmt.Sprintf("%s/%s/me/accounts?%s", graphBase, graphVer, params.Encode())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Meta API returned HTTP %d: %s", resp.StatusCode, truncateErr(raw))
	}

	var payload struct {
		Data []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Username    string `json:"username"`
			Category    string `json:"category"`
			AccessToken string `json:"access_token"`
			FanCount    int64  `json:"fan_count"`
			Picture     struct {
				Data struct {
					URL string `json:"url"`
				} `json:"data"`
			} `json:"picture"`
			InstagramBusinessAccount *struct {
				ID                string `json:"id"`
				Username          string `json:"username"`
				Name              string `json:"name"`
				ProfilePictureURL string `json:"profile_picture_url"`
				FollowersCount    int64  `json:"followers_count"`
			} `json:"instagram_business_account"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	existingFB := h.existingDestinationMap("facebook")
	existingIG := h.existingDestinationMap("instagram")
	out := make([]DiscoveredChannel, 0, len(payload.Data)*2)

	for _, p := range payload.Data {
		pid := strings.TrimSpace(p.ID)
		tok := strings.TrimSpace(p.AccessToken)
		if pid == "" || tok == "" {
			continue
		}
		exFB, alreadyFB := existingFB[pid]
		fbHandle := strings.TrimSpace(p.Username)
		if fbHandle != "" && !strings.HasPrefix(fbHandle, "@") {
			fbHandle = "@" + fbHandle
		}
		out = append(out, DiscoveredChannel{
			ID:               pid,
			Platform:         "facebook",
			Name:             firstNonEmpty(p.Name, "Facebook Page "+pid),
			Handle:           firstNonEmpty(fbHandle, p.Name),
			AvatarURL:        strings.TrimSpace(p.Picture.Data.URL),
			Followers:        p.FanCount,
			Category:         strings.TrimSpace(p.Category),
			AlreadyConnected: alreadyFB,
			DestinationID:    exFB.ID,
			Credentials: map[string]string{
				"pageId":      pid,
				"accessToken": tok,
				"avatarUrl":   strings.TrimSpace(p.Picture.Data.URL),
			},
		})

		if ig := p.InstagramBusinessAccount; ig != nil && strings.TrimSpace(ig.ID) != "" {
			igID := strings.TrimSpace(ig.ID)
			exIG, alreadyIG := existingIG[igID]
			igHandle := strings.TrimSpace(ig.Username)
			if igHandle != "" && !strings.HasPrefix(igHandle, "@") {
				igHandle = "@" + igHandle
			}
			out = append(out, DiscoveredChannel{
				ID:               igID,
				Platform:         "instagram",
				Name:             firstNonEmpty(ig.Name, igHandle, "Instagram Account"),
				Handle:           firstNonEmpty(igHandle, igID),
				AvatarURL:        strings.TrimSpace(ig.ProfilePictureURL),
				Followers:        ig.FollowersCount,
				Category:         "Instagram Professional",
				AlreadyConnected: alreadyIG,
				DestinationID:    exIG.ID,
				Credentials: map[string]string{
					"igUserId":    igID,
					"pageId":      pid,
					"accessToken": tok,
					"avatarUrl":   strings.TrimSpace(ig.ProfilePictureURL),
				},
			})
		}
	}

	return out, nil
}

// --- 3. TikTok 1-Click Connect (OAuth or Guided Browser Capture) ---

func (h *Handler) handleStartTikTokConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClientKey    string `json:"clientKey"`
		ClientSecret string `json:"clientSecret"`
		Mode         string `json:"mode"` // "auto" | "oauth" | "browser"
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&req)
	}

	clientKey := firstNonEmpty(req.ClientKey, os.Getenv("TIKTOK_CLIENT_KEY"))
	clientSecret := firstNonEmpty(req.ClientSecret, os.Getenv("TIKTOK_CLIENT_SECRET"))
	sessionID := newChannelSessionID("tiktok")
	now := time.Now().UTC().Format(time.RFC3339)

	// Path A: TikTok OAuth 2.0 when Client Key & Secret exist (and mode != "browser")
	if req.Mode != "browser" && clientKey != "" && clientSecret != "" {
		redirectURI := h.requestBaseURL(r) + "/api/channels/connect/tiktok/callback"
		params := url.Values{}
		params.Set("client_key", clientKey)
		params.Set("scope", "user.info.basic,video.publish,video.upload")
		params.Set("response_type", "code")
		params.Set("redirect_uri", redirectURI)
		params.Set("state", sessionID)
		authURL := "https://www.tiktok.com/v2/auth/authorize/?" + params.Encode()

		sess := &ChannelConnectSession{
			SessionID:    sessionID,
			Platform:     "tiktok",
			Mode:         "oauth",
			Stage:        "waiting_signin",
			Status:       "pending",
			Message:      "Browser opened — sign in to TikTok and allow video posting.",
			AuthURL:      authURL,
			StartedAt:    now,
			redirectURI:  redirectURI,
			clientID:     clientKey,
			clientSecret: clientSecret,
		}
		h.saveSession(sess)
		_ = geminiauth.OpenURLInDefaultBrowser(authURL)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	// Path B: 2-tier 1-click TikTok sign-in (Tier 1: user's open Chrome if CDP reachable; Tier 2: zero-permission Chrome sign-in window)
	checkCtx, checkCancel := context.WithTimeout(r.Context(), 2*time.Second)
	liveEp, liveErr := geminiauth.DiscoverLiveChrome(checkCtx)
	checkCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	if liveErr == nil && liveEp != nil {
		sess := &ChannelConnectSession{
			SessionID: sessionID,
			Platform:  "tiktok",
			Mode:      "browser",
			Stage:     "launching",
			Status:    "pending",
			Message:   fmt.Sprintf("Opening TikTok in your %s...", liveEp.Browser),
			StartedAt: now,
			cancel:    cancel,
		}
		h.saveSession(sess)
		go h.runTikTokBrowserCapture(ctx, cancel, sessionID)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	browserPath := geminiauth.FindBrowserBinary(h.cfg.StudioRoot)
	if browserPath == "" {
		cancel()
		sess := &ChannelConnectSession{
			SessionID: sessionID,
			Platform:  "tiktok",
			Mode:      "browser",
			Stage:     "error",
			Status:    "error",
			Error:     "Google Chrome or Microsoft Edge was not found. Install Chrome to sign in to TikTok in 1 click.",
			StartedAt: now,
			EndedAt:   now,
		}
		h.saveSession(sess)
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
		return
	}

	sess := &ChannelConnectSession{
		SessionID: sessionID,
		Platform:  "tiktok",
		Mode:      "browser",
		Stage:     "launching",
		Status:    "pending",
		Message:   "Opening TikTok sign-in window...",
		StartedAt: now,
		cancel:    cancel,
	}
	h.saveSession(sess)
	go h.runTikTokStandaloneBrowserCapture(ctx, cancel, sessionID, browserPath)
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": h.getSessionCopy(sessionID)})
}

func (h *Handler) handleTikTokOAuthCallback(w http.ResponseWriter, r *http.Request) {
	sessionID := strings.TrimSpace(r.URL.Query().Get("state"))
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	errParam := strings.TrimSpace(r.URL.Query().Get("error"))

	h.channelAuthMu.Lock()
	sess, ok := h.channelSessions[sessionID]
	var clientKey, clientSecret, redirectURI string
	if ok {
		clientKey = sess.clientID
		clientSecret = sess.clientSecret
		redirectURI = sess.redirectURI
	}
	h.channelAuthMu.Unlock()

	if !ok {
		writeOAuthResultHTML(w, false, "Session Expired", "Return to Khmer Reel Studio and click Connect TikTok again.")
		return
	}
	if errParam != "" || code == "" {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "TikTok sign-in was canceled. Click Try Again whenever you're ready."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Sign-In Canceled", "You can close this tab and return to Khmer Reel Studio.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "discovering"
		s.Message = "Finishing TikTok connection..."
	})

	base, err := h.tiktokBase()
	if err != nil {
		base = "https://open.tiktokapis.com"
	}
	form := url.Values{}
	form.Set("client_key", clientKey)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, base+"/v2/oauth/token/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Could not finish TikTok sign-in. Please try again."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Connection Error", "Return to Khmer Reel Studio and try again.")
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var tokResp struct {
		OpenID       string `json:"open_id"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	_ = json.Unmarshal(raw, &tokResp)
	if resp.StatusCode >= 300 || strings.TrimSpace(tokResp.AccessToken) == "" {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "TikTok did not approve posting access. Click Try Again to retry."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Sign-In Failed", "Return to Khmer Reel Studio and try again.")
		return
	}

	expiresAt := ""
	if tokResp.ExpiresIn > 0 {
		expiresAt = time.Now().UTC().Add(time.Duration(tokResp.ExpiresIn) * time.Second).Format(time.RFC3339)
	}
	handle := "@tiktok"
	name := "TikTok Account"
	avatar := ""
	infoReq, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, base+"/v2/user/info/?fields=open_id,display_name,username,avatar_url", nil)
	infoReq.Header.Set("Authorization", "Bearer "+tokResp.AccessToken)
	if infoResp, iErr := h.httpClient.Do(infoReq); iErr == nil {
		iRaw, _ := io.ReadAll(io.LimitReader(infoResp.Body, 512*1024))
		infoResp.Body.Close()
		var uInfo struct {
			Data struct {
				User struct {
					Username    string `json:"username"`
					DisplayName string `json:"display_name"`
					AvatarURL   string `json:"avatar_url"`
				} `json:"user"`
			} `json:"data"`
		}
		if json.Unmarshal(iRaw, &uInfo) == nil {
			if uInfo.Data.User.DisplayName != "" {
				name = uInfo.Data.User.DisplayName
			}
			if uInfo.Data.User.Username != "" {
				handle = "@" + strings.TrimPrefix(uInfo.Data.User.Username, "@")
			}
			avatar = uInfo.Data.User.AvatarURL
		}
	}

	ch := DiscoveredChannel{
		ID:        firstNonEmpty(tokResp.OpenID, handle),
		Platform:  "tiktok",
		Name:      name,
		Handle:    handle,
		AvatarURL: avatar,
		Credentials: map[string]string{
			"accessToken":  tokResp.AccessToken,
			"refreshToken": tokResp.RefreshToken,
			"clientKey":    clientKey,
			"clientSecret": clientSecret,
			"publishMode":  "direct",
			"privacyLevel": "PUBLIC_TO_EVERYONE",
			"expiresAt":    expiresAt,
			"avatarUrl":    avatar,
			"authMode":     "oauth",
		},
	}
	saved, saveErr := h.upsertDiscoveredChannel(ch)
	if saveErr != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Signed in to TikTok, but could not save credentials locally."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		writeOAuthResultHTML(w, false, "Save Error", "Return to Khmer Reel Studio and try again.")
		return
	}

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "connected"
		s.Status = "connected"
		s.Message = fmt.Sprintf("Connected TikTok (%s)!", handle)
		s.SavedIDs = []string{saved.ID}
		s.EndedAt = time.Now().UTC().Format(time.RFC3339)
	})
	writeOAuthResultHTML(w, true, "TikTok Connected!", "You can close this tab and return to Khmer Reel Studio.")
}

func (h *Handler) runTikTokBrowserCapture(ctx context.Context, cancel context.CancelFunc, sessionID string) {
	defer cancel()

	live, err := geminiauth.OpenOrReuseLiveChromeTab(ctx, "tiktok.com", "https://www.tiktok.com/login", true)
	if err != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = err.Error()
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		return
	}
	defer live.Close()

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "waiting_signin"
		s.Message = fmt.Sprintf("TikTok tab is open in your %s — sign in and this screen will connect automatically.", live.Endpoint.Browser)
	})

	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()
	missed := 0

	extractTikTokJS := `(() => {
		let handle = "";
		let avatar = "";
		const profileLinks = document.querySelectorAll('a[href*="/@"], [data-e2e="nav-profile"]');
		for (const el of profileLinks) {
			const href = el.getAttribute('href') || '';
			const m = href.match(/\/@([A-Za-z0-9._]+)/);
			if (m && m[1]) { handle = '@' + m[1]; break; }
		}
		if (!handle) {
			const m = (location.pathname || '').match(/\/@([A-Za-z0-9._]+)/);
			if (m && m[1]) handle = '@' + m[1];
		}
		const img = document.querySelector('[data-e2e="nav-profile"] img, [data-e2e="user-avatar"] img');
		if (img && img.src) avatar = img.src;
		return JSON.stringify({ handle, avatar, url: location.href || '' });
	})()`

	for {
		select {
		case <-ctx.Done():
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				if s.Status == "pending" {
					s.Status = "error"
					s.Stage = "error"
					s.Error = "TikTok sign-in timed out or was canceled."
					s.EndedAt = time.Now().UTC().Format(time.RFC3339)
				}
			})
			return

		case <-ticker.C:
			cookies, evalRaw, cErr := live.CaptureCookiesAndEval(ctx, extractTikTokJS)
			if cErr != nil {
				missed++
				if missed >= 4 {
					h.updateSession(sessionID, func(s *ChannelConnectSession) {
						s.Status = "error"
						s.Stage = "error"
						s.Error = "Lost connection to your Chrome tab before TikTok sign-in finished. Click Try Again."
						s.EndedAt = time.Now().UTC().Format(time.RFC3339)
					})
					return
				}
				continue
			}
			missed = 0

			var tiktokCookies []geminiauth.CapturedBrowserCookie
			hasSession := false
			var earliestExp time.Time
			for _, c := range cookies {
				if !strings.Contains(c.Domain, "tiktok.com") {
					continue
				}
				tiktokCookies = append(tiktokCookies, c)
				if (c.Name == "sessionid" || c.Name == "sid_tt" || c.Name == "sessionid_ss") && strings.TrimSpace(c.Value) != "" {
					hasSession = true
					if c.Expires > 0 {
						exp := time.Unix(int64(c.Expires), 0).UTC()
						if earliestExp.IsZero() || exp.Before(earliestExp) {
							earliestExp = exp
						}
					}
				}
			}
			if !hasSession {
				continue
			}

			var info struct {
				Handle string `json:"handle"`
				Avatar string `json:"avatar"`
			}
			_ = json.Unmarshal([]byte(evalRaw), &info)
			handle := firstNonEmpty(info.Handle, "@tiktok")
			expiresAt := ""
			if !earliestExp.IsZero() {
				expiresAt = earliestExp.Format(time.RFC3339)
			}

			ch := DiscoveredChannel{
				ID:        handle,
				Platform:  "tiktok",
				Name:      "TikTok " + handle,
				Handle:    handle,
				AvatarURL: info.Avatar,
				Credentials: map[string]string{
					"authMode":       "browser_session",
					"sessionCookies": geminiauth.MarshalCookiesCompact(tiktokCookies),
					"publishMode":    "direct",
					"privacyLevel":   "PUBLIC_TO_EVERYONE",
					"expiresAt":      expiresAt,
					"avatarUrl":      info.Avatar,
				},
			}
			saved, saveErr := h.upsertDiscoveredChannel(ch)
			if saveErr != nil {
				h.updateSession(sessionID, func(s *ChannelConnectSession) {
					s.Status = "error"
					s.Stage = "error"
					s.Error = "Signed in to TikTok, but failed to save encrypted session."
					s.EndedAt = time.Now().UTC().Format(time.RFC3339)
				})
				return
			}

			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Stage = "connected"
				s.Status = "connected"
				s.Message = fmt.Sprintf("Connected TikTok (%s)!", handle)
				s.SavedIDs = []string{saved.ID}
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			return
		}
	}
}

func (h *Handler) runTikTokStandaloneBrowserCapture(ctx context.Context, cancel context.CancelFunc, sessionID, browserPath string) {
	defer cancel()

	profileDir := filepath.Join(h.cfg.StudioRoot, "studio", "tiktok-auth", "browser-profile")
	_ = os.MkdirAll(profileDir, 0o700)
	geminiauth.CleanIsolatedProfileLocks(profileDir)

	port, err := geminiauth.AllocateLocalPort()
	if err != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Could not open TikTok sign-in window. Please try again."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		return
	}

	args := []string{
		"--user-data-dir=" + profileDir,
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-blink-features=AutomationControlled",
		"--window-position=140,80",
		"--window-size=1100,820",
	}
	if runtime.GOOS == "windows" {
		args = append(args, "--new-window", "https://www.tiktok.com/login")
	} else {
		args = append(args, "--app=https://www.tiktok.com/login")
	}

	cmd := exec.CommandContext(ctx, browserPath, args...)
	if err := cmd.Start(); err != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "Could not launch browser for TikTok sign-in."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		return
	}

	pid := 0
	if cmd.Process != nil {
		pid = cmd.Process.Pid
	}
	doneCh := make(chan error, 1)
	go func() { doneCh <- cmd.Wait() }()

	_, wsURL, err := geminiauth.WaitForBrowserPage(ctx, port, 14*time.Second, doneCh)
	if err != nil {
		h.updateSession(sessionID, func(s *ChannelConnectSession) {
			s.Status = "error"
			s.Stage = "error"
			s.Error = "TikTok sign-in window took too long to open. Click Try Again."
			s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		})
		return
	}

	go geminiauth.BringWindowToFront(pid, "TikTok")
	_, _, _ = geminiauth.CaptureCookiesAndEval(ctx, wsURL, "", true, false)

	h.updateSession(sessionID, func(s *ChannelConnectSession) {
		s.Stage = "waiting_signin"
		s.Message = "TikTok window is open — sign in to your account and this screen will connect automatically."
	})

	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()
	missed := 0

	extractTikTokJS := `(() => {
		let handle = "";
		let avatar = "";
		const profileLinks = document.querySelectorAll('a[href*="/@"], [data-e2e="nav-profile"]');
		for (const el of profileLinks) {
			const href = el.getAttribute('href') || '';
			const m = href.match(/\/@([A-Za-z0-9._]+)/);
			if (m && m[1]) { handle = '@' + m[1]; break; }
		}
		if (!handle) {
			const m = (location.pathname || '').match(/\/@([A-Za-z0-9._]+)/);
			if (m && m[1]) handle = '@' + m[1];
		}
		const img = document.querySelector('[data-e2e="nav-profile"] img, [data-e2e="user-avatar"] img');
		if (img && img.src) avatar = img.src;
		return JSON.stringify({ handle, avatar, url: location.href || '' });
	})()`

	for {
		select {
		case <-ctx.Done():
			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				if s.Status == "pending" {
					s.Status = "error"
					s.Stage = "error"
					s.Error = "TikTok sign-in timed out or was canceled."
					s.EndedAt = time.Now().UTC().Format(time.RFC3339)
				}
			})
			return

		case <-ticker.C:
			pages, pErr := geminiauth.InspectBrowserPages(ctx, port)
			if pErr != nil || len(pages) == 0 {
				missed++
				if missed >= 4 {
					h.updateSession(sessionID, func(s *ChannelConnectSession) {
						s.Status = "error"
						s.Stage = "error"
						s.Error = "TikTok window closed before sign-in finished. Click Try Again."
						s.EndedAt = time.Now().UTC().Format(time.RFC3339)
					})
					return
				}
				continue
			}
			missed = 0

			targetWS := pages[0].WSURL
			for _, p := range pages {
				if strings.Contains(p.URL, "tiktok.com") {
					targetWS = p.WSURL
					break
				}
			}

			cookies, evalRaw, cErr := geminiauth.CaptureCookiesAndEval(ctx, targetWS, extractTikTokJS, false, false)
			if cErr != nil {
				continue
			}

			var tiktokCookies []geminiauth.CapturedBrowserCookie
			hasSession := false
			var earliestExp time.Time
			for _, c := range cookies {
				if !strings.Contains(c.Domain, "tiktok.com") {
					continue
				}
				tiktokCookies = append(tiktokCookies, c)
				if (c.Name == "sessionid" || c.Name == "sid_tt" || c.Name == "sessionid_ss") && strings.TrimSpace(c.Value) != "" {
					hasSession = true
					if c.Expires > 0 {
						exp := time.Unix(int64(c.Expires), 0).UTC()
						if earliestExp.IsZero() || exp.Before(earliestExp) {
							earliestExp = exp
						}
					}
				}
			}
			if !hasSession {
				continue
			}

			var info struct {
				Handle string `json:"handle"`
				Avatar string `json:"avatar"`
			}
			_ = json.Unmarshal([]byte(evalRaw), &info)
			handle := firstNonEmpty(info.Handle, "@tiktok")
			expiresAt := ""
			if !earliestExp.IsZero() {
				expiresAt = earliestExp.Format(time.RFC3339)
			}

			ch := DiscoveredChannel{
				ID:        handle,
				Platform:  "tiktok",
				Name:      "TikTok " + handle,
				Handle:    handle,
				AvatarURL: info.Avatar,
				Credentials: map[string]string{
					"authMode":       "browser_session",
					"sessionCookies": geminiauth.MarshalCookiesCompact(tiktokCookies),
					"publishMode":    "direct",
					"privacyLevel":   "PUBLIC_TO_EVERYONE",
					"expiresAt":      expiresAt,
					"avatarUrl":      info.Avatar,
				},
			}
			saved, saveErr := h.upsertDiscoveredChannel(ch)
			_, _, _ = geminiauth.CaptureCookiesAndEval(ctx, targetWS, "", false, true)
			if saveErr != nil {
				h.updateSession(sessionID, func(s *ChannelConnectSession) {
					s.Status = "error"
					s.Stage = "error"
					s.Error = "Signed in to TikTok, but failed to save encrypted session."
					s.EndedAt = time.Now().UTC().Format(time.RFC3339)
				})
				return
			}

			h.updateSession(sessionID, func(s *ChannelConnectSession) {
				s.Stage = "connected"
				s.Status = "connected"
				s.Message = fmt.Sprintf("Connected TikTok (%s)!", handle)
				s.SavedIDs = []string{saved.ID}
				s.EndedAt = time.Now().UTC().Format(time.RFC3339)
			})
			return
		}
	}
}

// --- 4. Telegram Simplified 2-Step Verify & Auto-Detect ---

func normalizeTelegramChatID(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "https://t.me/")
	s = strings.TrimPrefix(s, "http://t.me/")
	s = strings.TrimPrefix(s, "t.me/")
	s = strings.TrimSuffix(s, "/")
	if strings.HasPrefix(s, "-") || (len(s) > 0 && s[0] >= '0' && s[0] <= '9') {
		return s
	}
	if !strings.HasPrefix(s, "@") {
		return "@" + s
	}
	return s
}

func (h *Handler) handleTelegramVerifyAndSave(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BotToken string `json:"botToken"`
		ChatID   string `json:"chatId"`
		Name     string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	botToken := strings.TrimSpace(req.BotToken)
	chatID := normalizeTelegramChatID(req.ChatID)
	if botToken == "" || chatID == "" {
		httpjson.Error(w, http.StatusBadRequest, "Please enter both your Telegram Bot Token and @channel_username.")
		return
	}

	base, err := h.telegramBase()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Step 1: Verify Bot Token via getMe
	meReq, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, fmt.Sprintf("%s/bot%s/getMe", base, botToken), nil)
	meResp, err := h.httpClient.Do(meReq)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, "Could not reach Telegram. Check your internet connection and try again.")
		return
	}
	meRaw, _ := io.ReadAll(io.LimitReader(meResp.Body, 256*1024))
	meResp.Body.Close()
	var meData struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"result"`
	}
	_ = json.Unmarshal(meRaw, &meData)
	if !meData.OK {
		httpjson.Error(w, http.StatusBadRequest, "That Bot Token is not valid. Copy the full token from @BotFather and try again.")
		return
	}

	// Step 2: Auto-detect Channel via getChat
	chatReq, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, fmt.Sprintf("%s/bot%s/getChat?chat_id=%s", base, botToken, url.QueryEscape(chatID)), nil)
	chatResp, err := h.httpClient.Do(chatReq)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, "Could not verify channel with Telegram. Please try again.")
		return
	}
	chatRaw, _ := io.ReadAll(io.LimitReader(chatResp.Body, 256*1024))
	chatResp.Body.Close()
	var chatData struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			ID       int64  `json:"id"`
			Title    string `json:"title"`
			Username string `json:"username"`
			Type     string `json:"type"`
		} `json:"result"`
	}
	_ = json.Unmarshal(chatRaw, &chatData)
	if !chatData.OK {
		httpjson.Error(w, http.StatusBadRequest, fmt.Sprintf("Channel %s was not found. Make sure @%s is added as an Admin in that channel.", chatID, meData.Result.Username))
		return
	}

	// Step 3: Check bot is Admin in channel (best-effort)
	if meData.Result.ID > 0 {
		memURL := fmt.Sprintf("%s/bot%s/getChatMember?chat_id=%s&user_id=%d", base, botToken, url.QueryEscape(chatID), meData.Result.ID)
		if memReq, mErr := http.NewRequestWithContext(r.Context(), http.MethodGet, memURL, nil); mErr == nil {
			if memResp, mErr := h.httpClient.Do(memReq); mErr == nil {
				memRaw, _ := io.ReadAll(io.LimitReader(memResp.Body, 256*1024))
				memResp.Body.Close()
				var memData struct {
					OK     bool `json:"ok"`
					Result struct {
						Status string `json:"status"`
					} `json:"result"`
				}
				if json.Unmarshal(memRaw, &memData) == nil && memData.OK {
					st := strings.ToLower(memData.Result.Status)
					if st != "administrator" && st != "creator" {
						httpjson.Error(w, http.StatusBadRequest, fmt.Sprintf("Bot @%s is not an Admin in %q yet. Add it as an Admin with Post Messages permission, then click Verify again.", meData.Result.Username, chatData.Result.Title))
						return
					}
				}
			}
		}
	}

	handle := chatID
	if chatData.Result.Username != "" {
		handle = "@" + chatData.Result.Username
	}
	displayName := firstNonEmpty(req.Name, chatData.Result.Title, handle)
	ch := DiscoveredChannel{
		ID:       fmt.Sprintf("%d", chatData.Result.ID),
		Platform: "telegram",
		Name:     displayName,
		Handle:   handle,
		Credentials: map[string]string{
			"botToken":    botToken,
			"chatId":      handle,
			"botUsername": "@" + meData.Result.Username,
			"chatTitle":   chatData.Result.Title,
			"chatType":    chatData.Result.Type,
		},
	}
	saved, err := h.upsertDiscoveredChannel(ch)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to save Telegram channel: "+err.Error())
		return
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":          true,
		"destination": saved,
		"botUsername": "@" + meData.Result.Username,
		"channelName": displayName,
		"handle":      handle,
	})
}

// --- Shared Save Selected Discovered Channels ---

func (h *Handler) handleSaveDiscoveredChannels(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SessionID   string   `json:"sessionId"`
		SelectedIDs []string `json:"selectedIds"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	h.channelAuthMu.Lock()
	sess, ok := h.channelSessions[strings.TrimSpace(req.SessionID)]
	var discovered []DiscoveredChannel
	if ok {
		discovered = make([]DiscoveredChannel, len(sess.Discovered))
		copy(discovered, sess.Discovered)
	}
	h.channelAuthMu.Unlock()

	if !ok || len(discovered) == 0 {
		httpjson.Error(w, http.StatusNotFound, "No discovered channels found for this session. Please click Connect again.")
		return
	}

	selectedSet := map[string]bool{}
	for _, id := range req.SelectedIDs {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			selectedSet[trimmed] = true
		}
	}

	saved := make([]db.SocialDestination, 0, len(discovered))
	savedIDs := make([]string, 0, len(discovered))
	for _, ch := range discovered {
		if len(selectedSet) > 0 && !selectedSet[ch.ID] {
			continue
		}
		dest, err := h.upsertDiscoveredChannel(ch)
		if err != nil {
			httpjson.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		saved = append(saved, *dest)
		savedIDs = append(savedIDs, dest.ID)
	}

	h.updateSession(req.SessionID, func(s *ChannelConnectSession) {
		s.Status = "connected"
		s.Stage = "connected"
		s.Message = fmt.Sprintf("Connected %d channel(s)!", len(saved))
		s.SavedIDs = savedIDs
		s.EndedAt = time.Now().UTC().Format(time.RFC3339)
	})

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":           true,
		"count":        len(saved),
		"destinations": saved,
	})
}

func (h *Handler) existingDestinationMap(platform string) map[string]db.SocialDestination {
	out := map[string]db.SocialDestination{}
	if h.socialDB == nil {
		return out
	}
	if dests, err := h.socialDB.ListDestinations(); err == nil {
		for _, d := range dests {
			if d.Platform == platform && strings.TrimSpace(d.AccountIdentifier) != "" {
				out[strings.TrimSpace(d.AccountIdentifier)] = d
			}
		}
	}
	return out
}

func (h *Handler) upsertDiscoveredChannel(ch DiscoveredChannel) (*db.SocialDestination, error) {
	enc, err := h.cipher.EncryptMap(ch.Credentials)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt credentials: %w", err)
	}
	hint := ""
	for _, k := range []string{"accessToken", "refreshToken", "botToken", "sessionCookies"} {
		if v := strings.TrimSpace(ch.Credentials[k]); v != "" {
			hint = crypto.MaskSecret(v)
			break
		}
	}

	existing := h.existingDestinationMap(ch.Platform)
	id := db.NewShortID("dest")
	if ex, ok := existing[strings.TrimSpace(ch.ID)]; ok && ex.ID != "" {
		id = ex.ID
	}

	now := time.Now().UTC().Format(time.RFC3339)
	dest := db.SocialDestination{
		ID:                 id,
		Platform:           ch.Platform,
		Name:               firstNonEmpty(ch.Name, ch.Handle, ch.Platform),
		Handle:             firstNonEmpty(ch.Handle, ch.Name),
		AccountIdentifier:  strings.TrimSpace(ch.ID),
		EncryptedCreds:     enc,
		HasCredentials:     len(ch.Credentials) > 0,
		CredentialHint:     hint,
		Enabled:            true,
		Status:             "connected",
		PermissionsSummary: fmt.Sprintf("Connected (%s) · encrypted locally", ch.Platform),
		LastCheckedAt:      now,
		LastError:          "",
	}
	if err := h.socialDB.UpsertDestination(dest); err != nil {
		return nil, err
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "channel_connect",
		Status:          "ok",
		Detail:          fmt.Sprintf("Connected %s channel %s (%s)", dest.Platform, dest.Name, dest.Handle),
	})
	return &dest, nil
}
