package hub

import (
	"encoding/json"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestNewsPostLogLifecycleAndRepostMerge(t *testing.T) {
	dir := t.TempDir()
	socialDB := db.NewSocialDB(filepath.Join(dir, "studio.db"))
	socialDB.InitHubSchema()
	socialDB.InitNewsLogSchema()
	defer socialDB.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	saved, err := socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:     "🚀 Go 1.25 Released",
		PostText:  "🚀 Go 1.25 Released\n\nBig performance boost for developers.",
		SourceURL: "https://go.dev/blog",
		Source:    "Gemini Web",
		PostedTargets: []db.NewsPostedTarget{
			{
				DestinationID:   "dest-tg-1",
				DestinationName: "@devnewskh",
				Platform:        "telegram",
				Status:          "published",
				RemoteID:        "101",
				PostedAt:        now,
			},
		},
	})
	if err != nil {
		t.Fatalf("InsertNewsPostLog failed: %v", err)
	}
	if saved.ID == "" {
		t.Fatal("expected generated news log ID")
	}

	// Repost same news to Facebook later — should keep Telegram AND add Facebook
	updated, err := socialDB.AppendNewsPostTargets(saved.ID, "", "", "", []db.NewsPostedTarget{
		{
			DestinationID:   "dest-fb-1",
			DestinationName: "DevNewsKH Page",
			Platform:        "facebook",
			Status:          "published",
			RemoteID:        "fb-202",
			RemoteURL:       "https://www.facebook.com/fb-202",
			PostedAt:        now,
		},
	})
	if err != nil {
		t.Fatalf("AppendNewsPostTargets failed: %v", err)
	}
	if len(updated.PostedTargets) != 2 {
		t.Fatalf("expected 2 posted targets after repost, got %d", len(updated.PostedTargets))
	}

	// Verify HTTP endpoints GET /api/news/logs and DELETE /api/news/logs/{id}
	h := NewHandler(config.AppConfig{StudioRoot: dir}, socialDB, nil, nil, nil, nil, nil, nil, nil)
	mux := http.NewServeMux()
	h.Register(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/news/logs?limit=20", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/news/logs returned %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK   bool             `json:"ok"`
		Logs []db.NewsPostLog `json:"logs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !resp.OK || len(resp.Logs) != 1 || len(resp.Logs[0].PostedTargets) != 2 {
		t.Fatalf("unexpected GET /api/news/logs response: %+v", resp)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/news/logs/"+saved.ID, nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/news/logs returned %d: %s", delRec.Code, delRec.Body.String())
	}

	remaining, err := socialDB.ListNewsPostLogs(20)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("expected 0 remaining logs after delete, got %d err=%v", len(remaining), err)
	}
}
