package db

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type AppSettingRow struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	IsSecret  bool   `json:"isSecret"`
	UpdatedAt string `json:"updatedAt"`
}

func (db *SocialDB) InitSettingsSchema() {
	if db == nil || !db.ready {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	schema := `
CREATE TABLE IF NOT EXISTS app_settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL DEFAULT '',
	is_secret INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL DEFAULT ''
);
`
	_ = db.execSQL(schema)
}

func (db *SocialDB) ListAppSettings() ([]AppSettingRow, error) {
	if db == nil || !db.ready {
		return []AppSettingRow{}, nil
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	raw, err := db.queryJSON(`SELECT key, value, is_secret AS isSecretInt, updated_at AS updatedAt FROM app_settings ORDER BY key ASC;`)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		Key         string `json:"key"`
		Value       string `json:"value"`
		IsSecretInt int    `json:"isSecretInt"`
		UpdatedAt   string `json:"updatedAt"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, err
	}
	out := make([]AppSettingRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, AppSettingRow{
			Key:       r.Key,
			Value:     r.Value,
			IsSecret:  r.IsSecretInt != 0,
			UpdatedAt: r.UpdatedAt,
		})
	}
	return out, nil
}

func (db *SocialDB) SetAppSetting(key, value string, isSecret bool) error {
	if db == nil || !db.ready {
		return fmt.Errorf("sqlite unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	secretInt := 0
	if isSecret {
		secretInt = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	q := fmt.Sprintf(
		`INSERT OR REPLACE INTO app_settings (key, value, is_secret, updated_at) VALUES (%s, %s, %d, %s);`,
		sqlQuote(strings.TrimSpace(key)),
		sqlQuote(value),
		secretInt,
		sqlQuote(now),
	)
	return db.execSQL(q)
}

func (db *SocialDB) DeleteAppSetting(key string) error {
	if db == nil || !db.ready {
		return fmt.Errorf("sqlite unavailable")
	}
	db.mu.Lock()
	defer db.mu.Unlock()

	q := fmt.Sprintf(`DELETE FROM app_settings WHERE key = %s;`, sqlQuote(strings.TrimSpace(key)))
	return db.execSQL(q)
}

func (db *SocialDB) GetAppSetting(key string) string {
	if db == nil || !db.ready {
		return ""
	}
	rows, err := db.ListAppSettings()
	if err != nil {
		return ""
	}
	want := strings.TrimSpace(key)
	for _, r := range rows {
		if r.Key == want {
			return strings.TrimSpace(r.Value)
		}
	}
	return ""
}
