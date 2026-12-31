package hub

import (
	"bytes"
	"encoding/json"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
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

func TestDeleteNewsPostLog_DeletesRemoteFacebookAndTelegram(t *testing.T) {
	dir := t.TempDir()
	cipher := crypto.NewTokenCipher(dir)
	socialDB := db.NewSocialDB(filepath.Join(dir, "studio.db"))
	socialDB.InitHubSchema()
	socialDB.InitNewsLogSchema()
	defer socialDB.Close()

	fbCreds, err := cipher.EncryptMap(map[string]string{
		"pageId":      "999888",
		"accessToken": "test-fb-token",
	})
	if err != nil {
		t.Fatalf("encrypt fb creds: %v", err)
	}
	tgCreds, err := cipher.EncryptMap(map[string]string{
		"botToken": "12345:TESTBOT",
		"chatId":   "@devnewskh",
	})
	if err != nil {
		t.Fatalf("encrypt tg creds: %v", err)
	}
	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID:                "dest-fb-del",
		Platform:          "facebook",
		Name:              "DevNewsKH Page",
		AccountIdentifier: "999888",
		EncryptedCreds:    fbCreds,
		Enabled:           true,
		Status:            "connected",
	}); err != nil {
		t.Fatalf("upsert fb dest: %v", err)
	}
	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID:                "dest-tg-del",
		Platform:          "telegram",
		Name:              "@devnewskh",
		AccountIdentifier: "@devnewskh",
		EncryptedCreds:    tgCreds,
		Enabled:           true,
		Status:            "connected",
	}); err != nil {
		t.Fatalf("upsert tg dest: %v", err)
	}

	var mu sync.Mutex
	var fbDeletedPaths []string
	var tgDeletedIDs []string

	mockFB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			mu.Lock()
			fbDeletedPaths = append(fbDeletedPaths, r.URL.Path)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true}`))
			return
		}
		http.Error(w, "unexpected", http.StatusMethodNotAllowed)
	}))
	defer mockFB.Close()

	mockTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ChatID    string          `json:"chat_id"`
			MessageID json.RawMessage `json:"message_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		tgDeletedIDs = append(tgDeletedIDs, string(bytes.Trim(body.MessageID, `"`)))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	}))
	defer mockTG.Close()

	cfg := config.AppConfig{
		StudioRoot:      dir,
		TelegramAPIBase: mockTG.URL,
		Facebook: config.FacebookConfig{
			GraphBaseURL:    mockFB.URL,
			GraphAPIVersion: "v21.0",
		},
	}
	h := NewHandler(cfg, socialDB, cipher, nil, nil, nil, nil, nil, nil)
	mux := http.NewServeMux()
	h.Register(mux)

	now := time.Now().UTC().Format(time.RFC3339)
	saved, err := socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Test Remote Delete",
		PostText: "Body",
		Source:   "Test",
		PostedTargets: []db.NewsPostedTarget{
			{
				DestinationID:   "dest-fb-del",
				DestinationName: "DevNewsKH Page",
				Platform:        "facebook",
				Status:          "published",
				RemoteID:        "fb_post_999",
				PostedAt:        now,
			},
			{
				DestinationID:   "dest-tg-del",
				DestinationName: "@devnewskh",
				Platform:        "telegram",
				Status:          "published",
				RemoteID:        "501",
				VoiceRemoteID:   "502",
				PostedAt:        now,
			},
		},
	})
	if err != nil {
		t.Fatalf("InsertNewsPostLog: %v", err)
	}

	// 1. Default delete removes remote Facebook + Telegram (text + voice) + local log
	delReq := httptest.NewRequest(http.MethodDelete, "/api/news/logs/"+saved.ID, nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/news/logs returned %d: %s", delRec.Code, delRec.Body.String())
	}
	var resp struct {
		OK                 bool `json:"ok"`
		DeletedRemoteCount int  `json:"deletedRemoteCount"`
		FailedRemoteCount  int  `json:"failedRemoteCount"`
	}
	if err := json.Unmarshal(delRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if !resp.OK || resp.DeletedRemoteCount != 2 || resp.FailedRemoteCount != 0 {
		t.Fatalf("unexpected remote delete summary: %+v body=%s", resp, delRec.Body.String())
	}
	if len(fbDeletedPaths) != 1 || fbDeletedPaths[0] != "/v21.0/fb_post_999" {
		t.Fatalf("expected Facebook DELETE /v21.0/fb_post_999, got %v", fbDeletedPaths)
	}
	if len(tgDeletedIDs) != 2 || tgDeletedIDs[0] != "501" || tgDeletedIDs[1] != "502" {
		t.Fatalf("expected Telegram deleteMessage for 501 and 502, got %v", tgDeletedIDs)
	}

	// 2. deleteRemote=false deletes ONLY local log and makes no remote calls
	fbDeletedPaths = nil
	tgDeletedIDs = nil
	saved2, err := socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Log Only Delete",
		PostText: "Body 2",
		Source:   "Test",
		PostedTargets: []db.NewsPostedTarget{
			{
				DestinationID:   "dest-fb-del",
				DestinationName: "DevNewsKH Page",
				Platform:        "facebook",
				Status:          "published",
				RemoteID:        "fb_post_keep",
				PostedAt:        now,
			},
		},
	})
	if err != nil {
		t.Fatalf("InsertNewsPostLog 2: %v", err)
	}
	logOnlyReq := httptest.NewRequest(http.MethodDelete, "/api/news/logs/"+saved2.ID+"?deleteRemote=false", nil)
	logOnlyRec := httptest.NewRecorder()
	mux.ServeHTTP(logOnlyRec, logOnlyReq)
	if logOnlyRec.Code != http.StatusOK {
		t.Fatalf("DELETE log-only returned %d: %s", logOnlyRec.Code, logOnlyRec.Body.String())
	}
	if len(fbDeletedPaths) != 0 || len(tgDeletedIDs) != 0 {
		t.Fatalf("expected no remote API calls for deleteRemote=false, got fb=%v tg=%v", fbDeletedPaths, tgDeletedIDs)
	}

	// 3. Legacy Telegram logs without voiceRemoteId: gap-of-2 deletes text+voice (41 & 42), while adjacent text (37 when 38 exists) deletes only 37
	tgDeletedIDs = nil
	legacy37, _ := socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Legacy Text Only 37",
		PostText: "Body 37",
		PostedTargets: []db.NewsPostedTarget{
			{DestinationID: "dest-tg-del", DestinationName: "@devnewskh", Platform: "telegram", Status: "published", RemoteID: "37", PostedAt: now},
		},
	})
	_, _ = socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Legacy Text Only 38",
		PostText: "Body 38",
		PostedTargets: []db.NewsPostedTarget{
			{DestinationID: "dest-tg-del", DestinationName: "@devnewskh", Platform: "telegram", Status: "published", RemoteID: "38", PostedAt: now},
		},
	})
	legacy41, _ := socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Legacy Text + Voice 41",
		PostText: "Body 41",
		PostedTargets: []db.NewsPostedTarget{
			{DestinationID: "dest-tg-del", DestinationName: "@devnewskh", Platform: "telegram", Status: "published", RemoteID: "41", PostedAt: now},
		},
	})
	_, _ = socialDB.InsertNewsPostLog(db.NewsPostLog{
		Title:    "Legacy Next 43",
		PostText: "Body 43",
		PostedTargets: []db.NewsPostedTarget{
			{DestinationID: "dest-tg-del", DestinationName: "@devnewskh", Platform: "telegram", Status: "published", RemoteID: "43", PostedAt: now},
		},
	})

	req37 := httptest.NewRequest(http.MethodDelete, "/api/news/logs/"+legacy37.ID, nil)
	rec37 := httptest.NewRecorder()
	mux.ServeHTTP(rec37, req37)
	if len(tgDeletedIDs) != 1 || tgDeletedIDs[0] != "37" {
		t.Fatalf("expected legacy text-only 37 to delete ONLY 37, got %v", tgDeletedIDs)
	}

	tgDeletedIDs = nil
	req41 := httptest.NewRequest(http.MethodDelete, "/api/news/logs/"+legacy41.ID, nil)
	rec41 := httptest.NewRecorder()
	mux.ServeHTTP(rec41, req41)
	if len(tgDeletedIDs) != 2 || tgDeletedIDs[0] != "41" || tgDeletedIDs[1] != "42" {
		t.Fatalf("expected legacy paired text+voice 41 to delete 41 and 42, got %v", tgDeletedIDs)
	}
}
