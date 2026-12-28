package db

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
)

// SavedResearchTopic is a persisted Cambodia AI research topic stored in studio/studio.db.
type SavedResearchTopic struct {
	ID              string   `json:"id"`
	Niche           string   `json:"niche"`
	TitleKhmer      string   `json:"titleKhmer"`
	Category        string   `json:"category"`
	HookKhmer       string   `json:"hookKhmer"`
	Summary         string   `json:"summary"`
	RecommendedSlot string   `json:"recommendedSlot"`
	SuggestedStyle  string   `json:"suggestedStyle"`
	WhyCambodia     string   `json:"whyCambodia"`
	SourceURLs      []string `json:"sourceUrls"`
	RelevanceScore  int      `json:"relevanceScore"`
	IsDuplicate     bool     `json:"isDuplicate"`
	Status          string   `json:"status"` // new | saved | used | dismissed
	SourceModel     string   `json:"sourceModel"`
	ResearchedAt    string   `json:"researchedAt"`
}

// AIChatHistoryEntry stores every Gemini Web / AI Topic Research prompt & reply locally in studio/studio.db.
type AIChatHistoryEntry struct {
	ID            string `json:"id"`
	ProjectRemark string `json:"projectRemark"`
	Category      string `json:"category"` // topic_research | gemini_web | script | other
	Title         string `json:"title"`
	Prompt        string `json:"prompt"`
	Response      string `json:"response"`
	SourceModel   string `json:"sourceModel"`
	AccountLabel  string `json:"accountLabel"`
	Status        string `json:"status"` // ok | error
	ErrorMessage  string `json:"errorMessage,omitempty"`
	CreatedAt     string `json:"createdAt"`
}

// InitResearchSchema creates the persistent research_topics and ai_chat_history tables in studio/studio.db.
func (db *SocialDB) InitResearchSchema() {
	if db == nil || !db.ready {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	schema := `
CREATE TABLE IF NOT EXISTS research_topics (
	id TEXT PRIMARY KEY,
	niche TEXT NOT NULL DEFAULT '',
	title_khmer TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT '',
	hook_khmer TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	recommended_slot TEXT NOT NULL DEFAULT '19:30 ICT',
	suggested_style TEXT NOT NULL DEFAULT 'coding-tutorial',
	why_cambodia TEXT NOT NULL DEFAULT '',
	source_urls_json TEXT NOT NULL DEFAULT '[]',
	relevance_score INTEGER NOT NULL DEFAULT 80,
	is_duplicate INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'new',
	source_model TEXT NOT NULL DEFAULT '',
	researched_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_research_topics_time ON research_topics (researched_at DESC);

CREATE TABLE IF NOT EXISTS ai_chat_history (
	id TEXT PRIMARY KEY,
	project_remark TEXT NOT NULL DEFAULT 'Khmer Reel Studio Project',
	category TEXT NOT NULL DEFAULT 'gemini_web',
	title TEXT NOT NULL DEFAULT '',
	prompt TEXT NOT NULL DEFAULT '',
	response TEXT NOT NULL DEFAULT '',
	source_model TEXT NOT NULL DEFAULT '',
	account_label TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'ok',
	error_message TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ai_chat_history_time ON ai_chat_history (created_at DESC);
`
	if err := db.execSQL(schema); err != nil {
		log.Printf("WARN: failed to init research_topics/ai_chat_history tables: %v", err)
	}
}

func (db *SocialDB) InsertResearchTopics(topics []SavedResearchTopic) error {
	if db == nil || !db.ready || len(topics) == 0 {
		return nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	var b strings.Builder
	b.WriteString("BEGIN IMMEDIATE;\n")
	for _, t := range topics {
		if t.ID == "" {
			t.ID = NewShortID("top")
		}
		if t.ResearchedAt == "" {
			t.ResearchedAt = now
		}
		if t.Status == "" {
			t.Status = "new"
		}
		if t.RelevanceScore <= 0 {
			t.RelevanceScore = 80
		}
		urlsJSON, _ := json.Marshal(t.SourceURLs)
		if len(urlsJSON) == 0 || string(urlsJSON) == "null" {
			urlsJSON = []byte("[]")
		}
		dupInt := 0
		if t.IsDuplicate {
			dupInt = 1
		}
		b.WriteString(fmt.Sprintf(`
INSERT OR REPLACE INTO research_topics
(id, niche, title_khmer, category, hook_khmer, summary, recommended_slot, suggested_style, why_cambodia, source_urls_json, relevance_score, is_duplicate, status, source_model, researched_at)
VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %d, %d, %s, %s, %s);
`,
			sqlQuote(t.ID), sqlQuote(t.Niche), sqlQuote(t.TitleKhmer), sqlQuote(t.Category),
			sqlQuote(t.HookKhmer), sqlQuote(t.Summary), sqlQuote(t.RecommendedSlot),
			sqlQuote(t.SuggestedStyle), sqlQuote(t.WhyCambodia), sqlQuote(string(urlsJSON)),
			t.RelevanceScore, dupInt, sqlQuote(t.Status), sqlQuote(t.SourceModel), sqlQuote(t.ResearchedAt),
		))
	}
	b.WriteString("COMMIT;\n")
	return db.execSQL(b.String())
}

func (db *SocialDB) ListResearchTopics(limit int) ([]SavedResearchTopic, error) {
	if db == nil || !db.ready {
		return []SavedResearchTopic{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	raw, err := db.queryJSON(fmt.Sprintf(`
		SELECT id, niche, title_khmer AS titleKhmer, category, hook_khmer AS hookKhmer,
		       summary, recommended_slot AS recommendedSlot, suggested_style AS suggestedStyle,
		       why_cambodia AS whyCambodia, source_urls_json AS sourceUrlsJson,
		       relevance_score AS relevanceScore, is_duplicate AS isDuplicateInt,
		       status, source_model AS sourceModel, researched_at AS researchedAt
		FROM research_topics
		ORDER BY researched_at DESC
		LIMIT %d;
	`, limit))
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID              string `json:"id"`
		Niche           string `json:"niche"`
		TitleKhmer      string `json:"titleKhmer"`
		Category        string `json:"category"`
		HookKhmer       string `json:"hookKhmer"`
		Summary         string `json:"summary"`
		RecommendedSlot string `json:"recommendedSlot"`
		SuggestedStyle  string `json:"suggestedStyle"`
		WhyCambodia     string `json:"whyCambodia"`
		SourceURLsJSON  string `json:"sourceUrlsJson"`
		RelevanceScore  int    `json:"relevanceScore"`
		IsDuplicateInt  int    `json:"isDuplicateInt"`
		Status          string `json:"status"`
		SourceModel     string `json:"sourceModel"`
		ResearchedAt    string `json:"researchedAt"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]SavedResearchTopic, 0, len(rows))
	for _, r := range rows {
		var urls []string
		_ = json.Unmarshal([]byte(r.SourceURLsJSON), &urls)
		if urls == nil {
			urls = []string{}
		}
		out = append(out, SavedResearchTopic{
			ID:              r.ID,
			Niche:           r.Niche,
			TitleKhmer:      r.TitleKhmer,
			Category:        r.Category,
			HookKhmer:       r.HookKhmer,
			Summary:         r.Summary,
			RecommendedSlot: r.RecommendedSlot,
			SuggestedStyle:  r.SuggestedStyle,
			WhyCambodia:     r.WhyCambodia,
			SourceURLs:      urls,
			RelevanceScore:  r.RelevanceScore,
			IsDuplicate:     r.IsDuplicateInt != 0,
			Status:          r.Status,
			SourceModel:     r.SourceModel,
			ResearchedAt:    r.ResearchedAt,
		})
	}
	return out, nil
}

func (db *SocialDB) UpdateResearchTopicStatus(id, status string) error {
	if db == nil || !db.ready {
		return fmt.Errorf("database unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.execSQL(fmt.Sprintf("UPDATE research_topics SET status = %s WHERE id = %s;", sqlQuote(status), sqlQuote(id)))
}

func (db *SocialDB) InsertAIChatHistory(entry AIChatHistoryEntry) error {
	if db == nil || !db.ready {
		return nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	if strings.TrimSpace(entry.ID) == "" {
		entry.ID = NewShortID("chat")
	}
	if strings.TrimSpace(entry.ProjectRemark) == "" {
		entry.ProjectRemark = "Khmer Reel Studio Project"
	}
	if strings.TrimSpace(entry.Category) == "" {
		entry.Category = "gemini_web"
	}
	if strings.TrimSpace(entry.Status) == "" {
		entry.Status = "ok"
	}
	if strings.TrimSpace(entry.CreatedAt) == "" {
		entry.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	sql := fmt.Sprintf(`
INSERT OR REPLACE INTO ai_chat_history
(id, project_remark, category, title, prompt, response, source_model, account_label, status, error_message, created_at)
VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s);
`,
		sqlQuote(entry.ID), sqlQuote(entry.ProjectRemark), sqlQuote(entry.Category),
		sqlQuote(entry.Title), sqlQuote(entry.Prompt), sqlQuote(entry.Response),
		sqlQuote(entry.SourceModel), sqlQuote(entry.AccountLabel), sqlQuote(entry.Status),
		sqlQuote(entry.ErrorMessage), sqlQuote(entry.CreatedAt),
	)
	return db.execSQL(sql)
}

func (db *SocialDB) ListAIChatHistory(limit int, category, search string) ([]AIChatHistoryEntry, error) {
	if db == nil || !db.ready {
		return []AIChatHistoryEntry{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	clauses := []string{"1=1"}
	cat := strings.TrimSpace(category)
	if cat != "" && cat != "all" {
		clauses = append(clauses, "category = "+sqlQuote(cat))
	}
	q := strings.TrimSpace(search)
	if q != "" {
		like := sqlQuote("%" + strings.ToLower(q) + "%")
		clauses = append(clauses, fmt.Sprintf("(LOWER(title) LIKE %s OR LOWER(prompt) LIKE %s OR LOWER(response) LIKE %s OR LOWER(project_remark) LIKE %s)", like, like, like, like))
	}

	raw, err := db.queryJSON(fmt.Sprintf(`
		SELECT id, project_remark AS projectRemark, category, title, prompt, response,
		       source_model AS sourceModel, account_label AS accountLabel,
		       status, error_message AS errorMessage, created_at AS createdAt
		FROM ai_chat_history
		WHERE %s
		ORDER BY created_at DESC
		LIMIT %d;
	`, strings.Join(clauses, " AND "), limit))
	if err != nil {
		return nil, err
	}
	var rows []AIChatHistoryEntry
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []AIChatHistoryEntry{}
	}
	return rows, nil
}

func (db *SocialDB) DeleteAIChatHistory(id string) error {
	if db == nil || !db.ready {
		return fmt.Errorf("database unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.execSQL(fmt.Sprintf("DELETE FROM ai_chat_history WHERE id = %s;", sqlQuote(strings.TrimSpace(id))))
}
