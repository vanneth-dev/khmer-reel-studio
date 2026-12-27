package geminiauth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeminiTasksURL(t *testing.T) {
	got := geminiTasksURL()
	if !strings.HasSuffix(got, "/tasks") {
		t.Fatalf("expected tasks URL ending in /tasks, got %q", got)
	}
	if !isGeminiTaskURL(got) {
		t.Fatalf("expected isGeminiTaskURL(%q) to be true", got)
	}
}

func TestIsGeminiTaskURL(t *testing.T) {
	base := strings.TrimSuffix(geminiAppURL, "/app")
	cases := []struct {
		url  string
		want bool
	}{
		{base + "/tasks", true},
		{base + "/tasks/abc123", true},
		{base + "/task/xyz", true},
		{base + "/u/0/tasks", true},
		{base + "/app", false},
		{base + "/app/123456", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isGeminiTaskURL(tc.url); got != tc.want {
			t.Errorf("isGeminiTaskURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestDetectProfileDirName(t *testing.T) {
	dir := t.TempDir()
	if got := detectProfileDirName(dir); got != "" {
		t.Fatalf("empty dir: got %q, want empty", got)
	}

	seeded := filepath.Join(dir, "Profile 2", "Network")
	if err := os.MkdirAll(seeded, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seeded, "Cookies"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := detectProfileDirName(dir); got != "Profile 2" {
		t.Fatalf("auto-detect seeded profile: got %q, want %q", got, "Profile 2")
	}

	saveProfileDirName(dir, "Profile 5")
	if got := detectProfileDirName(dir); got != "Profile 5" {
		t.Fatalf("marker file: got %q, want %q", got, "Profile 5")
	}

	saveProfileDirName(dir, "")
	if got := detectProfileDirName(dir); got != "Profile 2" {
		t.Fatalf("cleared marker fallback: got %q, want %q", got, "Profile 2")
	}
}

func TestBuildSetCookieParams(t *testing.T) {
	now := float64(1800000000)

	if _, ok := buildSetCookieParams(cdpCookie{Name: "OLD", Value: "v", Expires: now - 10}, now); ok {
		t.Fatalf("expected expired cookie to be skipped")
	}

	params, ok := buildSetCookieParams(cdpCookie{
		Name:     "__Secure-1PSID",
		Value:    "abc",
		Domain:   ".google.com",
		SameSite: "no_restriction",
		Expires:  now + 3600,
	}, now)
	if !ok {
		t.Fatalf("expected valid cookie")
	}
	if params["sameSite"] != "None" {
		t.Fatalf("expected sameSite=None, got %v", params["sameSite"])
	}
	if params["secure"] != true {
		t.Fatalf("expected secure=true for SameSite=None")
	}
}

func TestSanitizeHeadlessUA(t *testing.T) {
	in := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/135.0.0.0 Safari/537.36"
	got := sanitizeHeadlessUA(in)
	if strings.Contains(got, "HeadlessChrome") {
		t.Fatalf("HeadlessChrome was not stripped: %q", got)
	}
	if !strings.Contains(got, "Chrome/135.0.0.0") {
		t.Fatalf("expected real Chrome version preserved, got %q", got)
	}
}

func TestResolveAccountChromeSource(t *testing.T) {
	tmp := t.TempDir()
	userData := filepath.Join(tmp, "Chrome")
	if err := os.MkdirAll(filepath.Join(userData, "Profile 1"), 0o700); err != nil {
		t.Fatal(err)
	}
	accountDir := filepath.Join(tmp, "acc-1")
	discovered := []ChromeProfile{
		{
			ID:          "Google Chrome::Profile 1",
			Browser:     "Google Chrome",
			UserDataDir: userData,
			ProfileDir:  "Profile 1",
			DisplayName: "Vanneth",
			Email:       "vanneth.dev@gmail.com",
		},
	}

	got := resolveAccountChromeSource(accountDir, "VANNETH.DEV@gmail.com", discovered)
	if got == nil || got.ProfileDir != "Profile 1" {
		t.Fatalf("expected matched Profile 1, got %+v", got)
	}

	reloaded := resolveAccountChromeSource(accountDir, "", nil)
	if reloaded == nil || reloaded.ProfileDir != "Profile 1" {
		t.Fatalf("expected persisted chrome_source.json to reload, got %+v", reloaded)
	}
}
