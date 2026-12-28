package hub

import (
	"bytes"
	"encoding/json"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestChannelHub(t *testing.T, cfg config.AppConfig) (*Handler, *http.ServeMux) {
	t.Helper()
	tmp := t.TempDir()
	cfg.StudioRoot = tmp
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == "" {
		cfg.Port = "8787"
	}
	socialDB := db.NewSocialDB(filepath.Join(tmp, "studio.db"))
	socialDB.InitHubSchema()
	socialDB.InitResearchSchema()
	t.Cleanup(func() { _ = socialDB.Close() })

	cipher := crypto.NewTokenCipher(tmp)
	h := NewHandler(cfg, socialDB, cipher, nil, nil, nil, nil, nil, &http.Client{Timeout: 5 * time.Second})
	mux := http.NewServeMux()
	h.Register(mux)
	return h, mux
}

func TestMetaDiscoverAndSaveFacebookAndInstagram(t *testing.T) {
	mockMeta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/oauth/access_token") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "long-lived-user-token",
				"expires_in":   5184000,
			})
			return
		}
		if strings.Contains(r.URL.Path, "/me/accounts") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":           "100200300",
						"name":         "Khmer Tech Reels",
						"username":     "khmertechreels",
						"category":     "Digital Creator",
						"access_token": "page-token-xyz",
						"fan_count":    12500,
						"picture": map[string]any{
							"data": map[string]any{"url": "https://img.example.com/fb.jpg"},
						},
						"instagram_business_account": map[string]any{
							"id":                  "17841400999",
							"username":            "khmertech.ig",
							"name":                "Khmer Tech IG",
							"profile_picture_url": "https://img.example.com/ig.jpg",
							"followers_count":     8400,
						},
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockMeta.Close()

	var cfg config.AppConfig
	cfg.Facebook.GraphBaseURL = mockMeta.URL
	cfg.Facebook.GraphAPIVersion = "v21.0"
	cfg.Facebook.AppID = "app-1"
	cfg.Facebook.AppSecret = "sec-1"
	h, mux := newTestChannelHub(t, cfg)

	// Step 1: Start Meta connect with userAccessToken (fast discovery)
	body := bytes.NewBufferString(`{"userAccessToken":"short-token"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/channels/connect/meta/start", body)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("meta start failed: %d %s", rec.Code, rec.Body.String())
	}
	var startRes struct {
		OK      bool                  `json:"ok"`
		Session ChannelConnectSession `json:"session"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &startRes); err != nil {
		t.Fatal(err)
	}
	if startRes.Session.Status != "selecting" || len(startRes.Session.Discovered) != 2 {
		t.Fatalf("expected 2 discovered channels (FB + IG), got status=%s len=%d", startRes.Session.Status, len(startRes.Session.Discovered))
	}

	// Step 2: Save both selected channels encrypted in SQLite
	savePayload, _ := json.Marshal(map[string]any{
		"sessionId":   startRes.Session.SessionID,
		"selectedIds": []string{"100200300", "17841400999"},
	})
	saveReq := httptest.NewRequest(http.MethodPost, "/api/channels/connect/meta/save", bytes.NewReader(savePayload))
	saveRec := httptest.NewRecorder()
	mux.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("meta save failed: %d %s", saveRec.Code, saveRec.Body.String())
	}

	dests, err := h.socialDB.ListDestinations()
	if err != nil || len(dests) != 2 {
		t.Fatalf("expected 2 saved destinations, got %d err=%v", len(dests), err)
	}
	for _, d := range dests {
		if !strings.HasPrefix(d.EncryptedCreds, "enc:v1:") {
			t.Fatalf("expected encrypted credentials for %s, got %q", d.Platform, d.EncryptedCreds)
		}
		if d.Status != "connected" {
			t.Fatalf("expected connected status, got %q", d.Status)
		}
	}
}

func TestYouTubeOAuthCallbackAndSave(t *testing.T) {
	mockGoogle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "yt-access-123",
				"refresh_token": "yt-refresh-456",
				"expires_in":    3600,
			})
			return
		}
		if strings.Contains(r.URL.Path, "/youtube/v3/channels") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id": "UC123456789",
						"snippet": map[string]any{
							"title":     "Khmer Creator Studio",
							"customUrl": "@khmercreator",
							"thumbnails": map[string]any{
								"default": map[string]any{"url": "https://img.example.com/yt.jpg"},
							},
						},
						"statistics": map[string]any{"subscriberCount": "4200"},
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockGoogle.Close()

	var cfg config.AppConfig
	cfg.YouTube.APIBaseURL = mockGoogle.URL
	cfg.YouTube.OAuthTokenURL = mockGoogle.URL + "/token"
	h, mux := newTestChannelHub(t, cfg)

	sessID := "ch-youtube-test1"
	h.saveSession(&ChannelConnectSession{
		SessionID:    sessID,
		Platform:     "youtube",
		Mode:         "oauth",
		Stage:        "waiting_signin",
		Status:       "pending",
		clientID:     "cid",
		clientSecret: "csec",
		redirectURI:  "http://127.0.0.1:8787/api/channels/connect/youtube/callback",
		StartedAt:    time.Now().UTC().Format(time.RFC3339),
	})

	cbReq := httptest.NewRequest(http.MethodGet, "/api/channels/connect/youtube/callback?state="+sessID+"&code=auth-code-1", nil)
	cbRec := httptest.NewRecorder()
	mux.ServeHTTP(cbRec, cbReq)
	if cbRec.Code != http.StatusOK {
		t.Fatalf("youtube callback failed: %d", cbRec.Code)
	}

	sess := h.getSessionCopy(sessID)
	if sess == nil || sess.Status != "selecting" || len(sess.Discovered) != 1 {
		t.Fatalf("expected 1 discovered YouTube channel, got %+v", sess)
	}
	if sess.Discovered[0].AvatarURL != "https://img.example.com/yt.jpg" {
		t.Fatalf("expected avatar URL, got %q", sess.Discovered[0].AvatarURL)
	}

	saveReq := httptest.NewRequest(http.MethodPost, "/api/channels/connect/youtube/save", bytes.NewBufferString(`{"sessionId":"`+sessID+`","selectedIds":["UC123456789"]}`))
	saveRec := httptest.NewRecorder()
	mux.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("youtube save failed: %d %s", saveRec.Code, saveRec.Body.String())
	}
	dests, _ := h.socialDB.ListDestinations()
	if len(dests) != 1 || dests[0].Platform != "youtube" || dests[0].Handle != "@khmercreator" {
		t.Fatalf("unexpected saved YouTube destination: %+v", dests)
	}
}

func TestTelegramVerifyAndAutoDetect(t *testing.T) {
	mockTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":     true,
				"result": map[string]any{"id": 999, "username": "khmer_studio_bot"},
			})
		case strings.HasSuffix(r.URL.Path, "/getChat"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": true,
				"result": map[string]any{
					"id":       -1001234567890,
					"title":    "Khmer Daily Reels",
					"username": "khmerdailyreels",
					"type":     "channel",
				},
			})
		case strings.HasSuffix(r.URL.Path, "/getChatMember"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":     true,
				"result": map[string]any{"status": "administrator"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockTG.Close()

	t.Setenv("TELEGRAM_API_BASE_URL", mockTG.URL)
	h, mux := newTestChannelHub(t, config.AppConfig{})

	req := httptest.NewRequest(http.MethodPost, "/api/channels/connect/telegram/verify-save",
		bytes.NewBufferString(`{"botToken":"12345:AAH_TEST","chatId":"https://t.me/khmerdailyreels"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("telegram verify-save failed: %d %s", rec.Code, rec.Body.String())
	}

	dests, _ := h.socialDB.ListDestinations()
	if len(dests) != 1 || dests[0].Name != "Khmer Daily Reels" || dests[0].Handle != "@khmerdailyreels" {
		t.Fatalf("unexpected telegram destination: %+v", dests)
	}
}

func TestTikTokBrowserSessionHealthAndOverview(t *testing.T) {
	h, mux := newTestChannelHub(t, config.AppConfig{})

	_, err := h.upsertDiscoveredChannel(DiscoveredChannel{
		ID:        "@khmercreator",
		Platform:  "tiktok",
		Name:      "TikTok @khmercreator",
		Handle:    "@khmercreator",
		AvatarURL: "https://img.example.com/tt.jpg",
		Credentials: map[string]string{
			"authMode":       "browser_session",
			"sessionCookies": `[{"name":"sessionid","value":"abc"}]`,
			"expiresAt":      time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
			"avatarUrl":      "https://img.example.com/tt.jpg",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify overview endpoint returns all 5 platforms with TikTok connected
	req := httptest.NewRequest(http.MethodGet, "/api/channels/overview", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("overview failed: %d %s", rec.Code, rec.Body.String())
	}
	var ov struct {
		OK        bool                      `json:"ok"`
		Platforms []ChannelPlatformOverview `json:"platforms"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatal(err)
	}
	if len(ov.Platforms) != 5 {
		t.Fatalf("expected 5 platforms, got %d", len(ov.Platforms))
	}
	foundTT := false
	for _, p := range ov.Platforms {
		if p.Platform == "tiktok" {
			foundTT = true
			if p.Status != "connected" || len(p.Accounts) != 1 || p.Accounts[0].AvatarURL != "https://img.example.com/tt.jpg" {
				t.Fatalf("unexpected tiktok overview: %+v", p)
			}
		}
	}
	if !foundTT {
		t.Fatal("tiktok platform missing from overview")
	}
}

func TestOAuthBrokerZeroKeyYouTubeAndMetaConnect(t *testing.T) {
	mockBroker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/youtube/refresh" && r.Method == http.MethodPost {
			var body struct {
				RefreshToken string `json:"refresh_token"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.RefreshToken != "broker-yt-refresh" {
				http.Error(w, "bad refresh token", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "fresh-broker-access-token",
				"expires_in":   3600,
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockBroker.Close()

	mockGoogle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/youtube/v3/channels") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id": "UC_BROKER_1",
						"snippet": map[string]any{
							"title":     "Zero Key Creator",
							"customUrl": "@zerokey",
							"thumbnails": map[string]any{
								"medium": map[string]any{"url": "https://img.example.com/zk.jpg"},
							},
						},
						"statistics": map[string]any{"subscriberCount": "500"},
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockGoogle.Close()

	mockMeta := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/me/accounts") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{
					{
						"id":           "PAGE_BROKER_1",
						"name":         "Khmer Easy Page",
						"username":     "khmereasy",
						"access_token": "never-expiring-page-token",
						"fan_count":    4200,
						"picture":      map[string]any{"data": map[string]any{"url": "https://img.example.com/fb.jpg"}},
					},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer mockMeta.Close()

	var cfg config.AppConfig
	cfg.OAuthBrokerURL = mockBroker.URL
	cfg.YouTube.APIBaseURL = mockGoogle.URL
	cfg.Facebook.GraphBaseURL = mockMeta.URL
	cfg.Facebook.GraphAPIVersion = "v21.0"
	h, mux := newTestChannelHub(t, cfg)

	// 1. Overview should report 1-click ready for YouTube & Facebook even with zero local API keys.
	ovReq := httptest.NewRequest(http.MethodGet, "/api/channels/overview", nil)
	ovRec := httptest.NewRecorder()
	mux.ServeHTTP(ovRec, ovReq)
	if ovRec.Code != http.StatusOK {
		t.Fatalf("overview failed: %d %s", ovRec.Code, ovRec.Body.String())
	}
	var ov struct {
		OK                    bool                      `json:"ok"`
		OAuthBrokerConfigured bool                      `json:"oauthBrokerConfigured"`
		Platforms             []ChannelPlatformOverview `json:"platforms"`
	}
	if err := json.Unmarshal(ovRec.Body.Bytes(), &ov); err != nil {
		t.Fatal(err)
	}
	if !ov.OAuthBrokerConfigured {
		t.Fatal("expected oauthBrokerConfigured=true")
	}
	for _, p := range ov.Platforms {
		if (p.Platform == "youtube" || p.Platform == "facebook") && !p.HasOneClickReady {
			t.Fatalf("expected %s to have hasOneClickReady=true with broker", p.Platform)
		}
	}

	// 2. YouTube broker callback -> discover -> save -> refresh via broker
	ytSessID := "ch-youtube-broker-1"
	h.saveSession(&ChannelConnectSession{
		SessionID: ytSessID,
		Platform:  "youtube",
		Mode:      "oauth",
		Stage:     "waiting_signin",
		Status:    "pending",
		brokerURL: mockBroker.URL,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	})
	ytCB := httptest.NewRequest(http.MethodGet, "/api/channels/connect/youtube/callback?state="+ytSessID+"&broker=1&access_token=init-tok&refresh_token=broker-yt-refresh", nil)
	ytRec := httptest.NewRecorder()
	mux.ServeHTTP(ytRec, ytCB)
	if ytRec.Code != http.StatusOK {
		t.Fatalf("youtube broker callback failed: %d", ytRec.Code)
	}
	ytSess := h.getSessionCopy(ytSessID)
	if ytSess == nil || ytSess.Status != "selecting" || len(ytSess.Discovered) != 1 {
		t.Fatalf("expected 1 discovered YouTube channel, got %+v", ytSess)
	}
	ytSave := httptest.NewRequest(http.MethodPost, "/api/channels/connect/youtube/save", bytes.NewBufferString(`{"sessionId":"`+ytSessID+`","selectedIds":["UC_BROKER_1"]}`))
	ytSaveRec := httptest.NewRecorder()
	mux.ServeHTTP(ytSaveRec, ytSave)
	if ytSaveRec.Code != http.StatusOK {
		t.Fatalf("youtube broker save failed: %d %s", ytSaveRec.Code, ytSaveRec.Body.String())
	}

	refreshed, err := h.exchangeYouTubeRefreshToken(t.Context(), "", "", "broker-yt-refresh")
	if err != nil || refreshed != "fresh-broker-access-token" {
		t.Fatalf("expected broker YouTube refresh to succeed, got token=%q err=%v", refreshed, err)
	}

	// 3. Meta broker callback -> discover -> save
	fbSessID := "ch-meta-broker-1"
	h.saveSession(&ChannelConnectSession{
		SessionID: fbSessID,
		Platform:  "facebook",
		Mode:      "oauth",
		Stage:     "waiting_signin",
		Status:    "pending",
		brokerURL: mockBroker.URL,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	})
	fbCB := httptest.NewRequest(http.MethodGet, "/api/channels/connect/meta/callback?state="+fbSessID+"&broker=1&user_access_token=long-lived-user-tok", nil)
	fbRec := httptest.NewRecorder()
	mux.ServeHTTP(fbRec, fbCB)
	if fbRec.Code != http.StatusOK {
		t.Fatalf("meta broker callback failed: %d", fbRec.Code)
	}
	fbSess := h.getSessionCopy(fbSessID)
	if fbSess == nil || fbSess.Status != "selecting" || len(fbSess.Discovered) != 1 {
		t.Fatalf("expected 1 discovered Facebook page, got %+v", fbSess)
	}
	fbSave := httptest.NewRequest(http.MethodPost, "/api/channels/connect/meta/save", bytes.NewBufferString(`{"sessionId":"`+fbSessID+`","selectedIds":["PAGE_BROKER_1"]}`))
	fbSaveRec := httptest.NewRecorder()
	mux.ServeHTTP(fbSaveRec, fbSave)
	if fbSaveRec.Code != http.StatusOK {
		t.Fatalf("meta broker save failed: %d %s", fbSaveRec.Code, fbSaveRec.Body.String())
	}
}
