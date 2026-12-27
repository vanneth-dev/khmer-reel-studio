package settings

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"gemini-tts-studio/go/internal/autostart"
	"gemini-tts-studio/go/internal/config"
	"gemini-tts-studio/go/internal/crypto"
	"gemini-tts-studio/go/internal/db"
	"gemini-tts-studio/go/internal/geminiauth"
	"gemini-tts-studio/go/internal/httpjson"
	"gemini-tts-studio/go/internal/updater"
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
	{Key: "default_voice", EnvKey: "", IsSecret: false, Default: "Gemini-Desktop-Listen"},
	{Key: "default_style", EnvKey: "", IsSecret: false, Default: "charon-first-take"},
	{Key: "setup_dismissed", EnvKey: "", IsSecret: false, Default: "false"},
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
}

func NewHandler(cfg config.AppConfig, socialDB *db.SocialDB, cipher *crypto.TokenCipher, geminiAuth *geminiauth.Manager) *Handler {
	return &Handler{
		cfg:        cfg,
		db:         socialDB,
		cipher:     cipher,
		geminiAuth: geminiAuth,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/settings", h.handleGet)
	mux.HandleFunc("PUT /api/settings", h.handleUpdate)
	mux.HandleFunc("POST /api/settings/autostart", h.handleAutoStart)
	mux.HandleFunc("GET /api/settings/update", h.handleCheckUpdate)
	mux.HandleFunc("POST /api/settings/update/apply", h.handleApplyUpdate)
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

	_, ffmpegErr := exec.LookPath("ffmpeg")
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

	return map[string]any{
		"ok":            true,
		"appVersion":    updater.Version,
		"values":        values,
		"secretsSet":    secretsSet,
		"maskedSecrets": maskedSecrets,
		"autostart":     autostart.Status(h.cfg.StudioRoot),
		"readiness": map[string]any{
			"browserReady":       browserPath != "",
			"browserPath":        browserPath,
			"obscuraReady":       obscuraPath != "",
			"obscuraPath":        obscuraPath,
			"geminiReady":        geminiHealthy > 0,
			"geminiHealthyCount": geminiHealthy,
			"geminiTotalCount":   geminiTotal,
			"ffmpegReady":        ffmpegErr == nil,
			"dbEncrypted":        h.cipher != nil,
			"encryptionSource":   h.cipher.Source(),
			"inDocker":           dockerErr == nil,
		},
	}
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	httpjson.Write(w, http.StatusOK, h.buildSnapshot())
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

func (h *Handler) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	info := updater.Check(r.Context())
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":     info.Error == "",
		"update": info,
		"error":  info.Error,
	})
}

func (h *Handler) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	res, err := updater.Apply(r.Context())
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
