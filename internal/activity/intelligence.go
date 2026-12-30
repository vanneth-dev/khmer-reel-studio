package activity

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	"khmer-reel-studio/go/internal/httpjson"
)

const (
	sanitizedDBRelPath      = "studio/studio.db"
	latestLogsReportRelPath = "studio/analytics/latest-logs-report.md"
	activityReportAPIPath   = "/api/activity/report"
)

var (
	macHomePathRe     = regexp.MustCompile(`/Users/[^/\s"'` + "`" + `]+`)
	linuxHomePathRe   = regexp.MustCompile(`/home/[^/\s"'` + "`" + `]+`)
	winHomePathRe     = regexp.MustCompile(`(?i)[a-z]:\\Users\\[^\\\s"'` + "`" + `]+`)
	bearerSecretRe    = regexp.MustCompile(`(?i)(bearer\s+)[a-z0-9._\-+/=]{6,}`)
	tokenKeyValRe     = regexp.MustCompile(`(?i)((?:access_token|refresh_token|api_key|apikey|token|secret|password|client_secret)\s*[=:]\s*)[^\s&"',;]+`)
	knownSecretPrefRe = regexp.MustCompile(`\b(?:EAAG[A-Za-z0-9]{10,}|sk-[A-Za-z0-9_\-]{10,}|AIza[A-Za-z0-9_\-]{10,}|ghp_[A-Za-z0-9]{10,})\b`)
)

type ActivityOverview struct {
	TotalEvents            int     `json:"totalEvents"`
	TotalErrors            int     `json:"totalErrors"`
	ErrorRate              float64 `json:"errorRate"`
	AvgLatencyMs           float64 `json:"avgLatencyMs"`
	UserEvents             int     `json:"userEvents"`
	AgentEvents            int     `json:"agentEvents"`
	SystemEvents           int     `json:"systemEvents"`
	PageViews              int     `json:"pageViews"`
	APICalls               int     `json:"apiCalls"`
	UIActions              int     `json:"uiActions"`
	PublishTotal           int     `json:"publishTotal"`
	PublishOkCount         int     `json:"publishOkCount"`
	PublishErrorCount      int     `json:"publishErrorCount"`
	HighUsageFeatures      int     `json:"highUsageFeatures"`
	ErrorHotspotFeatures   int     `json:"errorHotspotFeatures"`
	PruneCandidateFeatures int     `json:"pruneCandidateFeatures"`
}

type BreakdownSlice struct {
	Key   string  `json:"key"`
	Label string  `json:"label"`
	Count int     `json:"count"`
	Share float64 `json:"share"`
}

type PublishErrorItem struct {
	ID           int64  `json:"id"`
	Platform     string `json:"platform"`
	Action       string `json:"action"`
	Target       string `json:"target"`
	ErrorMessage string `json:"errorMessage"`
	Detail       string `json:"detail"`
	CreatedAt    string `json:"createdAt"`
}

type ActivityInsight struct {
	ID       string `json:"id"`
	Severity string `json:"severity"` // high | medium | low
	Area     string `json:"area"`     // reliability | performance | adoption | publish
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Action   string `json:"action"`
}

type ActivityIntelligenceResponse struct {
	OK                  bool                    `json:"ok"`
	GeneratedAt         string                  `json:"generatedAt"`
	Days                int                     `json:"days"`
	DBPath              string                  `json:"dbPath"`
	ReliabilityScore    int                     `json:"reliabilityScore"`
	Status              string                  `json:"status"`
	Overview            ActivityOverview        `json:"overview"`
	DailyActivity       []db.DailyActivityPoint `json:"dailyActivity"`
	ActorBreakdown      []BreakdownSlice        `json:"actorBreakdown"`
	StatusBreakdown     []BreakdownSlice        `json:"statusBreakdown"`
	EventTypeBreakdown  []BreakdownSlice        `json:"eventTypeBreakdown"`
	Features            []db.FeatureUsageStat   `json:"features"`
	TopFailingActions   []db.ActionErrorStat    `json:"topFailingActions"`
	SlowestActions      []db.SlowActionStat     `json:"slowestActions"`
	RecentPublishErrors []PublishErrorItem      `json:"recentPublishErrors"`
	Insights            []ActivityInsight       `json:"insights"`
	ReportFilePath      string                  `json:"reportFilePath"`
	ReportAPIPath       string                  `json:"reportApiPath"`
}

type ActivityReportResponse struct {
	OK                bool   `json:"ok"`
	GeneratedAt       string `json:"generatedAt"`
	Scope             string `json:"scope"`
	Days              int    `json:"days"`
	Saved             bool   `json:"saved"`
	ReportPath        string `json:"reportPath"`
	DirectPromptURL   string `json:"directPromptUrl"`
	DirectMarkdownURL string `json:"directMarkdownUrl"`
	MarkdownReport    string `json:"markdownReport"`
	AIPrompt          string `json:"aiPrompt"`
	ReliabilityScore  int    `json:"reliabilityScore"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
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

func parseActivityDays(raw string) int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 30
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 30
	}
	return normalizeActivityDays(n)
}

func normalizeActivityDays(days int) int {
	switch days {
	case 0, 7, 14, 30, 90:
		return days
	default:
		return 30
	}
}

func normalizeActivityReportScope(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "errors", "performance", "usage", "publish":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "all"
	}
}

func normalizeActivityReportFormat(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "markdown", "prompt":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "json"
	}
}

func sanitizeActivityText(input, studioRoot string) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return ""
	}
	if root := strings.TrimSpace(studioRoot); root != "" {
		cleanRoot := filepath.Clean(root)
		if cleanRoot != "." && cleanRoot != "/" && cleanRoot != `\` {
			s = strings.ReplaceAll(s, cleanRoot, ".")
			s = strings.ReplaceAll(s, filepath.ToSlash(cleanRoot), ".")
		}
	}
	s = macHomePathRe.ReplaceAllString(s, "<home>")
	s = linuxHomePathRe.ReplaceAllString(s, "<home>")
	s = winHomePathRe.ReplaceAllString(s, "<home>")
	s = bearerSecretRe.ReplaceAllString(s, "${1}[REDACTED]")
	s = tokenKeyValRe.ReplaceAllString(s, "${1}[REDACTED]")
	s = knownSecretPrefRe.ReplaceAllString(s, "[REDACTED]")
	return s
}

func computeShare(part, total int) float64 {
	if total <= 0 || part <= 0 {
		return 0
	}
	return round1(float64(part) * 100.0 / float64(total))
}

func computeReliability(overview ActivityOverview, status5xx int) (int, string) {
	if overview.TotalEvents == 0 && overview.PublishTotal == 0 {
		return 100, "idle"
	}

	score := 100
	if overview.ErrorRate > 0 {
		score -= int(math.Round(math.Min(45, overview.ErrorRate*1.5)))
	}
	if status5xx > 0 {
		penalty := 8 + status5xx*4
		if penalty > 25 {
			penalty = 25
		}
		score -= penalty
	}
	switch {
	case overview.AvgLatencyMs > 1000:
		score -= 15
	case overview.AvgLatencyMs > 500:
		score -= 8
	case overview.AvgLatencyMs > 300:
		score -= 3
	}
	if overview.PublishErrorCount > 0 && overview.PublishTotal > 0 {
		pubErrRate := float64(overview.PublishErrorCount) * 100.0 / float64(overview.PublishTotal)
		score -= int(math.Round(math.Min(25, 5+pubErrRate*0.4)))
	}

	score = clampScore(score)
	switch {
	case score >= 80:
		return score, "healthy"
	case score >= 55:
		return score, "warning"
	default:
		return score, "critical"
	}
}

func (h *Handler) buildActivityIntelligence(days int) (ActivityIntelligenceResponse, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	days = normalizeActivityDays(days)

	breakdown, err := h.socialDB.SummarizeActivityBreakdown(days)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	dailyActivity, err := h.socialDB.SummarizeDailyActivity(days)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	features, _, err := h.socialDB.SummarizeActivity(days)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	topFailing, err := h.socialDB.SummarizeTopFailingActions(days, 10)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	slowest, err := h.socialDB.SummarizeSlowestActions(days, 10)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	publishTotal, publishOk, publishErrCount, err := h.socialDB.SummarizePublishLogCounts(days)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}
	rawPublishErrors, err := h.socialDB.SearchLogs("", "", "", "error", 10)
	if err != nil {
		return ActivityIntelligenceResponse{}, err
	}

	if dailyActivity == nil {
		dailyActivity = []db.DailyActivityPoint{}
	}
	if features == nil {
		features = []db.FeatureUsageStat{}
	}
	if topFailing == nil {
		topFailing = []db.ActionErrorStat{}
	}
	if slowest == nil {
		slowest = []db.SlowActionStat{}
	}

	for i := range topFailing {
		topFailing[i].Action = sanitizeActivityText(topFailing[i].Action, h.cfg.StudioRoot)
		topFailing[i].Path = sanitizeActivityText(topFailing[i].Path, h.cfg.StudioRoot)
	}
	for i := range slowest {
		slowest[i].Action = sanitizeActivityText(slowest[i].Action, h.cfg.StudioRoot)
		slowest[i].Path = sanitizeActivityText(slowest[i].Path, h.cfg.StudioRoot)
	}

	recentPublishErrors := make([]PublishErrorItem, 0, len(rawPublishErrors))
	for _, entry := range rawPublishErrors {
		target := db.FirstNonEmpty(
			strings.TrimSpace(entry.DestinationName),
			strings.TrimSpace(entry.ProjectSlug),
			strings.TrimSpace(entry.Title),
			strings.TrimSpace(entry.RemoteID),
			strings.TrimSpace(entry.DestinationID),
		)
		recentPublishErrors = append(recentPublishErrors, PublishErrorItem{
			ID:           entry.ID,
			Platform:     sanitizeActivityText(entry.Platform, h.cfg.StudioRoot),
			Action:       sanitizeActivityText(entry.Action, h.cfg.StudioRoot),
			Target:       sanitizeActivityText(target, h.cfg.StudioRoot),
			ErrorMessage: sanitizeActivityText(entry.ErrorMessage, h.cfg.StudioRoot),
			Detail:       sanitizeActivityText(entry.Detail, h.cfg.StudioRoot),
			CreatedAt:    strings.TrimSpace(entry.CreatedAt),
		})
	}

	highUsageFeatures := 0
	errorHotspotFeatures := 0
	pruneCandidateFeatures := 0
	for _, f := range features {
		switch f.Recommendation {
		case "improve_high_usage":
			highUsageFeatures++
		case "fix_errors":
			errorHotspotFeatures++
		case "unused_delete_candidate", "low_usage":
			pruneCandidateFeatures++
		}
	}

	errorRate := 0.0
	if breakdown.TotalEvents > 0 {
		errorRate = round2(float64(breakdown.TotalErrors) * 100.0 / float64(breakdown.TotalEvents))
	}

	overview := ActivityOverview{
		TotalEvents:            breakdown.TotalEvents,
		TotalErrors:            breakdown.TotalErrors,
		ErrorRate:              errorRate,
		AvgLatencyMs:           round1(breakdown.AvgLatencyMs),
		UserEvents:             breakdown.UserEvents,
		AgentEvents:            breakdown.AgentEvents,
		SystemEvents:           breakdown.SystemEvents,
		PageViews:              breakdown.PageViews,
		APICalls:               breakdown.APICalls,
		UIActions:              breakdown.UIActions,
		PublishTotal:           publishTotal,
		PublishOkCount:         publishOk,
		PublishErrorCount:      publishErrCount,
		HighUsageFeatures:      highUsageFeatures,
		ErrorHotspotFeatures:   errorHotspotFeatures,
		PruneCandidateFeatures: pruneCandidateFeatures,
	}

	actorTotal := breakdown.UserEvents + breakdown.AgentEvents + breakdown.SystemEvents
	actorBreakdown := []BreakdownSlice{
		{Key: "user", Label: "You", Count: breakdown.UserEvents, Share: computeShare(breakdown.UserEvents, actorTotal)},
		{Key: "ai_agent", Label: "AI Helper", Count: breakdown.AgentEvents, Share: computeShare(breakdown.AgentEvents, actorTotal)},
		{Key: "system", Label: "Auto Tasks", Count: breakdown.SystemEvents, Share: computeShare(breakdown.SystemEvents, actorTotal)},
	}

	statusTotal := breakdown.Status2xx + breakdown.Status4xx + breakdown.Status5xx
	statusBreakdown := []BreakdownSlice{
		{Key: "2xx", Label: "Worked OK", Count: breakdown.Status2xx, Share: computeShare(breakdown.Status2xx, statusTotal)},
		{Key: "4xx", Label: "Input Error", Count: breakdown.Status4xx, Share: computeShare(breakdown.Status4xx, statusTotal)},
		{Key: "5xx", Label: "App Error", Count: breakdown.Status5xx, Share: computeShare(breakdown.Status5xx, statusTotal)},
	}

	eventTotal := breakdown.APICalls + breakdown.PageViews + breakdown.UIActions
	eventTypeBreakdown := []BreakdownSlice{
		{Key: "api_call", Label: "App Requests", Count: breakdown.APICalls, Share: computeShare(breakdown.APICalls, eventTotal)},
		{Key: "page_view", Label: "Pages Opened", Count: breakdown.PageViews, Share: computeShare(breakdown.PageViews, eventTotal)},
		{Key: "ui_action", Label: "Button Clicks", Count: breakdown.UIActions, Share: computeShare(breakdown.UIActions, eventTotal)},
	}

	score, status := computeReliability(overview, breakdown.Status5xx)
	insights := buildActivityInsights(
		overview,
		breakdown.Status5xx,
		features,
		topFailing,
		slowest,
		recentPublishErrors,
		h.cfg.StudioRoot,
	)

	return ActivityIntelligenceResponse{
		OK:                  true,
		GeneratedAt:         now,
		Days:                days,
		DBPath:              sanitizedDBRelPath,
		ReliabilityScore:    score,
		Status:              status,
		Overview:            overview,
		DailyActivity:       dailyActivity,
		ActorBreakdown:      actorBreakdown,
		StatusBreakdown:     statusBreakdown,
		EventTypeBreakdown:  eventTypeBreakdown,
		Features:            features,
		TopFailingActions:   topFailing,
		SlowestActions:      slowest,
		RecentPublishErrors: recentPublishErrors,
		Insights:            insights,
		ReportFilePath:      latestLogsReportRelPath,
		ReportAPIPath:       activityReportAPIPath,
	}, nil
}

func buildActivityInsights(
	overview ActivityOverview,
	status5xx int,
	features []db.FeatureUsageStat,
	topFailing []db.ActionErrorStat,
	slowest []db.SlowActionStat,
	publishErrors []PublishErrorItem,
	studioRoot string,
) []ActivityInsight {
	insights := make([]ActivityInsight, 0, 8)

	if overview.TotalEvents == 0 && overview.PublishTotal == 0 {
		insights = append(insights, ActivityInsight{
			ID:       "idle_telemetry",
			Severity: "low",
			Area:     "adoption",
			Title:    "No logs recorded yet",
			Detail:   "Zero actions or publish logs were found in this date range.",
			Action:   "Use the app or switch the range to All Time to see logs.",
		})
		return insights
	}

	if status5xx > 0 {
		detail := fmt.Sprintf("Found %d server errors (5xx) in this date range.", status5xx)
		if len(topFailing) > 0 {
			detail = fmt.Sprintf("Found %d server errors (5xx). Most failures happened on %s (%d/%d errors, HTTP %d).",
				status5xx, topFailing[0].Action, topFailing[0].ErrorCount, topFailing[0].TotalCount, topFailing[0].LastStatusCode)
		}
		insights = append(insights, ActivityInsight{
			ID:       "server_5xx_errors",
			Severity: "high",
			Area:     "reliability",
			Title:    "Server errors (5xx) happened",
			Detail:   sanitizeActivityText(detail, studioRoot),
			Action:   "Check the failing backend handler and fix the crash or missing error check.",
		})
	}

	if overview.TotalErrors > 0 && (overview.ErrorRate >= 5 || overview.TotalErrors >= 3 || overview.ErrorHotspotFeatures > 0) {
		sev := "medium"
		if overview.ErrorRate >= 15 || overview.ErrorHotspotFeatures > 0 {
			sev = "high"
		}
		detail := fmt.Sprintf("%d of %d actions failed (%.2f%%).", overview.TotalErrors, overview.TotalEvents, overview.ErrorRate)
		if len(topFailing) > 0 {
			detail += fmt.Sprintf(" Most failed action: %s (%d errors, %.1f%%).", topFailing[0].Action, topFailing[0].ErrorCount, topFailing[0].ErrorRate)
		}
		insights = append(insights, ActivityInsight{
			ID:       "api_error_spike",
			Severity: sev,
			Area:     "reliability",
			Title:    "Many actions failed",
			Detail:   sanitizeActivityText(detail, studioRoot),
			Action:   "Fix bad inputs, add retries, and show clear error messages on the failing actions.",
		})
	}

	var slowHotspots []db.SlowActionStat
	for _, s := range slowest {
		if s.AvgLatencyMs > 500 {
			slowHotspots = append(slowHotspots, s)
		}
	}
	if len(slowHotspots) > 0 || overview.AvgLatencyMs > 500 {
		sev := "medium"
		detail := fmt.Sprintf("Average response time is %.1f ms.", overview.AvgLatencyMs)
		if len(slowHotspots) > 0 {
			top := slowHotspots[0]
			if top.AvgLatencyMs >= 1500 {
				sev = "high"
			}
			detail = fmt.Sprintf("%d action(s) take over 500 ms on average. Slowest: %s (avg %.1f ms, max %d ms across %d runs).",
				len(slowHotspots), top.Action, top.AvgLatencyMs, top.MaxLatencyMs, top.Calls)
		}
		insights = append(insights, ActivityInsight{
			ID:       "slow_routes_latency",
			Severity: sev,
			Area:     "performance",
			Title:    "Some actions are slow (over 500 ms)",
			Detail:   sanitizeActivityText(detail, studioRoot),
			Action:   "Speed up slow handlers, run heavy work in the background, or cache repeat reads.",
		})
	}

	if overview.PublishErrorCount > 0 || len(publishErrors) > 0 {
		sev := "medium"
		if overview.PublishErrorCount >= 3 || (overview.PublishTotal > 0 && float64(overview.PublishErrorCount)/float64(overview.PublishTotal) >= 0.25) {
			sev = "high"
		}
		detail := fmt.Sprintf("%d of %d publish logs failed.", overview.PublishErrorCount, overview.PublishTotal)
		if len(publishErrors) > 0 {
			latest := publishErrors[0]
			msg := db.FirstNonEmpty(latest.ErrorMessage, latest.Detail, "unknown error")
			detail = fmt.Sprintf("%d publish error(s). Latest: %s %s (%s) — %s",
				maxInt(overview.PublishErrorCount, len(publishErrors)), latest.Platform, latest.Action, db.FirstNonEmpty(latest.Target, "channel"), msg)
		}
		insights = append(insights, ActivityInsight{
			ID:       "publish_audit_failures",
			Severity: sev,
			Area:     "publish",
			Title:    "Some posts failed to publish",
			Detail:   sanitizeActivityText(detail, studioRoot),
			Action:   "Check channel logins and rate limits in Accounts, then retry the failed posts.",
		})
	}

	if overview.HighUsageFeatures > 0 {
		var names []string
		for _, f := range features {
			if f.Recommendation == "improve_high_usage" && len(names) < 3 {
				names = append(names, fmt.Sprintf("%s (%d)", f.Label, f.TotalEvents))
			}
		}
		insights = append(insights, ActivityInsight{
			ID:       "high_usage_polish",
			Severity: "low",
			Area:     "adoption",
			Title:    "Most-used pages to improve first",
			Detail:   fmt.Sprintf("%d top page(s): %s.", overview.HighUsageFeatures, strings.Join(names, ", ")),
			Action:   "Make these pages faster and easier to use first.",
		})
	}

	if overview.TotalEvents > 0 && overview.PruneCandidateFeatures > 0 {
		var names []string
		for _, f := range features {
			if (f.Recommendation == "unused_delete_candidate" || f.Recommendation == "low_usage") && len(names) < 4 {
				names = append(names, f.Label)
			}
		}
		insights = append(insights, ActivityInsight{
			ID:       "unused_prune_candidates",
			Severity: "low",
			Area:     "adoption",
			Title:    "Pages with little or no use",
			Detail:   fmt.Sprintf("%d page(s) had little or no use (such as %s).", overview.PruneCandidateFeatures, strings.Join(names, ", ")),
			Action:   "Hide, merge, or remove pages you do not need.",
		})
	}

	if overview.TotalEvents >= 5 {
		agentShare := computeShare(overview.AgentEvents, overview.TotalEvents)
		userShare := computeShare(overview.UserEvents, overview.TotalEvents)
		if overview.AgentEvents > overview.UserEvents {
			insights = append(insights, ActivityInsight{
				ID:       "actor_ratio_agent_heavy",
				Severity: "low",
				Area:     "adoption",
				Title:    "Most actions came from AI Agent",
				Detail:   fmt.Sprintf("AI Agent ran %.1f%% of actions (%d), compared to %.1f%% (%d) from you.", agentShare, overview.AgentEvents, userShare, overview.UserEvents),
				Action:   "Keep API responses clear and stable for automated runs.",
			})
		} else if overview.UserEvents > 0 && overview.AgentEvents == 0 {
			insights = append(insights, ActivityInsight{
				ID:       "actor_ratio_browser_only",
				Severity: "low",
				Area:     "adoption",
				Title:    "All actions came from you in the app",
				Detail:   fmt.Sprintf("You ran %.1f%% of actions (%d) with 0 AI Agent calls.", userShare, overview.UserEvents),
				Action:   "Focus on clear Khmer/English buttons, fast pages, and simple error messages.",
			})
		}
	}

	sort.SliceStable(insights, func(i, j int) bool {
		ri := severityRank(insights[i].Severity)
		rj := severityRank(insights[j].Severity)
		if ri != rj {
			return ri < rj
		}
		return insights[i].ID < insights[j].ID
	})

	return insights
}

func severityRank(sev string) int {
	switch sev {
	case "high":
		return 0
	case "medium":
		return 1
	default:
		return 2
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatWindowLabel(days int) string {
	if days == 0 {
		return "All Time"
	}
	return fmt.Sprintf("Last %d Days", days)
}

func buildActivityMarkdownReport(intel ActivityIntelligenceResponse, scope string) string {
	var b strings.Builder
	window := formatWindowLabel(intel.Days)

	b.WriteString(fmt.Sprintf("# Khmer Reel Studio — Smart Logs & Activity Intelligence Report (%s)\n\n", window))
	b.WriteString(fmt.Sprintf("- **Generated:** `%s`\n", intel.GeneratedAt))
	b.WriteString(fmt.Sprintf("- **Scope:** `%s` | **Window:** `%s` | **Database:** `%s`\n", scope, window, intel.DBPath))
	b.WriteString(fmt.Sprintf("- **Reliability Score:** **%d/100** (`%s`)\n\n", intel.ReliabilityScore, intel.Status))

	b.WriteString("## Telemetry Overview\n")
	b.WriteString("| Metric | Value |\n")
	b.WriteString("|---|---:|\n")
	b.WriteString(fmt.Sprintf("| Total Tracked Events | %d |\n", intel.Overview.TotalEvents))
	b.WriteString(fmt.Sprintf("| Total Errors (HTTP >= 400) | %d (%.2f%%) |\n", intel.Overview.TotalErrors, intel.Overview.ErrorRate))
	b.WriteString(fmt.Sprintf("| Average Timed Latency | %.1f ms |\n", intel.Overview.AvgLatencyMs))
	b.WriteString(fmt.Sprintf("| Actors (User / AI Agent / System) | %d / %d / %d |\n", intel.Overview.UserEvents, intel.Overview.AgentEvents, intel.Overview.SystemEvents))
	b.WriteString(fmt.Sprintf("| Event Types (API / Page View / UI) | %d / %d / %d |\n", intel.Overview.APICalls, intel.Overview.PageViews, intel.Overview.UIActions))
	b.WriteString(fmt.Sprintf("| Publish Logs (Total / OK / Errors) | %d / %d / %d |\n\n", intel.Overview.PublishTotal, intel.Overview.PublishOkCount, intel.Overview.PublishErrorCount))

	includeErrors := scope == "all" || scope == "errors"
	includePerf := scope == "all" || scope == "performance"
	includeUsage := scope == "all" || scope == "usage"
	includePublish := scope == "all" || scope == "publish"

	if includeErrors {
		b.WriteString("## Top Failing Actions\n")
		if len(intel.TopFailingActions) == 0 {
			b.WriteString("_No failing actions recorded in this window._\n\n")
		} else {
			b.WriteString("| Action | Feature | Method | Errors / Total | Error Rate | Last HTTP | Avg Latency |\n")
			b.WriteString("|---|---|---|---:|---:|---:|---:|\n")
			for _, a := range intel.TopFailingActions {
				b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %d / %d | %.2f%% | %d | %.1f ms |\n",
					a.Action, a.Feature, a.Method, a.ErrorCount, a.TotalCount, a.ErrorRate, a.LastStatusCode, a.AvgLatencyMs))
			}
			b.WriteString("\n")
		}
	}

	if includePerf {
		b.WriteString("## Slowest Actions\n")
		if len(intel.SlowestActions) == 0 {
			b.WriteString("_No timed actions with latency > 0ms recorded in this window._\n\n")
		} else {
			b.WriteString("| Action | Feature | Method | Calls | Avg Latency | Max Latency | Errors |\n")
			b.WriteString("|---|---|---|---:|---:|---:|---:|\n")
			for _, s := range intel.SlowestActions {
				b.WriteString(fmt.Sprintf("| `%s` | `%s` | `%s` | %d | %.1f ms | %d ms | %d |\n",
					s.Action, s.Feature, s.Method, s.Calls, s.AvgLatencyMs, s.MaxLatencyMs, s.ErrorCount))
			}
			b.WriteString("\n")
		}
	}

	if includeUsage {
		b.WriteString("## Feature Adoption & Pruning Signals\n")
		if len(intel.Features) == 0 {
			b.WriteString("_No feature adoption data available._\n\n")
		} else {
			b.WriteString("| Feature | Route | Total | Page Views | API Calls | Errors | Avg Latency | Decision |\n")
			b.WriteString("|---|---|---:|---:|---:|---:|---:|---|\n")
			for _, f := range intel.Features {
				b.WriteString(fmt.Sprintf("| %s | `%s` | %d | %d | %d | %d | %.1f ms | `%s` |\n",
					f.Label, f.Route, f.TotalEvents, f.PageViews, f.APICalls, f.ErrorCount, f.AvgLatencyMs, f.Recommendation))
			}
			b.WriteString("\n")
		}
	}

	if includePublish {
		b.WriteString("## Recent Publish Audit Failures\n")
		if len(intel.RecentPublishErrors) == 0 {
			b.WriteString("_No publish audit failures recorded._\n\n")
		} else {
			b.WriteString("| Platform | Action | Target | Error | Created At |\n")
			b.WriteString("|---|---|---|---|---|\n")
			for _, p := range intel.RecentPublishErrors {
				msg := db.FirstNonEmpty(p.ErrorMessage, p.Detail, "-")
				b.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %s | `%s` |\n",
					p.Platform, p.Action, db.FirstNonEmpty(p.Target, "-"), msg, p.CreatedAt))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("## Smart Insights\n")
	if len(intel.Insights) == 0 {
		b.WriteString("_No actionable alerts at this time._\n")
	} else {
		for _, ins := range intel.Insights {
			b.WriteString(fmt.Sprintf("- **[%s | %s] %s**: %s — _Action:_ %s\n",
				strings.ToUpper(ins.Severity), ins.Area, ins.Title, ins.Detail, ins.Action))
		}
	}

	return b.String()
}

func buildActivityAIPrompt(intel ActivityIntelligenceResponse, scope string) string {
	var b strings.Builder
	window := formatWindowLabel(intel.Days)

	b.WriteString("## Role\n")
	b.WriteString("You are a pragmatic senior Go + React full-stack engineer working on **Khmer Reel Studio** (Go backend + React/TypeScript frontend + SQLite store at `studio/studio.db`).\n\n")

	b.WriteString("## Objective\n")
	switch scope {
	case "errors":
		b.WriteString("Diagnose and fix the highest-impact API/action error hotspots, eliminate 5xx failures, and harden validation and error handling.\n\n")
	case "performance":
		b.WriteString("Optimize the slowest backend endpoints and queries (>500ms avg latency) to keep the local studio fast and responsive.\n\n")
	case "usage":
		b.WriteString("Polish the highest-usage creator workflows and simplify, merge, or prune unused/low-usage pages based on real activity telemetry.\n\n")
	case "publish":
		b.WriteString("Resolve failing social publishing audit errors (OAuth tokens, retries, timeouts, and clear bilingual error messages) without breaking existing channels.\n\n")
	default:
		b.WriteString("Use the live telemetry below to fix reliability bugs, optimize slow endpoints, resolve publish failures, and polish high-usage features while proposing safe pruning for unused tools.\n\n")
	}

	b.WriteString("## Live Telemetry Snapshot\n")
	b.WriteString(fmt.Sprintf("- Window: %s | Scope: `%s` | Generated: `%s`\n", window, scope, intel.GeneratedAt))
	b.WriteString(fmt.Sprintf("- Reliability Score: **%d/100** (`%s`)\n", intel.ReliabilityScore, intel.Status))
	b.WriteString(fmt.Sprintf("- Activity Events: %d total | %d errors (%.2f%%) | Avg Latency: %.1f ms\n",
		intel.Overview.TotalEvents, intel.Overview.TotalErrors, intel.Overview.ErrorRate, intel.Overview.AvgLatencyMs))
	b.WriteString(fmt.Sprintf("- Actors: user=%d, ai_agent=%d, system=%d | Types: api_call=%d, page_view=%d, ui_action=%d\n",
		intel.Overview.UserEvents, intel.Overview.AgentEvents, intel.Overview.SystemEvents,
		intel.Overview.APICalls, intel.Overview.PageViews, intel.Overview.UIActions))
	b.WriteString(fmt.Sprintf("- Publish Audit Logs: %d total | %d ok | %d errors\n",
		intel.Overview.PublishTotal, intel.Overview.PublishOkCount, intel.Overview.PublishErrorCount))
	b.WriteString(fmt.Sprintf("- Feature Signals: %d high-usage | %d error hotspots | %d prune candidates\n\n",
		intel.Overview.HighUsageFeatures, intel.Overview.ErrorHotspotFeatures, intel.Overview.PruneCandidateFeatures))

	if scope == "all" || scope == "errors" || scope == "performance" {
		b.WriteString("## Error Hotspots & Slowest Endpoints\n")
		if len(intel.TopFailingActions) == 0 {
			b.WriteString("- Failing Actions: none recorded.\n")
		} else {
			b.WriteString("### Top Failing Actions\n")
			for _, a := range intel.TopFailingActions {
				b.WriteString(fmt.Sprintf("- `%s` [%s] — %d/%d errors (%.2f%%), last HTTP %d, avg %.1fms\n",
					a.Action, a.Feature, a.ErrorCount, a.TotalCount, a.ErrorRate, a.LastStatusCode, a.AvgLatencyMs))
			}
		}
		if len(intel.SlowestActions) == 0 {
			b.WriteString("- Slowest Endpoints: none with duration > 0ms.\n")
		} else {
			b.WriteString("### Slowest Endpoints\n")
			for _, s := range intel.SlowestActions {
				b.WriteString(fmt.Sprintf("- `%s` [%s] — avg %.1fms, max %dms across %d calls (%d errors)\n",
					s.Action, s.Feature, s.AvgLatencyMs, s.MaxLatencyMs, s.Calls, s.ErrorCount))
			}
		}
		b.WriteString("\n")
	}

	if scope == "all" || scope == "usage" {
		b.WriteString("## Feature Adoption & Pruning Signals\n")
		for _, f := range intel.Features {
			if f.Recommendation == "improve_high_usage" || f.Recommendation == "fix_errors" || f.Recommendation == "unused_delete_candidate" || f.Recommendation == "low_usage" {
				b.WriteString(fmt.Sprintf("- **%s** (`%s`) -> `%s`: %d events, %d errors, avg %.1fms (%s)\n",
					f.Label, f.Route, f.Recommendation, f.TotalEvents, f.ErrorCount, f.AvgLatencyMs, f.Reason))
			}
		}
		b.WriteString("\n")
	}

	if scope == "all" || scope == "publish" {
		b.WriteString("## Publish Audit Failures\n")
		if len(intel.RecentPublishErrors) == 0 {
			b.WriteString("- None recorded.\n\n")
		} else {
			for _, p := range intel.RecentPublishErrors {
				msg := db.FirstNonEmpty(p.ErrorMessage, p.Detail, "unknown error")
				b.WriteString(fmt.Sprintf("- [%s] `%s` (%s) at %s: %s\n",
					p.Platform, p.Action, db.FirstNonEmpty(p.Target, "channel"), p.CreatedAt, msg))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("## Concrete Fix & Refactor Tasks\n")
	taskIdx := 1
	for _, ins := range intel.Insights {
		b.WriteString(fmt.Sprintf("%d. **[%s/%s] %s** — %s Next step: %s\n",
			taskIdx, strings.ToUpper(ins.Severity), ins.Area, ins.Title, ins.Detail, ins.Action))
		taskIdx++
	}
	if taskIdx == 1 {
		b.WriteString("1. Keep monitoring telemetry and verify no regressions in Go tests (`go test ./internal/...`).\n")
	}
	b.WriteString("\n")

	b.WriteString("## Output Format\n")
	b.WriteString("1. Root-cause diagnosis grouped by Reliability, Performance, Publish, and UX/Pruning.\n")
	b.WriteString("2. Minimal, focused code edits (exact file paths, no breaking changes, no secrets or machine paths).\n")
	b.WriteString("3. Verification results (`go test ./internal/...` and frontend build check).\n")

	return b.String()
}

func (h *Handler) generateActivityReport(days int, scope string, save bool) (ActivityReportResponse, error) {
	days = normalizeActivityDays(days)
	scope = normalizeActivityReportScope(scope)

	intel, err := h.buildActivityIntelligence(days)
	if err != nil {
		return ActivityReportResponse{}, err
	}

	markdownReport := sanitizeActivityText(buildActivityMarkdownReport(intel, scope), h.cfg.StudioRoot)
	aiPrompt := sanitizeActivityText(buildActivityAIPrompt(intel, scope), h.cfg.StudioRoot)

	saved := false
	if save {
		root := strings.TrimSpace(h.cfg.StudioRoot)
		if root == "" {
			root = "."
		}
		targetPath := filepath.Join(root, "studio", "analytics", "latest-logs-report.md")
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return ActivityReportResponse{}, fmt.Errorf("failed to create report directory: %w", err)
		}
		combined := markdownReport + "\n\n---\n\n## Ready-to-Paste AI Debug & Optimization Prompt\n\n```markdown\n" + aiPrompt + "\n```\n"
		if err := os.WriteFile(targetPath, []byte(combined), 0o644); err != nil {
			return ActivityReportResponse{}, fmt.Errorf("failed to save report: %w", err)
		}
		saved = true
	}

	return ActivityReportResponse{
		OK:                true,
		GeneratedAt:       intel.GeneratedAt,
		Scope:             scope,
		Days:              days,
		Saved:             saved,
		ReportPath:        latestLogsReportRelPath,
		DirectPromptURL:   fmt.Sprintf("%s?scope=%s&days=%d&format=prompt", activityReportAPIPath, scope, days),
		DirectMarkdownURL: fmt.Sprintf("%s?scope=%s&days=%d&format=markdown", activityReportAPIPath, scope, days),
		MarkdownReport:    markdownReport,
		AIPrompt:          aiPrompt,
		ReliabilityScore:  intel.ReliabilityScore,
	}, nil
}

// --- HTTP Handlers ---

func (h *Handler) handleActivityIntelligence(w http.ResponseWriter, r *http.Request) {
	days := parseActivityDays(r.URL.Query().Get("days"))
	intel, err := h.buildActivityIntelligence(days)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizeActivityText(err.Error(), h.cfg.StudioRoot))
		return
	}
	httpjson.Write(w, http.StatusOK, intel)
}

func (h *Handler) handleActivityReport(w http.ResponseWriter, r *http.Request) {
	days := parseActivityDays(r.URL.Query().Get("days"))
	scope := normalizeActivityReportScope(r.URL.Query().Get("scope"))
	format := normalizeActivityReportFormat(r.URL.Query().Get("format"))
	saveRaw := strings.TrimSpace(r.URL.Query().Get("save"))
	saveFlag := saveRaw == "1" || strings.EqualFold(saveRaw, "true")

	resp, err := h.generateActivityReport(days, scope, saveFlag)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizeActivityText(err.Error(), h.cfg.StudioRoot))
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

func (h *Handler) handleSaveActivityReport(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Scope string `json:"scope"`
		Days  *int   `json:"days"`
	}
	if r.Body != nil {
		err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body)
		if err != nil && !errors.Is(err, io.EOF) {
			httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
	}

	days := 30
	if body.Days != nil {
		days = normalizeActivityDays(*body.Days)
	}
	scope := normalizeActivityReportScope(body.Scope)

	resp, err := h.generateActivityReport(days, scope, true)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, sanitizeActivityText(err.Error(), h.cfg.StudioRoot))
		return
	}
	httpjson.Write(w, http.StatusOK, resp)
}
