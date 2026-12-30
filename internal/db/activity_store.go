package db

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"
)

type ActivityLogEntry struct {
	ID         int64  `json:"id"`
	Actor      string `json:"actor"`     // user | ai_agent | system
	EventType  string `json:"eventType"` // page_view | ui_action | api_call
	Feature    string `json:"feature"`
	Action     string `json:"action"`
	Path       string `json:"path"`
	Method     string `json:"method"`
	StatusCode int    `json:"statusCode"`
	DurationMs int64  `json:"durationMs"`
	MetaJSON   string `json:"metaJson"`
	CreatedAt  string `json:"createdAt"`
}

type FeatureUsageStat struct {
	Feature        string  `json:"feature"`
	Label          string  `json:"label"`
	Route          string  `json:"route"`
	Category       string  `json:"category"` // core | tool
	TotalEvents    int     `json:"totalEvents"`
	PageViews      int     `json:"pageViews"`
	APICalls       int     `json:"apiCalls"`
	UIActions      int     `json:"uiActions"`
	UserEvents     int     `json:"userEvents"`
	AgentEvents    int     `json:"agentEvents"`
	ErrorCount     int     `json:"errorCount"`
	AvgLatencyMs   float64 `json:"avgLatencyMs"`
	LastUsedAt     string  `json:"lastUsedAt"`
	Recommendation string  `json:"recommendation"` // improve_high_usage | fix_errors | keep | low_usage | unused_delete_candidate
	Reason         string  `json:"reason"`
}

type DailyActivityPoint struct {
	Date         string  `json:"date"`
	Events       int     `json:"events"`
	Errors       int     `json:"errors"`
	UserEvents   int     `json:"userEvents"`
	AgentEvents  int     `json:"agentEvents"`
	AvgLatencyMs float64 `json:"avgLatencyMs"`
}

type studioFeatureMeta struct {
	ID       string
	Label    string
	Route    string
	Category string
}

var knownStudioFeatures = []studioFeatureMeta{
	{ID: "overview", Label: "MMO Hub (Overview & Bulk Schedule)", Route: "/", Category: "core"},
	{ID: "video", Label: "Create Video (AI Studio)", Route: "/video", Category: "core"},
	{ID: "publish", Label: "Publish & Queue", Route: "/publish", Category: "core"},
	{ID: "calendar", Label: "Publishing Calendar", Route: "/calendar", Category: "core"},
	{ID: "automation", Label: "Autopilot 24/7", Route: "/automation", Category: "core"},
	{ID: "research", Label: "AI Research", Route: "/research", Category: "tool"},
	{ID: "accounts", Label: "Channels & Accounts", Route: "/accounts", Category: "tool"},
	{ID: "projects", Label: "Library (MP4 Projects)", Route: "/projects", Category: "tool"},
	{ID: "voice", Label: "Voice TTS (Khmer)", Route: "/voice", Category: "tool"},
	{ID: "analytics", Label: "Analytics", Route: "/analytics", Category: "tool"},
	{ID: "memory", Label: "Memory Rules", Route: "/memory", Category: "tool"},
	{ID: "logs", Label: "Logs & Activity", Route: "/logs", Category: "tool"},
}

func (db *SocialDB) InitActivitySchema() {
	if db == nil || !db.ready {
		return
	}
	schema := `
CREATE TABLE IF NOT EXISTS activity_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	actor TEXT NOT NULL DEFAULT 'user',
	event_type TEXT NOT NULL,
	feature TEXT NOT NULL,
	action TEXT NOT NULL,
	path TEXT NOT NULL DEFAULT '',
	method TEXT NOT NULL DEFAULT '',
	status_code INTEGER NOT NULL DEFAULT 200,
	duration_ms INTEGER NOT NULL DEFAULT 0,
	meta_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_activity_logs_created
	ON activity_logs (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_activity_logs_feature_created
	ON activity_logs (feature, created_at DESC);
`
	if err := db.execSQL(schema); err != nil {
		log.Printf("WARN: failed to initialize activity_logs schema: %v", err)
	}
}

func (db *SocialDB) InsertActivity(entry ActivityLogEntry) error {
	if db == nil || !db.ready {
		return nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	if strings.TrimSpace(entry.Actor) == "" {
		entry.Actor = "user"
	}
	if strings.TrimSpace(entry.EventType) == "" {
		entry.EventType = "ui_action"
	}
	if strings.TrimSpace(entry.Feature) == "" {
		entry.Feature = "other"
	}
	if strings.TrimSpace(entry.MetaJSON) == "" {
		entry.MetaJSON = "{}"
	}
	if strings.TrimSpace(entry.CreatedAt) == "" {
		entry.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	q := fmt.Sprintf(
		`INSERT INTO activity_logs
		(actor, event_type, feature, action, path, method, status_code, duration_ms, meta_json, created_at)
		VALUES (%s, %s, %s, %s, %s, %s, %d, %d, %s, %s);`,
		sqlQuote(entry.Actor),
		sqlQuote(entry.EventType),
		sqlQuote(entry.Feature),
		sqlQuote(entry.Action),
		sqlQuote(entry.Path),
		sqlQuote(entry.Method),
		entry.StatusCode,
		entry.DurationMs,
		sqlQuote(entry.MetaJSON),
		sqlQuote(entry.CreatedAt),
	)
	return db.execSQL(q)
}

func (db *SocialDB) ListActivityLogs(days int, feature, actor, eventType, query string, limit int) ([]ActivityLogEntry, error) {
	if db == nil || !db.ready {
		return []ActivityLogEntry{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var clauses []string
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		clauses = append(clauses, fmt.Sprintf("created_at >= %s", sqlQuote(since)))
	}
	if f := strings.TrimSpace(feature); f != "" && f != "all" {
		clauses = append(clauses, fmt.Sprintf("feature = %s", sqlQuote(f)))
	}
	if a := strings.TrimSpace(actor); a != "" && a != "all" {
		clauses = append(clauses, fmt.Sprintf("actor = %s", sqlQuote(a)))
	}
	if et := strings.TrimSpace(eventType); et != "" && et != "all" {
		clauses = append(clauses, fmt.Sprintf("event_type = %s", sqlQuote(et)))
	}
	if qStr := strings.TrimSpace(query); qStr != "" {
		like := sqlQuote("%" + qStr + "%")
		clauses = append(clauses, fmt.Sprintf(
			"(feature LIKE %s OR action LIKE %s OR path LIKE %s OR meta_json LIKE %s)",
			like, like, like, like,
		))
	}
	where := ""
	if len(clauses) > 0 {
		where = "WHERE " + strings.Join(clauses, " AND ")
	}

	q := fmt.Sprintf(
		`SELECT id, actor, event_type AS eventType, feature, action, path, method,
		        status_code AS statusCode, duration_ms AS durationMs, meta_json AS metaJson,
		        created_at AS createdAt
		 FROM activity_logs
		 %s
		 ORDER BY id DESC
		 LIMIT %d;`,
		where,
		limit,
	)
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	var out []ActivityLogEntry
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (db *SocialDB) SummarizeActivity(days int) ([]FeatureUsageStat, int, error) {
	if db == nil || !db.ready {
		return []FeatureUsageStat{}, 0, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	where := ""
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		where = fmt.Sprintf("WHERE created_at >= %s", sqlQuote(since))
	}

	q := fmt.Sprintf(
		`SELECT feature,
		        COUNT(*) AS totalEvents,
		        SUM(CASE WHEN event_type = 'page_view' THEN 1 ELSE 0 END) AS pageViews,
		        SUM(CASE WHEN event_type = 'api_call' THEN 1 ELSE 0 END) AS apiCalls,
		        SUM(CASE WHEN event_type = 'ui_action' THEN 1 ELSE 0 END) AS uiActions,
		        SUM(CASE WHEN actor = 'user' THEN 1 ELSE 0 END) AS userEvents,
		        SUM(CASE WHEN actor = 'ai_agent' THEN 1 ELSE 0 END) AS agentEvents,
		        SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END) AS errorCount,
		        COALESCE(AVG(duration_ms), 0) AS avgLatencyMs,
		        MAX(created_at) AS lastUsedAt
		 FROM activity_logs
		 %s
		 GROUP BY feature;`,
		where,
	)
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, 0, err
	}

	type aggRow struct {
		Feature      string  `json:"feature"`
		TotalEvents  int     `json:"totalEvents"`
		PageViews    int     `json:"pageViews"`
		APICalls     int     `json:"apiCalls"`
		UIActions    int     `json:"uiActions"`
		UserEvents   int     `json:"userEvents"`
		AgentEvents  int     `json:"agentEvents"`
		ErrorCount   int     `json:"errorCount"`
		AvgLatencyMs float64 `json:"avgLatencyMs"`
		LastUsedAt   string  `json:"lastUsedAt"`
	}
	var rows []aggRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, 0, err
	}

	byFeature := make(map[string]aggRow, len(rows))
	totalEvents := 0
	for _, r := range rows {
		byFeature[r.Feature] = r
		totalEvents += r.TotalEvents
	}

	stats := make([]FeatureUsageStat, 0, len(knownStudioFeatures))
	seen := make(map[string]bool, len(knownStudioFeatures))
	for _, meta := range knownStudioFeatures {
		seen[meta.ID] = true
		r := byFeature[meta.ID]
		rec, reason := classifyFeatureUsage(meta, r.TotalEvents, r.ErrorCount, totalEvents)
		stats = append(stats, FeatureUsageStat{
			Feature:        meta.ID,
			Label:          meta.Label,
			Route:          meta.Route,
			Category:       meta.Category,
			TotalEvents:    r.TotalEvents,
			PageViews:      r.PageViews,
			APICalls:       r.APICalls,
			UIActions:      r.UIActions,
			UserEvents:     r.UserEvents,
			AgentEvents:    r.AgentEvents,
			ErrorCount:     r.ErrorCount,
			AvgLatencyMs:   math.Round(r.AvgLatencyMs*100) / 100,
			LastUsedAt:     r.LastUsedAt,
			Recommendation: rec,
			Reason:         reason,
		})
	}

	// Include any extra tracked feature buckets (e.g. "other") if present
	for feat, r := range byFeature {
		if seen[feat] {
			continue
		}
		meta := studioFeatureMeta{ID: feat, Label: strings.Title(feat), Route: "", Category: "tool"}
		rec, reason := classifyFeatureUsage(meta, r.TotalEvents, r.ErrorCount, totalEvents)
		stats = append(stats, FeatureUsageStat{
			Feature:        feat,
			Label:          meta.Label,
			Route:          "",
			Category:       "tool",
			TotalEvents:    r.TotalEvents,
			PageViews:      r.PageViews,
			APICalls:       r.APICalls,
			UIActions:      r.UIActions,
			UserEvents:     r.UserEvents,
			AgentEvents:    r.AgentEvents,
			ErrorCount:     r.ErrorCount,
			AvgLatencyMs:   math.Round(r.AvgLatencyMs*100) / 100,
			LastUsedAt:     r.LastUsedAt,
			Recommendation: rec,
			Reason:         reason,
		})
	}

	sort.Slice(stats, func(i, j int) bool {
		if stats[i].TotalEvents != stats[j].TotalEvents {
			return stats[i].TotalEvents > stats[j].TotalEvents
		}
		return stats[i].Label < stats[j].Label
	})

	return stats, totalEvents, nil
}

func classifyFeatureUsage(meta studioFeatureMeta, count, errors, total int) (string, string) {
	if count == 0 {
		return "unused_delete_candidate", "0 events recorded in this period — candidate to hide, simplify, or remove."
	}
	if errors > 0 && float64(errors)/float64(count) >= 0.25 {
		return "fix_errors", fmt.Sprintf("%d of %d calls failed (%.0f%% error rate) — fix reliability first.", errors, count, float64(errors)*100/float64(count))
	}
	share := 0.0
	if total > 0 {
		share = float64(count) / float64(total)
	}
	if count >= 15 || (total >= 20 && share >= 0.18) {
		return "improve_high_usage", fmt.Sprintf("High usage (%d events, %.0f%% of activity) — prioritize polish & speed.", count, share*100)
	}
	if count <= 2 && meta.Category == "tool" {
		return "low_usage", fmt.Sprintf("Low usage (%d events) — review if still needed or merge into another page.", count)
	}
	return "keep", fmt.Sprintf("Active feature (%d events) — keep as-is.", count)
}

func (db *SocialDB) SummarizeDailyActivity(days int) ([]DailyActivityPoint, error) {
	if db == nil || !db.ready {
		return []DailyActivityPoint{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	where := ""
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		where = fmt.Sprintf("WHERE created_at >= %s", sqlQuote(since))
	}

	q := fmt.Sprintf(
		`SELECT substr(created_at, 1, 10) AS date,
		        COUNT(*) AS events,
		        COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS errors,
		        COALESCE(SUM(CASE WHEN actor = 'user' THEN 1 ELSE 0 END), 0) AS userEvents,
		        COALESCE(SUM(CASE WHEN actor = 'ai_agent' THEN 1 ELSE 0 END), 0) AS agentEvents,
		        COALESCE(AVG(duration_ms), 0) AS avgLatencyMs
		 FROM activity_logs
		 %s
		 GROUP BY substr(created_at, 1, 10)
		 ORDER BY date ASC;`,
		where,
	)
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	var out []DailyActivityPoint
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		return []DailyActivityPoint{}, nil
	}
	for i := range out {
		out[i].AvgLatencyMs = math.Round(out[i].AvgLatencyMs*100) / 100
	}
	return out, nil
}

func (db *SocialDB) GetActivityAverages(days int) (avgLatencyMs float64, totalEvents int, errorCount int, userEvents int, agentEvents int, err error) {
	if db == nil || !db.ready {
		return 0, 0, 0, 0, 0, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	where := ""
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		where = fmt.Sprintf("WHERE created_at >= %s", sqlQuote(since))
	}

	q := fmt.Sprintf(
		`SELECT COALESCE(AVG(duration_ms), 0) AS avgLatencyMs,
		        COUNT(*) AS totalEvents,
		        COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS errorCount,
		        COALESCE(SUM(CASE WHEN actor = 'user' THEN 1 ELSE 0 END), 0) AS userEvents,
		        COALESCE(SUM(CASE WHEN actor = 'ai_agent' THEN 1 ELSE 0 END), 0) AS agentEvents
		 FROM activity_logs
		 %s;`,
		where,
	)
	raw, err := db.queryJSON(q)
	if err != nil {
		return 0, 0, 0, 0, 0, err
	}
	type avgRow struct {
		AvgLatencyMs float64 `json:"avgLatencyMs"`
		TotalEvents  int     `json:"totalEvents"`
		ErrorCount   int     `json:"errorCount"`
		UserEvents   int     `json:"userEvents"`
		AgentEvents  int     `json:"agentEvents"`
	}
	var rows []avgRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, 0, 0, 0, 0, err
	}
	if len(rows) == 0 {
		return 0, 0, 0, 0, 0, nil
	}
	r := rows[0]
	return math.Round(r.AvgLatencyMs*100) / 100, r.TotalEvents, r.ErrorCount, r.UserEvents, r.AgentEvents, nil
}

func (db *SocialDB) ClearActivityLogs() error {
	if db == nil || !db.ready {
		return nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.execSQL("DELETE FROM activity_logs;")
}

type ActionErrorStat struct {
	Action         string  `json:"action"`
	Feature        string  `json:"feature"`
	Method         string  `json:"method"`
	Path           string  `json:"path"`
	TotalCount     int     `json:"totalCount"`
	ErrorCount     int     `json:"errorCount"`
	ErrorRate      float64 `json:"errorRate"`
	LastStatusCode int     `json:"lastStatusCode"`
	AvgLatencyMs   float64 `json:"avgLatencyMs"`
	LastSeenAt     string  `json:"lastSeenAt"`
}

type SlowActionStat struct {
	Action       string  `json:"action"`
	Feature      string  `json:"feature"`
	Method       string  `json:"method"`
	Path         string  `json:"path"`
	Calls        int     `json:"calls"`
	AvgLatencyMs float64 `json:"avgLatencyMs"`
	MaxLatencyMs int64   `json:"maxLatencyMs"`
	ErrorCount   int     `json:"errorCount"`
}

type ActivityBreakdownCounts struct {
	TotalEvents  int     `json:"totalEvents"`
	TotalErrors  int     `json:"totalErrors"`
	AvgLatencyMs float64 `json:"avgLatencyMs"`
	UserEvents   int     `json:"userEvents"`
	AgentEvents  int     `json:"agentEvents"`
	SystemEvents int     `json:"systemEvents"`
	PageViews    int     `json:"pageViews"`
	APICalls     int     `json:"apiCalls"`
	UIActions    int     `json:"uiActions"`
	Status2xx    int     `json:"status2xx"`
	Status4xx    int     `json:"status4xx"`
	Status5xx    int     `json:"status5xx"`
}

func (db *SocialDB) SummarizeTopFailingActions(days, limit int) ([]ActionErrorStat, error) {
	if db == nil || !db.ready {
		return []ActionErrorStat{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	where := ""
	subWhere := ""
	if days > 0 {
		since := sqlQuote(time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339))
		where = fmt.Sprintf("WHERE created_at >= %s", since)
		subWhere = fmt.Sprintf("AND a2.created_at >= %s", since)
	}

	q := fmt.Sprintf(
		`SELECT action,
		        feature,
		        method,
		        MAX(path) AS path,
		        COUNT(*) AS totalCount,
		        SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END) AS errorCount,
		        CAST(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END) AS REAL) * 100.0 / COUNT(*) AS errorRate,
		        COALESCE((
		            SELECT a2.status_code
		            FROM activity_logs a2
		            WHERE a2.action = activity_logs.action
		              AND a2.feature = activity_logs.feature
		              AND a2.method = activity_logs.method
		              AND a2.status_code >= 400
		              %s
		            ORDER BY a2.id DESC
		            LIMIT 1
		        ), 0) AS lastStatusCode,
		        COALESCE(AVG(duration_ms), 0) AS avgLatencyMs,
		        MAX(CASE WHEN status_code >= 400 THEN created_at ELSE '' END) AS lastSeenAt
		 FROM activity_logs
		 %s
		 GROUP BY action, feature, method
		 HAVING errorCount > 0
		 ORDER BY errorCount DESC, errorRate DESC, lastSeenAt DESC
		 LIMIT %d;`,
		subWhere,
		where,
		limit,
	)

	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	var out []ActionErrorStat
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		return []ActionErrorStat{}, nil
	}
	for i := range out {
		out[i].ErrorRate = math.Round(out[i].ErrorRate*100) / 100
		out[i].AvgLatencyMs = math.Round(out[i].AvgLatencyMs*10) / 10
	}
	return out, nil
}

func (db *SocialDB) SummarizeSlowestActions(days, limit int) ([]SlowActionStat, error) {
	if db == nil || !db.ready {
		return []SlowActionStat{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	clauses := []string{"duration_ms > 0"}
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		clauses = append(clauses, fmt.Sprintf("created_at >= %s", sqlQuote(since)))
	}
	where := "WHERE " + strings.Join(clauses, " AND ")

	q := fmt.Sprintf(
		`SELECT action,
		        feature,
		        method,
		        MAX(path) AS path,
		        COUNT(*) AS calls,
		        COALESCE(AVG(duration_ms), 0) AS avgLatencyMs,
		        COALESCE(MAX(duration_ms), 0) AS maxLatencyMs,
		        COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS errorCount
		 FROM activity_logs
		 %s
		 GROUP BY action, feature, method
		 ORDER BY avgLatencyMs DESC, maxLatencyMs DESC, calls DESC
		 LIMIT %d;`,
		where,
		limit,
	)

	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	var out []SlowActionStat
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if out == nil {
		return []SlowActionStat{}, nil
	}
	for i := range out {
		out[i].AvgLatencyMs = math.Round(out[i].AvgLatencyMs*10) / 10
	}
	return out, nil
}

func (db *SocialDB) SummarizeActivityBreakdown(days int) (ActivityBreakdownCounts, error) {
	if db == nil || !db.ready {
		return ActivityBreakdownCounts{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	where := ""
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		where = fmt.Sprintf("WHERE created_at >= %s", sqlQuote(since))
	}

	q := fmt.Sprintf(
		`SELECT COUNT(*) AS totalEvents,
		        COALESCE(SUM(CASE WHEN status_code >= 400 THEN 1 ELSE 0 END), 0) AS totalErrors,
		        COALESCE(AVG(CASE WHEN duration_ms > 0 THEN duration_ms END), 0) AS avgLatencyMs,
		        COALESCE(SUM(CASE WHEN actor = 'user' THEN 1 ELSE 0 END), 0) AS userEvents,
		        COALESCE(SUM(CASE WHEN actor = 'ai_agent' THEN 1 ELSE 0 END), 0) AS agentEvents,
		        COALESCE(SUM(CASE WHEN actor = 'system' THEN 1 ELSE 0 END), 0) AS systemEvents,
		        COALESCE(SUM(CASE WHEN event_type = 'page_view' THEN 1 ELSE 0 END), 0) AS pageViews,
		        COALESCE(SUM(CASE WHEN event_type = 'api_call' THEN 1 ELSE 0 END), 0) AS apiCalls,
		        COALESCE(SUM(CASE WHEN event_type = 'ui_action' THEN 1 ELSE 0 END), 0) AS uiActions,
		        COALESCE(SUM(CASE WHEN status_code >= 200 AND status_code < 300 THEN 1 ELSE 0 END), 0) AS status2xx,
		        COALESCE(SUM(CASE WHEN status_code >= 400 AND status_code < 500 THEN 1 ELSE 0 END), 0) AS status4xx,
		        COALESCE(SUM(CASE WHEN status_code >= 500 THEN 1 ELSE 0 END), 0) AS status5xx
		 FROM activity_logs
		 %s;`,
		where,
	)

	raw, err := db.queryJSON(q)
	if err != nil {
		return ActivityBreakdownCounts{}, err
	}
	var rows []ActivityBreakdownCounts
	if err := json.Unmarshal(raw, &rows); err != nil {
		return ActivityBreakdownCounts{}, err
	}
	if len(rows) == 0 {
		return ActivityBreakdownCounts{}, nil
	}
	out := rows[0]
	out.AvgLatencyMs = math.Round(out.AvgLatencyMs*10) / 10
	return out, nil
}

func (db *SocialDB) SummarizePublishLogCounts(days int) (total int, okCount int, errCount int, err error) {
	if db == nil || !db.ready {
		return 0, 0, 0, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	where := ""
	if days > 0 {
		since := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
		where = fmt.Sprintf("WHERE created_at >= %s", sqlQuote(since))
	}

	q := fmt.Sprintf(
		`SELECT COUNT(*) AS total,
		        COALESCE(SUM(CASE WHEN LOWER(status) = 'ok' THEN 1 ELSE 0 END), 0) AS okCount,
		        COALESCE(SUM(CASE WHEN LOWER(status) IN ('error', 'failed') THEN 1 ELSE 0 END), 0) AS errCount
		 FROM publish_logs
		 %s;`,
		where,
	)

	raw, err := db.queryJSON(q)
	if err != nil {
		return 0, 0, 0, err
	}
	var rows []struct {
		Total    int `json:"total"`
		OkCount  int `json:"okCount"`
		ErrCount int `json:"errCount"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return 0, 0, 0, err
	}
	if len(rows) == 0 {
		return 0, 0, 0, nil
	}
	return rows[0].Total, rows[0].OkCount, rows[0].ErrCount, nil
}

// --- Middleware & Route-to-Feature Mapping ---
