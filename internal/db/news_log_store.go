package db

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type NewsPostedTarget struct {
	DestinationID   string `json:"destinationId"`
	DestinationName string `json:"destinationName"`
	Platform        string `json:"platform"`
	Status          string `json:"status"` // published | failed | skipped
	RemoteID        string `json:"remoteId,omitempty"`
	VoiceRemoteID   string `json:"voiceRemoteId,omitempty"`
	RemoteURL       string `json:"remoteUrl,omitempty"`
	Message         string `json:"message,omitempty"`
	PostedAt        string `json:"postedAt"`
}

type NewsPostLog struct {
	ID            string             `json:"id"`
	Title         string             `json:"title"`
	PostText      string             `json:"postText"`
	SourceURL     string             `json:"sourceUrl,omitempty"`
	Source        string             `json:"source,omitempty"`
	PostedTargets []NewsPostedTarget `json:"postedTargets"`
	CreatedAt     string             `json:"createdAt"`
	UpdatedAt     string             `json:"updatedAt"`
}

func newNewsLogID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("news-%d-%s", time.Now().UnixMilli(), hex.EncodeToString(b[:]))
}

func (db *SocialDB) InitNewsLogSchema() {
	if db == nil || !db.ready {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	schema := `
CREATE TABLE IF NOT EXISTS news_post_logs (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL DEFAULT '',
	post_text TEXT NOT NULL DEFAULT '',
	source_url TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	posted_targets_json TEXT NOT NULL DEFAULT '[]',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_news_post_logs_created ON news_post_logs(created_at DESC);
`
	_ = db.execSQL(schema)
}

func (db *SocialDB) InsertNewsPostLog(entry NewsPostLog) (NewsPostLog, error) {
	if db == nil || !db.ready {
		return entry, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(entry.ID) == "" {
		entry.ID = newNewsLogID()
	}
	if entry.CreatedAt == "" {
		entry.CreatedAt = now
	}
	entry.UpdatedAt = now
	if entry.PostedTargets == nil {
		entry.PostedTargets = []NewsPostedTarget{}
	}
	targetsRaw, _ := json.Marshal(entry.PostedTargets)

	db.mu.Lock()
	defer db.mu.Unlock()

	q := fmt.Sprintf(`
INSERT OR REPLACE INTO news_post_logs
(id, title, post_text, source_url, source, posted_targets_json, created_at, updated_at)
VALUES (%s, %s, %s, %s, %s, %s, %s, %s);`,
		sqlQuote(entry.ID),
		sqlQuote(entry.Title),
		sqlQuote(entry.PostText),
		sqlQuote(entry.SourceURL),
		sqlQuote(entry.Source),
		sqlQuote(string(targetsRaw)),
		sqlQuote(entry.CreatedAt),
		sqlQuote(entry.UpdatedAt),
	)
	if err := db.execSQL(q); err != nil {
		return entry, err
	}
	return entry, nil
}

func parseNewsPostLogRows(raw []byte) ([]NewsPostLog, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return []NewsPostLog{}, nil
	}
	var rows []struct {
		ID                string `json:"id"`
		Title             string `json:"title"`
		PostText          string `json:"postText"`
		SourceURL         string `json:"sourceUrl"`
		Source            string `json:"source"`
		PostedTargetsJSON string `json:"postedTargetsJson"`
		CreatedAt         string `json:"createdAt"`
		UpdatedAt         string `json:"updatedAt"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]NewsPostLog, 0, len(rows))
	for _, r := range rows {
		var targets []NewsPostedTarget
		if strings.TrimSpace(r.PostedTargetsJSON) != "" {
			_ = json.Unmarshal([]byte(r.PostedTargetsJSON), &targets)
		}
		if targets == nil {
			targets = []NewsPostedTarget{}
		}
		out = append(out, NewsPostLog{
			ID:            r.ID,
			Title:         r.Title,
			PostText:      r.PostText,
			SourceURL:     r.SourceURL,
			Source:        r.Source,
			PostedTargets: targets,
			CreatedAt:     r.CreatedAt,
			UpdatedAt:     r.UpdatedAt,
		})
	}
	return out, nil
}

func (db *SocialDB) ListNewsPostLogs(limit int) ([]NewsPostLog, error) {
	if db == nil || !db.ready {
		return []NewsPostLog{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	q := fmt.Sprintf(`
SELECT id, title, post_text AS postText, source_url AS sourceUrl, source,
       posted_targets_json AS postedTargetsJson, created_at AS createdAt, updated_at AS updatedAt
FROM news_post_logs
ORDER BY created_at DESC
LIMIT %d;`, limit)
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	return parseNewsPostLogRows(raw)
}

func (db *SocialDB) GetNewsPostLog(id string) (*NewsPostLog, error) {
	if db == nil || !db.ready {
		return nil, fmt.Errorf("database not ready")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("news log id is required")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	q := fmt.Sprintf(`
SELECT id, title, post_text AS postText, source_url AS sourceUrl, source,
       posted_targets_json AS postedTargetsJson, created_at AS createdAt, updated_at AS updatedAt
FROM news_post_logs
WHERE id = %s
LIMIT 1;`, sqlQuote(id))
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	items, err := parseNewsPostLogRows(raw)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("news log %q not found", id)
	}
	return &items[0], nil
}

// AppendNewsPostTargets merges new publish results into an existing news log entry
// so posting to additional platforms later preserves all earlier platform records.
func (db *SocialDB) AppendNewsPostTargets(id, title, postText, sourceURL string, incoming []NewsPostedTarget) (*NewsPostLog, error) {
	cur, err := db.GetNewsPostLog(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(title) != "" {
		cur.Title = strings.TrimSpace(title)
	}
	if strings.TrimSpace(postText) != "" {
		cur.PostText = strings.TrimSpace(postText)
	}
	if strings.TrimSpace(sourceURL) != "" {
		cur.SourceURL = strings.TrimSpace(sourceURL)
	}

	indexByDest := map[string]int{}
	merged := make([]NewsPostedTarget, 0, len(cur.PostedTargets)+len(incoming))
	for _, t := range cur.PostedTargets {
		indexByDest[t.DestinationID] = len(merged)
		merged = append(merged, t)
	}
	for _, t := range incoming {
		if idx, exists := indexByDest[t.DestinationID]; exists {
			// Keep an earlier "published" record if a later attempt was merely skipped
			if merged[idx].Status == "published" && t.Status == "skipped" {
				continue
			}
			merged[idx] = t
		} else {
			indexByDest[t.DestinationID] = len(merged)
			merged = append(merged, t)
		}
	}
	cur.PostedTargets = merged
	saved, err := db.InsertNewsPostLog(*cur)
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (db *SocialDB) DeleteNewsPostLog(id string) error {
	if db == nil || !db.ready {
		return nil
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return fmt.Errorf("news log id is required")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.execSQL(fmt.Sprintf(`DELETE FROM news_post_logs WHERE id = %s;`, sqlQuote(id)))
}
