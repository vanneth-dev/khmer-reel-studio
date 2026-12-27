package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"gemini-tts-studio/go/internal/db"
	"gemini-tts-studio/go/internal/httpjson"
	"io"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) handleListResearchTopics(w http.ResponseWriter, r *http.Request) {
	topics, err := h.socialDB.ListResearchTopics(80)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":     true,
		"topics": topics,
	})
}

func (h *Handler) handleUpdateResearchTopicStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	switch req.Status {
	case "new", "saved", "used", "dismissed":
	default:
		httpjson.Error(w, http.StatusBadRequest, "status must be one of: new, saved, used, dismissed")
		return
	}
	if err := h.socialDB.UpdateResearchTopicStatus(id, req.Status); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "id": id, "status": req.Status})
}

func (h *Handler) handleEmergencyStopAutomation(w http.ResponseWriter, r *http.Request) {
	cfg, _ := h.socialDB.GetAutomationConfig()
	cfg.Enabled = false
	cfg.AutoGenEnabled = false
	cfg.RequireApproval = true
	if err := h.socialDB.SaveAutomationConfig(cfg); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	canceledJobID := ""
	live := h.getAutoGenLiveState()
	if live.Running && live.JobID != "" {
		if h.video.Jobs().CancelJob(live.JobID) {
			canceledJobID = live.JobID
		}
		h.setAutoGenLiveState(func(st *AutoGenLiveState) {
			st.Running = false
			st.Step = "error"
			st.LastError = "Stopped via Emergency Stop"
		})
	}

	detail := "Emergency stop activated: background worker paused, auto-video disabled, manual approval enforced."
	if canceledJobID != "" {
		detail += fmt.Sprintf(" Canceled active video job %s.", canceledJobID)
	}

	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType: "emergency_stop",
		Topic:   detail,
		Status:  "ok",
	})
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform: "system",
		Action:   "emergency_stop",
		Status:   "ok",
		Detail:   detail,
	})

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":            true,
		"config":        cfg,
		"canceledJobId": canceledJobID,
		"detail":        detail,
	})
}

func (h *Handler) researchCambodiaTopicsPersistent(ctx context.Context, niche string) ([]db.SavedResearchTopic, string, error) {
	existing, _ := h.socialDB.ListResearchTopics(100)
	seenTitles := map[string]bool{}
	for _, t := range existing {
		seenTitles[strings.ToLower(strings.TrimSpace(t.TitleKhmer))] = true
	}

	rawTopics, sourceModel, err := h.callGeminiWebResearch(ctx, niche)
	if err != nil {
		return nil, "", err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for i := range rawTopics {
		rawTopics[i].ID = db.NewShortID("top")
		rawTopics[i].Niche = niche
		rawTopics[i].SourceModel = sourceModel
		rawTopics[i].ResearchedAt = now
		rawTopics[i].Status = "new"
		if rawTopics[i].RelevanceScore <= 0 || rawTopics[i].RelevanceScore > 100 {
			rawTopics[i].RelevanceScore = 85
		}
		if rawTopics[i].SourceURLs == nil {
			rawTopics[i].SourceURLs = []string{}
		}
		norm := strings.ToLower(strings.TrimSpace(rawTopics[i].TitleKhmer))
		rawTopics[i].IsDuplicate = seenTitles[norm]
		seenTitles[norm] = true
	}

	_ = h.socialDB.InsertResearchTopics(rawTopics)
	return rawTopics, sourceModel, nil
}

func (h *Handler) callGeminiWebResearch(ctx context.Context, niche string) ([]db.SavedResearchTopic, string, error) {
	if h.geminiAuth == nil {
		return nil, "", fmt.Errorf("Gemini Web Auth manager is not initialized. Open Gemini Auth (/gemini-auth) to connect your Gemini Pro session.")
	}

	prompt := fmt.Sprintf(`You are an autonomous Cambodian content strategist for Phnom Penh Khmer Reels/Shorts/TikTok.
Research 5 high-CTR, current, practical short-video topic ideas for Cambodia right now in this niche: %s.
Return ONLY a valid JSON array (no markdown fences, no extra text before or after the JSON) of 5 objects with these exact keys:
titleKhmer, category, hookKhmer, summary (1 concise English or Khmer summary sentence), recommendedSlot (Phnom Penh ICT time like "19:30 ICT" or "12:00 ICT"), suggestedStyle (one of: coding-tutorial, stickman, 2d-story, pixar-3d, camera), whyCambodia (1 concise sentence), relevanceScore (integer 1-100), sourceUrls (array of 0-2 relevant reference URLs if known, or empty array []).
Use 100%% natural modern Phnom Penh spoken Khmer (ភាសានិយាយ) for titleKhmer and hookKhmer.`, niche)

	reply, acct, err := h.geminiAuth.AskGeminiWeb(ctx, "", prompt)
	if err != nil {
		return nil, "", fmt.Errorf("Gemini Web Auth required (no API key needed): %w — open Gemini Auth (/gemini-auth) to connect or refresh your session", err)
	}

	txt := strings.TrimSpace(reply)
	txt = strings.TrimPrefix(txt, "```json")
	txt = strings.TrimPrefix(txt, "```JSON")
	txt = strings.TrimPrefix(txt, "```")
	txt = strings.TrimSuffix(txt, "```")
	txt = strings.TrimSpace(txt)
	if start := strings.Index(txt, "["); start >= 0 {
		if end := strings.LastIndex(txt, "]"); end > start {
			txt = txt[start : end+1]
		}
	}

	var parsed []db.SavedResearchTopic
	if unmarshalErr := json.Unmarshal([]byte(txt), &parsed); unmarshalErr != nil || len(parsed) == 0 {
		return nil, "", fmt.Errorf("Gemini Web returned an unexpected format while researching topics — please retry")
	}

	sourceLabel := "Gemini Web Auth"
	if acct != nil {
		model := strings.TrimSpace(acct.ActiveModel)
		label := strings.TrimSpace(acct.Label)
		switch {
		case model != "" && label != "":
			sourceLabel = fmt.Sprintf("%s · %s", model, label)
		case model != "":
			sourceLabel = model
		case label != "":
			sourceLabel = fmt.Sprintf("Gemini Web Auth (%s)", label)
		}
	}
	return parsed, sourceLabel, nil
}
