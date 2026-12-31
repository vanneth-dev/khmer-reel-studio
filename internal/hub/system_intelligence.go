package hub

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/projects"
)

const (
	latestReportRelPath = "studio/analytics/latest-report.md"
	winningHooksRelPath = "studio/analytics/my-winning-hooks.md"
)

var (
	macHomePathRe     = regexp.MustCompile(`/Users/[^/\s"'` + "`" + `]+`)
	linuxHomePathRe   = regexp.MustCompile(`/home/[^/\s"'` + "`" + `]+`)
	winHomePathRe     = regexp.MustCompile(`(?i)[a-z]:\\Users\\[^\\\s"'` + "`" + `]+`)
	bearerSecretRe    = regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._\-+/=]{8,}`)
	tokenKeyValRe     = regexp.MustCompile(`(?i)((?:access_token|refresh_token|api_key|apikey|token|secret|password|client_secret)\s*[=:]\s*)[^\s&"',;]+`)
	knownSecretPrefRe = regexp.MustCompile(`\b(?:EAAG[A-Za-z0-9]{10,}|sk-[A-Za-z0-9_\-]{10,}|AIza[A-Za-z0-9_\-]{10,}|ghp_[A-Za-z0-9]{10,})\b`)
)

type HealthScores struct {
	System   int `json:"system"`
	Skills   int `json:"skills"`
	Pipeline int `json:"pipeline"`
	Content  int `json:"content"`
}

type IntelligenceSummary struct {
	TotalViews           int64   `json:"totalViews"`
	TotalLikes           int64   `json:"totalLikes"`
	TotalComments        int64   `json:"totalComments"`
	TotalShares          int64   `json:"totalShares"`
	TotalReach           int64   `json:"totalReach"`
	EngagementRate       float64 `json:"engagementRate"`
	TrackedPosts         int     `json:"trackedPosts"`
	TotalActivityEvents  int     `json:"totalActivityEvents"`
	APIErrorCount        int     `json:"apiErrorCount"`
	APIErrorRate         float64 `json:"apiErrorRate"`
	AvgLatencyMs         float64 `json:"avgLatencyMs"`
	UserEvents           int     `json:"userEvents"`
	AgentEvents          int     `json:"agentEvents"`
	ConnectedChannels    int     `json:"connectedChannels"`
	HealthyChannels      int     `json:"healthyChannels"`
	TotalProjects        int     `json:"totalProjects"`
	RenderedProjects     int     `json:"renderedProjects"`
	PublishedJobs        int     `json:"publishedJobs"`
	FailedJobs           int     `json:"failedJobs"`
	QueuedJobs           int     `json:"queuedJobs"`
	PublishSuccessRate   float64 `json:"publishSuccessRate"`
	SkillsCount          int     `json:"skillsCount"`
	SkillDepsReady       int     `json:"skillDepsReady"`
	SkillDepsTotal       int     `json:"skillDepsTotal"`
	SkillRequiredMissing int     `json:"skillRequiredMissing"`
	MemoryRulesEnabled   int     `json:"memoryRulesEnabled"`
	MemoryVoiceRuns      int     `json:"memoryVoiceRuns"`
	MemoryGoodRate       float64 `json:"memoryGoodRate"`
	HooksTracked         int     `json:"hooksTracked"`
}

type PlatformPerfStat struct {
	Platform       string  `json:"platform"`
	Posts          int     `json:"posts"`
	Views          int64   `json:"views"`
	Likes          int64   `json:"likes"`
	Comments       int64   `json:"comments"`
	Shares         int64   `json:"shares"`
	Reach          int64   `json:"reach"`
	EngagementRate float64 `json:"engagementRate"`
}

type PipelineNodeStat struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Stage       int    `json:"stage"`
	Status      string `json:"status"` // healthy | warning | critical | idle
	MetricLabel string `json:"metricLabel"`
	MetricValue string `json:"metricValue"`
	SubMetric   string `json:"subMetric"`
	ErrorCount  int    `json:"errorCount"`
	HealthScore int    `json:"healthScore"`
}

type SkillHealthItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	RelativePath string   `json:"relativePath"`
	ModuleCount  int      `json:"moduleCount"`
	LineCount    int      `json:"lineCount"`
	SizeKb       float64  `json:"sizeKb"`
	UpdatedAt    string   `json:"updatedAt"`
	HealthScore  int      `json:"healthScore"`
	Status       string   `json:"status"` // healthy | warning | critical | idle
	Signals      []string `json:"signals"`
	Improvements []string `json:"improvements"`
}

type SkillDepItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	NameKm    string `json:"nameKm"`
	Category  string `json:"category"`
	Purpose   string `json:"purpose"`
	PurposeKm string `json:"purposeKm"`
	Ready     bool   `json:"ready"`
	Version   string `json:"version"`
}

type MemoryHealthStat struct {
	AutoApply               bool    `json:"autoApply"`
	PreferredVoice          string  `json:"preferredVoice"`
	EnabledRules            int     `json:"enabledRules"`
	TotalRules              int     `json:"totalRules"`
	PronunciationFixes      int     `json:"pronunciationFixes"`
	TotalRuns               int     `json:"totalRuns"`
	GoodRuns                int     `json:"goodRuns"`
	BadRuns                 int     `json:"badRuns"`
	GoodRate                float64 `json:"goodRate"`
	rulesAddressedRecentBad bool
}

type RecentErrorItem struct {
	Source  string `json:"source"`
	Target  string `json:"target"`
	Message string `json:"message"`
	At      string `json:"at"`
}

type AutomationHealthStat struct {
	Enabled        bool              `json:"enabled"`
	AutoGenEnabled bool              `json:"autoGenEnabled"`
	Preset         string            `json:"preset"`
	RecentRuns     int               `json:"recentRuns"`
	OkRuns         int               `json:"okRuns"`
	FailedRuns     int               `json:"failedRuns"`
	RecentErrors   []RecentErrorItem `json:"recentErrors"`
}

type SmartInsight struct {
	ID       string `json:"id"`
	Severity string `json:"severity"` // high | medium | low
	Area     string `json:"area"`     // system | skill | pipeline | content
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Action   string `json:"action"`
}

type SystemIntelligenceResponse struct {
	OK                 bool                    `json:"ok"`
	GeneratedAt        string                  `json:"generatedAt"`
	Days               int                     `json:"days"`
	Platform           string                  `json:"platform"`
	OverallHealthScore int                     `json:"overallHealthScore"`
	HealthScores       HealthScores            `json:"healthScores"`
	Summary            IntelligenceSummary     `json:"summary"`
	DailyActivity      []db.DailyActivityPoint `json:"dailyActivity"`
	PlatformBreakdown  []PlatformPerfStat      `json:"platformBreakdown"`
	FeatureUsage       []db.FeatureUsageStat   `json:"featureUsage"`
	PipelineNodes      []PipelineNodeStat      `json:"pipelineNodes"`
	Skills             []SkillHealthItem       `json:"skills"`
	SkillDependencies  []SkillDepItem          `json:"skillDependencies"`
	MemoryHealth       MemoryHealthStat        `json:"memoryHealth"`
	Automation         AutomationHealthStat    `json:"automation"`
	Insights           []SmartInsight          `json:"insights"`
	ReportFilePath     string                  `json:"reportFilePath"`
	ReportApiPath      string                  `json:"reportApiPath"`
}

type AnalyticsReportResponse struct {
	OK                 bool   `json:"ok"`
	GeneratedAt        string `json:"generatedAt"`
	Scope              string `json:"scope"`
	Days               int    `json:"days"`
	Platform           string `json:"platform"`
	Saved              bool   `json:"saved"`
	ReportPath         string `json:"reportPath"`
	DirectPromptURL    string `json:"directPromptUrl"`
	DirectMarkdownURL  string `json:"directMarkdownUrl"`
	MarkdownReport     string `json:"markdownReport"`
	AIPrompt           string `json:"aiPrompt"`
	OverallHealthScore int    `json:"overallHealthScore"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func clampScore(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func parseIntelligenceDays(raw string) int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 30
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 30
	}
	switch n {
	case 0, 7, 14, 30, 90:
		return n
	default:
		return 30
	}
}

func normalizeIntelligencePlatform(raw string) string {
	p := strings.ToLower(strings.TrimSpace(raw))
	if p == "" || p == "all" {
		return "all"
	}
	return p
}

func normalizeReportScope(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "system", "skills", "content":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "all"
	}
}

func normalizeReportFormat(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "markdown", "prompt":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "json"
	}
}

func sanitizePrivacyText(input, studioRoot string) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return ""
	}
	if root := strings.TrimSpace(studioRoot); root != "" {
		cleanRoot := filepath.Clean(root)
		s = strings.ReplaceAll(s, cleanRoot, ".")
		s = strings.ReplaceAll(s, filepath.ToSlash(cleanRoot), ".")
	}
	s = macHomePathRe.ReplaceAllString(s, "<home>")
	s = linuxHomePathRe.ReplaceAllString(s, "<home>")
	s = winHomePathRe.ReplaceAllString(s, "<home>")
	s = bearerSecretRe.ReplaceAllString(s, "${1}[REDACTED]")
	s = tokenKeyValRe.ReplaceAllString(s, "${1}[REDACTED]")
	s = knownSecretPrefRe.ReplaceAllString(s, "[REDACTED]")
	return s
}

func (h *Handler) handleGetSystemIntelligence(w http.ResponseWriter, r *http.Request) {
	days := parseIntelligenceDays(r.URL.Query().Get("days"))
	platform := normalizeIntelligencePlatform(r.URL.Query().Get("platform"))

	intel, _, err := h.buildSystemIntelligence(days, platform)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizePrivacyText(err.Error(), h.cfg.StudioRoot))
		return
	}
	httpjson.Write(w, http.StatusOK, intel)
}

func (h *Handler) handleGetAnalyticsReport(w http.ResponseWriter, r *http.Request) {
	days := parseIntelligenceDays(r.URL.Query().Get("days"))
	platform := normalizeIntelligencePlatform(r.URL.Query().Get("platform"))
	scope := normalizeReportScope(r.URL.Query().Get("scope"))
	format := normalizeReportFormat(r.URL.Query().Get("format"))
	saveFlag := strings.TrimSpace(r.URL.Query().Get("save")) == "1" || strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("save")), "true")

	resp, err := h.generateAnalyticsReport(days, platform, scope, saveFlag)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizePrivacyText(err.Error(), h.cfg.StudioRoot))
		return
	}

	switch format {
	case "markdown":
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(resp.MarkdownReport))
	case "prompt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(resp.AIPrompt))
	default:
		httpjson.Write(w, http.StatusOK, resp)
	}
}

func (h *Handler) handleSaveAnalyticsReport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Scope    string `json:"scope"`
		Days     *int   `json:"days"`
		Platform string `json:"platform"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}

	days := 30
	if body.Days != nil {
		days = parseIntelligenceDays(strconv.Itoa(*body.Days))
	}
	platform := normalizeIntelligencePlatform(body.Platform)
	scope := normalizeReportScope(body.Scope)

	resp, err := h.generateAnalyticsReport(days, platform, scope, true)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizePrivacyText(err.Error(), h.cfg.StudioRoot))
		return
	}
	httpjson.Write(w, http.StatusOK, resp)
}

func (h *Handler) generateAnalyticsReport(days int, platform, scope string, save bool) (AnalyticsReportResponse, error) {
	intel, audit, err := h.buildSystemIntelligence(days, platform)
	if err != nil {
		return AnalyticsReportResponse{}, err
	}

	mdReport, aiPrompt := buildAnalyticsReport(intel, audit, scope)
	mdReport = sanitizePrivacyText(mdReport, h.cfg.StudioRoot)
	aiPrompt = sanitizePrivacyText(aiPrompt, h.cfg.StudioRoot)

	saved := false
	if save {
		if err := h.saveLatestAnalyticsReport(mdReport, aiPrompt); err != nil {
			return AnalyticsReportResponse{}, err
		}
		saved = true
	}

	qPlat := ""
	if platform != "all" {
		qPlat = "&platform=" + platform
	}

	return AnalyticsReportResponse{
		OK:                 true,
		GeneratedAt:        intel.GeneratedAt,
		Scope:              scope,
		Days:               days,
		Platform:           platform,
		Saved:              saved,
		ReportPath:         latestReportRelPath,
		DirectPromptURL:    fmt.Sprintf("/api/analytics/report?scope=%s&format=prompt&days=%d%s", scope, days, qPlat),
		DirectMarkdownURL:  fmt.Sprintf("/api/analytics/report?scope=%s&format=markdown&days=%d%s", scope, days, qPlat),
		MarkdownReport:     mdReport,
		AIPrompt:           aiPrompt,
		OverallHealthScore: intel.OverallHealthScore,
	}, nil
}

func (h *Handler) saveLatestAnalyticsReport(markdownReport, aiPrompt string) error {
	reportAbs := filepath.Join(h.cfg.StudioRoot, "studio", "analytics", "latest-report.md")
	if err := os.MkdirAll(filepath.Dir(reportAbs), 0o755); err != nil {
		return err
	}
	combined := strings.TrimSpace(markdownReport) + "\n\n---\n\n# Ready-to-Paste AI Improvement Prompt\n\n```text\n" + strings.TrimSpace(aiPrompt) + "\n```\n"
	return os.WriteFile(reportAbs, []byte(combined), 0o644)
}

func (h *Handler) buildSystemIntelligence(days int, platform string) (SystemIntelligenceResponse, HookAuditResponse, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	platformFilter := ""
	if platform != "all" {
		platformFilter = platform
	}

	// 1. Content analytics snapshots
	var snaps []db.AnalyticsSnapshot
	if h.socialDB != nil {
		if s, err := h.socialDB.ListAnalyticsSnapshots(platformFilter); err == nil && s != nil {
			snaps = s
		}
	}

	var totalViews, totalLikes, totalComments, totalShares, totalReach int64
	platMap := make(map[string]*PlatformPerfStat)
	for _, sn := range snaps {
		totalViews += sn.Views
		totalLikes += sn.Likes
		totalComments += sn.Comments
		totalShares += sn.Shares
		totalReach += sn.Reach

		p := strings.ToLower(strings.TrimSpace(sn.Platform))
		if p == "" {
			p = "other"
		}
		stat, ok := platMap[p]
		if !ok {
			stat = &PlatformPerfStat{Platform: p}
			platMap[p] = stat
		}
		stat.Posts++
		stat.Views += sn.Views
		stat.Likes += sn.Likes
		stat.Comments += sn.Comments
		stat.Shares += sn.Shares
		stat.Reach += sn.Reach
	}

	platformBreakdown := make([]PlatformPerfStat, 0, len(platMap))
	for _, st := range platMap {
		if st.Views > 0 {
			st.EngagementRate = round2(float64(st.Likes+st.Comments+st.Shares) * 100 / float64(st.Views))
		}
		platformBreakdown = append(platformBreakdown, *st)
	}
	sort.Slice(platformBreakdown, func(i, j int) bool {
		if platformBreakdown[i].Views != platformBreakdown[j].Views {
			return platformBreakdown[i].Views > platformBreakdown[j].Views
		}
		return platformBreakdown[i].Platform < platformBreakdown[j].Platform
	})

	engagementRate := 0.0
	if totalViews > 0 {
		engagementRate = round2(float64(totalLikes+totalComments+totalShares) * 100 / float64(totalViews))
	}

	// 2. Activity telemetry
	featureUsage := []db.FeatureUsageStat{}
	dailyActivity := []db.DailyActivityPoint{}
	var avgLatencyMs float64
	var totalActivityEvents, apiErrorCount, userEvents, agentEvents int
	if h.socialDB != nil {
		if fu, _, err := h.socialDB.SummarizeActivity(days); err == nil && fu != nil {
			featureUsage = fu
		}
		if da, err := h.socialDB.SummarizeDailyActivity(days); err == nil && da != nil {
			dailyActivity = da
		}
		if lat, tot, errs, uEv, aEv, err := h.socialDB.GetActivityAverages(days); err == nil {
			avgLatencyMs = round2(lat)
			totalActivityEvents = tot
			apiErrorCount = errs
			userEvents = uEv
			agentEvents = aEv
		}
	}
	apiErrorRate := 0.0
	if totalActivityEvents > 0 {
		apiErrorRate = round2(float64(apiErrorCount) * 100 / float64(totalActivityEvents))
	}

	featureByID := make(map[string]db.FeatureUsageStat, len(featureUsage))
	for _, f := range featureUsage {
		featureByID[f.Feature] = f
	}

	// 3. Channels, campaigns, automation, research
	var dests []db.SocialDestination
	var campaigns []db.PublishCampaign
	var autoCfg db.AutomationConfig
	var autoRuns []db.AutomationRun
	var topics []db.SavedResearchTopic
	if h.socialDB != nil {
		dests, _ = h.socialDB.ListDestinations()
		campaigns, _ = h.socialDB.ListCampaigns(200)
		autoCfg, _ = h.socialDB.GetAutomationConfig()
		autoRuns, _ = h.socialDB.ListAutomationRuns(50)
		topics, _ = h.socialDB.ListResearchTopics(200)
	}

	recentErrors := make([]RecentErrorItem, 0)
	connectedChannels := 0
	healthyChannels := 0
	for _, d := range dests {
		if !d.Enabled {
			continue
		}
		connectedChannels++
		if d.Status == "connected" && strings.TrimSpace(d.LastError) == "" {
			healthyChannels++
		} else if msg := sanitizePrivacyText(d.LastError, h.cfg.StudioRoot); msg != "" {
			recentErrors = append(recentErrors, RecentErrorItem{
				Source:  "channel",
				Target:  fmt.Sprintf("%s (%s)", d.Name, d.Platform),
				Message: msg,
				At:      d.LastCheckedAt,
			})
		}
	}

	publishedJobs := 0
	failedJobs := 0
	queuedJobs := 0
	for _, c := range campaigns {
		for _, j := range c.Jobs {
			switch j.Status {
			case "published":
				publishedJobs++
			case "failed":
				failedJobs++
				msg := sanitizePrivacyText(j.ErrorMessage, h.cfg.StudioRoot)
				if msg == "" {
					msg = "publish job failed"
				}
				at := j.UpdatedAt
				if at == "" {
					at = j.CreatedAt
				}
				recentErrors = append(recentErrors, RecentErrorItem{
					Source:  "publish_job",
					Target:  fmt.Sprintf("%s (%s)", j.DestinationName, j.Platform),
					Message: msg,
					At:      at,
				})
			case "queued", "scheduled_remote", "publishing":
				queuedJobs++
			}
		}
	}

	publishSuccessRate := 0.0
	if publishedJobs+failedJobs > 0 {
		if failedJobs == 0 {
			publishSuccessRate = 100.0
		} else {
			publishSuccessRate = round1(float64(publishedJobs) * 100 / float64(publishedJobs+failedJobs))
		}
	}

	okRuns := 0
	failedRuns := 0
	for _, run := range autoRuns {
		switch strings.ToLower(strings.TrimSpace(run.Status)) {
		case "ok", "completed", "success":
			okRuns++
		case "error", "failed":
			failedRuns++
			msg := sanitizePrivacyText(run.ErrorMessage, h.cfg.StudioRoot)
			if msg == "" {
				msg = "automation run failed"
			}
			at := run.FinishedAt
			if at == "" {
				at = run.StartedAt
			}
			recentErrors = append(recentErrors, RecentErrorItem{
				Source:  "automation",
				Target:  run.RunType,
				Message: msg,
				At:      at,
			})
		}
	}

	sort.Slice(recentErrors, func(i, j int) bool {
		return recentErrors[i].At > recentErrors[j].At
	})
	if len(recentErrors) > 10 {
		recentErrors = recentErrors[:10]
	}

	automation := AutomationHealthStat{
		Enabled:        autoCfg.Enabled,
		AutoGenEnabled: autoCfg.AutoGenEnabled,
		Preset:         autoCfg.Preset,
		RecentRuns:     len(autoRuns),
		OkRuns:         okRuns,
		FailedRuns:     failedRuns,
		RecentErrors:   recentErrors,
	}

	// 4. Projects
	totalProjects, renderedProjects := h.countProjects()

	// 5. Hook audit
	audit, err := h.buildHookAudit(platformFilter)
	if err != nil {
		audit = HookAuditResponse{
			LengthBuckets: []HookLengthBucket{},
			KeywordLifts:  []HookKeywordLift{},
			PlatformStats: []HookGroupStat{},
			TopHooks:      []HookRow{},
			BottomHooks:   []HookRow{},
			CsvPath:       "studio/analytics/my-reels.csv",
			RulesPath:     winningHooksRelPath,
		}
	}
	hooksTracked := audit.TotalVideos

	// 6. Voice Memory health
	memoryHealth := h.loadMemoryHealth()

	// 7. Skill dependencies (sanitized — no local filesystem Path!)
	browserPath := ""
	if h.geminiAuth != nil {
		browserPath = h.geminiAuth.FindBrowser()
	} else if strings.TrimSpace(h.cfg.StudioRoot) != "" {
		browserPath = geminiauth.FindBrowserBinary(h.cfg.StudioRoot)
	}
	rawDeps := deps.CheckSkillDependencies(h.cfg.StudioRoot, browserPath)
	skillDeps := make([]SkillDepItem, 0, len(rawDeps))
	skillDepsReady := 0
	skillRequiredMissing := 0
	missingRequiredNames := make([]string, 0)
	missingRecommendedNames := make([]string, 0)
	for _, d := range rawDeps {
		if d.Ready {
			skillDepsReady++
		} else if d.Category == "required" {
			skillRequiredMissing++
			missingRequiredNames = append(missingRequiredNames, d.Name)
		} else {
			missingRecommendedNames = append(missingRecommendedNames, d.Name)
		}
		skillDeps = append(skillDeps, SkillDepItem{
			ID:        d.ID,
			Name:      d.Name,
			NameKm:    d.NameKm,
			Category:  d.Category,
			Purpose:   d.Purpose,
			PurposeKm: d.PurposeKm,
			Ready:     d.Ready,
			Version:   sanitizePrivacyText(d.Version, h.cfg.StudioRoot),
		})
	}

	// 8. Skills scan
	skills := h.scanSkills(skillRequiredMissing, missingRequiredNames, hooksTracked, memoryHealth, featureByID)

	// 9. Pipeline nodes (EXACTLY 6 ordered stages)
	pipelineNodes := buildPipelineNodes(
		len(topics),
		len(skills),
		skillDepsReady,
		len(skillDeps),
		skillRequiredMissing,
		memoryHealth,
		totalProjects,
		renderedProjects,
		publishedJobs,
		failedJobs,
		queuedJobs,
		publishSuccessRate,
		connectedChannels,
		healthyChannels,
		len(snaps),
		hooksTracked,
		engagementRate,
		featureByID,
	)

	// 10. Health scores
	healthScores := computeHealthScores(
		apiErrorRate,
		avgLatencyMs,
		connectedChannels,
		healthyChannels,
		failedRuns,
		skills,
		skillRequiredMissing,
		pipelineNodes,
		len(snaps),
		hooksTracked,
		engagementRate,
	)
	overallScore := clampScore((healthScores.System*30 + healthScores.Skills*25 + healthScores.Pipeline*25 + healthScores.Content*20) / 100)

	summary := IntelligenceSummary{
		TotalViews:           totalViews,
		TotalLikes:           totalLikes,
		TotalComments:        totalComments,
		TotalShares:          totalShares,
		TotalReach:           totalReach,
		EngagementRate:       engagementRate,
		TrackedPosts:         len(snaps),
		TotalActivityEvents:  totalActivityEvents,
		APIErrorCount:        apiErrorCount,
		APIErrorRate:         apiErrorRate,
		AvgLatencyMs:         avgLatencyMs,
		UserEvents:           userEvents,
		AgentEvents:          agentEvents,
		ConnectedChannels:    connectedChannels,
		HealthyChannels:      healthyChannels,
		TotalProjects:        totalProjects,
		RenderedProjects:     renderedProjects,
		PublishedJobs:        publishedJobs,
		FailedJobs:           failedJobs,
		QueuedJobs:           queuedJobs,
		PublishSuccessRate:   publishSuccessRate,
		SkillsCount:          len(skills),
		SkillDepsReady:       skillDepsReady,
		SkillDepsTotal:       len(skillDeps),
		SkillRequiredMissing: skillRequiredMissing,
		MemoryRulesEnabled:   memoryHealth.EnabledRules,
		MemoryVoiceRuns:      memoryHealth.TotalRuns,
		MemoryGoodRate:       memoryHealth.GoodRate,
		HooksTracked:         hooksTracked,
	}

	// 11. Smart insights
	insights := buildSmartInsights(
		summary,
		featureUsage,
		memoryHealth,
		automation,
		audit,
		missingRequiredNames,
		missingRecommendedNames,
	)

	resp := SystemIntelligenceResponse{
		OK:                 true,
		GeneratedAt:        now,
		Days:               days,
		Platform:           platform,
		OverallHealthScore: overallScore,
		HealthScores:       healthScores,
		Summary:            summary,
		DailyActivity:      dailyActivity,
		PlatformBreakdown:  platformBreakdown,
		FeatureUsage:       featureUsage,
		PipelineNodes:      pipelineNodes,
		Skills:             skills,
		SkillDependencies:  skillDeps,
		MemoryHealth:       memoryHealth,
		Automation:         automation,
		Insights:           insights,
		ReportFilePath:     latestReportRelPath,
		ReportApiPath:      fmt.Sprintf("/api/analytics/report?scope=all&format=prompt&days=%d", days),
	}

	return resp, audit, nil
}

func (h *Handler) countProjects() (total int, rendered int) {
	projHandler := h.projects
	if projHandler == nil && strings.TrimSpace(h.cfg.StudioRoot) != "" {
		projHandler = projects.NewHandler(filepath.Join(h.cfg.StudioRoot, "studio", "projects"))
	}
	if projHandler == nil {
		return 0, 0
	}
	items, err := projHandler.ListSummaries()
	if err != nil {
		return 0, 0
	}
	for _, it := range items {
		total++
		if it.HasVideo {
			rendered++
		}
	}
	return total, rendered
}

func parseMemoryTimestamp(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func computeMemoryHealth(data memory.AgentMemoryData) MemoryHealthStat {
	stat := MemoryHealthStat{}

	enabledRules := 0
	var latestEnabledRuleAt time.Time
	for _, r := range data.LearnedRules {
		if !r.Enabled {
			continue
		}
		enabledRules++
		if ts := parseMemoryTimestamp(r.CreatedAt); ts.After(latestEnabledRuleAt) {
			latestEnabledRuleAt = ts
		}
	}

	goodRuns := 0
	badRuns := 0
	var latestBadRunAt time.Time
	for _, run := range data.Runs {
		switch strings.ToLower(strings.TrimSpace(run.Rating)) {
		case "good":
			goodRuns++
		case "bad":
			badRuns++
			if ts := parseMemoryTimestamp(run.CreatedAt); ts.After(latestBadRunAt) {
				latestBadRunAt = ts
			}
		}
	}

	goodRate := 0.0
	if rated := goodRuns + badRuns; rated > 0 {
		goodRate = round1(float64(goodRuns) * 100 / float64(rated))
	}

	stat.AutoApply = data.AutoApply
	stat.PreferredVoice = data.PreferredVoice
	stat.EnabledRules = enabledRules
	stat.TotalRules = len(data.LearnedRules)
	stat.PronunciationFixes = len(data.PronunciationFix)
	stat.TotalRuns = len(data.Runs)
	stat.GoodRuns = goodRuns
	stat.BadRuns = badRuns
	stat.GoodRate = goodRate
	stat.rulesAddressedRecentBad = stat.AutoApply &&
		stat.EnabledRules >= 3 &&
		!latestBadRunAt.IsZero() &&
		latestEnabledRuleAt.After(latestBadRunAt)
	return stat
}

func needsVoiceMemoryAttention(m MemoryHealthStat) bool {
	if m.rulesAddressedRecentBad {
		return false
	}
	rated := m.GoodRuns + m.BadRuns
	if rated == 0 {
		return false
	}
	if m.BadRuns >= 2 && (!m.AutoApply || m.EnabledRules == 0) {
		return true
	}
	if rated >= 3 && m.GoodRate < 70 {
		return true
	}
	return false
}

func (h *Handler) loadMemoryHealth() MemoryHealthStat {
	stat := MemoryHealthStat{}
	candidates := make([]string, 0, 2)
	if strings.TrimSpace(h.cfg.StudioRoot) != "" {
		candidates = append(candidates, filepath.Join(h.cfg.StudioRoot, "memory.json"))
	}
	if mp := strings.TrimSpace(h.cfg.MemoryPath); mp != "" {
		candidates = append(candidates, mp)
	}

	var raw []byte
	for _, p := range candidates {
		b, err := os.ReadFile(p)
		if err == nil {
			raw = b
			break
		}
	}
	if len(raw) == 0 {
		return stat
	}

	var data memory.AgentMemoryData
	if err := json.Unmarshal(raw, &data); err != nil {
		return stat
	}
	return computeMemoryHealth(data)
}

func parseSkillFrontmatter(content string) (name, description string) {
	trimmed := strings.TrimLeft(content, "\ufeff")
	if !strings.HasPrefix(trimmed, "---") {
		return "", ""
	}
	lines := strings.Split(trimmed, "\n")
	if len(lines) < 3 {
		return "", ""
	}
	currentKey := ""
	for i := 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if currentKey == "description" {
				part := strings.TrimSpace(line)
				if part != "" {
					if description != "" {
						description += " " + part
					} else {
						description = part
					}
				}
			}
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			currentKey = ""
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:idx]))
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if val == ">" || val == "|" || val == ">-" || val == "|-" {
			val = ""
		}
		currentKey = key
		switch key {
		case "name":
			name = val
		case "description":
			description = val
		}
	}
	return strings.TrimSpace(name), strings.TrimSpace(description)
}

func countSkillModules(skillDir string) int {
	count := 0
	_ = filepath.WalkDir(skillDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".md", ".py", ".js", ".ts", ".sh":
			count++
		}
		return nil
	})
	return count
}

func (h *Handler) scanSkills(
	skillRequiredMissing int,
	missingRequiredNames []string,
	hooksTracked int,
	memHealth MemoryHealthStat,
	featureByID map[string]db.FeatureUsageStat,
) []SkillHealthItem {
	skillsRoot := filepath.Join(h.cfg.StudioRoot, "skills")
	entries, err := os.ReadDir(skillsRoot)
	if err != nil {
		return []SkillHealthItem{}
	}

	items := make([]SkillHealthItem, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		skillDir := filepath.Join(skillsRoot, entry.Name())
		skillMDPath := filepath.Join(skillDir, "SKILL.md")
		info, err := os.Stat(skillMDPath)
		if err != nil || info.IsDir() {
			continue
		}
		raw, err := os.ReadFile(skillMDPath)
		if err != nil {
			continue
		}

		content := string(raw)
		name, desc := parseSkillFrontmatter(content)
		if name == "" {
			name = entry.Name()
		}
		lineCount := 0
		if strings.TrimSpace(content) != "" {
			lineCount = len(strings.Split(strings.TrimRight(content, "\n"), "\n"))
		}
		moduleCount := countSkillModules(skillDir)
		sizeKb := round2(float64(info.Size()) / 1024.0)
		relPath := filepath.ToSlash(filepath.Join("skills", entry.Name(), "SKILL.md"))

		score := 100
		signals := []string{
			fmt.Sprintf("%d files · %d lines (%.1f KB)", moduleCount, lineCount, sizeKb),
		}
		improvements := []string{}

		if strings.TrimSpace(desc) == "" {
			score -= 15
			improvements = append(improvements, fmt.Sprintf("Add a short description at the top of %s.", relPath))
		}
		if lineCount > 800 {
			score -= 10
			improvements = append(improvements, fmt.Sprintf("Split %s (%d lines) into smaller files so it stays easy to read.", relPath, lineCount))
		} else if lineCount < 20 {
			score -= 10
			improvements = append(improvements, fmt.Sprintf("Add clear steps and checks to %s.", relPath))
		}

		lowerID := strings.ToLower(entry.Name())
		isVideoSkill := strings.Contains(lowerID, "video")
		isMediaSkill := isVideoSkill || strings.Contains(lowerID, "slide")

		if isMediaSkill {
			if skillRequiredMissing > 0 {
				deduct := skillRequiredMissing * 20
				if deduct > 60 {
					deduct = 60
				}
				score -= deduct
				signals = append(signals, fmt.Sprintf("%d required tools missing", skillRequiredMissing))
				improvements = append(improvements, fmt.Sprintf("Install missing required tools: %s.", strings.Join(missingRequiredNames, ", ")))
			} else {
				signals = append(signals, "All required tools installed")
			}
		}

		if lowerID == "khmer-video" || isVideoSkill {
			signals = append(signals, fmt.Sprintf("%d videos checked in Hook Audit", hooksTracked))
			if hooksTracked < 5 {
				score -= 10
				improvements = append(improvements, "Add at least 5 videos in Hook Audit so hook tips have enough data.")
			}

			signals = append(signals, fmt.Sprintf("%d active voice rules", memHealth.EnabledRules))
			if needsVoiceMemoryAttention(memHealth) {
				score -= 10
				improvements = append(improvements, fmt.Sprintf("Voice good rate is %.1f%%. Add Khmer word fixes and pacing rules in Memory.", memHealth.GoodRate))
			}

			vidFeat := featureByID["video"]
			voiceFeat := featureByID["voice"]
			combinedEvents := vidFeat.TotalEvents + voiceFeat.TotalEvents
			combinedErrors := vidFeat.ErrorCount + voiceFeat.ErrorCount
			if combinedErrors > 0 && combinedEvents > 0 {
				errPct := float64(combinedErrors) * 100 / float64(combinedEvents)
				if errPct >= 20 || combinedErrors >= 3 {
					score -= 15
					signals = append(signals, fmt.Sprintf("%d video or voice errors (%.0f%%)", combinedErrors, errPct))
					improvements = append(improvements, "Check recent video and voice errors and add retry steps to SKILL.md.")
				}
			}
		}

		score = clampScore(score)
		status := statusFromScore(score)
		items = append(items, SkillHealthItem{
			ID:           entry.Name(),
			Name:         name,
			Description:  desc,
			RelativePath: relPath,
			ModuleCount:  moduleCount,
			LineCount:    lineCount,
			SizeKb:       sizeKb,
			UpdatedAt:    info.ModTime().UTC().Format(time.RFC3339),
			HealthScore:  score,
			Status:       status,
			Signals:      signals,
			Improvements: improvements,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}

func statusFromScore(score int) string {
	if score >= 80 {
		return "healthy"
	}
	if score >= 55 {
		return "warning"
	}
	return "critical"
}

func buildPipelineNodes(
	topicsCount int,
	skillsCount int,
	depsReady int,
	depsTotal int,
	reqMissing int,
	memHealth MemoryHealthStat,
	totalProjects int,
	renderedProjects int,
	publishedJobs int,
	failedJobs int,
	queuedJobs int,
	publishSuccessRate float64,
	connectedChannels int,
	healthyChannels int,
	trackedPosts int,
	hooksTracked int,
	engagementRate float64,
	featureByID map[string]db.FeatureUsageStat,
) []PipelineNodeStat {
	// Stage 1: Research
	resFeat := featureByID["research"]
	resScore := 90
	resStatus := "healthy"
	if topicsCount == 0 && resFeat.TotalEvents == 0 {
		resScore = 70
		resStatus = "idle"
	} else if resFeat.ErrorCount > 0 && resFeat.TotalEvents > 0 {
		rate := float64(resFeat.ErrorCount) / float64(resFeat.TotalEvents)
		if rate >= 0.25 {
			resScore = 45
			resStatus = "critical"
		} else {
			resScore = 75
			resStatus = "warning"
		}
	}

	// Stage 2: Skills
	skillsScore := 100
	skillsStatus := "healthy"
	if reqMissing > 0 {
		skillsScore = clampScore(100 - reqMissing*25)
		skillsStatus = "critical"
	} else if skillsCount == 0 {
		skillsScore = 60
		skillsStatus = "idle"
	} else if depsTotal > 0 && depsReady < depsTotal {
		skillsScore = 82
		skillsStatus = "warning"
	}

	// Stage 3: Studio (Video + Voice)
	vidFeat := featureByID["video"]
	voiceFeat := featureByID["voice"]
	studioEvents := vidFeat.TotalEvents + voiceFeat.TotalEvents
	studioErrors := vidFeat.ErrorCount + voiceFeat.ErrorCount
	studioScore := 90
	studioStatus := "healthy"
	if studioEvents == 0 && memHealth.TotalRuns == 0 {
		studioScore = 70
		studioStatus = "idle"
	} else {
		if studioEvents > 0 && studioErrors > 0 {
			rate := float64(studioErrors) / float64(studioEvents)
			if rate >= 0.25 {
				studioScore -= 40
			} else {
				studioScore -= 15
			}
		}
		if needsVoiceMemoryAttention(memHealth) {
			studioScore -= 15
		}
		studioScore = clampScore(studioScore)
		studioStatus = statusFromScore(studioScore)
	}

	// Stage 4: Projects
	projFeat := featureByID["projects"]
	projScore := 92
	projStatus := "healthy"
	if totalProjects == 0 {
		projScore = 70
		projStatus = "idle"
	} else if renderedProjects == 0 {
		projScore = 65
		projStatus = "warning"
	} else if renderedProjects < totalProjects {
		projScore = 82
		projStatus = "healthy"
	}
	if projFeat.ErrorCount > 0 {
		if projFeat.TotalEvents > 0 {
			rate := float64(projFeat.ErrorCount) / float64(projFeat.TotalEvents)
			if rate >= 0.25 {
				projScore = clampScore(projScore - 45)
			} else if rate >= 0.05 {
				projScore = clampScore(projScore - 20)
			} else {
				projScore = clampScore(projScore - 5)
			}
		} else {
			projScore = clampScore(projScore - 10)
		}
		projStatus = statusFromScore(projScore)
	}

	// Stage 5: Publish
	pubFeat := featureByID["publish"]
	unhealthyChannels := connectedChannels - healthyChannels
	if unhealthyChannels < 0 {
		unhealthyChannels = 0
	}
	pubErrors := failedJobs + unhealthyChannels + pubFeat.ErrorCount
	pubScore := 95
	pubStatus := "healthy"
	if connectedChannels == 0 && publishedJobs == 0 && failedJobs == 0 && queuedJobs == 0 {
		pubScore = 65
		pubStatus = "idle"
	} else {
		if failedJobs > 0 {
			if publishSuccessRate < 70 {
				pubScore -= 40
			} else {
				pubScore -= 20
			}
		}
		if unhealthyChannels > 0 {
			pubScore -= unhealthyChannels * 15
		}
		if pubFeat.ErrorCount > 0 {
			pubScore -= 10
		}
		pubScore = clampScore(pubScore)
		pubStatus = statusFromScore(pubScore)
	}

	// Stage 6: Analytics
	anaFeat := featureByID["analytics"]
	anaScore := 92
	anaStatus := "healthy"
	if trackedPosts == 0 && hooksTracked == 0 {
		anaScore = 65
		anaStatus = "idle"
	} else if hooksTracked < 5 {
		anaScore = 78
		anaStatus = "warning"
	}
	if anaFeat.ErrorCount > 0 {
		anaScore = clampScore(anaScore - anaFeat.ErrorCount*10)
		anaStatus = statusFromScore(anaScore)
	}

	resSub := "Ready"
	if resFeat.ErrorCount > 0 {
		resSub = fmt.Sprintf("%d errors", resFeat.ErrorCount)
	}

	studioMetricLabel := "Actions"
	studioMetricValue := fmt.Sprintf("%d", studioEvents)
	if memHealth.TotalRuns > 0 {
		studioMetricLabel = "Voice takes"
		studioMetricValue = fmt.Sprintf("%d", memHealth.TotalRuns)
	}
	studioSub := "Working well"
	if studioErrors > 0 {
		studioSub = fmt.Sprintf("%d errors", studioErrors)
	}

	projSub := "No videos yet"
	if totalProjects > 0 {
		if renderedProjects == totalProjects {
			projSub = "All ready"
		} else {
			projSub = fmt.Sprintf("%d unfinished", totalProjects-renderedProjects)
		}
	}

	return []PipelineNodeStat{
		{
			ID:          "research",
			Label:       "Ideas",
			Stage:       1,
			Status:      resStatus,
			MetricLabel: "Saved ideas",
			MetricValue: fmt.Sprintf("%d", topicsCount),
			SubMetric:   resSub,
			ErrorCount:  resFeat.ErrorCount,
			HealthScore: resScore,
		},
		{
			ID:          "skills",
			Label:       "Tools & SKILLs",
			Stage:       2,
			Status:      skillsStatus,
			MetricLabel: "Tools ready",
			MetricValue: fmt.Sprintf("%d/%d", depsReady, depsTotal),
			SubMetric:   fmt.Sprintf("%d SKILLs", skillsCount),
			ErrorCount:  reqMissing,
			HealthScore: skillsScore,
		},
		{
			ID:          "studio",
			Label:       "Create Video",
			Stage:       3,
			Status:      studioStatus,
			MetricLabel: studioMetricLabel,
			MetricValue: studioMetricValue,
			SubMetric:   studioSub,
			ErrorCount:  studioErrors,
			HealthScore: studioScore,
		},
		{
			ID:          "projects",
			Label:       "Saved Videos",
			Stage:       4,
			Status:      projStatus,
			MetricLabel: "Ready videos",
			MetricValue: fmt.Sprintf("%d/%d", renderedProjects, totalProjects),
			SubMetric:   projSub,
			ErrorCount:  projFeat.ErrorCount,
			HealthScore: projScore,
		},
		{
			ID:          "publish",
			Label:       "Publish",
			Stage:       5,
			Status:      pubStatus,
			MetricLabel: "Posted",
			MetricValue: fmt.Sprintf("%d", publishedJobs),
			SubMetric:   fmt.Sprintf("%d channels · %d failed", connectedChannels, failedJobs),
			ErrorCount:  pubErrors,
			HealthScore: pubScore,
		},
		{
			ID:          "analytics",
			Label:       "Views & Hooks",
			Stage:       6,
			Status:      anaStatus,
			MetricLabel: "Posts tracked",
			MetricValue: fmt.Sprintf("%d", trackedPosts),
			SubMetric:   fmt.Sprintf("%d hooks saved · %.1f%% engagement", hooksTracked, engagementRate),
			ErrorCount:  anaFeat.ErrorCount,
			HealthScore: anaScore,
		},
	}
}

func computeHealthScores(
	apiErrorRate float64,
	avgLatencyMs float64,
	connectedChannels int,
	healthyChannels int,
	failedRuns int,
	skills []SkillHealthItem,
	skillRequiredMissing int,
	pipelineNodes []PipelineNodeStat,
	trackedPosts int,
	hooksTracked int,
	engagementRate float64,
) HealthScores {
	// System score
	sysScore := 100
	if apiErrorRate >= 15 {
		sysScore -= 35
	} else if apiErrorRate >= 5 {
		sysScore -= 18
	} else if apiErrorRate >= 1 {
		sysScore -= 6
	}
	if avgLatencyMs >= 2000 {
		sysScore -= 15
	} else if avgLatencyMs >= 800 {
		sysScore -= 6
	}
	unhealthyCh := connectedChannels - healthyChannels
	if unhealthyCh > 0 {
		deduct := unhealthyCh * 15
		if deduct > 30 {
			deduct = 30
		}
		sysScore -= deduct
	}
	if failedRuns > 0 {
		deduct := failedRuns * 8
		if deduct > 24 {
			deduct = 24
		}
		sysScore -= deduct
	}
	sysScore = clampScore(sysScore)

	// Skills score
	skillsScore := 75
	if len(skills) > 0 {
		sum := 0
		for _, sk := range skills {
			sum += sk.HealthScore
		}
		skillsScore = sum / len(skills)
	} else if skillRequiredMissing > 0 {
		skillsScore = clampScore(80 - skillRequiredMissing*25)
	}
	skillsScore = clampScore(skillsScore)

	// Pipeline score
	pipeScore := 70
	if len(pipelineNodes) > 0 {
		sum := 0
		for _, n := range pipelineNodes {
			sum += n.HealthScore
		}
		pipeScore = sum / len(pipelineNodes)
	}
	pipeScore = clampScore(pipeScore)

	// Content score
	contentScore := 70
	if trackedPosts == 0 && hooksTracked == 0 {
		contentScore = 60
	} else {
		if trackedPosts > 0 {
			contentScore += 10
		}
		if hooksTracked >= 5 {
			contentScore += 10
		} else if hooksTracked > 0 {
			contentScore += 4
		}
		if engagementRate >= 6.0 {
			contentScore += 10
		} else if engagementRate >= 3.0 {
			contentScore += 5
		}
	}
	contentScore = clampScore(contentScore)

	return HealthScores{
		System:   sysScore,
		Skills:   skillsScore,
		Pipeline: pipeScore,
		Content:  contentScore,
	}
}

func buildSmartInsights(
	summary IntelligenceSummary,
	featureUsage []db.FeatureUsageStat,
	memHealth MemoryHealthStat,
	automation AutomationHealthStat,
	audit HookAuditResponse,
	missingRequiredNames []string,
	missingRecommendedNames []string,
) []SmartInsight {
	insights := make([]SmartInsight, 0)

	if summary.SkillRequiredMissing > 0 {
		insights = append(insights, SmartInsight{
			ID:       "skill_required_deps_missing",
			Severity: "high",
			Area:     "skill",
			Title:    fmt.Sprintf("Missing %d required tools", summary.SkillRequiredMissing),
			Detail:   fmt.Sprintf("Not installed: %s. Video export or caption checks may fail.", strings.Join(missingRequiredNames, ", ")),
			Action:   "Open Quick Setup -> Dependencies and click Install.",
		})
	}

	if summary.APIErrorCount >= 3 && summary.APIErrorRate >= 10 {
		insights = append(insights, SmartInsight{
			ID:       "high_api_error_rate",
			Severity: "high",
			Area:     "system",
			Title:    fmt.Sprintf("Many actions failed (%.1f%%)", summary.APIErrorRate),
			Detail:   fmt.Sprintf("%d of %d actions failed (avg speed %.0f ms).", summary.APIErrorCount, summary.TotalActivityEvents, summary.AvgLatencyMs),
			Action:   "Open Logs to see which actions failed and fix them.",
		})
	}

	for _, f := range featureUsage {
		if f.Recommendation == "fix_errors" {
			insights = append(insights, SmartInsight{
				ID:       "feature_errors_" + f.Feature,
				Severity: "high",
				Area:     "system",
				Title:    fmt.Sprintf("%s has frequent errors (%d/%d)", f.Label, f.ErrorCount, f.TotalEvents),
				Detail:   f.Reason,
				Action:   fmt.Sprintf("Check %s errors in Logs and fix the failing step.", f.Label),
			})
		}
	}

	if summary.FailedJobs > 0 {
		sev := "medium"
		if summary.PublishSuccessRate < 80 {
			sev = "high"
		}
		insights = append(insights, SmartInsight{
			ID:       "publish_failed_jobs",
			Severity: sev,
			Area:     "pipeline",
			Title:    fmt.Sprintf("%d posts failed to publish", summary.FailedJobs),
			Detail:   fmt.Sprintf("%d posted and %d failed (%.1f%% ok).", summary.PublishedJobs, summary.FailedJobs, summary.PublishSuccessRate),
			Action:   "Check channel logins in Accounts, then retry failed posts in Publish.",
		})
	}

	if unhealthy := summary.ConnectedChannels - summary.HealthyChannels; unhealthy > 0 {
		insights = append(insights, SmartInsight{
			ID:       "unhealthy_channels",
			Severity: "high",
			Area:     "pipeline",
			Title:    fmt.Sprintf("%d channel(s) have connection errors", unhealthy),
			Detail:   fmt.Sprintf("%d of %d active channels are working.", summary.HealthyChannels, summary.ConnectedChannels),
			Action:   "Open Accounts and reconnect the channels with errors.",
		})
	} else if summary.ConnectedChannels == 0 {
		insights = append(insights, SmartInsight{
			ID:       "no_connected_channels",
			Severity: "medium",
			Area:     "pipeline",
			Title:    "No social channels connected",
			Detail:   "Connect at least one channel to publish posts and sync stats.",
			Action:   "Connect Facebook, YouTube, TikTok, or Telegram in Accounts.",
		})
	}

	if automation.FailedRuns > 0 {
		insights = append(insights, SmartInsight{
			ID:       "automation_failed_runs",
			Severity: "medium",
			Area:     "system",
			Title:    fmt.Sprintf("%d auto-run(s) failed", automation.FailedRuns),
			Detail:   fmt.Sprintf("%d of %d recent auto-runs ended with an error.", automation.FailedRuns, automation.RecentRuns),
			Action:   "Check Recent Errors and verify your AI login and channel accounts.",
		})
	}

	if summary.HooksTracked < 5 {
		insights = append(insights, SmartInsight{
			ID:       "low_hook_samples",
			Severity: "medium",
			Area:     "content",
			Title:    fmt.Sprintf("Only %d videos in Hook Audit", summary.HooksTracked),
			Detail:   "Need at least 5 videos to find which opening hooks get more views.",
			Action:   "Sync Analytics or import studio/analytics/my-reels.csv.",
		})
	}

	if len(audit.KeywordLifts) > 0 && audit.KeywordLifts[0].Lift >= 1.25 {
		top := audit.KeywordLifts[0]
		insights = append(insights, SmartInsight{
			ID:       "winning_hook_keyword_" + top.Keyword,
			Severity: "low",
			Area:     "content",
			Title:    fmt.Sprintf("Top hook word: \"%s\" (%.2fx views)", top.Keyword, top.Lift),
			Detail:   fmt.Sprintf("Videos with \"%s\" get %.0f median views vs %.0f without (%d videos).", top.Keyword, top.MedianWith, top.MedianWithout, top.WithCount),
			Action:   fmt.Sprintf("Use \"%s\" more often in opening hooks and save it in %s.", top.Keyword, winningHooksRelPath),
		})
	}

	if needsVoiceMemoryAttention(memHealth) {
		insights = append(insights, SmartInsight{
			ID:       "low_memory_voice_rating",
			Severity: "medium",
			Area:     "skill",
			Title:    fmt.Sprintf("Voice quality rating is low (%.1f%%)", memHealth.GoodRate),
			Detail:   fmt.Sprintf("%d good and %d bad voice runs (%d active rules).", memHealth.GoodRuns, memHealth.BadRuns, memHealth.EnabledRules),
			Action:   "Add Khmer word fixes and pacing rules in Memory, then turn on Auto-Apply.",
		})
	}

	unusedTools := make([]string, 0)
	for _, f := range featureUsage {
		if f.Category == "tool" && f.Recommendation == "unused_delete_candidate" {
			unusedTools = append(unusedTools, f.Label)
		}
	}
	if summary.TotalActivityEvents >= 10 && len(unusedTools) >= 3 {
		insights = append(insights, SmartInsight{
			ID:       "unused_tool_features",
			Severity: "low",
			Area:     "system",
			Title:    fmt.Sprintf("%d pages were not used", len(unusedTools)),
			Detail:   fmt.Sprintf("Not used: %s.", strings.Join(unusedTools, ", ")),
			Action:   "Hide or remove pages you do not use to keep the menu simple.",
		})
	}

	if summary.TotalProjects > 0 && summary.RenderedProjects < summary.TotalProjects {
		unrendered := summary.TotalProjects - summary.RenderedProjects
		insights = append(insights, SmartInsight{
			ID:       "unrendered_projects",
			Severity: "low",
			Area:     "pipeline",
			Title:    fmt.Sprintf("%d project(s) not exported yet", unrendered),
			Detail:   fmt.Sprintf("%d of %d projects have a finished MP4 file.", summary.RenderedProjects, summary.TotalProjects),
			Action:   "Export ready drafts to MP4 or clean up old drafts.",
		})
	}

	if summary.SkillRequiredMissing == 0 && len(missingRecommendedNames) > 0 {
		insights = append(insights, SmartInsight{
			ID:       "skill_recommended_deps_missing",
			Severity: "low",
			Area:     "skill",
			Title:    fmt.Sprintf("%d optional tool(s) not installed", len(missingRecommendedNames)),
			Detail:   fmt.Sprintf("Optional: %s.", strings.Join(missingRecommendedNames, ", ")),
			Action:   "Install these only if you need 3D scenes or extra templates.",
		})
	}

	severityRank := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.Slice(insights, func(i, j int) bool {
		ri, rj := severityRank[insights[i].Severity], severityRank[insights[j].Severity]
		if ri != rj {
			return ri < rj
		}
		if insights[i].Area != insights[j].Area {
			return insights[i].Area < insights[j].Area
		}
		return insights[i].ID < insights[j].ID
	})

	return insights
}

func scopeIncludes(scope, section string) bool {
	if scope == "" || scope == "all" {
		return true
	}
	return scope == section
}

func buildAnalyticsReport(intel SystemIntelligenceResponse, audit HookAuditResponse, scope string) (markdownReport string, aiPrompt string) {
	scope = normalizeReportScope(scope)

	var md strings.Builder
	md.WriteString("# Khmer Reel Studio — Smart System & SKILL Analytics Report\n\n")
	md.WriteString(fmt.Sprintf("- **Generated:** %s\n", intel.GeneratedAt))
	md.WriteString(fmt.Sprintf("- **Window:** Last %d days (0 = all time)\n", intel.Days))
	md.WriteString(fmt.Sprintf("- **Platform Filter:** %s\n", intel.Platform))
	md.WriteString(fmt.Sprintf("- **Scope:** %s\n", scope))
	md.WriteString(fmt.Sprintf("- **Overall Health Score:** %d/100\n\n", intel.OverallHealthScore))

	md.WriteString("## Health Scores\n\n")
	md.WriteString("| Domain | Score |\n| :--- | :---: |\n")
	md.WriteString(fmt.Sprintf("| System | %d/100 |\n", intel.HealthScores.System))
	md.WriteString(fmt.Sprintf("| Skills | %d/100 |\n", intel.HealthScores.Skills))
	md.WriteString(fmt.Sprintf("| Pipeline | %d/100 |\n", intel.HealthScores.Pipeline))
	md.WriteString(fmt.Sprintf("| Content | %d/100 |\n\n", intel.HealthScores.Content))

	if scopeIncludes(scope, "system") {
		md.WriteString("## System Telemetry\n\n")
		md.WriteString(fmt.Sprintf("- **Activity Events:** %d (User: %d, AI Agent: %d)\n", intel.Summary.TotalActivityEvents, intel.Summary.UserEvents, intel.Summary.AgentEvents))
		md.WriteString(fmt.Sprintf("- **API Errors:** %d (%.2f%%) · **Avg Latency:** %.2f ms\n", intel.Summary.APIErrorCount, intel.Summary.APIErrorRate, intel.Summary.AvgLatencyMs))
		md.WriteString(fmt.Sprintf("- **Channels:** %d/%d healthy · **Projects:** %d/%d rendered\n", intel.Summary.HealthyChannels, intel.Summary.ConnectedChannels, intel.Summary.RenderedProjects, intel.Summary.TotalProjects))
		md.WriteString(fmt.Sprintf("- **Publish Jobs:** %d published, %d failed, %d queued (%.1f%% success)\n", intel.Summary.PublishedJobs, intel.Summary.FailedJobs, intel.Summary.QueuedJobs, intel.Summary.PublishSuccessRate))
		md.WriteString(fmt.Sprintf("- **Automation:** enabled=%t, autoGen=%t, preset=%q, recentRuns=%d (ok=%d, failed=%d)\n\n",
			intel.Automation.Enabled, intel.Automation.AutoGenEnabled, intel.Automation.Preset,
			intel.Automation.RecentRuns, intel.Automation.OkRuns, intel.Automation.FailedRuns))

		md.WriteString("## Pipeline Bottlenecks\n\n")
		md.WriteString("| Stage | Node | Status | Score | Metric | Details |\n| :---: | :--- | :---: | :---: | :--- | :--- |\n")
		for _, n := range intel.PipelineNodes {
			md.WriteString(fmt.Sprintf("| %d | %s | %s | %d | %s: %s | %s |\n",
				n.Stage, n.Label, n.Status, n.HealthScore, n.MetricLabel, n.MetricValue, n.SubMetric))
		}
		md.WriteString("\n")
	}

	if scopeIncludes(scope, "skills") {
		md.WriteString("## SKILL Health & Dependencies\n\n")
		md.WriteString(fmt.Sprintf("- **Installed SKILLs:** %d · **Dependencies Ready:** %d/%d (Required missing: %d)\n",
			intel.Summary.SkillsCount, intel.Summary.SkillDepsReady, intel.Summary.SkillDepsTotal, intel.Summary.SkillRequiredMissing))
		md.WriteString(fmt.Sprintf("- **Voice Memory (`memory.json`):** autoApply=%t, voice=%q, rules=%d/%d enabled, fixes=%d, runs=%d (%.1f%% good)\n\n",
			intel.MemoryHealth.AutoApply, intel.MemoryHealth.PreferredVoice, intel.MemoryHealth.EnabledRules,
			intel.MemoryHealth.TotalRules, intel.MemoryHealth.PronunciationFixes, intel.MemoryHealth.TotalRuns, intel.MemoryHealth.GoodRate))

		if len(intel.Skills) > 0 {
			md.WriteString("| SKILL | Path | Modules | Lines | Score | Status |\n| :--- | :--- | :---: | :---: | :---: | :---: |\n")
			for _, sk := range intel.Skills {
				md.WriteString(fmt.Sprintf("| %s | `%s` | %d | %d | %d | %s |\n",
					sk.Name, sk.RelativePath, sk.ModuleCount, sk.LineCount, sk.HealthScore, sk.Status))
			}
			md.WriteString("\n")
		}

		missingDeps := make([]string, 0)
		for _, d := range intel.SkillDependencies {
			if !d.Ready {
				missingDeps = append(missingDeps, fmt.Sprintf("%s (%s)", d.Name, d.Category))
			}
		}
		if len(missingDeps) > 0 {
			md.WriteString(fmt.Sprintf("- **Missing Dependencies:** %s\n\n", strings.Join(missingDeps, ", ")))
		}
	}

	if scopeIncludes(scope, "content") {
		md.WriteString("## Content & Hook Audit Summary\n\n")
		md.WriteString(fmt.Sprintf("- **Tracked Posts:** %d · **Views:** %d · **Engagement Rate:** %.2f%%\n",
			intel.Summary.TrackedPosts, intel.Summary.TotalViews, intel.Summary.EngagementRate))
		md.WriteString(fmt.Sprintf("- **Hooks Audited:** %d · **Median Views:** %.0f · **Mean Views:** %.0f\n",
			audit.TotalVideos, audit.MedianViews, audit.MeanViews))
		if len(intel.PlatformBreakdown) > 0 {
			md.WriteString("\n| Platform | Posts | Views | Likes | Comments | Shares | Eng % |\n| :--- | :---: | :---: | :---: | :---: | :---: | :---: |\n")
			for _, p := range intel.PlatformBreakdown {
				md.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %.2f%% |\n",
					p.Platform, p.Posts, p.Views, p.Likes, p.Comments, p.Shares, p.EngagementRate))
			}
		}
		if len(audit.KeywordLifts) > 0 {
			md.WriteString("\n### Top Hook Keyword Lifts\n")
			limit := len(audit.KeywordLifts)
			if limit > 5 {
				limit = 5
			}
			for _, kw := range audit.KeywordLifts[:limit] {
				md.WriteString(fmt.Sprintf("- `%s`: %.2fx lift (median %.0f with vs %.0f without, n=%d)\n",
					kw.Keyword, kw.Lift, kw.MedianWith, kw.MedianWithout, kw.WithCount))
			}
		}
		md.WriteString("\n")
	}

	if len(intel.Automation.RecentErrors) > 0 && (scope == "all" || scope == "system") {
		md.WriteString("## Recent Errors\n\n")
		for _, e := range intel.Automation.RecentErrors {
			md.WriteString(fmt.Sprintf("- [%s] `%s`: %s (%s)\n", e.Source, e.Target, e.Message, e.At))
		}
		md.WriteString("\n")
	}

	filteredInsights := filterInsightsByScope(intel.Insights, scope)
	md.WriteString("## Prioritized Recommendations\n\n")
	if len(filteredInsights) == 0 {
		md.WriteString("- No critical issues detected for this scope. Keep monitoring metrics.\n")
	} else {
		for _, ins := range filteredInsights {
			md.WriteString(fmt.Sprintf("- **[%s | %s] %s** — %s _Action:_ %s\n",
				strings.ToUpper(ins.Severity), ins.Area, ins.Title, ins.Detail, ins.Action))
		}
	}

	// Build structured AI Coding Agent Prompt
	var pr strings.Builder
	pr.WriteString("## Role\n")
	pr.WriteString("You are a senior engineer & AI SKILL architect for Khmer Reel Studio.\n\n")

	pr.WriteString("## Objective\n")
	switch scope {
	case "skills":
		pr.WriteString("Audit and improve the local SKILL definitions (`skills/*/SKILL.md`), voice memory rules (`memory.json`), and winning hook rules (`studio/analytics/my-winning-hooks.md`) based on live studio telemetry below.\n\n")
	case "system":
		pr.WriteString("Fix system reliability issues, reduce API errors/latency, unblock failed publish/automation jobs, and streamline unused studio tools based on live telemetry below.\n\n")
	case "content":
		pr.WriteString("Upgrade Khmer Reel hook formulas, content strategy, and `studio/analytics/my-winning-hooks.md` using the real performance and hook-lift data below.\n\n")
	default:
		pr.WriteString("Use the live Khmer Reel Studio telemetry below to fix top system/pipeline bottlenecks and upgrade `skills/*/SKILL.md` and `studio/analytics/my-winning-hooks.md` with data-backed improvements.\n\n")
	}

	pr.WriteString("## Live Analytics Snapshot\n")
	pr.WriteString(fmt.Sprintf("- Report File: `%s` | Window: %d days | Platform: `%s` | Scope: `%s`\n", latestReportRelPath, intel.Days, intel.Platform, scope))
	pr.WriteString(fmt.Sprintf("- Health Scores: Overall %d/100 (System %d, Skills %d, Pipeline %d, Content %d)\n",
		intel.OverallHealthScore, intel.HealthScores.System, intel.HealthScores.Skills, intel.HealthScores.Pipeline, intel.HealthScores.Content))
	pr.WriteString(fmt.Sprintf("- System: %d events (%d errors, %.2f%% error rate, %.1f ms avg latency), %d/%d healthy channels, %d published / %d failed jobs (%.1f%% success)\n",
		intel.Summary.TotalActivityEvents, intel.Summary.APIErrorCount, intel.Summary.APIErrorRate, intel.Summary.AvgLatencyMs,
		intel.Summary.HealthyChannels, intel.Summary.ConnectedChannels, intel.Summary.PublishedJobs, intel.Summary.FailedJobs, intel.Summary.PublishSuccessRate))
	pr.WriteString(fmt.Sprintf("- Skills & Memory: %d skills scanned, %d/%d deps ready (%d required missing), %d enabled voice rules, %d voice runs (%.1f%% good)\n",
		intel.Summary.SkillsCount, intel.Summary.SkillDepsReady, intel.Summary.SkillDepsTotal, intel.Summary.SkillRequiredMissing,
		intel.MemoryHealth.EnabledRules, intel.MemoryHealth.TotalRuns, intel.MemoryHealth.GoodRate))
	pr.WriteString(fmt.Sprintf("- Content & Hooks: %d posts, %d views, %.2f%% engagement, %d hooks audited (median %.0f views)\n\n",
		intel.Summary.TrackedPosts, intel.Summary.TotalViews, intel.Summary.EngagementRate, audit.TotalVideos, audit.MedianViews))

	pr.WriteString("## Detected Issues & Bottlenecks\n")
	issueCount := 0
	for _, ins := range filteredInsights {
		pr.WriteString(fmt.Sprintf("- [%s/%s] %s: %s -> %s\n", strings.ToUpper(ins.Severity), ins.Area, ins.Title, ins.Detail, ins.Action))
		issueCount++
	}
	for _, n := range intel.PipelineNodes {
		if n.Status == "critical" || n.Status == "warning" {
			pr.WriteString(fmt.Sprintf("- [PIPELINE:%s] Stage %d (%s): %s=%s (%s)\n", strings.ToUpper(n.Status), n.Stage, n.Label, n.MetricLabel, n.MetricValue, n.SubMetric))
			issueCount++
		}
	}
	for _, sk := range intel.Skills {
		for _, imp := range sk.Improvements {
			if scopeIncludes(scope, "skills") {
				pr.WriteString(fmt.Sprintf("- [SKILL:%s] %s\n", sk.ID, imp))
				issueCount++
			}
		}
	}
	if len(intel.Automation.RecentErrors) > 0 && scopeIncludes(scope, "system") {
		limit := len(intel.Automation.RecentErrors)
		if limit > 5 {
			limit = 5
		}
		for _, e := range intel.Automation.RecentErrors[:limit] {
			pr.WriteString(fmt.Sprintf("- [ERROR:%s] %s -> %s\n", e.Source, e.Target, e.Message))
			issueCount++
		}
	}
	if issueCount == 0 {
		pr.WriteString("- No critical issues detected; focus on incremental quality and conversion polish.\n")
	}
	pr.WriteString("\n")

	pr.WriteString("## Concrete Tasks\n")
	taskNum := 1
	if scopeIncludes(scope, "system") {
		pr.WriteString(fmt.Sprintf("%d. Diagnose and fix any high-error API endpoints, failed publish jobs, or unhealthy automation workflows shown above.\n", taskNum))
		taskNum++
	}
	if scopeIncludes(scope, "skills") {
		pr.WriteString(fmt.Sprintf("%d. Review `skills/*/SKILL.md` and resolve every flagged SKILL improvement while keeping instructions concise, modular, and Khmer-safe.\n", taskNum))
		taskNum++
	}
	if scopeIncludes(scope, "content") {
		pr.WriteString(fmt.Sprintf("%d. Update `%s` with data-backed hook length and winning keyword rules from the Hook Audit.\n", taskNum, winningHooksRelPath))
		taskNum++
	}
	pr.WriteString(fmt.Sprintf("%d. Preserve all existing user data, keep JSON slices non-nil, and never expose secrets or personal machine paths.\n\n", taskNum))

	pr.WriteString("## Output Format\n")
	pr.WriteString("1. Short root-cause summary (max 5 bullets)\n")
	pr.WriteString("2. Exact files changed (relative paths only)\n")
	pr.WriteString("3. Verification results (`go test ./internal/... ./pkg/...` and `npx vite build` if frontend changed)\n")

	return md.String(), pr.String()
}

func filterInsightsByScope(insights []SmartInsight, scope string) []SmartInsight {
	if scope == "" || scope == "all" {
		return insights
	}
	out := make([]SmartInsight, 0, len(insights))
	for _, ins := range insights {
		switch scope {
		case "system":
			if ins.Area == "system" || ins.Area == "pipeline" {
				out = append(out, ins)
			}
		case "skills":
			if ins.Area == "skill" {
				out = append(out, ins)
			}
		case "content":
			if ins.Area == "content" {
				out = append(out, ins)
			}
		}
	}
	return out
}
