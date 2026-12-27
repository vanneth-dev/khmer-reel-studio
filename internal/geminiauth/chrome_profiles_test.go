package geminiauth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverAndSeedChromeProfiles(t *testing.T) {
	tmp := t.TempDir()
	chromeRoot := filepath.Join(tmp, "Chrome")
	defDir := filepath.Join(chromeRoot, "Default")
	p1Dir := filepath.Join(chromeRoot, "Profile 1")
	if err := os.MkdirAll(filepath.Join(defDir, "Network"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p1Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	localState := `{
		"profile": {
			"info_cache": {
				"Profile 1": {"name": "Work", "gaia_name": "Work User", "user_name": "work@gmail.com"},
				"Default": {"name": "Personal", "gaia_name": "Vanneth", "user_name": "vanneth@gmail.com"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(chromeRoot, "Local State"), []byte(localState), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(defDir, "Cookies"), []byte("cookie-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	profiles := discoverChromeProfilesFromRoots([]browserDataRoot{{Browser: "Google Chrome", Path: chromeRoot}})
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}
	if profiles[0].ProfileDir != "Default" || profiles[0].Email != "vanneth@gmail.com" {
		t.Fatalf("expected Default profile first, got %+v", profiles[0])
	}

	if got := resolveRequestedChromeProfile("fresh", profiles); got != nil {
		t.Fatalf("expected nil for fresh profile, got %+v", got)
	}
	if got := resolveRequestedChromeProfile("", profiles); got == nil || got.ProfileDir != "Default" {
		t.Fatalf("expected Default for empty request, got %+v", got)
	}
	if got := resolveRequestedChromeProfile("Profile 1", profiles); got == nil || got.Email != "work@gmail.com" {
		t.Fatalf("expected Profile 1, got %+v", got)
	}

	dest := filepath.Join(tmp, "seeded")
	if err := seedProfileFromChrome(profiles[0], dest); err != nil {
		t.Fatalf("seedProfileFromChrome failed: %v", err)
	}
	gotCookies, err := os.ReadFile(filepath.Join(dest, "Default", "Cookies"))
	if err != nil || string(gotCookies) != "cookie-bytes" {
		t.Fatalf("expected seeded Cookies file, got %q err=%v", string(gotCookies), err)
	}
}
