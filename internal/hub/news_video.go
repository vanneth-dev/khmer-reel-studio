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

type newsStyleRouteRule struct {
	code     string
	label    string
	keywords []string
}

var newsStyleRouteRules = []newsStyleRouteRule{
	{
		code:  "N6",
		label: "Economy, Gold & Market Data",
		keywords: []string{
			"gold", "មាស", "usd", "khr", "រៀល", "ប្រាក់ដុល្លារ",
			"gdp", "stock", "stocks", "bitcoin", "crypto", "bank", "banks", "ធនាគារ",
			"khqr", "economy", "សេដ្ឋកិច្ច", "inflation", "oil", "ប្រេង",
			"tariff", "tariffs", "market", "markets", "ទីផ្សារ", "price", "prices", "តម្លៃ",
		},
	},
	{
		code:  "N5",
		label: "Geo-Map / World & ASEAN News",
		keywords: []string{
			"asean", "អាស៊ាន", "border", "borders", "ព្រំដែន", "map", "maps", "ផែនទី",
			"thailand", "vietnam", "china", "usa", "ukraine", "middle east",
			"storm", "storms", "ព្យុះ", "earthquake", "រញ្ជួយដី",
			"province", "provinces", "ខេត្ត", "world", "global", "អន្តរជាតិ",
		},
	},
	{
		code:  "N3",
		label: "Tech & AI Daily Digest",
		keywords: []string{
			"ai", "openai", "claude", "gemini", "gpt", "github", "apple", "google",
			"nvidia", "microsoft", "chip", "chips", "cpu", "gpu", "software",
			"cyber", "hack", "security", "app", "apps", "tech", "បច្ចេកវិទ្យា",
			"linux", "docker", "python", "developer", "developers", "coding", "startup", "startups",
		},
	},
	{
		code:  "N4",
		label: "Newspaper & Article Highlighter",
		keywords: []string{
			"report", "reports", "study", "studies", "survey", "របាយការណ៍",
			"ប្រកាស", "សេចក្ដីប្រកាស", "អនុក្រឹត្យ", "ច្បាប់",
			"policy", "official", "ministry", "ក្រសួង", "article", "articles", "paper",
		},
	},
	{
		code:  "N2",
		label: "Breaking News Flash",
		keywords: []string{
			"breaking", "urgent", "alert", "ទាន់ហេតុការណ៍", "បន្ទាន់", "ក្ដៅៗ", "ភ្លាមៗ", "just in",
		},
	},
	{
		code:  "N1",
		label: "3D Broadcast News Desk",
		keywords: []string{
			"summary", "digest", "daily", "ប្រចាំថ្ងៃ", "សង្ខេប", "ព័ត៌មានថ្ងៃនេះ", "evening news", "roundup",
		},
	},
}

func isASCIIOnly(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			return false
		}
	}
	return true
}

func isASCIIWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

func matchNewsKeyword(text, kw string) bool {
	if kw == "" || text == "" {
		return false
	}
	if !isASCIIOnly(kw) {
		return strings.Contains(text, kw)
	}
	offset := 0
	for {
		idx := strings.Index(text[offset:], kw)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(kw)
		leftOK := start == 0 || !isASCIIWordByte(text[start-1])
		rightOK := end == len(text) || !isASCIIWordByte(text[end])
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
		if offset >= len(text) {
			return false
		}
	}
}

// ResolveNewsVideoStyle deterministically maps AUTO/SMART requests to N1-N6 locally (0 API calls),
// while preserving explicit manual N1-N6 selections.
func ResolveNewsVideoStyle(requested, title, postText, sourceURL string) (resolvedCode string, routeReason string) {
	req := strings.ToUpper(strings.TrimSpace(requested))
	switch req {
	case "N1", "N2", "N3", "N4", "N5", "N6":
		return req, "Manual selection"
	case "", "AUTO", "SMART", "AUTO_ROUTER":
		// Continue to local keyword router.
	default:
		return "N2", "Default breaking news format"
	}

	text := strings.ToLower(strings.TrimSpace(title + " " + postText + " " + sourceURL))
	if text == "" {
		return "N2", "Default breaking news format"
	}

	bestCode := ""
	bestLabel := ""
	bestHits := 0
	var bestMatched []string

	for _, rule := range newsStyleRouteRules {
		hits := 0
		var matched []string
		for _, kw := range rule.keywords {
			if matchNewsKeyword(text, kw) {
				hits++
				if len(matched) < 3 {
					matched = append(matched, kw)
				}
			}
		}
		if hits > bestHits {
			bestHits = hits
			bestCode = rule.code
			bestLabel = rule.label
			bestMatched = matched
		}
	}

	if bestHits > 0 {
		return bestCode, fmt.Sprintf("Auto-routed to %s (%s: %s)", bestCode, bestLabel, strings.Join(bestMatched, ", "))
	}
	return "N2", "Default breaking news format"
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

	style := firstNonEmpty(req.Style, cfg.NewsVideoStyle)
	sourceURL := strings.TrimSpace(req.SourceURL)
	resolvedStyle, routeReason := ResolveNewsVideoStyle(style, title, postText, sourceURL)
	format := firstNonEmpty(req.Format, cfg.NewsVideoFormat, "9:16")
	duration := firstNonEmpty(req.Duration, cfg.NewsVideoDuration, "45-60s")
	scheduleAfter := cfg.NewsVideoScheduleAfter
	if req.ScheduleAfter != nil {
		scheduleAfter = *req.ScheduleAfter
	}

	go h.runNewsVideoPipeline(cfg, title, postText, sourceURL, resolvedStyle, format, duration, scheduleAfter, "manual")
	time.Sleep(60 * time.Millisecond)

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":            true,
		"live":          h.getAutoGenLiveState(),
		"resolvedStyle": resolvedStyle,
		"routeReason":   routeReason,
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

	requestedStyle := firstNonEmpty(style, cfg.NewsVideoStyle)
	resolvedStyle, routeReason := ResolveNewsVideoStyle(requestedStyle, title, postText, sourceURL)
	style = resolvedStyle
	log.Printf("[Auto-News Video] Style resolved (%s): %s — %s", trigger, style, routeReason)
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

	videoAgent, videoAgentModel, videoAgentEffort, videoUseWeb, videoDisableWebFallback := autopilotVideoEngineArgs(cfg)
	job, err := h.video.StartJob(video.VideoGenRequest{
		Topic:              promptBuilder.String(),
		VisualStyle:        style,
		Format:             format,
		Duration:           duration,
		ProjectName:        projectName,
		Agent:              videoAgent,
		AgentModel:         videoAgentModel,
		AgentEffort:        videoAgentEffort,
		UseWebAuth:         videoUseWeb,
		DisableWebFallback: videoDisableWebFallback,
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
