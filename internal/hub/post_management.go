package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/captionfmt"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// --- Official Platform Edit / Delete / Refresh Adapters ---

// EditDestinationPost edits an already published or remotely scheduled post ONLY where officially supported.
func (h *Handler) EditDestinationPost(ctx context.Context, d db.SocialDestination, remoteID, title, caption, scheduledAt string) error {
	creds, err := h.cipher.DecryptMap(d.EncryptedCreds)
	if err != nil {
		return fmt.Errorf("failed to decrypt credentials: %w", err)
	}
	switch d.Platform {
	case "youtube":
		token, err := h.exchangeYouTubeRefreshToken(ctx, creds["clientId"], creds["clientSecret"], creds["refreshToken"])
		if err != nil {
			return err
		}
		if err := h.updateYouTubeVideoWithToken(ctx, remoteID, title, caption, scheduledAt, token); err != nil {
			return err
		}
		h.youtube.SyncEditToCache(remoteID, title, caption, scheduledAt)
		return nil

	case "telegram":
		botToken := creds["botToken"]
		chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
		if botToken == "" || chatID == "" {
			return fmt.Errorf("missing Telegram botToken or chatId")
		}
		base, err := h.telegramBase()
		if err != nil {
			return err
		}
		fullCaption := captionfmt.FormatForPlatform(caption, "telegram")
		if title != "" && !strings.Contains(fullCaption, title) {
			fullCaption = strings.TrimSpace(title + "\n\n" + fullCaption)
		}
		if len([]rune(fullCaption)) > 1020 {
			fullCaption = string([]rune(fullCaption)[:1020]) + "..."
		}
		body, _ := json.Marshal(map[string]any{
			"chat_id":    chatID,
			"message_id": remoteID,
			"caption":    fullCaption,
		})
		endpoint := fmt.Sprintf("%s/bot%s/editMessageCaption", base, botToken)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		var tgRes struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &tgRes); err != nil || !tgRes.OK {
			return fmt.Errorf("Telegram editMessageCaption failed: %s", firstNonEmpty(tgRes.Description, truncateErr(raw)))
		}
		return nil

	case "facebook":
		token := firstNonEmpty(creds["accessToken"], h.cfg.Facebook.PageAccessToken)
		if token == "" {
			return fmt.Errorf("missing Facebook Page Access Token")
		}
		fullCaption := captionfmt.FormatForPlatform(caption, "facebook")
		if strings.TrimSpace(title) != "" && !strings.Contains(fullCaption, strings.TrimSpace(title)) {
			if fullCaption == "" {
				fullCaption = strings.TrimSpace(title)
			} else {
				fullCaption = strings.TrimSpace(title) + "\n\n" + fullCaption
			}
		}
		form := url.Values{}
		form.Set("access_token", token)
		if strings.Contains(remoteID, "_") {
			// Page Feed post ({page_id}_{post_id})
			form.Set("message", fullCaption)
		} else {
			// Facebook Video / Reel node ({video_id})
			form.Set("description", fullCaption)
			if strings.TrimSpace(title) != "" {
				form.Set("title", strings.TrimSpace(title))
			}
		}
		endpoint := fmt.Sprintf("%s/%s/%s", h.cfg.Facebook.GraphBaseURL, h.cfg.Facebook.GraphAPIVersion, url.PathEscape(remoteID))
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			return fmt.Errorf("Facebook Graph API rejected editing this Reel/post (%d: %s) — Meta restricts editing Reels via API; edit it in Meta Business Suite", resp.StatusCode, truncateErr(raw))
		}
		return nil

	case "instagram":
		return fmt.Errorf("Instagram Graph API does not support editing published Reels captions — edit in the Instagram app")

	case "tiktok":
		return fmt.Errorf("TikTok Content Posting API v2 does not support editing published videos — edit in the TikTok app")

	default:
		return fmt.Errorf("editing is not supported for platform: %s", d.Platform)
	}
}

func (h *Handler) safeHTTPClient() *http.Client {
	if h.httpClient != nil {
		return h.httpClient
	}
	return &http.Client{Timeout: 25 * time.Second}
}

// DeleteDestinationPost deletes a remote post where supported by the platform API.
func (h *Handler) DeleteDestinationPost(ctx context.Context, d db.SocialDestination, remoteID string) error {
	if h.cipher == nil {
		return fmt.Errorf("credentials cipher unavailable")
	}
	creds, err := h.cipher.DecryptMap(d.EncryptedCreds)
	if err != nil {
		return fmt.Errorf("failed to decrypt credentials: %w", err)
	}
	remoteID = strings.TrimSpace(remoteID)
	if remoteID == "" {
		return fmt.Errorf("missing remote post ID")
	}
	client := h.safeHTTPClient()

	switch strings.ToLower(strings.TrimSpace(d.Platform)) {
	case "youtube":
		token, err := h.exchangeYouTubeRefreshToken(ctx, creds["clientId"], creds["clientSecret"], creds["refreshToken"])
		if err != nil {
			return err
		}
		endpoint := fmt.Sprintf("%s/youtube/v3/videos?id=%s", strings.TrimRight(h.cfg.YouTube.APIBaseURL, "/"), url.QueryEscape(remoteID))
		req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			_ = h.socialDB.DeleteCacheItem("youtube", remoteID)
			_ = h.socialDB.DeleteAnalyticsSnapshot("youtube", remoteID)
			return nil
		}
		if resp.StatusCode >= 300 {
			lower := strings.ToLower(string(raw))
			if strings.Contains(lower, "videonotfound") || strings.Contains(lower, "cannot be found") {
				_ = h.socialDB.DeleteCacheItem("youtube", remoteID)
				_ = h.socialDB.DeleteAnalyticsSnapshot("youtube", remoteID)
				return nil
			}
			return fmt.Errorf("YouTube delete failed (%d): %s", resp.StatusCode, truncateErr(raw))
		}
		_ = h.socialDB.DeleteCacheItem("youtube", remoteID)
		_ = h.socialDB.DeleteAnalyticsSnapshot("youtube", remoteID)
		return nil

	case "telegram":
		botToken := strings.TrimSpace(creds["botToken"])
		chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
		if botToken == "" || chatID == "" {
			return fmt.Errorf("missing Telegram botToken or chatId")
		}
		base, err := h.telegramBase()
		if err != nil {
			return err
		}
		body, _ := json.Marshal(map[string]any{
			"chat_id":    chatID,
			"message_id": remoteID,
		})
		endpoint := fmt.Sprintf("%s/bot%s/deleteMessage", base, botToken)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		tgClient := telegramIPv4Client()
		resp, err := tgClient.Do(req)
		if err != nil {
			return fmt.Errorf("%s", redactBotToken(err.Error(), botToken))
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		var tgRes struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		if json.Unmarshal(raw, &tgRes) == nil && tgRes.OK {
			_ = h.socialDB.DeleteAnalyticsSnapshot("telegram", remoteID)
			return nil
		}
		desc := strings.ToLower(firstNonEmpty(tgRes.Description, string(raw)))
		if strings.Contains(desc, "message to delete not found") || strings.Contains(desc, "message_id_invalid") {
			_ = h.socialDB.DeleteAnalyticsSnapshot("telegram", remoteID)
			return nil
		}
		return fmt.Errorf("Telegram deleteMessage failed: %s", redactBotToken(firstNonEmpty(tgRes.Description, truncateErr(raw)), botToken))

	case "facebook":
		token := firstNonEmpty(creds["accessToken"], creds["pageAccessToken"], h.cfg.Facebook.PageAccessToken)
		if token == "" {
			return fmt.Errorf("missing Facebook Page Access Token")
		}
		base := strings.TrimRight(firstNonEmpty(h.cfg.Facebook.GraphBaseURL, "https://graph.facebook.com"), "/")
		apiVer := strings.Trim(firstNonEmpty(h.cfg.Facebook.GraphAPIVersion, "v21.0"), "/")
		endpoint := fmt.Sprintf("%s/%s/%s?access_token=%s", base, apiVer, url.PathEscape(remoteID), url.QueryEscape(token))
		req, _ := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			_ = h.socialDB.DeleteCacheItem("facebook", remoteID)
			_ = h.socialDB.DeleteAnalyticsSnapshot("facebook", remoteID)
			return nil
		}
		if resp.StatusCode >= 300 {
			lower := strings.ToLower(string(raw))
			if strings.Contains(lower, "does not exist") || strings.Contains(lower, "cannot be loaded") {
				_ = h.socialDB.DeleteCacheItem("facebook", remoteID)
				_ = h.socialDB.DeleteAnalyticsSnapshot("facebook", remoteID)
				return nil
			}
			return fmt.Errorf("Facebook delete failed (%d: %s) — if this is a Reel restricted by Meta API, delete it in Meta Business Suite", resp.StatusCode, truncateErr(raw))
		}
		_ = h.socialDB.DeleteCacheItem("facebook", remoteID)
		_ = h.socialDB.DeleteAnalyticsSnapshot("facebook", remoteID)
		return nil

	case "instagram":
		return fmt.Errorf("Instagram Graph API does not support deleting published Reels — delete in the Instagram app")

	case "tiktok":
		return fmt.Errorf("TikTok Content Posting API v2 does not support deleting published videos — delete in the TikTok app")

	default:
		return fmt.Errorf("deletion is not supported for platform: %s", d.Platform)
	}
}

// RefreshDestinationPostStatus queries the official platform API for the live status of a published/scheduled item.
func (h *Handler) RefreshDestinationPostStatus(ctx context.Context, d db.SocialDestination, remoteID string) (string, string, string, error) {
	creds, err := h.cipher.DecryptMap(d.EncryptedCreds)
	if err != nil {
		return "", "", "", err
	}
	switch d.Platform {
	case "youtube":
		token, err := h.exchangeYouTubeRefreshToken(ctx, creds["clientId"], creds["clientSecret"], creds["refreshToken"])
		if err != nil {
			return "", "", "", err
		}
		endpoint := fmt.Sprintf("%s/youtube/v3/videos?part=status&id=%s", h.cfg.YouTube.APIBaseURL, url.QueryEscape(remoteID))
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return "", "", "", err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			return "", "", "", fmt.Errorf("YouTube status HTTP %d: %s", resp.StatusCode, truncateErr(raw))
		}
		var out struct {
			Items []struct {
				Status struct {
					UploadStatus  string `json:"uploadStatus"`
					PrivacyStatus string `json:"privacyStatus"`
					PublishAt     string `json:"publishAt"`
				} `json:"status"`
			} `json:"items"`
		}
		_ = json.Unmarshal(raw, &out)
		if len(out.Items) == 0 {
			return "deleted", "", "Video no longer exists on YouTube", nil
		}
		st := out.Items[0].Status
		mapped := "published"
		if st.PublishAt != "" && st.PrivacyStatus == "private" {
			mapped = "scheduled_remote"
		}
		detail := fmt.Sprintf("YouTube upload=%s, privacy=%s%s", st.UploadStatus, st.PrivacyStatus, func() string {
			if st.PublishAt != "" {
				return ", publishAt=" + st.PublishAt
			}
			return ""
		}())
		return mapped, "https://www.youtube.com/shorts/" + remoteID, detail, nil

	case "facebook":
		token := creds["accessToken"]
		if token == "" {
			return "", "", "", fmt.Errorf("missing Facebook accessToken")
		}
		endpoint := fmt.Sprintf("%s/%s/%s?fields=status,permalink_url&access_token=%s",
			h.cfg.Facebook.GraphBaseURL, h.cfg.Facebook.GraphAPIVersion, url.PathEscape(remoteID), url.QueryEscape(token))
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return "", "", "", err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			return "", "", "", fmt.Errorf("Facebook status HTTP %d: %s", resp.StatusCode, truncateErr(raw))
		}
		var out struct {
			PermalinkURL string `json:"permalink_url"`
			Status       struct {
				VideoStatus     string `json:"video_status"`
				PublishingPhase struct {
					Status        string `json:"status"`
					PublishStatus string `json:"publish_status"`
				} `json:"publishing_phase"`
			} `json:"status"`
		}
		_ = json.Unmarshal(raw, &out)
		link := out.PermalinkURL
		if strings.HasPrefix(link, "/") {
			link = strings.Replace(h.cfg.Facebook.GraphBaseURL, "graph.", "www.", 1) + link
		}
		mapped := "published"
		if strings.EqualFold(out.Status.PublishingPhase.PublishStatus, "scheduled") ||
			strings.EqualFold(out.Status.VideoStatus, "scheduled") {
			mapped = "scheduled_remote"
		}
		phase := firstNonEmpty(out.Status.PublishingPhase.PublishStatus, out.Status.VideoStatus, "ready")
		return mapped, link, fmt.Sprintf("Meta status=%s", phase), nil

	case "instagram":
		token := creds["accessToken"]
		endpoint := fmt.Sprintf("%s/%s/%s?fields=id,permalink,timestamp&access_token=%s",
			h.cfg.Facebook.GraphBaseURL, h.cfg.Facebook.GraphAPIVersion, url.PathEscape(remoteID), url.QueryEscape(token))
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return "", "", "", err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode >= 300 {
			return "", "", "", fmt.Errorf("Instagram status HTTP %d: %s", resp.StatusCode, truncateErr(raw))
		}
		var out struct {
			Permalink string `json:"permalink"`
			Timestamp string `json:"timestamp"`
		}
		_ = json.Unmarshal(raw, &out)
		return "published", out.Permalink, "Instagram Reel live (" + out.Timestamp + ")", nil

	case "tiktok":
		token := creds["accessToken"]
		base, err := h.tiktokBase()
		if err != nil {
			return "", "", "", err
		}
		body, _ := json.Marshal(map[string]string{"publish_id": remoteID})
		endpoint := fmt.Sprintf("%s/v2/post/publish/status/fetch/", base)
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json; charset=UTF-8")
		resp, err := h.httpClient.Do(req)
		if err != nil {
			return "", "", "", err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		var out struct {
			Data struct {
				Status     string `json:"status"`
				FailReason string `json:"fail_reason"`
			} `json:"data"`
		}
		_ = json.Unmarshal(raw, &out)
		mapped := "published"
		if strings.EqualFold(out.Data.Status, "FAILED") {
			mapped = "failed"
		}
		return mapped, "", fmt.Sprintf("TikTok status=%s %s", out.Data.Status, out.Data.FailReason), nil

	case "telegram":
		return "published", "", "Telegram Bot API confirms delivery via message_id on send (no polling endpoint)", nil

	default:
		return "", "", "", fmt.Errorf("unsupported platform: %s", d.Platform)
	}
}

func (h *Handler) updateYouTubeVideoWithToken(ctx context.Context, videoID, title, description, publishAt, accessToken string) error {
	// Fetch current snippet first so categoryId is preserved (required by YouTube videos.update)
	getURL := fmt.Sprintf("%s/youtube/v3/videos?part=snippet,status&id=%s", h.cfg.YouTube.APIBaseURL, url.QueryEscape(videoID))
	gReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, getURL, nil)
	gReq.Header.Set("Authorization", "Bearer "+accessToken)
	gResp, err := h.httpClient.Do(gReq)
	if err != nil {
		return err
	}
	gRaw, _ := io.ReadAll(io.LimitReader(gResp.Body, 1<<20))
	_ = gResp.Body.Close()
	if gResp.StatusCode >= 300 {
		return fmt.Errorf("YouTube video lookup failed (%d): %s", gResp.StatusCode, truncateErr(gRaw))
	}
	var existing struct {
		Items []struct {
			Snippet struct {
				Title       string   `json:"title"`
				Description string   `json:"description"`
				CategoryID  string   `json:"categoryId"`
				Tags        []string `json:"tags"`
			} `json:"snippet"`
			Status struct {
				PrivacyStatus string `json:"privacyStatus"`
				PublishAt     string `json:"publishAt"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(gRaw, &existing); err != nil || len(existing.Items) == 0 {
		return fmt.Errorf("YouTube video %s not found", videoID)
	}

	cur := existing.Items[0]
	newTitle := firstNonEmpty(title, cur.Snippet.Title)
	if len([]rune(newTitle)) > 98 {
		newTitle = string([]rune(newTitle)[:98])
	}
	newDesc := description
	if strings.TrimSpace(newDesc) == "" {
		newDesc = cur.Snippet.Description
	}
	catID := firstNonEmpty(cur.Snippet.CategoryID, "22")

	payload := map[string]any{
		"id": videoID,
		"snippet": map[string]any{
			"title":       newTitle,
			"description": newDesc,
			"categoryId":  catID,
			"tags":        cur.Snippet.Tags,
		},
	}
	parts := "snippet"
	if strings.TrimSpace(publishAt) != "" && cur.Status.PrivacyStatus == "private" {
		payload["status"] = map[string]any{
			"privacyStatus": "private",
			"publishAt":     publishAt,
		}
		parts = "snippet,status"
	}

	body, _ := json.Marshal(payload)
	putURL := fmt.Sprintf("%s/youtube/v3/videos?part=%s", h.cfg.YouTube.APIBaseURL, parts)
	pReq, _ := http.NewRequestWithContext(ctx, http.MethodPut, putURL, bytes.NewReader(body))
	pReq.Header.Set("Authorization", "Bearer "+accessToken)
	pReq.Header.Set("Content-Type", "application/json")
	pResp, err := h.httpClient.Do(pReq)
	if err != nil {
		return err
	}
	pRaw, _ := io.ReadAll(io.LimitReader(pResp.Body, 1<<20))
	_ = pResp.Body.Close()
	if pResp.StatusCode >= 300 {
		return fmt.Errorf("YouTube videos.update failed (%d): %s", pResp.StatusCode, truncateErr(pRaw))
	}
	return nil
}

// --- Campaign & Job Edit / Delete / Refresh HTTP Handlers ---

func (h *Handler) handleEditCampaign(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var req struct {
		Title        *string `json:"title"`
		BaseCaption  *string `json:"baseCaption"`
		FirstComment *string `json:"firstComment"`
		ScheduledAt  *string `json:"scheduledAt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	campaigns, err := h.socialDB.ListCampaigns(100)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	var target *db.PublishCampaign
	for i := range campaigns {
		if campaigns[i].ID == id {
			target = &campaigns[i]
			break
		}
	}
	if target == nil {
		httpjson.Error(w, http.StatusNotFound, "Campaign not found")
		return
	}

	title := target.Title
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	caption := target.BaseCaption
	if req.BaseCaption != nil {
		caption = strings.TrimSpace(*req.BaseCaption)
	}
	firstComment := target.FirstComment
	if req.FirstComment != nil {
		firstComment = strings.TrimSpace(*req.FirstComment)
	}
	schedAt := target.ScheduledAt
	if req.ScheduledAt != nil {
		rawSched := strings.TrimSpace(*req.ScheduledAt)
		if rawSched == "" {
			schedAt = ""
		} else if parsed, err := time.Parse(time.RFC3339, rawSched); err != nil {
			httpjson.Error(w, http.StatusBadRequest, "scheduledAt must be RFC3339")
			return
		} else {
			schedAt = parsed.UTC().Format(time.RFC3339)
		}
	}

	if err := h.socialDB.UpdateCampaignContent(id, title, caption, firstComment, schedAt); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Push edits to any platform jobs that have already been uploaded or remotely scheduled
	var syncedPlatforms []string
	var warnings []string
	for _, job := range target.Jobs {
		if strings.TrimSpace(job.RemotePostID) == "" || job.Status == "canceled" || job.Status == "failed" {
			continue
		}
		dest, dErr := h.socialDB.GetDestination(job.DestinationID)
		if dErr != nil || dest == nil {
			warnings = append(warnings, fmt.Sprintf("%s (%s): destination account not found", job.DestinationName, job.Platform))
			continue
		}
		if editErr := h.EditDestinationPost(r.Context(), *dest, job.RemotePostID, title, caption, schedAt); editErr != nil {
			warnings = append(warnings, fmt.Sprintf("%s (%s): %s", dest.Name, dest.Platform, editErr.Error()))
			_ = h.socialDB.InsertLog(db.PublishLogEntry{
				Platform:        dest.Platform,
				DestinationID:   dest.ID,
				DestinationName: dest.Name,
				Action:          "post_edit",
				ProjectSlug:     target.ProjectSlug,
				RemoteID:        job.RemotePostID,
				Title:           title,
				Caption:         caption,
				Status:          "error",
				ErrorMessage:    editErr.Error(),
			})
		} else {
			syncedPlatforms = append(syncedPlatforms, fmt.Sprintf("%s (%s)", dest.Name, dest.Platform))
			_ = h.socialDB.InsertLog(db.PublishLogEntry{
				Platform:        dest.Platform,
				DestinationID:   dest.ID,
				DestinationName: dest.Name,
				Action:          "post_edit",
				ProjectSlug:     target.ProjectSlug,
				RemoteID:        job.RemotePostID,
				Title:           title,
				Caption:         caption,
				ScheduledAt:     schedAt,
				Status:          "ok",
				Detail:          "Synced campaign edit to live/scheduled post via platform API",
			})
		}
	}

	detail := "Updated campaign details in studio/studio.db"
	if len(syncedPlatforms) > 0 {
		detail += " and synced to " + strings.Join(syncedPlatforms, ", ")
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:    "multi",
		Action:      "campaign_edit",
		ProjectSlug: target.ProjectSlug,
		RemoteID:    id,
		Title:       title,
		Caption:     caption,
		ScheduledAt: schedAt,
		Status:      "ok",
		Detail:      detail,
	})

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":              true,
		"id":              id,
		"syncedPlatforms": syncedPlatforms,
		"warnings":        warnings,
	})
}

func (h *Handler) handleDeleteCampaign(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	campaigns, _ := h.socialDB.ListCampaigns(200)
	var target *db.PublishCampaign
	for i := range campaigns {
		if campaigns[i].ID == id {
			target = &campaigns[i]
			break
		}
	}
	if target == nil {
		httpjson.Error(w, http.StatusNotFound, "Campaign not found")
		return
	}

	deleteRemote := !strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("deleteRemote")), "false")
	remoteResults := make([]remoteDeleteResult, 0)
	deletedRemoteCount := 0
	failedRemoteCount := 0

	if deleteRemote && h.socialDB != nil && h.cipher != nil {
		destList, _ := h.socialDB.ListDestinations()
		destByID := make(map[string]db.SocialDestination, len(destList))
		for _, d := range destList {
			destByID[d.ID] = d
		}
		for _, job := range target.Jobs {
			if strings.TrimSpace(job.RemotePostID) == "" || job.Status == "canceled" || job.Status == "queued" || job.Status == "failed" {
				continue
			}
			dest, ok := destByID[job.DestinationID]
			if !ok {
				failedRemoteCount++
				remoteResults = append(remoteResults, remoteDeleteResult{
					DestinationID:   job.DestinationID,
					DestinationName: job.DestinationName,
					Platform:        job.Platform,
					RemoteID:        job.RemotePostID,
					Status:          "failed",
					Error:           "Destination no longer connected",
				})
				continue
			}
			if delErr := h.DeleteDestinationPost(r.Context(), dest, job.RemotePostID); delErr != nil {
				failedRemoteCount++
				remoteResults = append(remoteResults, remoteDeleteResult{
					DestinationID:   dest.ID,
					DestinationName: dest.Name,
					Platform:        dest.Platform,
					RemoteID:        job.RemotePostID,
					Status:          "failed",
					Error:           delErr.Error(),
				})
				_ = h.socialDB.InsertLog(db.PublishLogEntry{
					Platform:        dest.Platform,
					DestinationID:   dest.ID,
					DestinationName: dest.Name,
					Action:          "post_delete",
					ProjectSlug:     target.ProjectSlug,
					RemoteID:        job.RemotePostID,
					Title:           target.Title,
					Status:          "error",
					ErrorMessage:    delErr.Error(),
				})
			} else {
				deletedRemoteCount++
				remoteResults = append(remoteResults, remoteDeleteResult{
					DestinationID:   dest.ID,
					DestinationName: dest.Name,
					Platform:        dest.Platform,
					RemoteID:        job.RemotePostID,
					Status:          "deleted",
				})
				_ = h.socialDB.InsertLog(db.PublishLogEntry{
					Platform:        dest.Platform,
					DestinationID:   dest.ID,
					DestinationName: dest.Name,
					Action:          "post_delete",
					ProjectSlug:     target.ProjectSlug,
					RemoteID:        job.RemotePostID,
					Title:           target.Title,
					Status:          "ok",
					Detail:          "Deleted published video via official platform API",
				})
			}
		}
	}

	if err := h.socialDB.DeleteCampaign(id); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:    "multi",
		Action:      "campaign_delete",
		ProjectSlug: target.ProjectSlug,
		RemoteID:    id,
		Title:       target.Title,
		Status:      "ok",
		Detail:      fmt.Sprintf("Deleted campaign record (remote deleted: %d, failed: %d)", deletedRemoteCount, failedRemoteCount),
	})
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"id":                 id,
		"deletedRemoteCount": deletedRemoteCount,
		"failedRemoteCount":  failedRemoteCount,
		"remoteResults":      remoteResults,
	})
}

func (h *Handler) handleEditCampaignJob(w http.ResponseWriter, r *http.Request) {
	campaignID := strings.TrimSpace(r.PathValue("id"))
	jobID := strings.TrimSpace(r.PathValue("jobId"))

	var req struct {
		Title       string `json:"title"`
		Caption     string `json:"caption"`
		ScheduledAt string `json:"scheduledAt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	job, camp, err := h.findCampaignJob(campaignID, jobID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	dest, err := h.socialDB.GetDestination(job.DestinationID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}

	if job.RemotePostID == "" {
		httpjson.Error(w, http.StatusBadRequest, "This job has not been uploaded to the platform yet — edit the scheduled campaign instead")
		return
	}

	if err := h.EditDestinationPost(r.Context(), *dest, job.RemotePostID, req.Title, req.Caption, req.ScheduledAt); err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "post_edit",
			ProjectSlug:     camp.ProjectSlug,
			RemoteID:        job.RemotePostID,
			Title:           req.Title,
			Caption:         req.Caption,
			Status:          "error",
			ErrorMessage:    err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "post_edit",
		ProjectSlug:     camp.ProjectSlug,
		RemoteID:        job.RemotePostID,
		Title:           req.Title,
		Caption:         req.Caption,
		ScheduledAt:     req.ScheduledAt,
		Status:          "ok",
		Detail:          "Updated live/scheduled post via official platform API",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "jobId": jobID, "remotePostId": job.RemotePostID})
}

func (h *Handler) handleDeleteCampaignJob(w http.ResponseWriter, r *http.Request) {
	campaignID := strings.TrimSpace(r.PathValue("id"))
	jobID := strings.TrimSpace(r.PathValue("jobId"))

	job, camp, err := h.findCampaignJob(campaignID, jobID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	dest, err := h.socialDB.GetDestination(job.DestinationID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}

	// Case 1: Not yet sent to platform — safe local cancel/delete before publication
	if job.RemotePostID == "" || job.Status == "queued" || job.Status == "failed" {
		job.Status = "canceled"
		job.ErrorMessage = "Removed before publication"
		_ = h.socialDB.UpdateJob(*job)
		_ = h.socialDB.RecomputeCampaignStatus(campaignID)
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "scheduled_delete",
			ProjectSlug:     camp.ProjectSlug,
			Title:           camp.Title,
			Status:          "ok",
			Detail:          "Canceled queued destination job before publication",
		})
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "scope": "scheduled_local"})
		return
	}

	// Case 2: Already on platform — delete ONLY where officially supported
	if err := h.DeleteDestinationPost(r.Context(), *dest, job.RemotePostID); err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "post_delete",
			ProjectSlug:     camp.ProjectSlug,
			RemoteID:        job.RemotePostID,
			Title:           camp.Title,
			Status:          "error",
			ErrorMessage:    err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	job.Status = "canceled"
	job.ErrorMessage = "Deleted from platform"
	_ = h.socialDB.UpdateJob(*job)
	_ = h.socialDB.RecomputeCampaignStatus(campaignID)
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "post_delete",
		ProjectSlug:     camp.ProjectSlug,
		RemoteID:        job.RemotePostID,
		Title:           camp.Title,
		Status:          "ok",
		Detail:          "Permanently deleted post via official platform API",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "scope": "social_platform"})
}

func (h *Handler) handleRefreshCampaignJobStatus(w http.ResponseWriter, r *http.Request) {
	campaignID := strings.TrimSpace(r.PathValue("id"))
	jobID := strings.TrimSpace(r.PathValue("jobId"))

	job, camp, err := h.findCampaignJob(campaignID, jobID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, err.Error())
		return
	}
	if job.RemotePostID == "" {
		httpjson.Error(w, http.StatusBadRequest, "Job has no remote post ID yet")
		return
	}
	dest, err := h.socialDB.GetDestination(job.DestinationID)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}

	nextStatus, nextURL, detail, err := h.RefreshDestinationPostStatus(r.Context(), *dest, job.RemotePostID)
	if err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "status_refresh",
			ProjectSlug:     camp.ProjectSlug,
			RemoteID:        job.RemotePostID,
			Status:          "error",
			ErrorMessage:    err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if nextStatus != "" {
		if nextStatus == "deleted" {
			job.Status = "canceled"
		} else {
			job.Status = nextStatus
		}
	}
	if nextURL != "" {
		job.RemoteURL = nextURL
	}
	if nextStatus == "failed" || nextStatus == "deleted" {
		job.ErrorMessage = detail
	} else {
		job.ErrorMessage = ""
	}
	if nextStatus == "published" && job.PublishedAt == "" {
		job.PublishedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_ = h.socialDB.UpdateJob(*job)
	_ = h.socialDB.RecomputeCampaignStatus(campaignID)

	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "status_refresh",
		ProjectSlug:     camp.ProjectSlug,
		RemoteID:        job.RemotePostID,
		Status:          "ok",
		Detail:          detail,
	})
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "job": job, "detail": detail})
}

// Single-post Edit endpoints for Facebook Feed & YouTube Videos in PublishPage Queue
func (h *Handler) handleFacebookEditPost(w http.ResponseWriter, r *http.Request) {
	postID := strings.TrimSpace(r.PathValue("postId"))
	var req struct {
		Message     string `json:"message"`
		AccessToken string `json:"accessToken"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	token := firstNonEmpty(req.AccessToken, h.cfg.Facebook.PageAccessToken)
	if token == "" {
		httpjson.Error(w, http.StatusBadRequest, "Missing Facebook Page Access Token")
		return
	}
	cleanMessage := captionfmt.FormatForPlatform(req.Message, "facebook")
	form := url.Values{}
	form.Set("message", cleanMessage)
	form.Set("access_token", token)
	endpoint := fmt.Sprintf("%s/%s/%s", h.cfg.Facebook.GraphBaseURL, h.cfg.Facebook.GraphAPIVersion, url.PathEscape(postID))
	httpReq, _ := http.NewRequestWithContext(r.Context(), http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := h.httpClient.Do(httpReq)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, err.Error())
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg := fmt.Sprintf("Facebook edit failed (%d): %s", resp.StatusCode, truncateErr(raw))
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:     "facebook",
			Action:       "post_edit",
			RemoteID:     postID,
			Caption:      req.Message,
			Status:       "error",
			ErrorMessage: msg,
		})
		httpjson.Error(w, http.StatusBadRequest, msg)
		return
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform: "facebook",
		Action:   "post_edit",
		RemoteID: postID,
		Caption:  req.Message,
		Status:   "ok",
		Detail:   "Updated Facebook Page post message via Graph API",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "postId": postID})
}

func (h *Handler) handleYouTubeEditVideo(w http.ResponseWriter, r *http.Request) {
	videoID := strings.TrimSpace(r.PathValue("videoId"))
	var req struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		PublishAt     string `json:"publishAt"`
		PrivacyStatus string `json:"privacyStatus"`
		AccessToken   string `json:"accessToken"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	token, err := h.youtube.ResolveAccessToken(r.Context(), r, req.AccessToken)
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.updateYouTubeVideoWithToken(r.Context(), videoID, req.Title, req.Description, req.PublishAt, token); err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:     "youtube",
			Action:       "post_edit",
			RemoteID:     videoID,
			Title:        req.Title,
			Caption:      req.Description,
			Status:       "error",
			ErrorMessage: err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.youtube.SyncEditToCache(videoID, req.Title, req.Description, req.PublishAt)
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:    "youtube",
		Action:      "post_edit",
		RemoteID:    videoID,
		Title:       req.Title,
		Caption:     req.Description,
		ScheduledAt: req.PublishAt,
		Status:      "ok",
		Detail:      "Updated YouTube video via Data API v3 videos.update",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "videoId": videoID})
}

func (h *Handler) findCampaignJob(campaignID, jobID string) (*db.CampaignJob, *db.PublishCampaign, error) {
	campaigns, err := h.socialDB.ListCampaigns(100)
	if err != nil {
		return nil, nil, err
	}
	for i := range campaigns {
		if campaigns[i].ID != campaignID {
			continue
		}
		for j := range campaigns[i].Jobs {
			if campaigns[i].Jobs[j].ID == jobID {
				return &campaigns[i].Jobs[j], &campaigns[i], nil
			}
		}
	}
	return nil, nil, fmt.Errorf("campaign job not found")
}

type publishedRemoteVideoItem struct {
	ID              string `json:"id"`
	DestinationID   string `json:"destinationId"`
	DestinationName string `json:"destinationName"`
	Platform        string `json:"platform"`
	RemotePostID    string `json:"remotePostId"`
	Title           string `json:"title"`
	URL             string `json:"url"`
	Views           int64  `json:"views"`
	Likes           int64  `json:"likes"`
	Comments        int64  `json:"comments"`
	SyncedAt        string `json:"syncedAt"`
	CanEdit         bool   `json:"canEdit"`
	CanDelete       bool   `json:"canDelete"`
	CanRefresh      bool   `json:"canRefresh"`
	CapabilityNote  string `json:"capabilityNote,omitempty"`
}

func remotePlatformCapabilities(platform string) (bool, bool, bool, string) {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "youtube":
		return true, true, true, ""
	case "facebook":
		return true, true, true, "Supports editing & deleting Facebook Page videos and posts (Meta may restrict some Reels)."
	case "telegram":
		return true, true, false, "Telegram supports editing caption & deleting messages."
	case "instagram":
		return false, false, true, "Instagram API does not allow deleting published Reels — manage in Instagram app."
	case "tiktok":
		return false, false, true, "TikTok API does not allow deleting published videos — manage in TikTok app."
	default:
		return false, false, false, ""
	}
}

func (h *Handler) handleListPublishedVideos(w http.ResponseWriter, r *http.Request) {
	doSync := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("sync")), "true")
	platformFilter := strings.TrimSpace(r.URL.Query().Get("platform"))

	syncedCount := 0
	var warnings []string

	if doSync && h.socialDB != nil && h.cipher != nil {
		dests, _ := h.socialDB.ListDestinations()
		for _, d := range dests {
			if !d.Enabled || !d.HasCredentials {
				continue
			}
			if platformFilter != "" && platformFilter != "all" && !strings.EqualFold(d.Platform, platformFilter) {
				continue
			}
			snaps, err := h.FetchDestinationAnalytics(r.Context(), d)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s (%s): %v", d.Name, d.Platform, err))
				continue
			}
			if len(snaps) > 0 {
				_ = h.socialDB.UpsertAnalyticsSnapshots(snaps)
				syncedCount += len(snaps)
			}
		}
	}

	snaps, err := h.socialDB.ListAnalyticsSnapshots(platformFilter)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	items := make([]publishedRemoteVideoItem, 0, len(snaps))
	for _, s := range snaps {
		canEdit, canDelete, canRefresh, note := remotePlatformCapabilities(s.Platform)
		items = append(items, publishedRemoteVideoItem{
			ID:              fmt.Sprintf("%s:%s", s.Platform, s.RemotePostID),
			DestinationID:   s.DestinationID,
			DestinationName: s.AccountName,
			Platform:        s.Platform,
			RemotePostID:    s.RemotePostID,
			Title:           s.Title,
			URL:             s.URL,
			Views:           s.Views,
			Likes:           s.Likes,
			Comments:        s.Comments,
			SyncedAt:        s.SyncedAt,
			CanEdit:         canEdit,
			CanDelete:       canDelete,
			CanRefresh:      canRefresh,
			CapabilityNote:  note,
		})
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":           true,
		"syncedCount":  syncedCount,
		"warnings":     warnings,
		"remoteVideos": items,
	})
}

func (h *Handler) handleEditDestinationRemotePost(w http.ResponseWriter, r *http.Request) {
	destID := strings.TrimSpace(r.PathValue("destId"))
	remoteID := strings.TrimSpace(r.PathValue("remoteId"))
	if destID == "" || remoteID == "" {
		httpjson.Error(w, http.StatusBadRequest, "Destination ID and remote post ID are required")
		return
	}
	var req struct {
		Title       string `json:"title"`
		Caption     string `json:"caption"`
		ScheduledAt string `json:"scheduledAt"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	dest, err := h.socialDB.GetDestination(destID)
	if err != nil || dest == nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}
	if err := h.EditDestinationPost(r.Context(), *dest, remoteID, req.Title, req.Caption, req.ScheduledAt); err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "post_edit",
			RemoteID:        remoteID,
			Title:           req.Title,
			Caption:         req.Caption,
			Status:          "error",
			ErrorMessage:    err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "post_edit",
		RemoteID:        remoteID,
		Title:           req.Title,
		Caption:         req.Caption,
		ScheduledAt:     req.ScheduledAt,
		Status:          "ok",
		Detail:          "Updated live platform video from Published Control Center",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":            true,
		"destinationId": dest.ID,
		"remotePostId":  remoteID,
	})
}

func (h *Handler) handleDeleteDestinationRemotePost(w http.ResponseWriter, r *http.Request) {
	destID := strings.TrimSpace(r.PathValue("destId"))
	remoteID := strings.TrimSpace(r.PathValue("remoteId"))
	if destID == "" || remoteID == "" {
		httpjson.Error(w, http.StatusBadRequest, "Destination ID and remote post ID are required")
		return
	}
	dest, err := h.socialDB.GetDestination(destID)
	if err != nil || dest == nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}
	if err := h.DeleteDestinationPost(r.Context(), *dest, remoteID); err != nil {
		_ = h.socialDB.InsertLog(db.PublishLogEntry{
			Platform:        dest.Platform,
			DestinationID:   dest.ID,
			DestinationName: dest.Name,
			Action:          "post_delete",
			RemoteID:        remoteID,
			Status:          "error",
			ErrorMessage:    err.Error(),
		})
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = h.socialDB.InsertLog(db.PublishLogEntry{
		Platform:        dest.Platform,
		DestinationID:   dest.ID,
		DestinationName: dest.Name,
		Action:          "post_delete",
		RemoteID:        remoteID,
		Status:          "ok",
		Detail:          "Deleted live platform video from Published Control Center",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":            true,
		"destinationId": dest.ID,
		"remotePostId":  remoteID,
	})
}

func (h *Handler) handleRefreshDestinationRemotePost(w http.ResponseWriter, r *http.Request) {
	destID := strings.TrimSpace(r.PathValue("destId"))
	remoteID := strings.TrimSpace(r.PathValue("remoteId"))
	if destID == "" || remoteID == "" {
		httpjson.Error(w, http.StatusBadRequest, "Destination ID and remote post ID are required")
		return
	}
	dest, err := h.socialDB.GetDestination(destID)
	if err != nil || dest == nil {
		httpjson.Error(w, http.StatusNotFound, "Destination not found")
		return
	}
	nextStatus, nextURL, detail, err := h.RefreshDestinationPostStatus(r.Context(), *dest, remoteID)
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if nextStatus == "deleted" {
		_ = h.socialDB.DeleteCacheItem(dest.Platform, remoteID)
		_ = h.socialDB.DeleteAnalyticsSnapshot(dest.Platform, remoteID)
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":        true,
		"status":    nextStatus,
		"remoteUrl": nextURL,
		"detail":    detail,
	})
}
