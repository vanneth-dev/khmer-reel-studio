package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func (h *Handler) handleListAIChatHistory(w http.ResponseWriter, r *http.Request) {
	limit := 60
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	items, err := h.socialDB.ListAIChatHistory(limit, category, search)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":      true,
		"history": items,
	})
}

func (h *Handler) handleDeleteAIChatHistory(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpjson.Error(w, http.StatusBadRequest, "missing chat history id")
		return
	}
	if err := h.socialDB.DeleteAIChatHistory(id); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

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

func (h *Handler) researchCambodiaTopicsPersistentWithOptions(ctx context.Context, niche string, newsMode bool, useGeminiWeb bool) ([]db.SavedResearchTopic, string, error) {
	cfg, _ := h.socialDB.GetAutomationConfig()
	aiEngine, localAgent := resolveAutopilotAIEngine("", "", &useGeminiWeb, cfg)
	return h.researchCambodiaTopicsPersistentWithEngine(ctx, niche, newsMode, aiEngine, localAgent)
}

func (h *Handler) researchCambodiaTopicsPersistentWithEngine(ctx context.Context, niche string, newsMode bool, aiEngine, localAgent string) ([]db.SavedResearchTopic, string, error) {
	existing, _ := h.socialDB.ListResearchTopics(100)
	seenTitles := map[string]bool{}
	for _, t := range existing {
		seenTitles[strings.ToLower(strings.TrimSpace(t.TitleKhmer))] = true
	}

	rawTopics, sourceModel, err := h.callAutopilotResearchWithEngine(ctx, niche, newsMode, aiEngine, localAgent)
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

func parseResearchTopicsJSON(reply string) ([]db.SavedResearchTopic, error) {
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
	if err := json.Unmarshal([]byte(txt), &parsed); err != nil || len(parsed) == 0 {
		return nil, fmt.Errorf("AI returned an unexpected format while researching topics — please retry")
	}
	return parsed, nil
}

func (h *Handler) collectGeminiAPIKeys() []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		k := strings.TrimSpace(raw)
		if k == "" || strings.HasPrefix(strings.ToLower(k), "your_") || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, k)
	}
	for _, k := range h.cfg.APIKeys {
		add(k)
	}
	for _, envName := range []string{"GEMINI_API_KEY", "GEMINI_API_KEY_2", "GEMINI_API_KEY_3"} {
		add(os.Getenv(envName))
	}
	return out
}

func (h *Handler) callGeminiAPIResearchFallback(ctx context.Context, niche, prompt string) ([]db.SavedResearchTopic, string, error) {
	keys := h.collectGeminiAPIKeys()
	if len(keys) == 0 {
		return nil, "", fmt.Errorf("no Gemini API key configured")
	}
	base := strings.TrimRight(strings.TrimSpace(h.cfg.GeminiBaseURL), "/")
	if base == "" {
		base = "https://generativelanguage.googleapis.com/v1beta/models"
	}
	models := []string{"gemini-2.5-flash", "gemini-2.0-flash"}
	payloadBytes, _ := json.Marshal(map[string]any{
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]any{{"text": "[Khmer Reel Studio Project]\n" + prompt}},
			},
		},
		"generationConfig": map[string]any{
			"temperature":      0.7,
			"responseMimeType": "application/json",
		},
	})

	var lastErr error
	for _, key := range keys {
		for _, model := range models {
			endpoint := fmt.Sprintf("%s/%s:generateContent?key=%s", base, url.PathEscape(model), url.QueryEscape(key))
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := h.httpClient.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
			_ = resp.Body.Close()
			if resp.StatusCode >= 300 {
				lastErr = fmt.Errorf("Gemini API (%s) returned HTTP %d: %s", model, resp.StatusCode, truncateErr(raw))
				continue
			}
			var decoded struct {
				Candidates []struct {
					Content struct {
						Parts []struct {
							Text string `json:"text"`
						} `json:"parts"`
					} `json:"content"`
				} `json:"candidates"`
			}
			if err := json.Unmarshal(raw, &decoded); err != nil || len(decoded.Candidates) == 0 {
				lastErr = fmt.Errorf("Gemini API (%s) returned empty candidates", model)
				continue
			}
			var replyBuf strings.Builder
			for _, p := range decoded.Candidates[0].Content.Parts {
				replyBuf.WriteString(p.Text)
			}
			reply := strings.TrimSpace(replyBuf.String())
			parsed, pErr := parseResearchTopicsJSON(reply)
			if pErr != nil {
				lastErr = pErr
				continue
			}
			sourceLabel := fmt.Sprintf("Gemini API (%s)", model)
			_ = h.socialDB.InsertAIChatHistory(db.AIChatHistoryEntry{
				ProjectRemark: "Khmer Reel Studio Project",
				Category:      "topic_research",
				Title:         niche,
				Prompt:        prompt,
				Response:      reply,
				SourceModel:   sourceLabel,
				AccountLabel:  "API Key Fallback",
				Status:        "ok",
			})
			return parsed, sourceLabel, nil
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("Gemini API fallback failed")
	}
	return nil, "", lastErr
}

func (h *Handler) callGeminiWebResearchWithOptions(ctx context.Context, niche string, newsMode bool, useGeminiWeb bool) ([]db.SavedResearchTopic, string, error) {
	cfg, _ := h.socialDB.GetAutomationConfig()
	aiEngine, localAgent := resolveAutopilotAIEngine("", "", &useGeminiWeb, cfg)
	return h.callAutopilotResearchWithEngine(ctx, niche, newsMode, aiEngine, localAgent)
}

func (h *Handler) callAutopilotResearchWithEngine(ctx context.Context, niche string, newsMode bool, aiEngine, localAgent string) ([]db.SavedResearchTopic, string, error) {
	var prompt string
	if newsMode {
		prompt = fmt.Sprintf(`Return ONLY a valid JSON array (no markdown fences, no intro text) of 5 trending daily NEWS video ideas for Cambodia right now about: %s.
Exact JSON keys for each object: titleKhmer, category, hookKhmer, summary, recommendedSlot (e.g. "19:30 ICT"), suggestedStyle (one of: coding-tutorial, stickman, 2d-story, pixar-3d, camera), whyCambodia, relevanceScore (1-100), sourceUrls (array of 0-2 URLs).
Use natural spoken Phnom Penh Khmer for titleKhmer and hookKhmer. Reply concisely and fast.`, niche)
	} else {
		prompt = fmt.Sprintf(`You are an autonomous Cambodian content strategist for Phnom Penh Khmer Reels/Shorts/TikTok.
Research 5 high-CTR, current, practical short-video topic ideas for Cambodia right now in this niche: %s.
Return ONLY a valid JSON array (no markdown fences, no extra text before or after the JSON) of 5 objects with these exact keys:
titleKhmer, category, hookKhmer, summary (1 concise English or Khmer summary sentence), recommendedSlot (Phnom Penh ICT time like "19:30 ICT" or "12:00 ICT"), suggestedStyle (one of: coding-tutorial, stickman, 2d-story, pixar-3d, camera), whyCambodia (1 concise sentence), relevanceScore (integer 1-100), sourceUrls (array of 0-2 relevant reference URLs if known, or empty array []).
Use 100%% natural modern Phnom Penh spoken Khmer (ភាសានិយាយ) for titleKhmer and hookKhmer.`, niche)
	}

	var aiErr error
	reply, sourceLabel, err := h.askAutopilotAI(ctx, aiEngine, localAgent, "topic_research", prompt)
	if err == nil {
		parsed, pErr := parseResearchTopicsJSON(reply)
		if pErr == nil {
			return parsed, sourceLabel, nil
		}
		aiErr = pErr
	} else {
		aiErr = err
	}

	// Automatic fallback to Gemini API key if configured and engine allows fallback.
	if db.NormalizeAutomationAIEngine(aiEngine, true) != "local_agent" {
		if topics, apiSource, apiErr := h.callGeminiAPIResearchFallback(ctx, niche, prompt); apiErr == nil {
			return topics, apiSource, nil
		}
	}

	var finalErr error
	aiErrStr := ""
	if aiErr != nil {
		aiErrStr = strings.ToLower(aiErr.Error())
	}
	isAuthError := strings.Contains(aiErrStr, "not signed in") ||
		strings.Contains(aiErrStr, "expired") ||
		strings.Contains(aiErrStr, "login in browser") ||
		strings.Contains(aiErrStr, "no healthy gemini") ||
		strings.Contains(aiErrStr, "no gemini web account")
	if isAuthError {
		finalErr = fmt.Errorf("AI Topic Research needs a Local AI Agent (Settings → AI Agents), an active Gemini Web session, or a Gemini API key. Details: %v", aiErr)
	} else {
		finalErr = fmt.Errorf("AI Topic Research could not complete — please click Try Again. Details: %v", aiErr)
	}
	_ = h.socialDB.InsertAIChatHistory(db.AIChatHistoryEntry{
		ProjectRemark: "Khmer Reel Studio Project",
		Category:      "topic_research",
		Title:         niche,
		Prompt:        prompt,
		SourceModel:   aiEngine,
		Status:        "error",
		ErrorMessage:  finalErr.Error(),
	})
	return nil, "", finalErr
}
