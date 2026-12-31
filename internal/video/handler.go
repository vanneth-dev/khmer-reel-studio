package video

import (
	"encoding/json"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/httpjson"
	"net/http"
	"strings"
)

type Handler struct {
	cfg        config.AppConfig
	db         *db.SocialDB
	jobs       *VideoJobManager
	geminiAuth *geminiauth.Manager
}

func NewHandler(cfg config.AppConfig, jobs *VideoJobManager, geminiAuth *geminiauth.Manager) *Handler {
	return &Handler{cfg: cfg, jobs: jobs, geminiAuth: geminiAuth}
}

func (h *Handler) SetDB(socialDB *db.SocialDB) {
	h.db = socialDB
}

func (h *Handler) Jobs() *VideoJobManager {
	return h.jobs
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/video/skill-catalog", h.handleGetSkillCatalog)
	mux.HandleFunc("POST /api/video/generate", h.handleStartVideoJob)
	mux.HandleFunc("GET /api/video/jobs/{id}", h.handleGetVideoJob)
	mux.HandleFunc("POST /api/video/jobs/{id}/cancel", h.handleCancelVideoJob)
}

func (h *Handler) handleStartVideoJob(w http.ResponseWriter, r *http.Request) {
	var req VideoGenRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON body.")
		return
	}
	if strings.TrimSpace(req.Topic) == "" && strings.TrimSpace(req.Script) == "" && strings.TrimSpace(req.SourceBaseName) == "" {
		httpjson.Error(w, http.StatusBadRequest, "Provide a topic, paste a script, or select an existing voiceover first.")
		return
	}
	if h.db != nil {
		if strings.TrimSpace(req.Voice) == "" && strings.TrimSpace(req.Model) == "" {
			if savedVoice := h.db.GetAppSetting("default_voice"); savedVoice != "" {
				req.Voice, req.Model = config.DefaultVoiceModel(savedVoice, "")
			}
		}
		if strings.TrimSpace(req.Format) == "" {
			if savedFormat := h.db.GetAppSetting("default_video_format"); savedFormat == "9:16" || savedFormat == "16:9" {
				req.Format = savedFormat
			}
		}
	}

	job, err := h.StartJob(req)
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":  true,
		"job": job,
	})
}

func (h *Handler) handleGetVideoJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	job, ok := h.jobs.Get(id)
	if !ok {
		httpjson.Error(w, http.StatusNotFound, "Video job not found.")
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":  true,
		"job": job,
	})
}

func (h *Handler) handleCancelVideoJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if !h.jobs.CancelJob(id) {
		httpjson.Error(w, http.StatusNotFound, "Running video job not found.")
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true})
}
