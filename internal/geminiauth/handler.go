package geminiauth

import (
	"encoding/json"
	"io"
	"khmer-reel-studio/go/internal/httpjson"
	"net/http"
	"strings"
)

type Handler struct {
	mgr *Manager
}

func NewHandler(mgr *Manager) *Handler {
	return &Handler{mgr: mgr}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/gemini-auth/status", h.handleStatus)
	mux.HandleFunc("POST /api/gemini-auth/accounts", h.handleCreateAccount)
	mux.HandleFunc("PATCH /api/gemini-auth/accounts/{id}", h.handleUpdateAccount)
	mux.HandleFunc("DELETE /api/gemini-auth/accounts/{id}", h.handleDeleteAccount)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/activate", h.handleActivate)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/login", h.handleStartLogin)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/login-cancel", h.handleCancelLogin)
	mux.HandleFunc("GET /api/gemini-auth/accounts/{id}/login-status", h.handleLoginStatus)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/check", h.handleCheckAccount)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/refresh", h.handleRefreshAccount)
	mux.HandleFunc("POST /api/gemini-auth/check-all", h.handleCheckAll)
	mux.HandleFunc("POST /api/gemini-auth/ask", h.handleAsk)
	mux.HandleFunc("POST /api/gemini-auth/engine", h.handleSaveEngine)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/import-cookies", h.handleImportCookies)
	mux.HandleFunc("POST /api/gemini-auth/accounts/{id}/open-desktop", h.handleOpenDesktopApp)
	mux.HandleFunc("POST /api/gemini-auth/open-browser", h.handleOpenDefaultBrowser)
	mux.HandleFunc("POST /api/gemini-auth/open-privacy-settings", h.handleOpenPrivacySettings)
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	httpjson.Write(w, http.StatusOK, h.mgr.StatusSnapshot())
}

func (h *Handler) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label         string `json:"label"`
		AutoKeepAlive *bool  `json:"autoKeepAlive"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&body); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	keepAlive := true
	if body.AutoKeepAlive != nil {
		keepAlive = *body.AutoKeepAlive
	}
	acc, err := h.mgr.CreateAccount(body.Label, keepAlive)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "account": acc})
}

func (h *Handler) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var body struct {
		Label         string `json:"label"`
		AutoKeepAlive *bool  `json:"autoKeepAlive"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&body); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	acc, err := h.mgr.UpdateAccount(id, body.Label, body.AutoKeepAlive)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "account": acc})
}

func (h *Handler) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := h.mgr.DeleteAccount(id); err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleActivate(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := h.mgr.SetActive(id); err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleStartLogin(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var body struct {
		ChromeProfile string `json:"chromeProfile"`
		Mode          string `json:"mode"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&body)
	}
	sess, err := h.mgr.StartLoginWithMode(id, body.Mode, body.ChromeProfile)
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "session": sess})
}

func (h *Handler) handleCancelLogin(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	h.mgr.CancelLogin(id)
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleLoginStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	sess := h.mgr.GetLoginSession(id)
	acc, _ := h.mgr.db.GetGeminiAuthAccount(id)
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"session": sess,
		"account": acc,
	})
}

func (h *Handler) handleCheckAccount(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	acc, err := h.mgr.CheckAccount(id, false)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "account": acc})
}

func (h *Handler) handleRefreshAccount(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	acc, err := h.mgr.RefreshAccount(id)
	if err != nil {
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":      false,
			"error":   err.Error(),
			"account": acc,
		})
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "account": acc})
}

func (h *Handler) handleCheckAll(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.mgr.CheckAll(true)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":       true,
		"accounts": accounts,
	})
}

func (h *Handler) handleAsk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AccountID string `json:"accountId"`
		Prompt    string `json:"prompt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&body); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	reply, acc, err := h.mgr.AskGeminiWeb(r.Context(), body.AccountID, body.Prompt)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"reply":   reply,
		"account": acc,
	})
}

func (h *Handler) handleSaveEngine(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BrowserPath string `json:"browserPath"`
		ObscuraPath string `json:"obscuraPath"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&body); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	if err := h.mgr.SaveEngineConfig(body.BrowserPath, body.ObscuraPath); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, h.mgr.StatusSnapshot())
}

func (h *Handler) handleImportCookies(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var body struct {
		Cookies string `json:"cookies"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 512*1024)).Decode(&body); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	acc, err := h.mgr.ImportCookies(id, body.Cookies)
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "account": acc})
}

func (h *Handler) handleOpenDesktopApp(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if err := h.mgr.OpenDesktopApp(id); err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleOpenDefaultBrowser(w http.ResponseWriter, r *http.Request) {
	if err := h.mgr.OpenDefaultBrowserLogin(); err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleOpenPrivacySettings(w http.ResponseWriter, r *http.Request) {
	if err := h.mgr.OpenPrivacySettings(); err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}
