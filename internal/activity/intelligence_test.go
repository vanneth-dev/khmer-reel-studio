package activity

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
)

func newTestActivityMux(t *testing.T) (*http.ServeMux, *db.SocialDB, string) {
	t.Helper()
	root := t.TempDir()
	dbPath := filepath.Join(root, "studio", "studio.db")
	socialDB := db.NewSocialDB(dbPath)
	socialDB.InitActivitySchema()

	cfg := config.AppConfig{
		StudioRoot: root,
		DBPath:     dbPath,
	}
	h := NewHandler(cfg, socialDB)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, socialDB, root
}

func TestActivityIntelligenceEmptyDB(t *testing.T) {
	mux, _, _ := newTestActivityMux(t)

	req := httptest.NewRequest(http.MethodGet, "/api/activity/intelligence?days=30", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rawBody := rec.Body.String()
	// Ensure no slice serialized as null
	for _, key := range []string{
		`"dailyActivity":[]`,
		`"topFailingActions":[]`,
		`"slowestActions":[]`,
		`"recentPublishErrors":[]`,
	} {
		if !strings.Contains(rawBody, key) {
			t.Errorf("expected empty array %s in response, got: %s", key, rawBody)
		}
	}
	if strings.Contains(rawBody, `:null`) {
		t.Errorf("expected no null fields in JSON response, got: %s", rawBody)
	}

	var resp ActivityIntelligenceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !resp.OK {
		t.Fatalf("expected ok=true")
	}
	if resp.Status != "idle" {
		t.Fatalf("expected status=idle, got %q", resp.Status)
	}
	if resp.DBPath != "studio/studio.db" {
		t.Fatalf("expected sanitized dbPath studio/studio.db, got %q", resp.DBPath)
	}
	if resp.ReportFilePath != "studio/analytics/latest-logs-report.md" {
		t.Fatalf("unexpected reportFilePath: %q", resp.ReportFilePath)
	}
	if resp.ReportAPIPath != "/api/activity/report" {
		t.Fatalf("unexpected reportApiPath: %q", resp.ReportAPIPath)
	}
	if len(resp.ActorBreakdown) != 3 {
		t.Fatalf("expected 3 actorBreakdown slices, got %d", len(resp.ActorBreakdown))
	}
	if len(resp.StatusBreakdown) != 3 {
		t.Fatalf("expected 3 statusBreakdown slices, got %d", len(resp.StatusBreakdown))
	}
	if len(resp.EventTypeBreakdown) != 3 {
		t.Fatalf("expected 3 eventTypeBreakdown slices, got %d", len(resp.EventTypeBreakdown))
	}
	if resp.Insights == nil {
		t.Fatalf("expected non-nil insights slice")
	}
}

func TestActivityIntelligencePopulated(t *testing.T) {
	mux, socialDB, _ := newTestActivityMux(t)
	now := time.Now().UTC()

	// Seed activity_logs across actors, event types, statuses, and latencies
	entries := []db.ActivityLogEntry{
		// Failing slow endpoint (3 errors: 400, 500, 502 + 1 ok = 75% error rate)
		{Actor: "user", EventType: "api_call", Feature: "video", Action: "POST /api/video/render", Path: "/api/video/render", Method: "POST", StatusCode: 200, DurationMs: 1200, CreatedAt: now.Add(-3 * time.Hour).Format(time.RFC3339)},
		{Actor: "user", EventType: "api_call", Feature: "video", Action: "POST /api/video/render", Path: "/api/video/render", Method: "POST", StatusCode: 400, DurationMs: 1600, CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339)},
		{Actor: "ai_agent", EventType: "api_call", Feature: "video", Action: "POST /api/video/render", Path: "/api/video/render", Method: "POST", StatusCode: 500, DurationMs: 1800, CreatedAt: now.Add(-90 * time.Minute).Format(time.RFC3339)},
		{Actor: "ai_agent", EventType: "api_call", Feature: "video", Action: "POST /api/video/render", Path: "/api/video/render", Method: "POST", StatusCode: 502, DurationMs: 2000, CreatedAt: now.Add(-60 * time.Minute).Format(time.RFC3339)},

		// Secondary failing action (1 error of 2 = 50% error rate)
		{Actor: "ai_agent", EventType: "api_call", Feature: "research", Action: "GET /api/research/topics", Path: "/api/research/topics", Method: "GET", StatusCode: 200, DurationMs: 650, CreatedAt: now.Add(-50 * time.Minute).Format(time.RFC3339)},
		{Actor: "ai_agent", EventType: "api_call", Feature: "research", Action: "GET /api/research/topics", Path: "/api/research/topics", Method: "GET", StatusCode: 429, DurationMs: 750, CreatedAt: now.Add(-45 * time.Minute).Format(time.RFC3339)},

		// Page views and UI actions (duration_ms = 0, should not appear in slowestActions)
		{Actor: "user", EventType: "page_view", Feature: "overview", Action: "view_overview", Path: "/", Method: "UI", StatusCode: 200, DurationMs: 0, CreatedAt: now.Add(-40 * time.Minute).Format(time.RFC3339)},
		{Actor: "user", EventType: "ui_action", Feature: "overview", Action: "click_schedule", Path: "/", Method: "UI", StatusCode: 200, DurationMs: 0, CreatedAt: now.Add(-35 * time.Minute).Format(time.RFC3339)},
		{Actor: "system", EventType: "api_call", Feature: "automation", Action: "POST /api/automation/run", Path: "/api/automation/run", Method: "POST", StatusCode: 200, DurationMs: 120, CreatedAt: now.Add(-30 * time.Minute).Format(time.RFC3339)},
	}
	for _, e := range entries {
		if err := socialDB.InsertActivity(e); err != nil {
			t.Fatalf("insert activity failed: %v", err)
		}
	}

	// Seed publish_logs (1 ok, 2 errors)
	if err := socialDB.InsertLog(db.PublishLogEntry{
		Platform:        "facebook",
		Action:          "publish_reel",
		DestinationName: "Khmer Tech Page",
		Status:          "ok",
		Detail:          "Published successfully",
		CreatedAt:       now.Add(-20 * time.Minute).Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("insert publish ok log failed: %v", err)
	}
	if err := socialDB.InsertLog(db.PublishLogEntry{
		Platform:        "youtube",
		Action:          "upload_short",
		DestinationName: "Khmer Dev YT",
		Status:          "error",
		ErrorMessage:    "quotaExceeded on YouTube Data API",
		Detail:          "HTTP 403 quotaExceeded",
		CreatedAt:       now.Add(-15 * time.Minute).Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("insert publish error log 1 failed: %v", err)
	}
	if err := socialDB.InsertLog(db.PublishLogEntry{
		Platform:     "telegram",
		Action:       "publish_video",
		ProjectSlug:  "khmer-ai-news",
		Status:       "error",
		ErrorMessage: "timeout waiting for Telegram API",
		CreatedAt:    now.Add(-10 * time.Minute).Format(time.RFC3339),
	}); err != nil {
		t.Fatalf("insert publish error log 2 failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/activity/intelligence?days=30", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp ActivityIntelligenceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if resp.Overview.TotalEvents != 9 {
		t.Fatalf("expected 9 totalEvents, got %d", resp.Overview.TotalEvents)
	}
	if resp.Overview.TotalErrors != 4 {
		t.Fatalf("expected 4 totalErrors, got %d", resp.Overview.TotalErrors)
	}
	if resp.Overview.UserEvents != 4 || resp.Overview.AgentEvents != 4 || resp.Overview.SystemEvents != 1 {
		t.Fatalf("unexpected actor counts: user=%d agent=%d system=%d", resp.Overview.UserEvents, resp.Overview.AgentEvents, resp.Overview.SystemEvents)
	}
	if resp.Overview.APICalls != 7 || resp.Overview.PageViews != 1 || resp.Overview.UIActions != 1 {
		t.Fatalf("unexpected event type counts: api=%d page=%d ui=%d", resp.Overview.APICalls, resp.Overview.PageViews, resp.Overview.UIActions)
	}
	if resp.Overview.PublishTotal != 3 || resp.Overview.PublishOkCount != 1 || resp.Overview.PublishErrorCount != 2 {
		t.Fatalf("unexpected publish counts: total=%d ok=%d err=%d", resp.Overview.PublishTotal, resp.Overview.PublishOkCount, resp.Overview.PublishErrorCount)
	}
	if resp.ReliabilityScore >= 80 || resp.Status == "idle" || resp.Status == "healthy" {
		t.Fatalf("expected degraded reliability score & status, got score=%d status=%q", resp.ReliabilityScore, resp.Status)
	}

	// Verify topFailingActions ordering & lastStatusCode
	if len(resp.TopFailingActions) != 2 {
		t.Fatalf("expected 2 failing actions, got %d", len(resp.TopFailingActions))
	}
	if resp.TopFailingActions[0].Action != "POST /api/video/render" {
		t.Fatalf("expected top failing action POST /api/video/render, got %q", resp.TopFailingActions[0].Action)
	}
	if resp.TopFailingActions[0].ErrorCount != 3 || resp.TopFailingActions[0].LastStatusCode != 502 {
		t.Fatalf("unexpected top failing action stats: %+v", resp.TopFailingActions[0])
	}

	// Verify slowestActions ordering & exclusion of duration_ms == 0
	if len(resp.SlowestActions) != 3 {
		t.Fatalf("expected 3 timed actions, got %d", len(resp.SlowestActions))
	}
	if resp.SlowestActions[0].Action != "POST /api/video/render" || resp.SlowestActions[0].MaxLatencyMs != 2000 {
		t.Fatalf("unexpected slowest action: %+v", resp.SlowestActions[0])
	}
	if resp.SlowestActions[0].AvgLatencyMs < resp.SlowestActions[1].AvgLatencyMs {
		t.Fatalf("slowestActions not ordered DESC: %+v", resp.SlowestActions)
	}

	// Verify recentPublishErrors
	if len(resp.RecentPublishErrors) != 2 {
		t.Fatalf("expected 2 recent publish errors, got %d", len(resp.RecentPublishErrors))
	}
	if resp.RecentPublishErrors[0].Platform != "telegram" {
		t.Fatalf("expected latest publish error first (telegram), got %q", resp.RecentPublishErrors[0].Platform)
	}

	// Verify statusBreakdown counts (2xx=5, 4xx=2, 5xx=2)
	statusMap := make(map[string]int)
	for _, s := range resp.StatusBreakdown {
		statusMap[s.Key] = s.Count
	}
	if statusMap["2xx"] != 5 || statusMap["4xx"] != 2 || statusMap["5xx"] != 2 {
		t.Fatalf("unexpected statusBreakdown: %+v", resp.StatusBreakdown)
	}

	// Verify insights exist and are sorted high -> medium -> low
	if len(resp.Insights) < 4 {
		t.Fatalf("expected at least 4 insights, got %d", len(resp.Insights))
	}
	prevRank := -1
	for _, ins := range resp.Insights {
		rank := severityRank(ins.Severity)
		if rank < prevRank {
			t.Fatalf("insights not sorted high -> medium -> low: %+v", resp.Insights)
		}
		prevRank = rank
	}
}

func TestActivityReportFormatsAndSave(t *testing.T) {
	mux, socialDB, root := newTestActivityMux(t)

	_ = socialDB.InsertActivity(db.ActivityLogEntry{
		Actor:      "user",
		EventType:  "api_call",
		Feature:    "video",
		Action:     "POST /api/video/generate",
		Path:       "/api/video/generate",
		Method:     "POST",
		StatusCode: 500,
		DurationMs: 920,
	})

	// 1. GET format=json (default, save=0)
	req := httptest.NewRequest(http.MethodGet, "/api/activity/report?scope=all&days=30", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var jsonResp ActivityReportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &jsonResp); err != nil {
		t.Fatalf("unmarshal report json failed: %v", err)
	}
	if !jsonResp.OK || jsonResp.Saved || jsonResp.Scope != "all" || jsonResp.Days != 30 {
		t.Fatalf("unexpected json report metadata: %+v", jsonResp)
	}
	if jsonResp.ReportPath != "studio/analytics/latest-logs-report.md" {
		t.Fatalf("unexpected reportPath: %q", jsonResp.ReportPath)
	}
	if !strings.Contains(jsonResp.DirectPromptURL, "format=prompt") || !strings.Contains(jsonResp.DirectMarkdownURL, "format=markdown") {
		t.Fatalf("unexpected direct URLs: prompt=%q md=%q", jsonResp.DirectPromptURL, jsonResp.DirectMarkdownURL)
	}
	for _, section := range []string{
		"## Role",
		"## Objective",
		"## Live Telemetry Snapshot",
		"## Error Hotspots & Slowest Endpoints",
		"## Feature Adoption & Pruning Signals",
		"## Publish Audit Failures",
		"## Concrete Fix & Refactor Tasks",
		"## Output Format",
	} {
		if !strings.Contains(jsonResp.AIPrompt, section) {
			t.Errorf("expected aiPrompt to contain %q", section)
		}
	}

	// 2. GET format=markdown
	reqMd := httptest.NewRequest(http.MethodGet, "/api/activity/report?scope=errors&days=7&format=markdown", nil)
	recMd := httptest.NewRecorder()
	mux.ServeHTTP(recMd, reqMd)
	if recMd.Code != http.StatusOK {
		t.Fatalf("expected 200 for markdown, got %d", recMd.Code)
	}
	if ct := recMd.Header().Get("Content-Type"); !strings.Contains(ct, "text/markdown") {
		t.Fatalf("expected text/markdown content-type, got %q", ct)
	}
	if !strings.Contains(recMd.Body.String(), "## Top Failing Actions") {
		t.Fatalf("expected markdown report sections, got: %s", recMd.Body.String())
	}

	// 3. GET format=prompt
	reqPrompt := httptest.NewRequest(http.MethodGet, "/api/activity/report?scope=performance&days=14&format=prompt", nil)
	recPrompt := httptest.NewRecorder()
	mux.ServeHTTP(recPrompt, reqPrompt)
	if recPrompt.Code != http.StatusOK {
		t.Fatalf("expected 200 for prompt, got %d", recPrompt.Code)
	}
	if ct := recPrompt.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Fatalf("expected text/plain content-type, got %q", ct)
	}
	if !strings.Contains(recPrompt.Body.String(), "## Role") {
		t.Fatalf("expected AI prompt text, got: %s", recPrompt.Body.String())
	}

	// 4. GET save=1
	reqSave := httptest.NewRequest(http.MethodGet, "/api/activity/report?scope=usage&days=30&save=1", nil)
	recSave := httptest.NewRecorder()
	mux.ServeHTTP(recSave, reqSave)
	if recSave.Code != http.StatusOK {
		t.Fatalf("expected 200 for save=1, got %d", recSave.Code)
	}
	var saveResp ActivityReportResponse
	if err := json.Unmarshal(recSave.Body.Bytes(), &saveResp); err != nil {
		t.Fatalf("unmarshal save=1 failed: %v", err)
	}
	if !saveResp.Saved {
		t.Fatalf("expected saved=true for save=1")
	}

	savedFile := filepath.Join(root, "studio", "analytics", "latest-logs-report.md")
	data, err := os.ReadFile(savedFile)
	if err != nil {
		t.Fatalf("expected saved report file at %s: %v", savedFile, err)
	}
	if !strings.Contains(string(data), "## Ready-to-Paste AI Debug & Optimization Prompt") {
		t.Fatalf("saved file missing combined AI prompt section")
	}

	// 5. POST /api/activity/report/save
	postBody := bytes.NewBufferString(`{"scope":"publish","days":0}`)
	reqPost := httptest.NewRequest(http.MethodPost, "/api/activity/report/save", postBody)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, reqPost)
	if recPost.Code != http.StatusOK {
		t.Fatalf("expected 200 for POST save, got %d: %s", recPost.Code, recPost.Body.String())
	}
	var postResp ActivityReportResponse
	if err := json.Unmarshal(recPost.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("unmarshal POST save failed: %v", err)
	}
	if !postResp.Saved || postResp.Scope != "publish" || postResp.Days != 0 {
		t.Fatalf("unexpected POST save response: %+v", postResp)
	}
	data2, err := os.ReadFile(savedFile)
	if err != nil {
		t.Fatalf("failed reading saved file after POST: %v", err)
	}
	if !strings.Contains(string(data2), "All Time") {
		t.Fatalf("expected saved file to reflect days=0 (All Time)")
	}
}

func TestActivityPrivacySanitization(t *testing.T) {
	mux, socialDB, root := newTestActivityMux(t)

	_ = socialDB.InsertActivity(db.ActivityLogEntry{
		Actor:      "ai_agent",
		EventType:  "api_call",
		Feature:    "video",
		Action:     "POST /Users/secretdev/video?api_key=my_secret_12345",
		Path:       "/Users/secretdev/studio/render?token=EAAG1234567890abcdef",
		Method:     "POST",
		StatusCode: 500,
		DurationMs: 850,
	})
	_ = socialDB.InsertLog(db.PublishLogEntry{
		Platform:        "facebook",
		Action:          "publish_reel",
		DestinationName: `C:\Users\bob\page`,
		Status:          "error",
		ErrorMessage:    "Failed auth: Bearer superSecretBearerToken999 at /Users/secretdev/file.mp4",
		Detail:          "client_secret=topsecretvalue999 /home/alice/creds sk-abcdefghijklmno",
	})

	// Check intelligence endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/activity/intelligence?days=30", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Check report + save
	reqRep := httptest.NewRequest(http.MethodGet, "/api/activity/report?scope=all&days=30&save=1", nil)
	recRep := httptest.NewRecorder()
	mux.ServeHTTP(recRep, reqRep)
	if recRep.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recRep.Code)
	}

	savedBytes, err := os.ReadFile(filepath.Join(root, "studio", "analytics", "latest-logs-report.md"))
	if err != nil {
		t.Fatalf("expected saved report file: %v", err)
	}

	corpus := rec.Body.String() + "\n" + recRep.Body.String() + "\n" + string(savedBytes)
	forbidden := []string{
		"/Users/secretdev",
		"/home/alice",
		`C:\Users\bob`,
		"superSecretBearerToken999",
		"my_secret_12345",
		"EAAG1234567890abcdef",
		"topsecretvalue999",
		"sk-abcdefghijklmno",
		root,
	}
	for _, secret := range forbidden {
		if strings.Contains(corpus, secret) {
			t.Errorf("privacy leak detected: found %q in output", secret)
		}
	}
}

func TestActivityEndpointsSanitizeDBPath(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "studio", "studio.db")
	socialDB := db.NewSocialDB(dbPath)
	socialDB.InitActivitySchema()

	cfg := config.AppConfig{
		StudioRoot: "/Users/personaluser/khmer-reel-studio",
		DBPath:     "/Users/personaluser/khmer-reel-studio/studio/studio.db",
	}
	h := NewHandler(cfg, socialDB)
	mux := http.NewServeMux()
	h.Register(mux)

	endpoints := []string{
		"/api/activity?days=30",
		"/api/activity/summary?days=30",
		"/api/audit-logs",
		"/api/publish/logs",
	}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", ep, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if strings.Contains(body, "/Users/") {
			t.Errorf("%s leaked personal home path: %s", ep, body)
		}
		var payload struct {
			DBPath string `json:"dbPath"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s invalid JSON: %v", ep, err)
		}
		if payload.DBPath != "studio/studio.db" {
			t.Errorf("%s expected dbPath=studio/studio.db, got %q", ep, payload.DBPath)
		}
	}
}

func TestMapPathToFeature(t *testing.T) {
	cases := map[string]string{
		"/api/tts/generate":       "voice",
		"/api/news/auto-post":     "automation",
		"/api/gemini-auth/status": "accounts",
		"/api/settings/providers": "settings",
		"/api/settings":           "settings",
		"/api/unknown/something":  "other",
	}
	for path, want := range cases {
		if got := mapPathToFeature(path); got != want {
			t.Errorf("mapPathToFeature(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestExtractResponseErrorMessage(t *testing.T) {
	got := extractResponseErrorMessage([]byte(`{"error":"Gemini API quota exceeded (429)"}`), "/Users/dev/project")
	if got != "Gemini API quota exceeded (429)" {
		t.Fatalf("unexpected error extraction: %q", got)
	}
	sanitized := extractResponseErrorMessage([]byte(`{"message":"missing file /Users/dev/project/studio/foo.db"}`), "/Users/dev/project")
	if strings.Contains(sanitized, "/Users/dev/project") {
		t.Fatalf("expected studioRoot sanitized, got %q", sanitized)
	}
}
