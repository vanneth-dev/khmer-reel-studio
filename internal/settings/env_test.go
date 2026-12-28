package settings

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
)

func TestRawEnvEndpoints(t *testing.T) {
	tmpRoot := t.TempDir()
	exampleContent := "SAMPLE_KEY=example_value\n"
	if err := os.WriteFile(filepath.Join(tmpRoot, ".env.example"), []byte(exampleContent), 0o600); err != nil {
		t.Fatalf("write .env.example: %v", err)
	}

	socialDB := db.NewSocialDB(filepath.Join(tmpRoot, "studio.db"))
	socialDB.InitSettingsSchema()

	h := NewHandler(config.AppConfig{StudioRoot: tmpRoot}, socialDB, nil, nil)
	mux := http.NewServeMux()
	h.Register(mux)

	// 1. GET before .env exists
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/settings/env", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/settings/env status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var getRes struct {
		OK      bool   `json:"ok"`
		Exists  bool   `json:"exists"`
		Path    string `json:"path"`
		Content string `json:"content"`
		Example string `json:"example"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &getRes); err != nil {
		t.Fatalf("unmarshal GET: %v", err)
	}
	if !getRes.OK || getRes.Exists || getRes.Example != exampleContent {
		t.Fatalf("unexpected initial GET response: %+v", getRes)
	}

	// 2. PUT raw .env
	t.Setenv("KRS_TEST_ENV_ONE", "")
	t.Setenv("KRS_TEST_ENV_TWO", "")
	t.Setenv("KRS_TEST_ENV_EXPORT", "")

	rawEnv := "# comment line\nKRS_TEST_ENV_ONE=hello_world\nKRS_TEST_ENV_TWO=\"quoted value\"\nexport KRS_TEST_ENV_EXPORT='single_quoted'\n"
	payload, _ := json.Marshal(map[string]string{"content": rawEnv})
	putRec := httptest.NewRecorder()
	mux.ServeHTTP(putRec, httptest.NewRequest(http.MethodPut, "/api/settings/env", bytes.NewReader(payload)))
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /api/settings/env status = %d, body = %s", putRec.Code, putRec.Body.String())
	}

	var putRes struct {
		OK           bool   `json:"ok"`
		Exists       bool   `json:"exists"`
		AppliedCount int    `json:"appliedCount"`
		Content      string `json:"content"`
	}
	if err := json.Unmarshal(putRec.Body.Bytes(), &putRes); err != nil {
		t.Fatalf("unmarshal PUT: %v", err)
	}
	if !putRes.OK || !putRes.Exists || putRes.AppliedCount != 3 {
		t.Fatalf("unexpected PUT response: %+v", putRes)
	}

	if got := os.Getenv("KRS_TEST_ENV_ONE"); got != "hello_world" {
		t.Fatalf("KRS_TEST_ENV_ONE = %q, want hello_world", got)
	}
	if got := os.Getenv("KRS_TEST_ENV_TWO"); got != "quoted value" {
		t.Fatalf("KRS_TEST_ENV_TWO = %q, want quoted value", got)
	}
	if got := os.Getenv("KRS_TEST_ENV_EXPORT"); got != "single_quoted" {
		t.Fatalf("KRS_TEST_ENV_EXPORT = %q, want single_quoted", got)
	}

	// Verify file exists on disk with 0600 permissions on Unix.
	envPath := filepath.Join(tmpRoot, ".env")
	info, err := os.Stat(envPath)
	if err != nil {
		t.Fatalf("stat .env: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf(".env permissions = %o, want 0600", info.Mode().Perm())
	}

	// 3. GET after save
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/settings/env", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second GET status = %d", rec2.Code)
	}
	var getRes2 struct {
		OK      bool   `json:"ok"`
		Exists  bool   `json:"exists"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &getRes2); err != nil {
		t.Fatalf("unmarshal second GET: %v", err)
	}
	if !getRes2.OK || !getRes2.Exists || getRes2.Content != rawEnv {
		t.Fatalf("unexpected second GET response: %+v", getRes2)
	}
}
