package hub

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
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/projects"
)

func newTestIntelligenceMux(t *testing.T, studioRoot string, socialDB *db.SocialDB) *http.ServeMux {
	t.Helper()
	cfg := config.AppConfig{
		StudioRoot: studioRoot,
		MemoryPath: filepath.Join(studioRoot, "memory.json"),
	}
	projHandler := projects.NewHandler(filepath.Join(studioRoot, "studio", "projects"))
	h := NewHandler(cfg, socialDB, nil, projHandler, nil, nil, nil, nil, &http.Client{Timeout: 5 * time.Second})
	mux := http.NewServeMux()
	h.Register(mux)
	return mux
}

func TestSystemIntelligenceEmptyStudioAndNonNilSlices(t *testing.T) {
	tmp := t.TempDir()
	socialDB := db.NewSocialDB(filepath.Join(tmp, "studio.db"))
	if !socialDB.Ready() {
		t.Skip("sqlite3 unavailable in test environment")
	}
	defer socialDB.Close()
	socialDB.InitHubSchema()
	socialDB.InitActivitySchema()
	socialDB.InitResearchSchema()

	mux := newTestIntelligenceMux(t, tmp, socialDB)

	req := httptest.NewRequest(http.MethodGet, "/api/analytics/intelligence", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	rawBody := rec.Body.String()
	if strings.Contains(rawBody, "/Users/") {
		t.Fatalf("privacy leak: response contains /Users/ personal path")
	}

	// Verify every top-level slice is a non-nil JSON array (not null)
	var rawMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rawMap); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	sliceKeys := []string{
		"dailyActivity",
		"platformBreakdown",
		"featureUsage",
		"pipelineNodes",
		"skills",
		"skillDependencies",
		"insights",
	}
	for _, k := range sliceKeys {
		v, exists := rawMap[k]
		if !exists {
			t.Fatalf("missing required key %q", k)
		}
		if _, ok := v.([]any); !ok {
			t.Fatalf("key %q must be JSON array [], got %T (%v)", k, v, v)
		}
	}
	autoMap, ok := rawMap["automation"].(map[string]any)
	if !ok {
		t.Fatalf("expected automation object")
	}
	if _, ok := autoMap["recentErrors"].([]any); !ok {
		t.Fatalf("automation.recentErrors must be JSON array [], got %T", autoMap["recentErrors"])
	}

	var resp SystemIntelligenceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !resp.OK {
		t.Fatalf("expected ok=true")
	}
	if resp.Days != 30 || resp.Platform != "all" {
		t.Fatalf("unexpected defaults: days=%d platform=%q", resp.Days, resp.Platform)
	}
	if resp.ReportFilePath != "studio/analytics/latest-report.md" {
		t.Fatalf("unexpected reportFilePath: %q", resp.ReportFilePath)
	}
	if resp.ReportApiPath != "/api/analytics/report?scope=all&format=prompt&days=30" {
		t.Fatalf("unexpected reportApiPath: %q", resp.ReportApiPath)
	}

	wantStages := []string{"research", "skills", "studio", "projects", "publish", "analytics"}
	if len(resp.PipelineNodes) != len(wantStages) {
		t.Fatalf("expected %d pipelineNodes, got %d", len(wantStages), len(resp.PipelineNodes))
	}
	for i, id := range wantStages {
		if resp.PipelineNodes[i].ID != id || resp.PipelineNodes[i].Stage != i+1 {
			t.Fatalf("stage %d mismatch: got id=%q stage=%d", i, resp.PipelineNodes[i].ID, resp.PipelineNodes[i].Stage)
		}
	}

	// Ensure skillDependencies omits raw Path
	if depsArr, ok := rawMap["skillDependencies"].([]any); ok {
		for _, item := range depsArr {
			if depObj, ok := item.(map[string]any); ok {
				if _, hasPath := depObj["path"]; hasPath {
					t.Fatalf("skillDependencies must not expose raw path field")
				}
			}
		}
	}
}

func TestSystemIntelligencePopulatedStudioAndReports(t *testing.T) {
	tmp := t.TempDir()

	// 1. Seed skills directory
	videoSkillDir := filepath.Join(tmp, "skills", "khmer-video")
	if err := os.MkdirAll(filepath.Join(videoSkillDir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	videoSkillMD := strings.Join([]string{
		"---",
		"name: khmer-video",
		"description: End-to-end Khmer vertical video production workflow.",
		"---",
		"# Khmer Video Skill",
		"Line 1", "Line 2", "Line 3", "Line 4", "Line 5",
		"Line 6", "Line 7", "Line 8", "Line 9", "Line 10",
		"Line 11", "Line 12", "Line 13", "Line 14", "Line 15",
		"Line 16", "Line 17", "Line 18", "Line 19", "Line 20",
	}, "\n")
	if err := os.WriteFile(filepath.Join(videoSkillDir, "SKILL.md"), []byte(videoSkillMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(videoSkillDir, "references", "workflow.md"), []byte("# Workflow\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(videoSkillDir, "references", "qa.py"), []byte("print('ok')\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	promptSkillDir := filepath.Join(tmp, "skills", "prompt-improver")
	if err := os.MkdirAll(promptSkillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(promptSkillDir, "SKILL.md"), []byte("---\nname: prompt-improver\ndescription: Improve prompts.\n---\n# Prompt Improver\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 2. Seed memory.json
	memJSON := `{
		"autoApply": true,
		"preferredVoice": "Charon",
		"learnedRules": [
			{"id":"r1","category":"style","rule":"Keep spoken Khmer warm","enabled":true},
			{"id":"r2","category":"pacing","rule":"Short pauses","enabled":false}
		],
		"pronunciationFixes": [
			{"id":"p1","find":"API","replace":"អេភីអាយ","enabled":true}
		],
		"runs": [
			{"id":"run1","voice":"Charon","rating":"good"},
			{"id":"run2","voice":"Charon","rating":"bad"},
			{"id":"run3","voice":"Charon","rating":"bad"}
		]
	}`
	if err := os.WriteFile(filepath.Join(tmp, "memory.json"), []byte(memJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// 3. Seed studio/projects (1 rendered, 1 unrendered)
	renderedOut := filepath.Join(tmp, "studio", "projects", "reel-one", "output")
	if err := os.MkdirAll(renderedOut, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(renderedOut, "final.mp4"), []byte("fake-mp4"), 0o644); err != nil {
		t.Fatal(err)
	}
	draftDir := filepath.Join(tmp, "studio", "projects", "reel-draft")
	if err := os.MkdirAll(draftDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(draftDir, "storyboard.json"), []byte(`{"scenes":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// 4. Seed SQLite
	socialDB := db.NewSocialDB(filepath.Join(tmp, "studio.db"))
	if !socialDB.Ready() {
		t.Skip("sqlite3 unavailable in test environment")
	}
	defer socialDB.Close()
	socialDB.InitHubSchema()
	socialDB.InitActivitySchema()
	socialDB.InitResearchSchema()

	now := time.Now().UTC()
	day1 := now.AddDate(0, 0, -2).Format(time.RFC3339)
	day2 := now.AddDate(0, 0, -1).Format(time.RFC3339)

	activities := []db.ActivityLogEntry{
		{Actor: "user", EventType: "api_call", Feature: "video", Action: "render", StatusCode: 200, DurationMs: 120, CreatedAt: day1},
		{Actor: "ai_agent", EventType: "api_call", Feature: "video", Action: "render", StatusCode: 500, DurationMs: 480, CreatedAt: day1},
		{Actor: "user", EventType: "api_call", Feature: "publish", Action: "create", StatusCode: 500, DurationMs: 300, CreatedAt: day2},
		{Actor: "user", EventType: "api_call", Feature: "publish", Action: "create", StatusCode: 502, DurationMs: 200, CreatedAt: day2},
		{Actor: "user", EventType: "page_view", Feature: "analytics", Action: "view", StatusCode: 200, DurationMs: 50, CreatedAt: day2},
	}
	for _, a := range activities {
		if err := socialDB.InsertActivity(a); err != nil {
			t.Fatalf("InsertActivity: %v", err)
		}
	}

	// Verify DB helpers directly
	daily, err := socialDB.SummarizeDailyActivity(30)
	if err != nil {
		t.Fatalf("SummarizeDailyActivity: %v", err)
	}
	if len(daily) != 2 {
		t.Fatalf("expected 2 daily activity buckets, got %d", len(daily))
	}
	if daily[0].Date > daily[1].Date {
		t.Fatalf("expected ASC date ordering, got %s then %s", daily[0].Date, daily[1].Date)
	}
	avgLat, totEv, errCnt, uEv, aEv, err := socialDB.GetActivityAverages(30)
	if err != nil {
		t.Fatalf("GetActivityAverages: %v", err)
	}
	if totEv != 5 || errCnt != 3 || uEv != 4 || aEv != 1 || avgLat != 230 {
		t.Fatalf("unexpected activity averages: lat=%.2f tot=%d err=%d u=%d a=%d", avgLat, totEv, errCnt, uEv, aEv)
	}

	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID: "dest_yt", Platform: "youtube", Name: "Khmer Tech YT", AccountIdentifier: "UC123", Enabled: true, Status: "connected",
	}); err != nil {
		t.Fatal(err)
	}
	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID: "dest_fb", Platform: "facebook", Name: "Khmer Tech FB", AccountIdentifier: "12345", Enabled: true, Status: "error",
		LastError:     "failed reading /Users/alice/private/token.json with Bearer sk-secret1234567890",
		LastCheckedAt: day2,
	}); err != nil {
		t.Fatal(err)
	}

	camp := db.PublishCampaign{
		ID: "cmp_1", ProjectSlug: "reel-one", Title: "AI Agent Guide", Timezone: "Asia/Phnom_Penh", ApprovalStatus: "approved", Status: "partial_failed",
	}
	jobs := []db.CampaignJob{
		{ID: "j1", CampaignID: "cmp_1", DestinationID: "dest_yt", Platform: "youtube", DestinationName: "Khmer Tech YT", IdempotencyKey: "k1", Status: "published"},
		{ID: "j2", CampaignID: "cmp_1", DestinationID: "dest_fb", Platform: "facebook", DestinationName: "Khmer Tech FB", IdempotencyKey: "k2", Status: "failed", ErrorMessage: "expired token at /Users/bob/creds"},
		{ID: "j3", CampaignID: "cmp_1", DestinationID: "dest_yt", Platform: "youtube", DestinationName: "Khmer Tech YT", IdempotencyKey: "k3", Status: "queued"},
	}
	if err := socialDB.CreateCampaignWithJobs(camp, jobs); err != nil {
		t.Fatal(err)
	}

	if err := socialDB.InsertAutomationRun(db.AutomationRun{
		RunType: "video_pipeline", Topic: "Docker AI", Status: "error", ErrorMessage: "ffmpeg failed in /Users/charlie/work",
	}); err != nil {
		t.Fatal(err)
	}
	if err := socialDB.InsertAutomationRun(db.AutomationRun{
		RunType: "analytics_sync", Topic: "Synced", Status: "ok",
	}); err != nil {
		t.Fatal(err)
	}

	snaps := []db.AnalyticsSnapshot{
		{DestinationID: "dest_yt", Platform: "youtube", AccountName: "Khmer Tech YT", RemotePostID: "v1", Title: "Claude AI tool for developers", Views: 2000, Likes: 150, Comments: 30, Shares: 20, Reach: 1800},
		{DestinationID: "dest_fb", Platform: "facebook", AccountName: "Khmer Tech FB", RemotePostID: "f1", Title: "Docker deployment tips", Views: 1000, Likes: 40, Comments: 10, Shares: 10, Reach: 900},
	}
	if err := socialDB.UpsertAnalyticsSnapshots(snaps); err != nil {
		t.Fatal(err)
	}

	mux := newTestIntelligenceMux(t, tmp, socialDB)

	// Call GET /api/analytics/intelligence
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/analytics/intelligence?days=30&platform=all", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("intelligence status %d: %s", rec.Code, rec.Body.String())
	}
	bodyStr := rec.Body.String()
	if strings.Contains(bodyStr, "/Users/") || strings.Contains(bodyStr, "sk-secret1234567890") {
		t.Fatalf("privacy leak in intelligence payload: %s", bodyStr)
	}

	var intel SystemIntelligenceResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &intel); err != nil {
		t.Fatalf("unmarshal intelligence: %v", err)
	}

	if intel.Summary.TotalViews != 3000 || intel.Summary.TrackedPosts != 2 {
		t.Fatalf("unexpected content summary: %+v", intel.Summary)
	}
	if intel.Summary.ConnectedChannels != 2 || intel.Summary.HealthyChannels != 1 {
		t.Fatalf("unexpected channels: connected=%d healthy=%d", intel.Summary.ConnectedChannels, intel.Summary.HealthyChannels)
	}
	if intel.Summary.TotalProjects != 2 || intel.Summary.RenderedProjects != 1 {
		t.Fatalf("unexpected projects: total=%d rendered=%d", intel.Summary.TotalProjects, intel.Summary.RenderedProjects)
	}
	if intel.Summary.PublishedJobs != 1 || intel.Summary.FailedJobs != 1 || intel.Summary.QueuedJobs != 1 || intel.Summary.PublishSuccessRate != 50.0 {
		t.Fatalf("unexpected publish stats: %+v", intel.Summary)
	}
	if intel.Summary.SkillsCount != 2 {
		t.Fatalf("expected 2 skills, got %d", intel.Summary.SkillsCount)
	}
	if intel.Skills[0].ID != "khmer-video" || intel.Skills[0].ModuleCount != 3 {
		t.Fatalf("unexpected khmer-video skill: %+v", intel.Skills[0])
	}
	if intel.MemoryHealth.EnabledRules != 1 || intel.MemoryHealth.TotalRules != 2 || intel.MemoryHealth.TotalRuns != 3 || intel.MemoryHealth.GoodRate != 33.3 {
		t.Fatalf("unexpected memory health: %+v", intel.MemoryHealth)
	}
	if len(intel.Automation.RecentErrors) < 3 {
		t.Fatalf("expected >=3 sanitized recent errors, got %d", len(intel.Automation.RecentErrors))
	}
	if len(intel.Insights) == 0 || intel.Insights[0].Severity != "high" {
		t.Fatalf("expected high severity insight first, got %+v", intel.Insights)
	}

	// Test GET /api/analytics/report?format=json&save=1
	recJSON := httptest.NewRecorder()
	mux.ServeHTTP(recJSON, httptest.NewRequest(http.MethodGet, "/api/analytics/report?scope=all&format=json&days=30&save=1", nil))
	if recJSON.Code != http.StatusOK {
		t.Fatalf("report json status %d: %s", recJSON.Code, recJSON.Body.String())
	}
	if strings.Contains(recJSON.Body.String(), "/Users/") || strings.Contains(recJSON.Body.String(), "sk-secret1234567890") {
		t.Fatalf("privacy leak in report JSON")
	}
	var repResp AnalyticsReportResponse
	if err := json.Unmarshal(recJSON.Body.Bytes(), &repResp); err != nil {
		t.Fatalf("unmarshal report json: %v", err)
	}
	if !repResp.OK || !repResp.Saved || repResp.ReportPath != "studio/analytics/latest-report.md" {
		t.Fatalf("unexpected report response metadata: %+v", repResp)
	}
	savedFile := filepath.Join(tmp, "studio", "analytics", "latest-report.md")
	savedBytes, err := os.ReadFile(savedFile)
	if err != nil {
		t.Fatalf("expected latest-report.md to be written: %v", err)
	}
	if strings.Contains(string(savedBytes), "/Users/") || strings.Contains(string(savedBytes), "sk-secret1234567890") {
		t.Fatalf("privacy leak in saved latest-report.md")
	}

	// Test GET /api/analytics/report?format=markdown
	recMD := httptest.NewRecorder()
	mux.ServeHTTP(recMD, httptest.NewRequest(http.MethodGet, "/api/analytics/report?scope=system&format=markdown&days=14", nil))
	if recMD.Code != http.StatusOK {
		t.Fatalf("report markdown status %d", recMD.Code)
	}
	if ct := recMD.Header().Get("Content-Type"); !strings.Contains(ct, "text/markdown") {
		t.Fatalf("expected text/markdown content-type, got %q", ct)
	}
	if !strings.Contains(recMD.Body.String(), "## System Telemetry") || strings.Contains(recMD.Body.String(), "/Users/") {
		t.Fatalf("unexpected markdown report content")
	}

	// Test GET /api/analytics/report?format=prompt
	recPrompt := httptest.NewRecorder()
	mux.ServeHTTP(recPrompt, httptest.NewRequest(http.MethodGet, "/api/analytics/report?scope=skills&format=prompt&days=30", nil))
	if recPrompt.Code != http.StatusOK {
		t.Fatalf("report prompt status %d", recPrompt.Code)
	}
	if ct := recPrompt.Header().Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Fatalf("expected text/plain content-type, got %q", ct)
	}
	promptStr := recPrompt.Body.String()
	for _, heading := range []string{"## Role", "## Objective", "## Live Analytics Snapshot", "## Detected Issues & Bottlenecks", "## Concrete Tasks", "## Output Format"} {
		if !strings.Contains(promptStr, heading) {
			t.Fatalf("prompt missing heading %q", heading)
		}
	}
	if strings.Contains(promptStr, "/Users/") {
		t.Fatalf("privacy leak in prompt output")
	}

	// Test POST /api/analytics/report/save
	postBody := bytes.NewBufferString(`{"scope":"content","days":7,"platform":"youtube"}`)
	recPost := httptest.NewRecorder()
	mux.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/api/analytics/report/save", postBody))
	if recPost.Code != http.StatusOK {
		t.Fatalf("POST report/save status %d: %s", recPost.Code, recPost.Body.String())
	}
	var saveResp AnalyticsReportResponse
	if err := json.Unmarshal(recPost.Body.Bytes(), &saveResp); err != nil {
		t.Fatalf("unmarshal POST save resp: %v", err)
	}
	if !saveResp.OK || !saveResp.Saved || saveResp.Scope != "content" || saveResp.Days != 7 || saveResp.Platform != "youtube" {
		t.Fatalf("unexpected POST save response: %+v", saveResp)
	}
}

func TestProjectsStageErrorRateScoring(t *testing.T) {
	// High volume with <1% error rate (9 errors / 2764 events, 26/26 MP4s ready) -> healthy (>=80)
	nodes := buildPipelineNodes(
		5, 2, 5, 5, 0,
		MemoryHealthStat{},
		26, 26,
		10, 0, 0, 100.0,
		2, 2, 10, 5, 5.0,
		map[string]db.FeatureUsageStat{
			"projects": {Feature: "projects", TotalEvents: 2764, ErrorCount: 9},
		},
	)
	var projNode *PipelineNodeStat
	for i := range nodes {
		if nodes[i].ID == "projects" {
			projNode = &nodes[i]
			break
		}
	}
	if projNode == nil {
		t.Fatal("missing projects pipeline node")
	}
	if projNode.Status != "healthy" || projNode.HealthScore < 80 {
		t.Fatalf("expected healthy (>=80) for <1%% error rate, got status=%q score=%d", projNode.Status, projNode.HealthScore)
	}

	// High error rate (>=25%) -> critical (<55)
	nodesHighErr := buildPipelineNodes(
		5, 2, 5, 5, 0,
		MemoryHealthStat{},
		26, 26,
		10, 0, 0, 100.0,
		2, 2, 10, 5, 5.0,
		map[string]db.FeatureUsageStat{
			"projects": {Feature: "projects", TotalEvents: 20, ErrorCount: 6},
		},
	)
	for _, n := range nodesHighErr {
		if n.ID == "projects" {
			if n.Status != "critical" || n.HealthScore >= 55 {
				t.Fatalf("expected critical (<55) for 30%% error rate, got status=%q score=%d", n.Status, n.HealthScore)
			}
		}
	}
}

func TestNeedsVoiceMemoryAttention(t *testing.T) {
	// 1. 27 total runs (2 old bad, 0 good, 25 unrated) + 10 newer enabled rules + autoApply: true -> false
	runs1 := make([]memory.GenerationRun, 0, 27)
	runs1 = append(runs1,
		memory.GenerationRun{ID: "bad1", Rating: "bad", CreatedAt: "2026-03-01 10:00"},
		memory.GenerationRun{ID: "bad2", Rating: "bad", CreatedAt: "2026-03-02 14:30:00"},
	)
	for i := 0; i < 25; i++ {
		runs1 = append(runs1, memory.GenerationRun{ID: "unrated", Rating: "", CreatedAt: "2026-03-10 09:00"})
	}
	rules1 := make([]memory.LearnedRule, 0, 10)
	for i := 0; i < 10; i++ {
		rules1 = append(rules1, memory.LearnedRule{ID: "r", Enabled: true, CreatedAt: "2026-03-12T08:00:00Z"})
	}
	stat1 := computeMemoryHealth(memory.AgentMemoryData{
		AutoApply:    true,
		LearnedRules: rules1,
		Runs:         runs1,
	})
	if !stat1.rulesAddressedRecentBad {
		t.Fatalf("expected rulesAddressedRecentBad=true when newer enabled rules exist after old bad runs")
	}
	if needsVoiceMemoryAttention(stat1) {
		t.Fatalf("expected needsVoiceMemoryAttention=false when old bad runs were addressed by newer enabled rules")
	}

	// 2. 3+ rated runs with <70% good and a newer bad run after rules -> true
	stat2 := computeMemoryHealth(memory.AgentMemoryData{
		AutoApply: true,
		LearnedRules: []memory.LearnedRule{
			{ID: "r1", Enabled: true, CreatedAt: "2026-03-01 10:00"},
			{ID: "r2", Enabled: true, CreatedAt: "2026-03-01 10:05"},
			{ID: "r3", Enabled: true, CreatedAt: "2026-03-01 10:10"},
		},
		Runs: []memory.GenerationRun{
			{ID: "g1", Rating: "good", CreatedAt: "2026-03-02 10:00"},
			{ID: "b1", Rating: "bad", CreatedAt: "2026-03-03 10:00"},
			{ID: "b2", Rating: "bad", CreatedAt: "2026-03-05 15:00"},
		},
	})
	if stat2.rulesAddressedRecentBad {
		t.Fatalf("expected rulesAddressedRecentBad=false when bad run is newer than enabled rules")
	}
	if !needsVoiceMemoryAttention(stat2) {
		t.Fatalf("expected needsVoiceMemoryAttention=true for 33.3%% good rate with newer bad run")
	}

	// 3. 2 bad runs with 0 enabled rules -> true
	stat3 := computeMemoryHealth(memory.AgentMemoryData{
		AutoApply:    true,
		LearnedRules: []memory.LearnedRule{},
		Runs: []memory.GenerationRun{
			{ID: "b1", Rating: "bad", CreatedAt: "2026-03-01 10:00"},
			{ID: "b2", Rating: "bad", CreatedAt: "2026-03-02 10:00"},
		},
	})
	if !needsVoiceMemoryAttention(stat3) {
		t.Fatalf("expected needsVoiceMemoryAttention=true for 2 bad runs with 0 enabled rules")
	}
}
