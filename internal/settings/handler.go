package settings

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/autostart"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/updater"
)

type settingSpec struct {
	Key      string
	EnvKey   string
	IsSecret bool
	Default  string
}

var allowedSettings = []settingSpec{
	{Key: "studio_name", EnvKey: "", IsSecret: false, Default: "Khmer Reel Studio"},
	{Key: "timezone", EnvKey: "TZ", IsSecret: false, Default: "Asia/Phnom_Penh"},
	{Key: "default_voice", EnvKey: "", IsSecret: false, Default: config.DesktopTTSVoice},
	{Key: "default_style", EnvKey: "", IsSecret: false, Default: "charon-first-take"},
	{Key: "default_video_format", EnvKey: "", IsSecret: false, Default: "9:16"},
	{Key: "manual_review_first", EnvKey: "", IsSecret: false, Default: "true"},
	{Key: "setup_dismissed", EnvKey: "", IsSecret: false, Default: "false"},
	{Key: "local_ai_agent", EnvKey: "TTS_LOCAL_AGENT", IsSecret: false, Default: "auto"},
	{Key: "local_ai_agents_enabled", EnvKey: "TTS_LOCAL_AGENTS_ENABLED", IsSecret: false, Default: ""},
	{Key: "ollama_model", EnvKey: "TTS_OLLAMA_MODEL", IsSecret: false, Default: ""},
	{Key: "local_llm_url", EnvKey: "TTS_LOCAL_LLM_URL", IsSecret: false, Default: ""},
	{Key: "local_llm_model", EnvKey: "TTS_LOCAL_LLM_MODEL", IsSecret: false, Default: ""},
	{Key: "gemini_api_key", EnvKey: "GEMINI_API_KEY", IsSecret: true},
	{Key: "facebook_app_id", EnvKey: "FACEBOOK_APP_ID", IsSecret: false},
	{Key: "facebook_app_secret", EnvKey: "FACEBOOK_APP_SECRET", IsSecret: true},
	{Key: "facebook_page_id", EnvKey: "FACEBOOK_PAGE_ID", IsSecret: false},
	{Key: "facebook_page_token", EnvKey: "FACEBOOK_PAGE_ACCESS_TOKEN", IsSecret: true},
	{Key: "youtube_client_id", EnvKey: "YOUTUBE_CLIENT_ID", IsSecret: false},
	{Key: "youtube_client_secret", EnvKey: "YOUTUBE_CLIENT_SECRET", IsSecret: true},
	{Key: "youtube_refresh_token", EnvKey: "YOUTUBE_REFRESH_TOKEN", IsSecret: true},
}

type Handler struct {
	cfg        config.AppConfig
	db         *db.SocialDB
	cipher     *crypto.TokenCipher
	geminiAuth *geminiauth.Manager
	installMgr *deps.InstallManager
}

const backgroundRunningSettingKey = "BACKGROUND_RUNNING"

func NewHandler(cfg config.AppConfig, socialDB *db.SocialDB, cipher *crypto.TokenCipher, geminiAuth *geminiauth.Manager) *Handler {
	h := &Handler{
		cfg:        cfg,
		db:         socialDB,
		cipher:     cipher,
		geminiAuth: geminiAuth,
		installMgr: deps.NewInstallManager(),
	}
	h.readBackgroundRunning()
	return h
}

func (h *Handler) readBackgroundRunning() bool {
	val := true
	if h.db != nil {
		if rows, err := h.db.ListAppSettings(); err == nil {
			for _, r := range rows {
				if r.Key == backgroundRunningSettingKey {
					val = strings.EqualFold(strings.TrimSpace(r.Value), "true")
					break
				}
			}
		}
	}
	autostart.SetBackgroundRunning(val)
	return val
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/settings", h.handleGet)
	mux.HandleFunc("PUT /api/settings", h.handleUpdate)
	mux.HandleFunc("GET /api/settings/local-agents", h.handleListLocalAgents)
	mux.HandleFunc("GET /api/settings/local-agents/models", h.handleListLocalAgentModels)
	mux.HandleFunc("GET /api/settings/env", h.handleGetEnv)
	mux.HandleFunc("PUT /api/settings/env", h.handleSaveEnv)
	mux.HandleFunc("POST /api/settings/autostart", h.handleAutoStart)
	mux.HandleFunc("POST /api/settings/background", h.handleBackgroundRunning)
	mux.HandleFunc("GET /api/settings/update", h.handleCheckUpdate)
	mux.HandleFunc("POST /api/settings/update/apply", h.handleApplyUpdate)
	mux.HandleFunc("POST /api/settings/restart", h.handleRestartApp)
	mux.HandleFunc("POST /api/settings/test-connection", h.handleTestConnection)
	mux.HandleFunc("POST /api/settings/install-ffmpeg", h.handleInstallFFmpeg)
	mux.HandleFunc("POST /api/settings/install-dep", h.handleInstallDep)
	mux.HandleFunc("POST /api/settings/install-all-deps", h.handleInstallAllDeps)
	mux.HandleFunc("GET /api/settings/install-status", h.handleInstallStatus)
	mux.HandleFunc("POST /api/settings/install-cancel", h.handleInstallCancel)
}

func (h *Handler) ApplyToEnv() {
	rows, err := h.db.ListAppSettings()
	if err != nil {
		return
	}
	specByKey := make(map[string]settingSpec, len(allowedSettings))
	for _, sp := range allowedSettings {
		specByKey[sp.Key] = sp
	}
	for _, r := range rows {
		sp, ok := specByKey[r.Key]
		if !ok || sp.EnvKey == "" {
			continue
		}
		val := h.decryptValue(r.Value, r.IsSecret)
		if strings.TrimSpace(val) != "" {
			_ = os.Setenv(sp.EnvKey, strings.TrimSpace(val))
		}
	}
}

func (h *Handler) encryptValue(plain string) string {
	if h.cipher == nil || strings.TrimSpace(plain) == "" {
		return plain
	}
	enc, err := h.cipher.EncryptMap(map[string]string{"v": plain})
	if err != nil {
		return plain
	}
	return enc
}

func (h *Handler) decryptValue(raw string, isSecret bool) string {
	if !isSecret || h.cipher == nil || strings.TrimSpace(raw) == "" {
		return raw
	}
	if !strings.HasPrefix(raw, "enc:v1:") {
		return raw
	}
	m, err := h.cipher.DecryptMap(raw)
	if err != nil {
		return ""
	}
	return m["v"]
}

func (h *Handler) buildSnapshot() map[string]any {
	rows, _ := h.db.ListAppSettings()
	rowMap := make(map[string]db.AppSettingRow, len(rows))
	for _, r := range rows {
		rowMap[r.Key] = r
	}

	values := make(map[string]string, len(allowedSettings))
	secretsSet := make(map[string]bool)
	maskedSecrets := make(map[string]string)

	for _, sp := range allowedSettings {
		raw := sp.Default
		fromDB := false
		if r, ok := rowMap[sp.Key]; ok {
			raw = h.decryptValue(r.Value, r.IsSecret)
			fromDB = true
		} else if sp.EnvKey != "" {
			if envVal := strings.TrimSpace(os.Getenv(sp.EnvKey)); envVal != "" {
				raw = envVal
			}
		}

		if sp.IsSecret {
			hasVal := strings.TrimSpace(raw) != ""
			secretsSet[sp.Key] = hasVal
			if hasVal {
				maskedSecrets[sp.Key] = crypto.MaskSecret(raw)
			} else {
				maskedSecrets[sp.Key] = ""
			}
			values[sp.Key] = ""
		} else {
			if !fromDB && strings.TrimSpace(raw) == "" {
				raw = sp.Default
			}
			values[sp.Key] = raw
		}
	}

	ffmpegPath := deps.FindFFmpeg(h.cfg.StudioRoot)
	_, dockerErr := os.Stat("/.dockerenv")

	browserPath := ""
	obscuraPath := ""
	geminiHealthy := 0
	geminiTotal := 0
	if h.geminiAuth != nil {
		browserPath = h.geminiAuth.FindBrowser()
		obscuraPath = h.geminiAuth.FindObscura()
		snap := h.geminiAuth.StatusSnapshot()
		if v, ok := snap["healthyCount"].(int); ok {
			geminiHealthy = v
		}
		if v, ok := snap["totalCount"].(int); ok {
			geminiTotal = v
		}
	}

	encryptionSource := "none"
	if h.cipher != nil {
		encryptionSource = h.cipher.Source()
	}

	skillDeps := deps.CheckSkillDependencies(h.cfg.StudioRoot, browserPath)
	missingRequired := 0
	missingRecommended := 0
	for _, d := range skillDeps {
		if !d.Ready {
			if d.Category == "required" {
				missingRequired++
			} else {
				missingRecommended++
			}
		}
	}

	localAgentCatalog := config.CatalogLocalAgents()
	localAgentsInstalled := 0
	for _, a := range localAgentCatalog {
		if a.Installed {
			localAgentsInstalled++
		}
	}

	var autoCfg db.AutomationConfig
	if h.db != nil {
		autoCfg, _ = h.db.GetAutomationConfig()
	}
	as := autostart.Status(h.cfg.StudioRoot)
	bgEnabled := h.readBackgroundRunning()

	return map[string]any{
		"ok":            true,
		"appVersion":    updater.Version,
		"values":        values,
		"secretsSet":    secretsSet,
		"maskedSecrets": maskedSecrets,
		"autostart":     as,
		"backgroundRunning": map[string]any{
			"enabled":          bgEnabled,
			"autoStartEnabled": as.Enabled,
			"autopilotEnabled": autoCfg.Enabled || autoCfg.AutoGenEnabled || autoCfg.NewsResearchEnabled,
			"platform":         as.Platform,
			"supported":        as.Supported,
		},
		"readiness": map[string]any{
			"browserReady":                 browserPath != "",
			"browserPath":                  browserPath,
			"obscuraReady":                 obscuraPath != "",
			"obscuraPath":                  obscuraPath,
			"geminiReady":                  geminiHealthy > 0,
			"geminiHealthyCount":           geminiHealthy,
			"geminiTotalCount":             geminiTotal,
			"ffmpegReady":                  ffmpegPath != "",
			"ffmpegPath":                   ffmpegPath,
			"dbEncrypted":                  h.cipher != nil,
			"encryptionSource":             encryptionSource,
			"inDocker":                     dockerErr == nil,
			"skillDeps":                    skillDeps,
			"skillRequiredReady":           missingRequired == 0,
			"skillMissingRequiredCount":    missingRequired,
			"skillMissingRecommendedCount": missingRecommended,
			"localAgents":                  localAgentCatalog,
			"localAgentsInstalledCount":    localAgentsInstalled,
		},
	}
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	httpjson.Write(w, http.StatusOK, h.buildSnapshot())
}

func (h *Handler) handleListLocalAgents(w http.ResponseWriter, r *http.Request) {
	catalog := config.CatalogLocalAgents()
	var installed []config.LocalAgent
	videoCapable := 0
	for _, a := range catalog {
		if a.Installed {
			installed = append(installed, a)
			if a.SupportsVideo {
				videoCapable++
			}
		}
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":                true,
		"agents":            catalog,
		"installed":         installed,
		"installedCount":    len(installed),
		"videoCapableCount": videoCapable,
		"defaultAgent":      config.ResolveDefaultLocalAgent(h.cfg.DefaultLocalAgent, installed),
		"platform":          runtime.GOOS,
	})
}

func (h *Handler) handleListLocalAgentModels(w http.ResponseWriter, r *http.Request) {
	requested := strings.TrimSpace(r.URL.Query().Get("agent"))
	agentID, agentLabel, models := memory.ListLocalAgentModels(r.Context(), h.cfg, requested)
	if models == nil {
		models = []memory.LocalAgentModel{}
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":         true,
		"agentId":    agentID,
		"agentLabel": agentLabel,
		"models":     models,
	})
}

func (h *Handler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Values map[string]string `json:"values"`
		Clear  []string          `json:"clear"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
		return
	}

	specByKey := make(map[string]settingSpec, len(allowedSettings))
	for _, sp := range allowedSettings {
		specByKey[sp.Key] = sp
	}

	for _, k := range body.Clear {
		sp, ok := specByKey[k]
		if !ok {
			continue
		}
		_ = h.db.DeleteAppSetting(sp.Key)
		if sp.EnvKey != "" {
			_ = os.Unsetenv(sp.EnvKey)
		}
	}

	for k, v := range body.Values {
		sp, ok := specByKey[k]
		if !ok {
			continue
		}
		trimmed := strings.TrimSpace(v)
		if sp.IsSecret && trimmed == "" {
			continue
		}
		stored := trimmed
		if sp.IsSecret {
			stored = h.encryptValue(trimmed)
		}
		if err := h.db.SetAppSetting(sp.Key, stored, sp.IsSecret); err != nil {
			httpjson.Write(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if sp.EnvKey != "" {
			_ = os.Setenv(sp.EnvKey, trimmed)
		}
	}

	httpjson.Write(w, http.StatusOK, h.buildSnapshot())
}

func (h *Handler) handleAutoStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
		return
	}
	var err error
	if body.Enabled {
		_, err = autostart.Enable(h.cfg.StudioRoot)
	} else {
		_, err = autostart.Disable(h.cfg.StudioRoot)
	}
	if err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	httpjson.Write(w, http.StatusOK, h.buildSnapshot())
}

func (h *Handler) handleBackgroundRunning(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Enabled       bool  `json:"enabled"`
		SyncAutoStart *bool `json:"syncAutoStart"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&body); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
		return
	}

	valStr := "false"
	if body.Enabled {
		valStr = "true"
	}
	if h.db != nil {
		if err := h.db.SetAppSetting(backgroundRunningSettingKey, valStr, false); err != nil {
			httpjson.Write(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "Failed to save background running setting"})
			return
		}
	}
	autostart.SetBackgroundRunning(body.Enabled)

	syncAutoStart := true
	if body.SyncAutoStart != nil {
		syncAutoStart = *body.SyncAutoStart
	}
	if syncAutoStart && autostart.Status(h.cfg.StudioRoot).Supported {
		if body.Enabled {
			if _, err := autostart.Enable(h.cfg.StudioRoot); err != nil {
				log.Printf("WARN: failed to enable OS auto-start while enabling background running")
			}
		} else {
			if _, err := autostart.Disable(h.cfg.StudioRoot); err != nil {
				log.Printf("WARN: failed to disable OS auto-start while disabling background running")
			}
		}
	}

	h.handleGet(w, r)
}

func (h *Handler) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	info := updater.CheckForRoot(r.Context(), h.cfg.StudioRoot)
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":     info.Error == "",
		"update": info,
		"error":  info.Error,
	})
}

func (h *Handler) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ForceRebuild bool `json:"forceRebuild"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	res, err := updater.ApplyWithOptions(r.Context(), h.cfg.StudioRoot, body.ForceRebuild)
	if err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":     true,
		"result": res,
	})
}

func (h *Handler) handleRestartApp(w http.ResponseWriter, r *http.Request) {
	_, ok, reason := updater.CanSelfRestart()
	if !ok {
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":         false,
			"restarting": false,
			"error":      reason,
		})
		return
	}
	if err := updater.RestartSelf(450 * time.Millisecond); err != nil {
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":         false,
			"restarting": false,
			"error":      err.Error(),
		})
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":         true,
		"restarting": true,
		"message":    "Restarting Khmer Reel Studio...",
	})
}

func (h *Handler) resolveSettingValue(key string, overrides map[string]string) string {
	if overrides != nil {
		if v := strings.TrimSpace(overrides[key]); v != "" {
			return v
		}
	}
	rows, _ := h.db.ListAppSettings()
	for _, r := range rows {
		if r.Key == key {
			if v := strings.TrimSpace(h.decryptValue(r.Value, r.IsSecret)); v != "" {
				return v
			}
		}
	}
	for _, sp := range allowedSettings {
		if sp.Key == key && sp.EnvKey != "" {
			if v := strings.TrimSpace(os.Getenv(sp.EnvKey)); v != "" {
				return v
			}
		}
	}
	return ""
}

func (h *Handler) handleTestConnection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Target string            `json:"target"`
		Values map[string]string `json:"values"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Invalid request"})
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}

	switch strings.TrimSpace(body.Target) {
	case "gemini_web":
		if h.geminiAuth == nil {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Gemini browser sign-in manager is not initialized.",
			})
			return
		}
		snap := h.geminiAuth.StatusSnapshot()
		healthy, _ := snap["healthyCount"].(int)
		total, _ := snap["totalCount"].(int)
		if healthy > 0 {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": fmt.Sprintf("Gemini is connected (%d of %d active).", healthy, total),
			})
			return
		}
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": "Gemini is not signed in yet. Click 1-Click Sign In to connect.",
		})
		return

	case "gemini_api_key":
		key := h.resolveSettingValue("gemini_api_key", body.Values)
		if key == "" {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Enter a Gemini API key first.",
			})
			return
		}
		q := url.Values{}
		q.Set("key", key)
		endpoint := (&url.URL{
			Scheme:   "https",
			Host:     "generativelanguage.googleapis.com",
			Path:     "/v1beta/models",
			RawQuery: q.Encode(),
		}).String()
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint, nil)
		resp, err := client.Do(req)
		if err != nil {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Could not reach Google Gemini API.",
				"detail":  err.Error(),
			})
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "Gemini API key is valid and working.",
			})
			return
		}
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": "Gemini API key was rejected. Please check the key and try again.",
			"detail":  fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw))),
		})
		return

	case "facebook":
		pageID := h.resolveSettingValue("facebook_page_id", body.Values)
		token := h.resolveSettingValue("facebook_page_token", body.Values)
		if pageID == "" || token == "" {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Enter both Facebook Page ID and Page Access Token first.",
			})
			return
		}
		q := url.Values{}
		q.Set("fields", "id,name")
		q.Set("access_token", token)
		endpoint := (&url.URL{
			Scheme:   "https",
			Host:     "graph.facebook.com",
			Path:     "/v22.0/" + url.PathEscape(pageID),
			RawQuery: q.Encode(),
		}).String()
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint, nil)
		resp, err := client.Do(req)
		if err != nil {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Could not reach Facebook Graph API.",
				"detail":  err.Error(),
			})
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var parsed struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(raw, &parsed)
			msg := "Facebook Page token is valid."
			if parsed.Name != "" {
				msg = fmt.Sprintf("Connected to Facebook Page: %s", parsed.Name)
			}
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": msg,
			})
			return
		}
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": "Facebook Page credentials were rejected or expired.",
			"detail":  fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw))),
		})
		return

	case "youtube":
		clientID := h.resolveSettingValue("youtube_client_id", body.Values)
		clientSecret := h.resolveSettingValue("youtube_client_secret", body.Values)
		refreshToken := h.resolveSettingValue("youtube_refresh_token", body.Values)
		if clientID == "" || clientSecret == "" || refreshToken == "" {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Enter YouTube Client ID, Client Secret, and Refresh Token first.",
			})
			return
		}
		form := url.Values{}
		form.Set("client_id", clientID)
		form.Set("client_secret", clientSecret)
		form.Set("refresh_token", refreshToken)
		form.Set("grant_type", "refresh_token")
		endpoint := (&url.URL{
			Scheme: "https",
			Host:   "oauth2.googleapis.com",
			Path:   "/token",
		}).String()
		req, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := client.Do(req)
		if err != nil {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      false,
				"message": "Could not reach Google OAuth for YouTube.",
				"detail":  err.Error(),
			})
			return
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			httpjson.Write(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "YouTube OAuth credentials are valid.",
			})
			return
		}
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":      false,
			"message": "YouTube credentials were rejected. Please verify your Client ID, Secret, and Refresh Token.",
			"detail":  fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw))),
		})
		return

	default:
		httpjson.Write(w, http.StatusBadRequest, map[string]any{
			"ok":      false,
			"message": "Unsupported test target.",
		})
	}
}

func (h *Handler) handleInstallFFmpeg(w http.ResponseWriter, r *http.Request) {
	path, err := deps.InstallFFmpeg(r.Context(), h.cfg.StudioRoot)
	if err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": err.Error(),
		})
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":       true,
		"path":     path,
		"message":  "FFmpeg installed successfully.",
		"settings": h.buildSnapshot(),
	})
}

func (h *Handler) handleInstallDep(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.ID) == "" {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "Missing dependency id",
		})
		return
	}
	browserPath := ""
	if h.geminiAuth != nil {
		browserPath = h.geminiAuth.FindBrowser()
	}
	job := h.installMgr.Start(h.cfg.StudioRoot, browserPath, []string{strings.TrimSpace(body.ID)}, false)
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"job":     job,
		"message": job.Detail,
	})
}

func (h *Handler) handleInstallAllDeps(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IncludeRecommended bool `json:"includeRecommended"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	browserPath := ""
	if h.geminiAuth != nil {
		browserPath = h.geminiAuth.FindBrowser()
	}
	job := h.installMgr.Start(h.cfg.StudioRoot, browserPath, nil, body.IncludeRecommended)
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"job":     job,
		"message": job.Detail,
	})
}

func (h *Handler) handleInstallStatus(w http.ResponseWriter, r *http.Request) {
	job := h.installMgr.Status()
	resp := map[string]any{
		"ok":  true,
		"job": job,
	}
	if job.Status == "done" || job.Status == "error" || job.Status == "cancelled" {
		resp["settings"] = h.buildSnapshot()
	}
	httpjson.Write(w, http.StatusOK, resp)
}

func (h *Handler) handleInstallCancel(w http.ResponseWriter, r *http.Request) {
	job := h.installMgr.Cancel()
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":       true,
		"job":      job,
		"settings": h.buildSnapshot(),
	})
}

const maxRawEnvBytes = 256 * 1024

func (h *Handler) envFilePath() string {
	return filepath.Join(h.cfg.StudioRoot, ".env")
}

func (h *Handler) handleGetEnv(w http.ResponseWriter, r *http.Request) {
	envPath := h.envFilePath()
	var content string
	exists := false

	data, err := os.ReadFile(envPath)
	if err == nil {
		exists = true
		content = string(data)
	} else if !os.IsNotExist(err) {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to read .env: %v", err),
		})
		return
	}

	var example string
	if exBytes, exErr := os.ReadFile(filepath.Join(h.cfg.StudioRoot, ".env.example")); exErr == nil {
		example = string(exBytes)
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"path":    envPath,
		"exists":  exists,
		"content": content,
		"example": example,
	})
}

func (h *Handler) handleSaveEnv(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, maxRawEnvBytes+8192)).Decode(&body); err != nil {
		httpjson.Write(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": "Invalid JSON body",
		})
		return
	}
	if len(body.Content) > maxRawEnvBytes {
		httpjson.Write(w, http.StatusRequestEntityTooLarge, map[string]any{
			"ok":    false,
			"error": ".env content exceeds 256 KB limit",
		})
		return
	}

	normalized := strings.ReplaceAll(body.Content, "\r\n", "\n")
	if normalized != "" && !strings.HasSuffix(normalized, "\n") {
		normalized += "\n"
	}

	envPath := h.envFilePath()
	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to prepare .env directory: %v", err),
		})
		return
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(envPath), ".env.tmp-*")
	if err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to create temp .env file: %v", err),
		})
		return
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(0o600); err != nil {
		_ = tmpFile.Close()
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to set .env permissions: %v", err),
		})
		return
	}
	if _, err := tmpFile.WriteString(normalized); err != nil {
		_ = tmpFile.Close()
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to write .env: %v", err),
		})
		return
	}
	if err := tmpFile.Close(); err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to flush .env: %v", err),
		})
		return
	}
	if err := os.Rename(tmpPath, envPath); err != nil {
		httpjson.Write(w, http.StatusInternalServerError, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("Failed to save .env: %v", err),
		})
		return
	}
	cleanupTmp = false

	applied := applyRawEnvLines(normalized)

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":           true,
		"path":         envPath,
		"exists":       true,
		"content":      normalized,
		"appliedCount": applied,
		"settings":     h.buildSnapshot(),
	})
}

func applyRawEnvLines(content string) int {
	applied := 0
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		if key == "" || strings.ContainsAny(key, " \t") {
			continue
		}
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		_ = os.Setenv(key, val)
		applied++
	}
	return applied
}
