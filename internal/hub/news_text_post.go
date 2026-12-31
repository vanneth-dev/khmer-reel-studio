package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type DevNewsHistoryItem struct {
	RunStamp  string `json:"runStamp"`
	Title     string `json:"title"`
	SourceURL string `json:"sourceUrl"`
	PostText  string `json:"postText"`
}

var (
	urlExtractRE = regexp.MustCompile(`https?://[^\s<>"]+`)
	metaTagRE    = regexp.MustCompile(`(?is)<meta\s+[^>]*>`)
	attrPropRE   = regexp.MustCompile(`(?i)(?:property|name)=["']([^"']+)["']`)
	attrContRE   = regexp.MustCompile(`(?i)content=["']([^"']+)["']`)
)

func (h *Handler) handlePreviewNewsURL(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	meta := fetchNewsLinkMeta(r.Context(), req.URL)
	resp := map[string]any{
		"ok":          true,
		"available":   meta.Available,
		"status":      meta.Status,
		"url":         meta.URL,
		"title":       meta.Title,
		"description": meta.Description,
		"image":       meta.Image,
		"siteName":    meta.SiteName,
	}
	if meta.Err != "" {
		resp["error"] = meta.Err
	}
	httpjson.Write(w, http.StatusOK, resp)
}

func devNewsHistoryPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".gemini", "config", "sidecars", "important-tech-news-5h", "sent-history.txt")
}

// readDevNewsHistory parses the latest posts from the DevNewsKH (Every 3h, 7AM-10PM) sidecar sent-history.txt.
func readDevNewsHistory(limit int) []DevNewsHistoryItem {
	p := devNewsHistoryPath()
	if p == "" {
		return nil
	}
	raw, err := os.ReadFile(p)
	if err != nil || len(raw) == 0 {
		return nil
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	parts := strings.Split(text, "=== RUN ")
	var items []DevNewsHistoryItem
	for i := len(parts) - 1; i >= 0 && len(items) < limit; i-- {
		chunk := strings.TrimSpace(parts[i])
		if chunk == "" {
			continue
		}
		nl := strings.IndexByte(chunk, '\n')
		if nl < 0 {
			continue
		}
		header := strings.TrimSpace(strings.TrimSuffix(chunk[:nl], "==="))
		body := strings.TrimSpace(chunk[nl+1:])
		if body == "" {
			continue
		}
		firstLine := body
		if idx := strings.IndexByte(body, '\n'); idx > 0 {
			firstLine = strings.TrimSpace(body[:idx])
		}
		srcURL := ""
		if m := urlExtractRE.FindString(body); m != "" {
			srcURL = strings.TrimRight(m, ".,)")
		}
		items = append(items, DevNewsHistoryItem{
			RunStamp:  header,
			Title:     firstLine,
			SourceURL: srcURL,
			PostText:  body,
		})
	}
	return items
}

func (h *Handler) handleGenerateDevNewsPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Topics        string `json:"topics"`
		Source        string `json:"source"` // "devnewskh" | "gemini" | "local_agent" | "auto"
		UseGeminiWeb  *bool  `json:"useGeminiWeb"`
		AIEngine      string `json:"aiEngine"`
		LocalAIAgent  string `json:"localAiAgent"`
		LocalAIModel  string `json:"localAiModel"`
		LocalAIEffort string `json:"localAiEffort"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)

	history := readDevNewsHistory(8)
	source := strings.ToLower(strings.TrimSpace(req.Source))
	if source == "devnewskh" {
		if len(history) == 0 {
			httpjson.Error(w, http.StatusNotFound, "No posts found yet in DevNewsKH (Every 3h, 7AM-10PM) history (~/.gemini/config/sidecars/important-tech-news-5h/sent-history.txt).")
			return
		}
		latest := history[0]
		httpjson.Write(w, http.StatusOK, map[string]any{
			"ok":          true,
			"source":      "DevNewsKH Automation (" + latest.RunStamp + ")",
			"title":       latest.Title,
			"sourceUrl":   latest.SourceURL,
			"postText":    latest.PostText,
			"historyList": history,
		})
		return
	}

	topics := strings.TrimSpace(req.Topics)
	if topics == "" {
		topics = "Software engineering, AI/LLM coding agents, cybersecurity CVEs, and developer hardware"
	}
	savedCfg, _ := h.socialDB.GetAutomationConfig()
	aiOpts := resolveAutopilotAIOptions(req.AIEngine, req.LocalAIAgent, req.LocalAIModel, req.LocalAIEffort, req.UseGeminiWeb, savedCfg)

	recentRecords := h.collectRecentNewsRecords(history)
	dedupBlock := buildNewsDedupPromptBlock(recentRecords)

	todayICT := time.Now().In(time.FixedZone("ICT", 7*3600)).Format("02 Jan 2006")
	buildPrompt := func(extraNote string) string {
		return fmt.Sprintf(`Act as the lead Cambodian tech editor for @devnewskh — an original, credible Khmer IT developer, AI & dev-hardware newsletter.
Research 1 genuinely important, fresh, verified developer/AI/cybersecurity/hardware news story about: %s (today is %s).%s%s
Write ONLY the final ready-to-post plain text message in clean, easy-to-read Cambodian Khmer (keep key English tech terms intact). NO Markdown symbols (no **, no *, no #, no backticks), NO intro or explanation before/after the post.
Use this exact @devnewskh layout (under 3,500 characters):
(1) One category emoji + sharp, authoritative Khmer headline
(2) Blank line + 2-3 sentences lead (what happened, who is behind it, why it matters now)
(3) Blank line + 1 short context sentence on background/trend
(4) Blank line + 3-4 lines starting with '🔹 ', each a short clear paragraph with concrete facts/numbers/specs
(5) Blank line + '💡 សម្រាប់អ្នកអភិវឌ្ឍន៍' followed on the next line by 2-3 concrete actionable sentences
(6) Blank line + '🔗 <Source Name> — <Direct verified URL>'
(7) '🗓 <Verified date in Khmer>'
(8) 4 concise hashtags starting with #devnewskh and ending with #Cambodia`, topics, todayICT, dedupBlock, extraNote)
	}

	var postText string
	var sourceLabel string
	var aiErr error
	extraNote := ""
	for attempt := 0; attempt < 2; attempt++ {
		reply, srcLabel, err := h.askAutopilotAI(r.Context(), aiOpts, "news_text_research", buildPrompt(extraNote))
		if err != nil || strings.TrimSpace(reply) == "" {
			aiErr = err
			break
		}
		candText := strings.TrimSpace(reply)
		candTitle := candText
		if idx := strings.IndexByte(candText, '\n'); idx > 0 {
			candTitle = strings.TrimSpace(candText[:idx])
		}
		candURL := ""
		if m := urlExtractRE.FindString(candText); m != "" {
			candURL = strings.TrimRight(m, ".,)")
		}
		if dupRec, dupReason, isDup := findDuplicateNewsStory(candTitle, candURL, candText, recentRecords); isDup && attempt == 0 {
			log.Printf("[News Research] Duplicate meaning detected (%s vs %q); retrying for a fresh story...", dupReason, dupRec.Title)
			extraNote = fmt.Sprintf("\nREJECTED DUPLICATE: Your previous answer repeated the same event as %q (%s). Pick a COMPLETELY DIFFERENT news story/topic!\n", dupRec.Title, dupReason)
			continue
		}
		postText = candText
		sourceLabel = srcLabel
		break
	}

	if postText == "" {
		errMsg := "Could not generate @devnewskh text post."
		if aiErr != nil {
			errMsg = fmt.Sprintf("%s Details: %v", errMsg, aiErr)
		}
		httpjson.Error(w, http.StatusServiceUnavailable, errMsg)
		return
	}

	// Run Deep Multi-Pass QA (3 to 4 passes: Cleanliness → Native Khmer → Grammar → Final Gate)
	qaRes := deepQANewsPost(r.Context(), postText, func(qCtx context.Context, qPrompt string) (string, error) {
		qReply, _, qErr := h.askAutopilotAI(qCtx, aiOpts, "news_text_qa", qPrompt)
		return qReply, qErr
	}, loadKhmerStyleGuide(h.cfg.StudioRoot))
	postText = qaRes.PostText
	firstLine := postText
	if idx := strings.IndexByte(postText, '\n'); idx > 0 {
		firstLine = strings.TrimSpace(postText[:idx])
	}
	srcURL := ""
	if m := urlExtractRE.FindString(postText); m != "" {
		srcURL = strings.TrimRight(m, ".,)")
	}

	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType:    "news_text_research",
		Topic:      firstLine,
		Status:     "ok",
		StartedAt:  time.Now().UTC().Format(time.RFC3339),
		FinishedAt: time.Now().UTC().Format(time.RFC3339),
	})

	savedLog, _ := h.socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:     firstLine,
		PostText:  postText,
		SourceURL: srcURL,
		Source:    sourceLabel,
	})

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":          true,
		"source":      sourceLabel,
		"title":       firstLine,
		"sourceUrl":   srcURL,
		"postText":    postText,
		"qaPasses":    qaRes.Passes,
		"qaPassed":    qaRes.Passed,
		"qaSummary":   qaRes.Summary,
		"logId":       savedLog.ID,
		"log":         savedLog,
		"historyList": history,
	})
}

func (h *Handler) handleListNewsPostLogs(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	logs, err := h.socialDB.ListNewsPostLogs(limit)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":   true,
		"logs": logs,
	})
}

type remoteDeleteResult struct {
	DestinationID   string `json:"destinationId"`
	DestinationName string `json:"destinationName"`
	Platform        string `json:"platform"`
	RemoteID        string `json:"remoteId"`
	Status          string `json:"status"` // deleted | skipped | failed
	Error           string `json:"error,omitempty"`
}

func (h *Handler) deleteFacebookNewsPost(ctx context.Context, creds map[string]string, remoteID string) error {
	token := firstNonEmpty(creds["accessToken"], creds["pageAccessToken"])
	if token == "" {
		return fmt.Errorf("missing Facebook accessToken")
	}
	base := strings.TrimRight(firstNonEmpty(h.cfg.Facebook.GraphBaseURL, "https://graph.facebook.com"), "/")
	apiVer := firstNonEmpty(h.cfg.Facebook.GraphAPIVersion, "v21.0")
	endpoint := fmt.Sprintf("%s/%s/%s?access_token=%s", base, strings.Trim(apiVer, "/"), url.PathEscape(strings.TrimSpace(remoteID)), url.QueryEscape(token))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	client := h.httpClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode >= 300 {
		lower := strings.ToLower(string(raw))
		if strings.Contains(lower, "does not exist") || strings.Contains(lower, "cannot be loaded") {
			return nil
		}
		return fmt.Errorf("Facebook delete HTTP %d: %s", resp.StatusCode, truncateErr(raw))
	}
	return nil
}

func (h *Handler) deleteTelegramNewsMessage(ctx context.Context, d db.SocialDestination, creds map[string]string, remoteID string) error {
	botToken := strings.TrimSpace(creds["botToken"])
	chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
	if botToken == "" || chatID == "" {
		return fmt.Errorf("missing Telegram botToken or chatId")
	}
	base, err := h.telegramBase()
	if err != nil {
		return err
	}
	trimmedID := strings.TrimSpace(remoteID)
	var msgIDVal any = trimmedID
	if parsedID, pErr := strconv.ParseInt(trimmedID, 10, 64); pErr == nil && parsedID > 0 {
		msgIDVal = parsedID
	}
	body, _ := json.Marshal(map[string]any{
		"chat_id":    chatID,
		"message_id": msgIDVal,
	})
	endpoint := fmt.Sprintf("%s/bot%s/deleteMessage", base, botToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := telegramIPv4Client()
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s", redactBotToken(err.Error(), botToken))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	var tgRes struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if json.Unmarshal(raw, &tgRes) == nil && tgRes.OK {
		return nil
	}
	desc := strings.ToLower(firstNonEmpty(tgRes.Description, string(raw)))
	if strings.Contains(desc, "message to delete not found") || strings.Contains(desc, "message_id_invalid") {
		return nil
	}
	return fmt.Errorf("Telegram deleteMessage failed: %s", redactBotToken(firstNonEmpty(tgRes.Description, truncateErr(raw)), botToken))
}

// inferLegacyTelegramVoiceMessageID finds the paired voice message_id (remoteId + 1)
// for older news logs saved before voiceRemoteId was persisted, without risking
// deleting another logged post's text message.
func inferLegacyTelegramVoiceMessageID(pt db.NewsPostedTarget, allLogs []db.NewsPostLog, voiceEnabled bool) string {
	if strings.TrimSpace(pt.VoiceRemoteID) != "" {
		return strings.TrimSpace(pt.VoiceRemoteID)
	}
	msgID, err := strconv.ParseInt(strings.TrimSpace(pt.RemoteID), 10, 64)
	if err != nil || msgID <= 0 {
		return ""
	}
	knownIDs := make(map[int64]bool)
	var maxID int64
	for _, lg := range allLogs {
		for _, t := range lg.PostedTargets {
			if t.DestinationID != pt.DestinationID || !strings.EqualFold(t.Platform, "telegram") {
				continue
			}
			if id, e := strconv.ParseInt(strings.TrimSpace(t.RemoteID), 10, 64); e == nil && id > 0 {
				knownIDs[id] = true
				if id > maxID {
					maxID = id
				}
			}
			if vid, e := strconv.ParseInt(strings.TrimSpace(t.VoiceRemoteID), 10, 64); e == nil && vid > 0 {
				knownIDs[vid] = true
			}
		}
	}
	candidate := msgID + 1
	if knownIDs[candidate] {
		return ""
	}
	hasVoiceHint := strings.Contains(strings.ToLower(pt.Message), "voice") ||
		strings.Contains(strings.ToLower(pt.Message), "audio")
	hasPairedGap := knownIDs[msgID+2]
	isLatestWithVoice := voiceEnabled && msgID == maxID
	if hasVoiceHint || hasPairedGap || isLatestWithVoice {
		return fmt.Sprintf("%d", candidate)
	}
	return ""
}

func (h *Handler) handleDeleteNewsPostLog(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		httpjson.Error(w, http.StatusBadRequest, "News log ID is required.")
		return
	}

	deleteRemote := !strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("deleteRemote")), "false")
	remoteResults := make([]remoteDeleteResult, 0)
	deletedRemoteCount := 0
	failedRemoteCount := 0

	if deleteRemote && h.socialDB != nil && h.cipher != nil {
		if entry, err := h.socialDB.GetNewsPostLog(id); err == nil && entry != nil && len(entry.PostedTargets) > 0 {
			destList, _ := h.socialDB.ListDestinations()
			destByID := make(map[string]db.SocialDestination, len(destList))
			for _, d := range destList {
				destByID[d.ID] = d
			}
			allLogs, _ := h.socialDB.ListNewsPostLogs(200)
			autoCfg, _ := h.socialDB.GetAutomationConfig()

			for _, pt := range entry.PostedTargets {
				if pt.Status != "published" || strings.TrimSpace(pt.RemoteID) == "" {
					continue
				}
				dest, ok := destByID[pt.DestinationID]
				if !ok {
					failedRemoteCount++
					remoteResults = append(remoteResults, remoteDeleteResult{
						DestinationID:   pt.DestinationID,
						DestinationName: pt.DestinationName,
						Platform:        pt.Platform,
						RemoteID:        pt.RemoteID,
						Status:          "failed",
						Error:           "Destination no longer connected",
					})
					continue
				}
				creds, decErr := h.cipher.DecryptMap(dest.EncryptedCreds)
				if decErr != nil {
					failedRemoteCount++
					remoteResults = append(remoteResults, remoteDeleteResult{
						DestinationID:   pt.DestinationID,
						DestinationName: pt.DestinationName,
						Platform:        pt.Platform,
						RemoteID:        pt.RemoteID,
						Status:          "failed",
						Error:           "Could not decrypt channel credentials",
					})
					continue
				}

				var delErr error
				switch strings.ToLower(strings.TrimSpace(dest.Platform)) {
				case "facebook":
					delErr = h.deleteFacebookNewsPost(r.Context(), creds, pt.RemoteID)
				case "telegram":
					delErr = h.deleteTelegramNewsMessage(r.Context(), dest, creds, pt.RemoteID)
					voiceID := inferLegacyTelegramVoiceMessageID(pt, allLogs, autoCfg.NewsVoiceEnabled)
					if voiceID != "" {
						if vErr := h.deleteTelegramNewsMessage(r.Context(), dest, creds, voiceID); vErr != nil && delErr == nil {
							log.Printf("[Telegram Voice Delete] failed deleting voice message %s: %v", voiceID, vErr)
						}
					}
				default:
					delErr = h.DeleteDestinationPost(r.Context(), dest, pt.RemoteID)
				}

				if delErr != nil {
					failedRemoteCount++
					remoteResults = append(remoteResults, remoteDeleteResult{
						DestinationID:   pt.DestinationID,
						DestinationName: pt.DestinationName,
						Platform:        pt.Platform,
						RemoteID:        pt.RemoteID,
						Status:          "failed",
						Error:           delErr.Error(),
					})
				} else {
					deletedRemoteCount++
					remoteResults = append(remoteResults, remoteDeleteResult{
						DestinationID:   pt.DestinationID,
						DestinationName: pt.DestinationName,
						Platform:        pt.Platform,
						RemoteID:        pt.RemoteID,
						Status:          "deleted",
					})
				}
			}
		}
	}

	if err := h.socialDB.DeleteNewsPostLog(id); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	if deletedRemoteCount > 0 || failedRemoteCount > 0 {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform: "multi",
			Action:   "news_post_delete",
			Status:   "ok",
			Title:    id,
			Detail:   fmt.Sprintf("Deleted news post log (remote deleted: %d, failed: %d)", deletedRemoteCount, failedRemoteCount),
		})
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"deletedRemoteCount": deletedRemoteCount,
		"failedRemoteCount":  failedRemoteCount,
		"remoteResults":      remoteResults,
	})
}

func (h *Handler) handlePublishDevNewsTextPost(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LogID          string   `json:"logId,omitempty"`
		Source         string   `json:"source,omitempty"`
		PostText       string   `json:"postText"`
		SourceURL      string   `json:"sourceUrl"`
		DestinationIDs []string `json:"destinationIds"`
		IncludeVoice   bool     `json:"includeVoice,omitempty"`
		VoiceAudioPath string   `json:"voiceAudioPath,omitempty"`
		Voice          string   `json:"voice,omitempty"`
		VoiceStyle     string   `json:"voiceStyle,omitempty"`
		VoiceFormat    string   `json:"voiceFormat,omitempty"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	postText := sanitizeNewsPostText(req.PostText)
	if postText == "" {
		httpjson.Error(w, http.StatusBadRequest, "postText is required")
		return
	}
	for _, iss := range detectNewsPostIssues(postText) {
		if strings.HasPrefix(iss, "inappropriate_word:") {
			word := strings.TrimPrefix(iss, "inappropriate_word:")
			httpjson.Error(w, http.StatusBadRequest, fmt.Sprintf("Blocked by News QA safety check: inappropriate wording detected (%s). Please edit and remove it before posting.", word))
			return
		}
	}

	allDests, err := h.socialDB.ListDestinations()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	selected := map[string]bool{}
	for _, id := range req.DestinationIDs {
		selected[strings.TrimSpace(id)] = true
	}

	var targets []db.SocialDestination
	for _, d := range allDests {
		if !d.Enabled {
			continue
		}
		if len(selected) > 0 && !selected[d.ID] {
			continue
		}
		targets = append(targets, d)
	}
	if len(targets) == 0 {
		httpjson.Error(w, http.StatusBadRequest, "No enabled destinations selected — check at least one Facebook Page or Telegram Channel.")
		return
	}

	type publishResultItem struct {
		DestinationID   string `json:"destinationId"`
		DestinationName string `json:"destinationName"`
		Platform        string `json:"platform"`
		Status          string `json:"status"` // published | skipped | failed
		RemoteID        string `json:"remoteId,omitempty"`
		VoiceRemoteID   string `json:"voiceRemoteId,omitempty"`
		RemoteURL       string `json:"remoteUrl,omitempty"`
		Message         string `json:"message,omitempty"`
	}

	voiceAudioPath := strings.TrimSpace(req.VoiceAudioPath)
	voiceAudioURL := ""
	if req.IncludeVoice && voiceAudioPath == "" && h.tts != nil {
		if aPath, aURL, _, vErr := h.tts.SynthesizeNewsAudio(r.Context(), postText, req.Voice, req.VoiceStyle, req.VoiceFormat); vErr == nil {
			voiceAudioPath = aPath
			voiceAudioURL = aURL
		} else {
			log.Printf("[News Voice] TTS synthesis skipped on publish: %v", vErr)
		}
	}

	postTitle := postText
	if idx := strings.IndexByte(postText, '\n'); idx > 0 {
		postTitle = strings.TrimSpace(postText[:idx])
	}

	var results []publishResultItem
	publishedCount := 0
	for _, d := range targets {
		creds, decErr := h.cipher.DecryptMap(d.EncryptedCreds)
		if decErr != nil {
			results = append(results, publishResultItem{
				DestinationID:   d.ID,
				DestinationName: d.Name,
				Platform:        d.Platform,
				Status:          "failed",
				Message:         "Failed to decrypt credentials: " + decErr.Error(),
			})
			continue
		}

		switch d.Platform {
		case "facebook":
			res, pubErr := h.publishFacebookTextFeed(r.Context(), d, creds, postText, req.SourceURL)
			if pubErr != nil {
				results = append(results, publishResultItem{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "failed",
					Message:         pubErr.Error(),
				})
			} else {
				publishedCount++
				results = append(results, publishResultItem{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "published",
					RemoteID:        res.RemoteID,
					RemoteURL:       res.RemoteURL,
				})
			}
		case "telegram":
			res, pubErr := h.publishTelegramTextMessage(r.Context(), d, creds, postText, req.SourceURL)
			if pubErr != nil {
				results = append(results, publishResultItem{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "failed",
					Message:         pubErr.Error(),
				})
			} else {
				publishedCount++
				voiceNote := ""
				voiceRemoteID := ""
				if req.IncludeVoice && voiceAudioPath != "" {
					if vMsgID, aErr := h.publishTelegramAudioMessage(r.Context(), d, creds, voiceAudioPath, postTitle); aErr != nil {
						log.Printf("[Telegram Voice News] sendAudio failed: %v", aErr)
					} else {
						voiceNote = "Text + Khmer Voice Audio sent"
						voiceRemoteID = vMsgID
					}
				}
				results = append(results, publishResultItem{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "published",
					RemoteID:        res.RemoteID,
					VoiceRemoteID:   voiceRemoteID,
					RemoteURL:       res.RemoteURL,
					Message:         voiceNote,
				})
			}
		default:
			results = append(results, publishResultItem{
				DestinationID:   d.ID,
				DestinationName: d.Name,
				Platform:        d.Platform,
				Status:          "skipped",
				Message:         fmt.Sprintf("%s only supports video uploads via API (text news posts publish to Facebook Pages & Telegram).", d.Platform),
			})
		}
	}

	title := postText
	if idx := strings.IndexByte(postText, '\n'); idx > 0 {
		title = strings.TrimSpace(postText[:idx])
	}
	status := "ok"
	if publishedCount == 0 {
		status = "error"
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform: "multi",
		Action:   "news_text_post",
		Title:    title,
		Caption:  postText,
		Status:   status,
		Detail:   fmt.Sprintf("Published @devnewskh text post to %d/%d destination(s)", publishedCount, len(targets)),
	})

	postedAt := time.Now().UTC().Format(time.RFC3339)
	postedTargets := make([]db.NewsPostedTarget, 0, len(results))
	for _, rItem := range results {
		postedTargets = append(postedTargets, db.NewsPostedTarget{
			DestinationID:   rItem.DestinationID,
			DestinationName: rItem.DestinationName,
			Platform:        rItem.Platform,
			Status:          rItem.Status,
			RemoteID:        rItem.RemoteID,
			VoiceRemoteID:   rItem.VoiceRemoteID,
			RemoteURL:       rItem.RemoteURL,
			Message:         rItem.Message,
			PostedAt:        postedAt,
		})
	}
	var savedLog *db.NewsPostLog
	if strings.TrimSpace(req.LogID) != "" {
		if updated, uErr := h.socialDB.AppendNewsPostTargets(req.LogID, title, postText, req.SourceURL, postedTargets); uErr == nil {
			savedLog = updated
		}
	}
	if savedLog == nil {
		created, _ := h.socialDB.InsertNewsPostLog(db.NewsPostLog{
			Title:         title,
			PostText:      postText,
			SourceURL:     req.SourceURL,
			Source:        firstNonEmpty(req.Source, "Manual Post"),
			PostedTargets: postedTargets,
		})
		savedLog = &created
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":             publishedCount > 0,
		"publishedCount": publishedCount,
		"results":        results,
		"logId":          savedLog.ID,
		"log":            savedLog,
		"voiceAudioUrl":  voiceAudioURL,
		"voiceAudioPath": voiceAudioPath,
	})
}

func (h *Handler) publishFacebookTextFeed(ctx context.Context, d db.SocialDestination, creds map[string]string, message, link string) (AdapterPublishResult, error) {
	pageID := firstNonEmpty(creds["pageId"], d.AccountIdentifier)
	token := strings.TrimSpace(creds["accessToken"])
	if pageID == "" || token == "" {
		return AdapterPublishResult{}, fmt.Errorf("missing Facebook pageId or accessToken")
	}
	graphVer := "v21.0"
	cleanLink := strings.TrimSpace(link)
	if !strings.HasPrefix(cleanLink, "http") {
		if m := urlExtractRE.FindString(message); m != "" {
			cleanLink = strings.TrimRight(m, ".,)")
		}
	}

	// Always generate a fresh editorial cover image via Gemini Web Auth first so Facebook posts always have a crisp 1200x630 cover photo.
	if h.geminiAuth != nil {
		if aiCover, genErr := h.generateFacebookNewsCoverWithGemini(ctx, message); genErr == nil && len(aiCover) > 0 {
			if res, photoErr := h.publishFacebookPhotoBytes(ctx, graphVer, pageID, token, message, aiCover); photoErr == nil {
				return res, nil
			} else {
				log.Printf("[Facebook News] Gemini Auth cover upload failed (%v), falling back to article og:image...", photoErr)
			}
		} else if genErr != nil {
			log.Printf("[Facebook News] Gemini Auth image generation skipped/failed (%v), falling back to article og:image...", genErr)
		}
	}

	// Fallback 1: attach a crisp 1200x630 fitted cover image from the article's og:image / twitter:image
	if strings.HasPrefix(cleanLink, "http") {
		meta := fetchNewsLinkMeta(ctx, cleanLink)
		if meta.Image != "" {
			if jpgBytes, fitErr := downloadFittedNewsCover(ctx, meta.Image); fitErr == nil && len(jpgBytes) > 0 {
				if res, photoErr := h.publishFacebookPhotoBytes(ctx, graphVer, pageID, token, message, jpgBytes); photoErr == nil {
					return res, nil
				} else {
					log.Printf("[Facebook News] Fitted photo upload failed (%v), trying direct URL photo...", photoErr)
				}
			}
			if res, photoErr := h.publishFacebookPhotoURL(ctx, graphVer, pageID, token, message, meta.Image); photoErr == nil {
				return res, nil
			} else {
				log.Printf("[Facebook News] URL photo upload failed (%v), falling back to /feed link preview...", photoErr)
			}
		}
	}

	// Fallback: native Facebook /feed link preview card
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s/feed", graphVer, url.PathEscape(pageID))
	form := url.Values{}
	form.Set("message", message)
	if strings.HasPrefix(cleanLink, "http") {
		form.Set("link", cleanLink)
	}
	form.Set("access_token", token)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return AdapterPublishResult{}, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		return AdapterPublishResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return AdapterPublishResult{}, fmt.Errorf("Facebook /feed HTTP %d: %s", resp.StatusCode, truncateErr(raw))
	}
	var out struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &out)
	remoteURL := ""
	if out.ID != "" {
		remoteURL = "https://www.facebook.com/" + out.ID
	}
	return AdapterPublishResult{Status: "published", RemoteID: out.ID, RemoteURL: remoteURL}, nil
}

func telegramIPv4Client() *http.Client {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		TLSHandshakeTimeout:   20 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 2 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   45 * time.Second,
	}
}

func redactBotToken(errStr, token string) string {
	if token == "" {
		return errStr
	}
	return strings.ReplaceAll(errStr, token, "<REDACTED>")
}

func (h *Handler) publishTelegramTextMessage(ctx context.Context, d db.SocialDestination, creds map[string]string, message, sourceURL string) (AdapterPublishResult, error) {
	botToken := strings.TrimSpace(creds["botToken"])
	chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
	if botToken == "" || chatID == "" {
		return AdapterPublishResult{}, fmt.Errorf("missing Telegram botToken or chatId")
	}
	base, err := h.telegramBase()
	if err != nil {
		return AdapterPublishResult{}, err
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", strings.TrimRight(base, "/"), url.PathEscape(botToken))
	bodyMap := map[string]any{
		"chat_id": chatID,
		"text":    message,
	}
	if strings.HasPrefix(strings.TrimSpace(sourceURL), "http") {
		bodyMap["link_preview_options"] = map[string]any{
			"is_disabled":        false,
			"url":                strings.TrimSpace(sourceURL),
			"prefer_large_media": true,
			"show_above_text":    true,
		}
	}
	payload, _ := json.Marshal(bodyMap)

	client := telegramIPv4Client()
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		httpReq, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if reqErr != nil {
			return AdapterPublishResult{}, fmt.Errorf("%s", redactBotToken(reqErr.Error(), botToken))
		}
		httpReq.Header.Set("Content-Type", "application/json")
		resp, doErr := client.Do(httpReq)
		if doErr != nil {
			lastErr = fmt.Errorf("%s", redactBotToken(doErr.Error(), botToken))
			time.Sleep(600 * time.Millisecond)
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			return AdapterPublishResult{}, fmt.Errorf("Telegram sendMessage HTTP %d: %s", resp.StatusCode, truncateErr(raw))
		}
		var out struct {
			OK     bool `json:"ok"`
			Result struct {
				MessageID int64 `json:"message_id"`
			} `json:"result"`
		}
		_ = json.Unmarshal(raw, &out)
		return AdapterPublishResult{
			Status:   "published",
			RemoteID: fmt.Sprintf("%d", out.Result.MessageID),
		}, nil
	}
	return AdapterPublishResult{}, lastErr
}

// tickAutoNewsTextPost checks if it's time to automatically research & post a @devnewskh text post.
func (h *Handler) tickAutoNewsTextPost() {
	if h.socialDB == nil || !h.socialDB.Ready() {
		return
	}
	cfg, err := h.socialDB.GetAutomationConfig()
	if err != nil || !cfg.Enabled || !cfg.NewsResearchEnabled {
		return
	}

	h.newsAutoMu.Lock()
	if h.newsAutoRunning {
		h.newsAutoMu.Unlock()
		return
	}
	h.newsAutoMu.Unlock()

	// Guard 1: Sleep-time protection (Asia/Phnom_Penh active hours only, default 07:00–22:00)
	ictLoc, err := time.LoadLocation("Asia/Phnom_Penh")
	if err != nil {
		ictLoc = time.FixedZone("ICT", 7*3600)
	}
	nowICT := time.Now().In(ictLoc)
	startH := cfg.NewsActiveStartHour
	endH := cfg.NewsActiveEndHour
	if startH < 0 || startH > 23 {
		startH = 7
	}
	if endH <= 0 || endH > 24 {
		endH = 22
	}
	if nowICT.Hour() < startH || nowICT.Hour() >= endH {
		return
	}

	// Smart Auto pacing (newsIntervalMinutes == 0): adapts check speed to Cambodia ICT hours
	// and enforces a minimum 2.5h cooldown between actual published posts so the channel stays clean.
	smartAuto := cfg.NewsIntervalMinutes == 0
	intervalMin := cfg.NewsIntervalMinutes
	minPublishGap := time.Duration(0)
	if smartAuto {
		minPublishGap = 150 * time.Minute // 2.5h minimum gap between published posts
		switch hICT := nowICT.Hour(); {
		case hICT >= 7 && hICT < 10:
			intervalMin = 60 // Morning catch-up for overnight US/global launches
		case hICT >= 10 && hICT < 14:
			intervalMin = 90 // Lunch peak
		case hICT >= 14 && hICT < 18:
			intervalMin = 120 // Calm afternoon
		default:
			intervalMin = 90 // Evening prime time (18:00–22:00)
		}
	} else if intervalMin < 10 {
		intervalMin = 10
	}

	maxPerDay := cfg.NewsMaxPerDay
	if maxPerDay <= 0 {
		maxPerDay = 4
	}

	todayKey := nowICT.Format("2006-01-02")
	runs, err := h.socialDB.ListAutomationRuns(60)
	if err == nil {
		todayPublished := 0
		checkedLastRun := false
		checkedLastPublished := false
		for _, r := range runs {
			if r.RunType != "news_text_auto_post" {
				continue
			}
			if t, pErr := time.Parse(time.RFC3339, r.StartedAt); pErr == nil {
				if !checkedLastRun {
					checkedLastRun = true
					if time.Since(t) < time.Duration(intervalMin)*time.Minute {
						return
					}
				}
				if r.Status == "completed" {
					if !checkedLastPublished {
						checkedLastPublished = true
						if minPublishGap > 0 && time.Since(t) < minPublishGap {
							return
						}
					}
					if t.In(ictLoc).Format("2006-01-02") == todayKey {
						todayPublished++
					}
				}
			}
		}
		// Guard 2: Daily max post cap so channel never gets flooded or messy
		if todayPublished >= maxPerDay {
			return
		}
	}

	go h.runAutoNewsTextPipeline(cfg)
}

func (h *Handler) runAutoNewsTextPipeline(cfg db.AutomationConfig) {
	h.newsAutoMu.Lock()
	if h.newsAutoRunning {
		h.newsAutoMu.Unlock()
		return
	}
	h.newsAutoRunning = true
	h.newsAutoMu.Unlock()
	defer func() {
		h.newsAutoMu.Lock()
		h.newsAutoRunning = false
		h.newsAutoMu.Unlock()
	}()

	started := time.Now().UTC().Format(time.RFC3339)
	topics := strings.TrimSpace(cfg.NewsResearchTopics)
	if topics == "" {
		topics = "Software engineering, AI/LLM coding agents, cybersecurity CVEs & dev hardware"
	}

	history := readDevNewsHistory(8)
	recentRecords := h.collectRecentNewsRecords(history)
	dedupBlock := buildNewsDedupPromptBlock(recentRecords)
	todayICT := time.Now().In(time.FixedZone("ICT", 7*3600)).Format("02 Jan 2006")
	buildAutoPrompt := func(extraNote string) string {
		return fmt.Sprintf(`Act as the lead Cambodian tech editor for @devnewskh — an original, credible Khmer IT developer, AI & dev-hardware newsletter.
STRICT QUALITY GATE: Check for 1 GENUINELY IMPORTANT, high-signal, verified news story from the last 12 hours about: %s (today is %s).
Skip minor patch notes, rumors, fluff, coupons, or duplicates. If there is NO genuinely important fresh unseen story right now, reply with ONLY this exact word: SKIP_NO_IMPORTANT_NEWS
%s%s
Otherwise, write ONLY the final ready-to-post plain text message in clean, easy-to-read Cambodian Khmer (keep key English tech terms intact). NO Markdown symbols (no **, no *, no #, no backticks), NO intro or explanation before/after the post.
Use this exact @devnewskh layout (under 3,500 characters):
(1) One category emoji + sharp, authoritative Khmer headline
(2) Blank line + 2-3 sentences lead (what happened, who is behind it, why it matters now)
(3) Blank line + 1 short context sentence on background/trend
(4) Blank line + 3-4 lines starting with '🔹 ', each a short clear paragraph with concrete facts/numbers/specs
(5) Blank line + '💡 សម្រាប់អ្នកអភិវឌ្ឍន៍' followed on the next line by 2-3 concrete actionable sentences
(6) Blank line + '🔗 <Source Name> — <Direct verified URL>'
(7) '🗓 <Verified date in Khmer>'
(8) 4 concise hashtags starting with #devnewskh and ending with #Cambodia`, topics, todayICT, dedupBlock, extraNote)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	aiOpts := resolveAutopilotAIOptions(cfg.AIEngine, cfg.LocalAIAgent, cfg.LocalAIModel, cfg.LocalAIEffort, nil, cfg)
	var postText string
	var firstLine string
	extraNote := ""
	for attempt := 0; attempt < 2; attempt++ {
		reply, _, err := h.askAutopilotAI(ctx, aiOpts, "news_text_auto_post", buildAutoPrompt(extraNote))
		if err != nil || strings.TrimSpace(reply) == "" {
			errMsg := "Autopilot AI returned empty news post"
			if err != nil {
				errMsg = err.Error()
			}
			log.Printf("[Auto-News Worker] Research failed (%s): %s", aiOpts.Engine, errMsg)
			_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
				RunType:      "news_text_auto_post",
				Topic:        topics,
				Status:       "error",
				ErrorMessage: errMsg,
				StartedAt:    started,
				FinishedAt:   time.Now().UTC().Format(time.RFC3339),
			})
			return
		}

		candText := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(reply), "```"), "```"))
		// Guard 3: Skip low-signal / duplicate stories so channel stays clean
		if strings.Contains(strings.ToUpper(candText), "SKIP_NO_IMPORTANT_NEWS") || len([]rune(candText)) < 120 {
			log.Printf("[Auto-News Worker] No high-signal story in this cycle; skipped cleanly.")
			_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
				RunType:    "news_text_auto_post",
				Topic:      "Skipped: no high-signal story in this cycle",
				Status:     "skipped",
				StartedAt:  started,
				FinishedAt: time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		candTitle := candText
		if idx := strings.IndexByte(candText, '\n'); idx > 0 {
			candTitle = strings.TrimSpace(candText[:idx])
		}
		candURL := ""
		if m := urlExtractRE.FindString(candText); m != "" {
			candURL = strings.TrimRight(m, ".,)")
		}
		if dupRec, dupReason, isDup := findDuplicateNewsStory(candTitle, candURL, candText, recentRecords); isDup {
			if attempt == 0 {
				log.Printf("[Auto-News Worker] Duplicate meaning detected (%s vs %q); retrying once...", dupReason, dupRec.Title)
				extraNote = fmt.Sprintf("\nREJECTED DUPLICATE: Your previous answer repeated the same event as %q (%s). Pick a COMPLETELY DIFFERENT story or reply SKIP_NO_IMPORTANT_NEWS.\n", dupRec.Title, dupReason)
				continue
			}
			log.Printf("[Auto-News Worker] Duplicate story detected (%s — %s); skipped.", candTitle, dupReason)
			_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
				RunType:    "news_text_auto_post",
				Topic:      "Skipped duplicate: " + candTitle,
				Status:     "skipped",
				StartedAt:  started,
				FinishedAt: time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		postText = candText
		firstLine = candTitle
		break
	}
	// Guard 4: Deep Multi-Pass QA (3-4 passes: Cleanliness → 100% Native Khmer → Khmer Grammar → Final Gate)
	qaRes := deepQANewsPost(ctx, postText, func(qCtx context.Context, qPrompt string) (string, error) {
		qReply, _, qErr := h.askAutopilotAI(qCtx, aiOpts, "news_text_qa", qPrompt)
		return qReply, qErr
	}, loadKhmerStyleGuide(h.cfg.StudioRoot))
	if !qaRes.Passed {
		log.Printf("[Auto-News Worker] Blocked by Deep QA (%s); skipped.", qaRes.Summary)
		_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
			RunType:      "news_text_auto_post",
			Topic:        "Blocked by Deep QA: " + firstLine,
			Status:       "skipped",
			ErrorMessage: qaRes.Summary,
			StartedAt:    started,
			FinishedAt:   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	postText = qaRes.PostText
	if idx := strings.IndexByte(postText, '\n'); idx > 0 {
		firstLine = strings.TrimSpace(postText[:idx])
	}
	srcURL := ""
	if m := urlExtractRE.FindString(postText); m != "" {
		srcURL = strings.TrimRight(m, ".,)")
	}

	allDests, _ := h.socialDB.ListDestinations()
	selected := map[string]bool{}
	for _, id := range cfg.DefaultDestinationIDs {
		selected[strings.TrimSpace(id)] = true
	}

	autoVoicePath := ""
	if cfg.NewsVoiceEnabled && h.tts != nil {
		if aPath, _, _, vErr := h.tts.SynthesizeNewsAudio(ctx, postText, cfg.NewsVoice, cfg.NewsVoiceStyle, cfg.NewsVoiceFormat); vErr == nil {
			autoVoicePath = aPath
		} else {
			log.Printf("[Auto-News Worker] Voice TTS skipped: %v", vErr)
		}
	}

	published := 0
	var postedTargets []db.NewsPostedTarget
	postedAt := time.Now().UTC().Format(time.RFC3339)
	for _, d := range allDests {
		if !d.Enabled {
			continue
		}
		if len(selected) > 0 && !selected[d.ID] {
			continue
		}
		if d.Platform != "facebook" && d.Platform != "telegram" {
			continue
		}
		creds, decErr := h.cipher.DecryptMap(d.EncryptedCreds)
		if decErr != nil {
			postedTargets = append(postedTargets, db.NewsPostedTarget{
				DestinationID:   d.ID,
				DestinationName: d.Name,
				Platform:        d.Platform,
				Status:          "failed",
				Message:         "Failed to decrypt credentials",
				PostedAt:        postedAt,
			})
			continue
		}
		switch d.Platform {
		case "facebook":
			if res, pErr := h.publishFacebookTextFeed(ctx, d, creds, postText, srcURL); pErr == nil {
				published++
				postedTargets = append(postedTargets, db.NewsPostedTarget{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "published",
					RemoteID:        res.RemoteID,
					RemoteURL:       res.RemoteURL,
					PostedAt:        postedAt,
				})
			} else {
				postedTargets = append(postedTargets, db.NewsPostedTarget{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "failed",
					Message:         pErr.Error(),
					PostedAt:        postedAt,
				})
			}
		case "telegram":
			if res, pErr := h.publishTelegramTextMessage(ctx, d, creds, postText, srcURL); pErr == nil {
				published++
				voiceRemoteID := ""
				voiceNote := ""
				if autoVoicePath != "" {
					if vMsgID, aErr := h.publishTelegramAudioMessage(ctx, d, creds, autoVoicePath, firstLine); aErr != nil {
						log.Printf("[Auto-News Worker] Telegram sendAudio failed: %v", aErr)
					} else {
						voiceRemoteID = vMsgID
						voiceNote = "Text + Khmer Voice Audio sent"
					}
				}
				postedTargets = append(postedTargets, db.NewsPostedTarget{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "published",
					RemoteID:        res.RemoteID,
					VoiceRemoteID:   voiceRemoteID,
					RemoteURL:       res.RemoteURL,
					Message:         voiceNote,
					PostedAt:        postedAt,
				})
			} else {
				postedTargets = append(postedTargets, db.NewsPostedTarget{
					DestinationID:   d.ID,
					DestinationName: d.Name,
					Platform:        d.Platform,
					Status:          "failed",
					Message:         pErr.Error(),
					PostedAt:        postedAt,
				})
			}
		}
	}

	_, _ = h.socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:         firstLine,
		PostText:      postText,
		SourceURL:     srcURL,
		Source:        "Auto-News Worker",
		PostedTargets: postedTargets,
	})

	status := "completed"
	if published == 0 {
		status = "error"
	}
	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType:    "news_text_auto_post",
		Topic:      firstLine,
		Status:     status,
		StartedAt:  started,
		FinishedAt: time.Now().UTC().Format(time.RFC3339),
	})
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform: "multi",
		Action:   "news_text_auto_post",
		Title:    firstLine,
		Caption:  postText,
		Status:   status,
		Detail:   fmt.Sprintf("Auto-posted @devnewskh text news to %d channel(s) (every %d min)", published, cfg.NewsIntervalMinutes),
	})
	log.Printf("[Auto-News Worker] Published @devnewskh text post to %d channel(s): %s", published, firstLine)

	if cfg.NewsVideoEnabled {
		go h.runNewsVideoPipeline(
			cfg,
			firstLine,
			postText,
			srcURL,
			cfg.NewsVideoStyle,
			cfg.NewsVideoFormat,
			cfg.NewsVideoDuration,
			cfg.NewsVideoScheduleAfter,
			"scheduled",
		)
	}
}
