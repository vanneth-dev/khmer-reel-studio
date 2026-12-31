package hub

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
)

func TestCampaignAndRemoteVideoControl(t *testing.T) {
	dir := t.TempDir()
	cipher := crypto.NewTokenCipher(dir)
	socialDB := db.NewSocialDB(filepath.Join(dir, "studio.db"))
	socialDB.InitHubSchema()
	defer socialDB.Close()

	fbCreds, err := cipher.EncryptMap(map[string]string{
		"pageId":      "777001",
		"accessToken": "test-fb-page-token",
	})
	if err != nil {
		t.Fatalf("encrypt fb creds: %v", err)
	}
	tgCreds, err := cipher.EncryptMap(map[string]string{
		"botToken": "99999:TESTTG",
		"chatId":   "@khmervideos",
	})
	if err != nil {
		t.Fatalf("encrypt tg creds: %v", err)
	}

	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID:                "dest-fb-vid",
		Platform:          "facebook",
		Name:              "Khmer Tech FB",
		AccountIdentifier: "777001",
		EncryptedCreds:    fbCreds,
		Enabled:           true,
		Status:            "connected",
	}); err != nil {
		t.Fatalf("upsert fb dest: %v", err)
	}
	if err := socialDB.UpsertDestination(db.SocialDestination{
		ID:                "dest-tg-vid",
		Platform:          "telegram",
		Name:              "@khmervideos",
		AccountIdentifier: "@khmervideos",
		EncryptedCreds:    tgCreds,
		Enabled:           true,
		Status:            "connected",
	}); err != nil {
		t.Fatalf("upsert tg dest: %v", err)
	}

	var mu sync.Mutex
	var fbDeleted []string
	var fbEdited []string
	var tgDeleted []string

	mockFB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodDelete:
			fbDeleted = append(fbDeleted, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true}`))
		case http.MethodPost:
			fbEdited = append(fbEdited, r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"success":true}`))
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	defer mockFB.Close()

	mockTG := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ChatID    string `json:"chat_id"`
			MessageID string `json:"message_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		tgDeleted = append(tgDeleted, body.MessageID)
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
	h.httpClient = mockFB.Client()
	mux := http.NewServeMux()
	h.Register(mux)

	now := time.Now().UTC().Format(time.RFC3339)

	// 1. Campaign delete removes remote Facebook + Telegram posts AND local campaign
	camp := db.PublishCampaign{
		ID:             "camp_vid_1",
		ProjectSlug:    "ai-news-reel",
		Title:          "AI News Reel",
		BaseCaption:    "Watch this AI update",
		ApprovalStatus: "approved",
		Status:         "completed",
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	jobs := []db.CampaignJob{
		{
			ID:              "job_fb_1",
			CampaignID:      camp.ID,
			DestinationID:   "dest-fb-vid",
			Platform:        "facebook",
			DestinationName: "Khmer Tech FB",
			IdempotencyKey:  "idem_fb_1",
			Status:          "published",
			RemotePostID:    "fb_vid_1001",
			RemoteURL:       "https://facebook.com/fb_vid_1001",
			PublishedAt:     now,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
		{
			ID:              "job_tg_1",
			CampaignID:      camp.ID,
			DestinationID:   "dest-tg-vid",
			Platform:        "telegram",
			DestinationName: "@khmervideos",
			IdempotencyKey:  "idem_tg_1",
			Status:          "published",
			RemotePostID:    "8801",
			PublishedAt:     now,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
	}
	if err := socialDB.CreateCampaignWithJobs(camp, jobs); err != nil {
		t.Fatalf("CreateCampaignWithJobs: %v", err)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/campaigns/"+camp.ID, nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/campaigns returned %d: %s", delRec.Code, delRec.Body.String())
	}
	var delResp struct {
		OK                 bool `json:"ok"`
		DeletedRemoteCount int  `json:"deletedRemoteCount"`
		FailedRemoteCount  int  `json:"failedRemoteCount"`
	}
	if err := json.Unmarshal(delRec.Body.Bytes(), &delResp); err != nil {
		t.Fatalf("decode delete campaign resp: %v", err)
	}
	if !delResp.OK || delResp.DeletedRemoteCount != 2 || delResp.FailedRemoteCount != 0 {
		t.Fatalf("unexpected campaign delete summary: %+v body=%s", delResp, delRec.Body.String())
	}
	if len(fbDeleted) != 1 || fbDeleted[0] != "/v21.0/fb_vid_1001" {
		t.Fatalf("expected FB delete /v21.0/fb_vid_1001, got %v", fbDeleted)
	}
	if len(tgDeleted) != 1 || tgDeleted[0] != "8801" {
		t.Fatalf("expected TG delete 8801, got %v", tgDeleted)
	}

	// 2. deleteRemote=false deletes ONLY local campaign
	fbDeleted = nil
	tgDeleted = nil
	camp2 := camp
	camp2.ID = "camp_vid_2"
	jobs2 := []db.CampaignJob{
		{
			ID:              "job_fb_2",
			CampaignID:      camp2.ID,
			DestinationID:   "dest-fb-vid",
			Platform:        "facebook",
			DestinationName: "Khmer Tech FB",
			IdempotencyKey:  "idem_fb_2",
			Status:          "published",
			RemotePostID:    "fb_vid_keep",
			PublishedAt:     now,
			CreatedAt:       now,
			UpdatedAt:       now,
		},
	}
	if err := socialDB.CreateCampaignWithJobs(camp2, jobs2); err != nil {
		t.Fatalf("CreateCampaignWithJobs 2: %v", err)
	}
	delLocalReq := httptest.NewRequest(http.MethodDelete, "/api/campaigns/"+camp2.ID+"?deleteRemote=false", nil)
	delLocalRec := httptest.NewRecorder()
	mux.ServeHTTP(delLocalRec, delLocalReq)
	if delLocalRec.Code != http.StatusOK {
		t.Fatalf("DELETE local campaign returned %d: %s", delLocalRec.Code, delLocalRec.Body.String())
	}
	if len(fbDeleted) != 0 {
		t.Fatalf("expected 0 remote FB calls when deleteRemote=false, got %v", fbDeleted)
	}

	// 3. Published remote videos list, edit, and delete endpoints
	if err := socialDB.UpsertAnalyticsSnapshots([]db.AnalyticsSnapshot{
		{
			DestinationID: "dest-fb-vid",
			Platform:      "facebook",
			AccountName:   "Khmer Tech FB",
			RemotePostID:  "fb_remote_555",
			Title:         "Synced FB Video",
			URL:           "https://facebook.com/fb_remote_555",
			Views:         1200,
			Likes:         85,
			Comments:      12,
			SyncedAt:      now,
		},
	}); err != nil {
		t.Fatalf("UpsertAnalyticsSnapshots: %v", err)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/published-videos", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /api/published-videos returned %d: %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		OK           bool                       `json:"ok"`
		RemoteVideos []publishedRemoteVideoItem `json:"remoteVideos"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode published videos: %v", err)
	}
	if !listResp.OK || len(listResp.RemoteVideos) != 1 || !listResp.RemoteVideos[0].CanDelete || !listResp.RemoteVideos[0].CanEdit {
		t.Fatalf("unexpected published videos response: %+v", listResp)
	}

	editPayload := bytes.NewBufferString(`{"title":"Updated FB Title","caption":"Updated caption"}`)
	editReq := httptest.NewRequest(http.MethodPut, "/api/destinations/dest-fb-vid/posts/fb_remote_555", editPayload)
	editRec := httptest.NewRecorder()
	mux.ServeHTTP(editRec, editReq)
	if editRec.Code != http.StatusOK {
		t.Fatalf("PUT remote post returned %d: %s", editRec.Code, editRec.Body.String())
	}
	if len(fbEdited) != 1 || fbEdited[0] != "/v21.0/fb_remote_555" {
		t.Fatalf("expected FB edit /v21.0/fb_remote_555, got %v", fbEdited)
	}

	delRemoteReq := httptest.NewRequest(http.MethodDelete, "/api/destinations/dest-fb-vid/posts/fb_remote_555", nil)
	delRemoteRec := httptest.NewRecorder()
	mux.ServeHTTP(delRemoteRec, delRemoteReq)
	if delRemoteRec.Code != http.StatusOK {
		t.Fatalf("DELETE remote post returned %d: %s", delRemoteRec.Code, delRemoteRec.Body.String())
	}
	if len(fbDeleted) != 1 || fbDeleted[0] != "/v21.0/fb_remote_555" {
		t.Fatalf("expected FB remote delete /v21.0/fb_remote_555, got %v", fbDeleted)
	}

	snapsAfter, _ := socialDB.ListAnalyticsSnapshots("facebook")
	if len(snapsAfter) != 0 {
		t.Fatalf("expected analytics snapshot purged after remote delete, got %d", len(snapsAfter))
	}
}
