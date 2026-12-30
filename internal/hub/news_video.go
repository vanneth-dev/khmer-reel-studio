package hub

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/video"
)

func newsVideoStyleLabel(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "N1":
		return "N1 Broadcast News Desk (Blender 3D studio desk + HyperFrames lower-third chyron & live ticker)"
	case "N2":
		return "N2 Breaking News Flash (High-contrast crimson/navy breaking banner + kinetic headline cards)"
	case "N3":
		return "N3 Tech & AI Daily Digest (Dark editorial HyperFrames UI cards + spec/benchmark badges)"
	case "N4":
		return "N4 Newspaper & Article Highlighter (Animated article cutout + yellow/red marker highlight sweep)"
	case "N5":
		return "N5 Geo-Map / World & ASEAN News (MapLibre/Blender 3D map zoom + animated location pins & borders)"
	case "N6":
		return "N6 Economy, Gold & Market Data News (Animated charts + KHR/USD/Gold/Market ticker cards)"
	default:
		return "N2 Breaking News Flash (High-contrast crimson/navy breaking banner + kinetic headline cards)"
	}
}

func (h *Handler) handleGenerateNewsVideo(w http.ResponseWriter, r *http.Request) {
	if h.video == nil {
		httpjson.Error(w, http.StatusServiceUnavailable, "Video engine is not available.")
		return
	}
	var req struct {
		Title         string `json:"title"`
		PostText      string `json:"postText"`
		SourceURL     string `json:"sourceUrl"`
		Style         string `json:"style"`
		Format        string `json:"format"`
		Duration      string `json:"duration"`
		ScheduleAfter *bool  `json:"scheduleAfter"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	postText := strings.TrimSpace(req.PostText)
	title := strings.TrimSpace(req.Title)
	if title == "" && postText != "" {
		if idx := strings.IndexByte(postText, '\n'); idx > 0 {
			title = strings.TrimSpace(postText[:idx])
		} else {
			title = postText
		}
	}
	if title == "" && postText == "" {
		httpjson.Error(w, http.StatusBadRequest, "postText or title is required to generate a news video.")
		return
	}

	h.autoGenMu.Lock()
	if h.autoGenLive.Running {
		live := h.autoGenLive
		h.autoGenMu.Unlock()
		httpjson.Write(w, http.StatusConflict, map[string]any{
			"ok":    false,
			"error": "Another video generation job is already running.",
			"live":  live,
		})
		return
	}
	h.autoGenMu.Unlock()

	cfg, err := h.socialDB.GetAutomationConfig()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	style := firstNonEmpty(req.Style, cfg.NewsVideoStyle, "N2")
	format := firstNonEmpty(req.Format, cfg.NewsVideoFormat, "9:16")
	duration := firstNonEmpty(req.Duration, cfg.NewsVideoDuration, "45-60s")
	scheduleAfter := cfg.NewsVideoScheduleAfter
	if req.ScheduleAfter != nil {
		scheduleAfter = *req.ScheduleAfter
	}

	go h.runNewsVideoPipeline(cfg, title, postText, strings.TrimSpace(req.SourceURL), style, format, duration, scheduleAfter, "manual")
	time.Sleep(60 * time.Millisecond)

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":   true,
		"live": h.getAutoGenLiveState(),
	})
}

func (h *Handler) runNewsVideoPipeline(
	cfg db.AutomationConfig,
	title, postText, sourceURL, style, format, duration string,
	scheduleAfter bool,
	trigger string,
) {
	if h.video == nil {
		return
	}
	h.autoGenMu.Lock()
	if h.autoGenLive.Running {
		h.autoGenMu.Unlock()
		log.Printf("[Auto-News Video] Skipped (%s): another video generation job is already running.", trigger)
		return
	}
	started := time.Now().UTC().Format(time.RFC3339)
	projectName := fmt.Sprintf("news_%s", time.Now().Format("20060102_150405"))
	h.autoGenLive = AutoGenLiveState{
		Running:     true,
		Step:        "rendering",
		Topic:       title,
		ProjectSlug: projectName,
		StartedAt:   started,
		Trigger:     trigger,
	}
	h.autoGenMu.Unlock()

	defer func() {
		h.setAutoGenLiveState(func(st *AutoGenLiveState) {
			st.Running = false
		})
	}()

	style = firstNonEmpty(style, cfg.NewsVideoStyle, "N2")
	format = firstNonEmpty(format, cfg.NewsVideoFormat, "9:16")
	duration = firstNonEmpty(duration, cfg.NewsVideoDuration, "45-60s")
	styleDesc := newsVideoStyleLabel(style)

	var promptBuilder strings.Builder
	promptBuilder.WriteString(fmt.Sprintf("Create a 100%% free ($0 local-first) Khmer News Video using style %s (follow skills/khmer-video/references/news-video-styles.md).\n", styleDesc))
	promptBuilder.WriteString("STRICT RULES: Clean dry Phnom Penh Khmer Charon voiceover with ZERO trailing outro sound effects/chimes; NO default creator signature/watermark; Kantumruy Pro Bold + Inter typography; 100% audio-verified captions.srt.\n")
	if title != "" {
		promptBuilder.WriteString(fmt.Sprintf("Headline: %s\n", title))
	}
	if sourceURL != "" {
		promptBuilder.WriteString(fmt.Sprintf("Verified Source URL: %s\n", sourceURL))
	}
	if postText != "" {
		promptBuilder.WriteString("\nVerified Khmer News Story:\n")
		promptBuilder.WriteString(postText)
	}

	job, err := h.video.StartJob(video.VideoGenRequest{
		Topic:       promptBuilder.String(),
		VisualStyle: style,
		Format:      format,
		Duration:    duration,
		ProjectName: projectName,
		UseWebAuth:  cfg.NewsUseGeminiWeb,
	})
	if err != nil {
		errMsg := "Failed to start news video job: " + err.Error()
		log.Printf("[Auto-News Video] %s", errMsg)
		h.setAutoGenLiveState(func(st *AutoGenLiveState) {
			st.Step = "error"
			st.LastError = errMsg
		})
		_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
			RunType:      "news_video_gen",
			Topic:        title,
			Status:       "error",
			ProjectSlug:  projectName,
			ErrorMessage: errMsg,
			StartedAt:    started,
			FinishedAt:   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	h.setAutoGenLiveState(func(st *AutoGenLiveState) {
		st.JobID = job.ID
	})
	log.Printf("[Auto-News Video] Started %s (%s, %s, %s) job %s for: %s", style, format, duration, trigger, job.ID, title)

	deadline := time.Now().Add(26 * time.Minute)
	var finalJob *video.VideoJob
	for time.Now().Before(deadline) {
		time.Sleep(3 * time.Second)
		j, ok := h.video.Jobs().Get(job.ID)
		if !ok {
			break
		}
		if j.Status != "running" {
			finalJob = j
			break
		}
	}

	if finalJob == nil || finalJob.Status != "done" || finalJob.VideoFile == "" {
		errMsg := "News video generation did not produce an MP4"
		if finalJob != nil && finalJob.Error != "" {
			errMsg = finalJob.Error
		}
		log.Printf("[Auto-News Video] Job %s failed: %s", job.ID, errMsg)
		h.setAutoGenLiveState(func(st *AutoGenLiveState) {
			st.Step = "error"
			st.LastError = errMsg
		})
		_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
			RunType:      "news_video_gen",
			Topic:        title,
			Status:       "error",
			ProjectSlug:  projectName,
			ErrorMessage: errMsg,
			StartedAt:    started,
			FinishedAt:   time.Now().UTC().Format(time.RFC3339),
		})
		return
	}

	slug := filepath.Base(finalJob.ProjectDir)
	campaignID := ""
	if scheduleAfter {
		h.setAutoGenLiveState(func(st *AutoGenLiveState) {
			st.Step = "scheduling"
			st.ProjectSlug = slug
		})
		idea := ResearchTopicIdea{
			TitleKhmer:     title,
			HookKhmer:      title,
			SuggestedStyle: style,
		}
		if cid, schedErr := h.autoScheduleGeneratedVideo(cfg, slug, idea, finalJob.ProjectDir); schedErr != nil {
			log.Printf("[Auto-News Video] Video rendered (%s) but auto-schedule skipped: %v", slug, schedErr)
		} else {
			campaignID = cid
		}
	}

	h.setAutoGenLiveState(func(st *AutoGenLiveState) {
		st.Step = "done"
		st.ProjectSlug = slug
		st.CampaignID = campaignID
		st.LastError = ""
	})

	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType:     "news_video_gen",
		Topic:       title,
		Status:      "completed",
		ProjectSlug: slug,
		CampaignID:  campaignID,
		StartedAt:   started,
		FinishedAt:  time.Now().UTC().Format(time.RFC3339),
	})
	log.Printf("[Auto-News Video] Completed news video %s (style=%s, campaign=%s)", slug, style, campaignID)
}
