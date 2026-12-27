package db

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type GeminiAuthAccount struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Email           string `json:"email"`
	ProfileDir      string `json:"profileDir"`
	IsActive        bool   `json:"isActive"`
	AutoKeepAlive   bool   `json:"autoKeepAlive"`
	Status          string `json:"status"`
	ActiveModel     string `json:"activeModel"`
	HasRefreshToken bool   `json:"hasRefreshToken"`
	ExpiresAt       string `json:"expiresAt"`
	LastCheckedAt   string `json:"lastCheckedAt"`
	LastRefreshedAt string `json:"lastRefreshedAt"`
	LastError       string `json:"lastError"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

func (db *SocialDB) InitGeminiAuthSchema() {
	if db == nil || !db.ready {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	schema := `
CREATE TABLE IF NOT EXISTS gemini_auth_accounts (
	id TEXT PRIMARY KEY,
	label TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	profile_dir TEXT NOT NULL DEFAULT '',
	is_active INTEGER NOT NULL DEFAULT 0,
	auto_keepalive INTEGER NOT NULL DEFAULT 1,
	status TEXT NOT NULL DEFAULT 'needs_login',
	active_model TEXT NOT NULL DEFAULT '',
	has_refresh_token INTEGER NOT NULL DEFAULT 0,
	expires_at TEXT NOT NULL DEFAULT '',
	last_checked_at TEXT NOT NULL DEFAULT '',
	last_refreshed_at TEXT NOT NULL DEFAULT '',
	last_error TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);
`
	_ = db.execSQL(schema)
	_ = db.execSQL(`ALTER TABLE gemini_auth_accounts ADD COLUMN active_model TEXT NOT NULL DEFAULT '';`)
}

func (db *SocialDB) ListGeminiAuthAccounts() ([]GeminiAuthAccount, error) {
	if db == nil || !db.ready {
		return []GeminiAuthAccount{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	q := `SELECT id, label, email, profile_dir AS profileDir,
	             is_active AS isActiveInt, auto_keepalive AS autoKeepAliveInt,
	             status, active_model AS activeModel, has_refresh_token AS hasRefreshTokenInt,
	             expires_at AS expiresAt, last_checked_at AS lastCheckedAt,
	             last_refreshed_at AS lastRefreshedAt, last_error AS lastError,
	             created_at AS createdAt, updated_at AS updatedAt
	      FROM gemini_auth_accounts
	      ORDER BY is_active DESC, created_at ASC;`
	raw, err := db.queryJSON(q)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ID                 string `json:"id"`
		Label              string `json:"label"`
		Email              string `json:"email"`
		ProfileDir         string `json:"profileDir"`
		IsActiveInt        int    `json:"isActiveInt"`
		AutoKeepAliveInt   int    `json:"autoKeepAliveInt"`
		Status             string `json:"status"`
		ActiveModel        string `json:"activeModel"`
		HasRefreshTokenInt int    `json:"hasRefreshTokenInt"`
		ExpiresAt          string `json:"expiresAt"`
		LastCheckedAt      string `json:"lastCheckedAt"`
		LastRefreshedAt    string `json:"lastRefreshedAt"`
		LastError          string `json:"lastError"`
		CreatedAt          string `json:"createdAt"`
		UpdatedAt          string `json:"updatedAt"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]GeminiAuthAccount, 0, len(rows))
	for _, r := range rows {
		out = append(out, GeminiAuthAccount{
			ID:              r.ID,
			Label:           r.Label,
			Email:           r.Email,
			ProfileDir:      r.ProfileDir,
			IsActive:        r.IsActiveInt != 0,
			AutoKeepAlive:   r.AutoKeepAliveInt != 0,
			Status:          r.Status,
			ActiveModel:     r.ActiveModel,
			HasRefreshToken: r.HasRefreshTokenInt != 0,
			ExpiresAt:       r.ExpiresAt,
			LastCheckedAt:   r.LastCheckedAt,
			LastRefreshedAt: r.LastRefreshedAt,
			LastError:       r.LastError,
			CreatedAt:       r.CreatedAt,
			UpdatedAt:       r.UpdatedAt,
		})
	}
	return out, nil
}

func (db *SocialDB) GetGeminiAuthAccount(id string) (*GeminiAuthAccount, error) {
	items, err := db.ListGeminiAuthAccounts()
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.ID == id {
			cp := it
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("gemini auth account not found: %s", id)
}

func (db *SocialDB) UpsertGeminiAuthAccount(acc GeminiAuthAccount) error {
	if db == nil || !db.ready {
		return fmt.Errorf("sqlite unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	if acc.CreatedAt == "" {
		acc.CreatedAt = now
	}
	acc.UpdatedAt = now
	if acc.Status == "" {
		acc.Status = "needs_login"
	}

	isActive := 0
	if acc.IsActive {
		isActive = 1
	}
	autoKeep := 0
	if acc.AutoKeepAlive {
		autoKeep = 1
	}
	hasRefresh := 0
	if acc.HasRefreshToken {
		hasRefresh = 1
	}

	q := fmt.Sprintf(
		`INSERT OR REPLACE INTO gemini_auth_accounts
		(id, label, email, profile_dir, is_active, auto_keepalive, status, active_model, has_refresh_token, expires_at, last_checked_at, last_refreshed_at, last_error, created_at, updated_at)
		VALUES (%s, %s, %s, %s, %d, %d, %s, %s, %d, %s, %s, %s, %s, %s, %s);`,
		sqlQuote(strings.TrimSpace(acc.ID)),
		sqlQuote(strings.TrimSpace(acc.Label)),
		sqlQuote(strings.TrimSpace(acc.Email)),
		sqlQuote(strings.TrimSpace(acc.ProfileDir)),
		isActive,
		autoKeep,
		sqlQuote(acc.Status),
		sqlQuote(strings.TrimSpace(acc.ActiveModel)),
		hasRefresh,
		sqlQuote(acc.ExpiresAt),
		sqlQuote(acc.LastCheckedAt),
		sqlQuote(acc.LastRefreshedAt),
		sqlQuote(acc.LastError),
		sqlQuote(acc.CreatedAt),
		sqlQuote(acc.UpdatedAt),
	)
	return db.execSQL(q)
}

func (db *SocialDB) SetActiveGeminiAuthAccount(id string) error {
	if db == nil || !db.ready {
		return fmt.Errorf("sqlite unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	q := fmt.Sprintf(
		"BEGIN IMMEDIATE;\nUPDATE gemini_auth_accounts SET is_active = 0;\nUPDATE gemini_auth_accounts SET is_active = 1, updated_at = %s WHERE id = %s;\nCOMMIT;\n",
		sqlQuote(now),
		sqlQuote(id),
	)
	return db.execSQL(q)
}

func (db *SocialDB) DeleteGeminiAuthAccount(id string) error {
	if db == nil || !db.ready {
		return fmt.Errorf("sqlite unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	q := fmt.Sprintf("DELETE FROM gemini_auth_accounts WHERE id = %s;", sqlQuote(id))
	return db.execSQL(q)
}
