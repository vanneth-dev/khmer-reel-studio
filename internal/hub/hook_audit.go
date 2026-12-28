package hub

import (
	"encoding/csv"
	"encoding/json"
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

var defaultHookKeywords = []string{
	"claude", "gemini", "chatgpt", "gpt", "ai", "github", "git", "docker",
	"python", "go", "golang", "c++", "api", "sql", "redis", "react", "nextjs",
	"linux", "free", "tool", "skill", "agent", "automation", "khqr",
	"youtube", "tiktok", "reels",
}

var hookTokenSplitRe = regexp.MustCompile(`[\s។៕,;:!?()\[\]"']+`)

const starterWinningHooksMD = `# My Winning Hooks (Data-Backed Rules)

> Auto-synced from Khmer Reel Studio Analytics & studio/analytics/my-reels.csv.
> Always check these rules before drafting new hooks in khmer-video.

## Active Rules
1. Lead with a concrete tool name, bug, or specific outcome in the first 1.5 seconds.
2. Follow the 8-Beat Retention Formula (Hook -> Promise -> Value 1 -> Open Loop 1 -> Value 2 -> Open Loop 2 -> Value 3 -> Single CTA).
3. Never ask for likes/comments/follows before delivering Value 1-3.
4. Run the Humanizer pass to remove AI fluff and stiff textbook Khmer before TTS.

## Watchlist / Hypotheses to Test
- Test optimal hook length (<=12 vs 13-16 words) once 15+ videos are logged.
- Track median lift when naming an AI model/tool in the opening line vs. generic tech hooks.
`

type HookRow struct {
	Hook     string `json:"hook"`
	Views    int64  `json:"views"`
	Likes    int64  `json:"likes"`
	Saves    int64  `json:"saves"`
	Shares   int64  `json:"shares"`
	Platform string `json:"platform"`
	Style    string `json:"style"`
	Date     string `json:"date"`
	Words    int    `json:"words"`
	Source   string `json:"source"` // "csv" | "sqlite"
}

type HookLengthBucket struct {
	Label       string  `json:"label"`
	Count       int     `json:"count"`
	MedianViews float64 `json:"medianViews"`
	VsOverall   float64 `json:"vsOverall"`
}

type HookKeywordLift struct {
	Keyword       string  `json:"keyword"`
	WithCount     int     `json:"withCount"`
	MedianWith    float64 `json:"medianWith"`
	WithoutCount  int     `json:"withoutCount"`
	MedianWithout float64 `json:"medianWithout"`
	Lift          float64 `json:"lift"`
}

type HookGroupStat struct {
	Name        string  `json:"name"`
	Count       int     `json:"count"`
	MedianViews float64 `json:"medianViews"`
}

type HookAuditResponse struct {
	OK            bool               `json:"ok"`
	AuditedAt     string             `json:"auditedAt"`
	TotalVideos   int                `json:"totalVideos"`
	MedianViews   float64            `json:"medianViews"`
	MeanViews     float64            `json:"meanViews"`
	LengthBuckets []HookLengthBucket `json:"lengthBuckets"`
	KeywordLifts  []HookKeywordLift  `json:"keywordLifts"`
	PlatformStats []HookGroupStat    `json:"platformStats"`
	TopHooks      []HookRow          `json:"topHooks"`
	BottomHooks   []HookRow          `json:"bottomHooks"`
	RulesMarkdown string             `json:"rulesMarkdown"`
	CsvPath       string             `json:"csvPath"`
	RulesPath     string             `json:"rulesPath"`
}

func (h *Handler) analyticsPaths() (dirPath, csvPath, rulesPath string) {
	dirPath = filepath.Join(h.cfg.StudioRoot, "studio", "analytics")
	csvPath = filepath.Join(dirPath, "my-reels.csv")
	rulesPath = filepath.Join(dirPath, "my-winning-hooks.md")
	return dirPath, csvPath, rulesPath
}

func (h *Handler) ensureAnalyticsFiles() (csvPath, rulesPath string, err error) {
	dirPath, csvPath, rulesPath := h.analyticsPaths()
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return csvPath, rulesPath, err
	}
	if _, err := os.Stat(rulesPath); os.IsNotExist(err) {
		_ = os.WriteFile(rulesPath, []byte(starterWinningHooksMD), 0o644)
	}
	if _, err := os.Stat(csvPath); os.IsNotExist(err) {
		_ = os.WriteFile(csvPath, []byte("hook,views,likes,saves,shares,platform,style,date\n"), 0o644)
	}
	return csvPath, rulesPath, nil
}

func countHookWords(s string) int {
	parts := hookTokenSplitRe.Split(strings.TrimSpace(s), -1)
	n := 0
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
}

func parseHookInt(s string) int64 {
	cleaned := strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if cleaned == "" {
		return 0
	}
	if v, err := strconv.ParseInt(cleaned, 10, 64); err == nil {
		return v
	}
	if f, err := strconv.ParseFloat(cleaned, 64); err == nil {
		return int64(math.Round(f))
	}
	return 0
}

func readHooksCSV(csvPath string) ([]HookRow, error) {
	f, err := os.Open(csvPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil || len(records) < 2 {
		return nil, nil
	}

	colIdx := map[string]int{}
	for i, h := range records[0] {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		colIdx[key] = i
	}
	hookCol, hasHook := colIdx["hook"]
	viewsCol, hasViews := colIdx["views"]
	if !hasHook || !hasViews {
		return nil, nil
	}

	get := func(rec []string, key string) string {
		idx, ok := colIdx[key]
		if !ok || idx >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[idx])
	}

	out := make([]HookRow, 0, len(records)-1)
	for _, rec := range records[1:] {
		if hookCol >= len(rec) || viewsCol >= len(rec) {
			continue
		}
		hook := strings.TrimSpace(rec[hookCol])
		if hook == "" {
			continue
		}
		out = append(out, HookRow{
			Hook:     hook,
			Views:    parseHookInt(rec[viewsCol]),
			Likes:    parseHookInt(get(rec, "likes")),
			Saves:    parseHookInt(get(rec, "saves")),
			Shares:   parseHookInt(get(rec, "shares")),
			Platform: strings.ToLower(get(rec, "platform")),
			Style:    get(rec, "style"),
			Date:     get(rec, "date"),
			Words:    countHookWords(hook),
			Source:   "csv",
		})
	}
	return out, nil
}

func writeHooksCSV(csvPath string, rows []HookRow) error {
	f, err := os.Create(csvPath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write([]string{"hook", "views", "likes", "saves", "shares", "platform", "style", "date"}); err != nil {
		return err
	}
	for _, row := range rows {
		rec := []string{
			row.Hook,
			strconv.FormatInt(row.Views, 10),
			strconv.FormatInt(row.Likes, 10),
			strconv.FormatInt(row.Saves, 10),
			strconv.FormatInt(row.Shares, 10),
			row.Platform,
			row.Style,
			row.Date,
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

func mergeHooks(csvRows []HookRow, snaps []db.AnalyticsSnapshot, platformFilter string) []HookRow {
	pf := strings.ToLower(strings.TrimSpace(platformFilter))
	if pf == "all" {
		pf = ""
	}

	byKey := map[string]HookRow{}
	order := make([]string, 0, len(csvRows)+len(snaps))

	makeKey := func(hook, platform string) string {
		return strings.ToLower(strings.TrimSpace(hook)) + "||" + strings.ToLower(strings.TrimSpace(platform))
	}

	for _, r := range csvRows {
		if pf != "" && strings.ToLower(r.Platform) != pf {
			continue
		}
		k := makeKey(r.Hook, r.Platform)
		if existing, ok := byKey[k]; ok {
			if r.Views > existing.Views {
				byKey[k] = r
			}
		} else {
			byKey[k] = r
			order = append(order, k)
		}
	}

	for _, sn := range snaps {
		title := strings.TrimSpace(sn.Title)
		if title == "" {
			continue
		}
		plat := strings.ToLower(strings.TrimSpace(sn.Platform))
		if pf != "" && plat != pf {
			continue
		}
		dateStr := sn.SyncedAt
		if len(dateStr) >= 10 {
			dateStr = dateStr[:10]
		}
		row := HookRow{
			Hook:     title,
			Views:    sn.Views,
			Likes:    sn.Likes,
			Saves:    0,
			Shares:   sn.Shares,
			Platform: plat,
			Style:    "",
			Date:     dateStr,
			Words:    countHookWords(title),
			Source:   "sqlite",
		}
		k := makeKey(row.Hook, row.Platform)
		if existing, ok := byKey[k]; ok {
			if row.Views >= existing.Views {
				if row.Style == "" {
					row.Style = existing.Style
				}
				if row.Saves == 0 {
					row.Saves = existing.Saves
				}
				byKey[k] = row
			}
		} else {
			byKey[k] = row
			order = append(order, k)
		}
	}

	merged := make([]HookRow, 0, len(order))
	for _, k := range order {
		merged = append(merged, byKey[k])
	}
	return merged
}

func calcMedianInt64(vals []int64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]int64(nil), vals...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return float64(cp[mid])
	}
	return float64(cp[mid-1]+cp[mid]) / 2.0
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (h *Handler) buildHookAudit(platform string) (HookAuditResponse, error) {
	csvPath, rulesPath, err := h.ensureAnalyticsFiles()
	if err != nil {
		return HookAuditResponse{}, err
	}
	csvRows, _ := readHooksCSV(csvPath)
	snaps, _ := h.socialDB.ListAnalyticsSnapshots("")
	rows := mergeHooks(csvRows, snaps, platform)

	rulesBytes, _ := os.ReadFile(rulesPath)
	resp := HookAuditResponse{
		OK:            true,
		AuditedAt:     time.Now().UTC().Format(time.RFC3339),
		TotalVideos:   len(rows),
		LengthBuckets: []HookLengthBucket{},
		KeywordLifts:  []HookKeywordLift{},
		PlatformStats: []HookGroupStat{},
		TopHooks:      []HookRow{},
		BottomHooks:   []HookRow{},
		RulesMarkdown: string(rulesBytes),
		CsvPath:       "studio/analytics/my-reels.csv",
		RulesPath:     "studio/analytics/my-winning-hooks.md",
	}

	if len(rows) == 0 {
		return resp, nil
	}

	allViews := make([]int64, 0, len(rows))
	var sumViews int64
	for _, r := range rows {
		allViews = append(allViews, r.Views)
		sumViews += r.Views
	}
	medAll := calcMedianInt64(allViews)
	resp.MedianViews = math.Round(medAll)
	resp.MeanViews = math.Round(float64(sumViews) / float64(len(rows)))

	// 1. Word-count buckets
	bucketOrder := []string{"<= 12 words", "13-16 words", "17+ words"}
	bucketVals := map[string][]int64{}
	for _, r := range rows {
		label := "17+ words"
		if r.Words <= 12 {
			label = "<= 12 words"
		} else if r.Words <= 16 {
			label = "13-16 words"
		}
		bucketVals[label] = append(bucketVals[label], r.Views)
	}
	for _, label := range bucketOrder {
		vals := bucketVals[label]
		if len(vals) == 0 {
			continue
		}
		m := calcMedianInt64(vals)
		ratio := 0.0
		if medAll > 0 {
			ratio = round2(m / medAll)
		}
		resp.LengthBuckets = append(resp.LengthBuckets, HookLengthBucket{
			Label:       label,
			Count:       len(vals),
			MedianViews: math.Round(m),
			VsOverall:   ratio,
		})
	}

	// 2. Keyword / tool-name lift
	for _, kw := range defaultHookKeywords {
		re := regexp.MustCompile(`(?i)(^|[^a-z0-9])` + regexp.QuoteMeta(kw) + `([^a-z0-9]|$)`)
		var withKW, withoutKW []int64
		for _, r := range rows {
			if re.MatchString(r.Hook) {
				withKW = append(withKW, r.Views)
			} else {
				withoutKW = append(withoutKW, r.Views)
			}
		}
		if len(withKW) >= 2 && len(withoutKW) >= 2 {
			mw := calcMedianInt64(withKW)
			mwo := calcMedianInt64(withoutKW)
			lift := 0.0
			if mwo > 0 {
				lift = round2(mw / mwo)
			}
			resp.KeywordLifts = append(resp.KeywordLifts, HookKeywordLift{
				Keyword:       kw,
				WithCount:     len(withKW),
				MedianWith:    math.Round(mw),
				WithoutCount:  len(withoutKW),
				MedianWithout: math.Round(mwo),
				Lift:          lift,
			})
		}
	}
	sort.Slice(resp.KeywordLifts, func(i, j int) bool {
		return resp.KeywordLifts[i].Lift > resp.KeywordLifts[j].Lift
	})
	if len(resp.KeywordLifts) > 10 {
		resp.KeywordLifts = resp.KeywordLifts[:10]
	}

	// 3. Platform stats
	platVals := map[string][]int64{}
	for _, r := range rows {
		p := r.Platform
		if p == "" {
			p = "unspecified"
		}
		platVals[p] = append(platVals[p], r.Views)
	}
	for p, vals := range platVals {
		resp.PlatformStats = append(resp.PlatformStats, HookGroupStat{
			Name:        p,
			Count:       len(vals),
			MedianViews: math.Round(calcMedianInt64(vals)),
		})
	}
	sort.Slice(resp.PlatformStats, func(i, j int) bool {
		return resp.PlatformStats[i].MedianViews > resp.PlatformStats[j].MedianViews
	})

	// 4. Top & bottom hooks
	sorted := append([]HookRow(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Views > sorted[j].Views })
	topCount := 5
	if len(sorted) < topCount {
		topCount = len(sorted)
	}
	resp.TopHooks = sorted[:topCount]

	if len(sorted) > 5 {
		bot := sorted[len(sorted)-5:]
		// Reverse so lowest appears first
		for i := len(bot) - 1; i >= 0; i-- {
			resp.BottomHooks = append(resp.BottomHooks, bot[i])
		}
	}

	return resp, nil
}

func (h *Handler) handleGetHookAudit(w http.ResponseWriter, r *http.Request) {
	platform := strings.TrimSpace(r.URL.Query().Get("platform"))
	audit, err := h.buildHookAudit(platform)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, audit)
}

func (h *Handler) handleSyncHookAuditCSV(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Platform string `json:"platform"`
		Hook     string `json:"hook"`
		Views    int64  `json:"views"`
		Likes    int64  `json:"likes"`
		Style    string `json:"style"`
		Date     string `json:"date"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)

	csvPath, _, err := h.ensureAnalyticsFiles()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	csvRows, _ := readHooksCSV(csvPath)
	snaps, _ := h.socialDB.ListAnalyticsSnapshots("")
	merged := mergeHooks(csvRows, snaps, "")

	if strings.TrimSpace(req.Hook) != "" {
		d := strings.TrimSpace(req.Date)
		if d == "" {
			d = time.Now().Format("2006-01-02")
		}
		p := strings.ToLower(strings.TrimSpace(req.Platform))
		if p == "" || p == "all" {
			p = "reels"
		}
		manual := HookRow{
			Hook:     strings.TrimSpace(req.Hook),
			Views:    req.Views,
			Likes:    req.Likes,
			Platform: p,
			Style:    strings.TrimSpace(req.Style),
			Date:     d,
			Words:    countHookWords(req.Hook),
			Source:   "csv",
		}
		merged = append(merged, manual)
	}

	if err := writeHooksCSV(csvPath, merged); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed writing my-reels.csv: "+err.Error())
		return
	}

	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType: "hook_audit_sync",
		Topic:   fmt.Sprintf("Synced %d hooks into studio/analytics/my-reels.csv", len(merged)),
		Status:  "ok",
	})

	audit, err := h.buildHookAudit(req.Platform)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpjson.Write(w, http.StatusOK, audit)
}

func (h *Handler) handleSaveHookRules(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RulesMarkdown string `json:"rulesMarkdown"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	_, rulesPath, err := h.ensureAnalyticsFiles()
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	content := strings.TrimSpace(req.RulesMarkdown) + "\n"
	if err := os.WriteFile(rulesPath, []byte(content), 0o644); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed saving my-winning-hooks.md: "+err.Error())
		return
	}
	_ = h.socialDB.InsertAutomationRun(db.AutomationRun{
		RunType: "hook_rules_save",
		Topic:   "Updated studio/analytics/my-winning-hooks.md",
		Status:  "ok",
	})
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":            true,
		"rulesPath":     "studio/analytics/my-winning-hooks.md",
		"rulesMarkdown": content,
	})
}
