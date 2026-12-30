package settings

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"khmer-reel-studio/go/internal/autostart"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
)

func TestBackgroundRunningToggleAndPersistence(t *testing.T) {
	t.Cleanup(func() {
		autostart.SetBackgroundRunning(true)
	})

	root := t.TempDir()
	dbPath := filepath.Join(root, "studio", "studio.db")
	socialDB := db.NewSocialDB(dbPath)
	if !socialDB.Ready() {
		t.Skip("sqlite3 unavailable in test environment")
	}
	defer socialDB.Close()
	socialDB.InitSettingsSchema()
	socialDB.InitHubSchema()

	cfg := config.AppConfig{
		StudioRoot: root,
		DBPath:     dbPath,
	}
	h := NewHandler(cfg, socialDB, nil, nil)
	mux := http.NewServeMux()
	h.Register(mux)

	// 1. Default state is enabled=true
	if !autostart.IsBackgroundRunning() {
		t.Fatalf("expected autostart.IsBackgroundRunning() == true by default")
	}

	reqGet := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	recGet := httptest.NewRecorder()
	mux.ServeHTTP(recGet, reqGet)
	if recGet.Code != http.StatusOK {
		t.Fatalf("GET /api/settings failed: %d %s", recGet.Code, recGet.Body.String())
	}

	var snap struct {
		OK                bool `json:"ok"`
		BackgroundRunning struct {
			Enabled          bool   `json:"enabled"`
			AutoStartEnabled bool   `json:"autoStartEnabled"`
			AutopilotEnabled bool   `json:"autopilotEnabled"`
			Platform         string `json:"platform"`
			Supported        bool   `json:"supported"`
		} `json:"backgroundRunning"`
	}
	if err := json.Unmarshal(recGet.Body.Bytes(), &snap); err != nil {
		t.Fatalf("unmarshal GET /api/settings: %v", err)
	}
	if !snap.OK || !snap.BackgroundRunning.Enabled {
		t.Fatalf("expected backgroundRunning.enabled=true by default, got %+v", snap.BackgroundRunning)
	}

	// 2. Toggle OFF (without touching host OS LaunchAgents/Startup)
	reqOff := httptest.NewRequest(http.MethodPost, "/api/settings/background", bytes.NewBufferString(`{"enabled":false,"syncAutoStart":false}`))
	recOff := httptest.NewRecorder()
	mux.ServeHTTP(recOff, reqOff)
	if recOff.Code != http.StatusOK {
		t.Fatalf("POST /api/settings/background (off) failed: %d %s", recOff.Code, recOff.Body.String())
	}
	if err := json.Unmarshal(recOff.Body.Bytes(), &snap); err != nil {
		t.Fatalf("unmarshal POST off: %v", err)
	}
	if snap.BackgroundRunning.Enabled {
		t.Fatalf("expected backgroundRunning.enabled=false after toggle off")
	}
	if autostart.IsBackgroundRunning() {
		t.Fatalf("expected autostart.IsBackgroundRunning() == false after toggle off")
	}

	// 3. Re-initializing handler reads persisted false on startup
	autostart.SetBackgroundRunning(true)
	_ = NewHandler(cfg, socialDB, nil, nil)
	if autostart.IsBackgroundRunning() {
		t.Fatalf("expected NewHandler to sync persisted false to autostart.IsBackgroundRunning()")
	}

	// 4. Toggle ON (without touching host OS LaunchAgents/Startup)
	reqOn := httptest.NewRequest(http.MethodPost, "/api/settings/background", bytes.NewBufferString(`{"enabled":true,"syncAutoStart":false}`))
	recOn := httptest.NewRecorder()
	mux.ServeHTTP(recOn, reqOn)
	if recOn.Code != http.StatusOK {
		t.Fatalf("POST /api/settings/background (on) failed: %d %s", recOn.Code, recOn.Body.String())
	}
	if err := json.Unmarshal(recOn.Body.Bytes(), &snap); err != nil {
		t.Fatalf("unmarshal POST on: %v", err)
	}
	if !snap.BackgroundRunning.Enabled {
		t.Fatalf("expected backgroundRunning.enabled=true after toggle on")
	}
	if !autostart.IsBackgroundRunning() {
		t.Fatalf("expected autostart.IsBackgroundRunning() == true after toggle on")
	}
}
