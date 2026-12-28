package geminiauth

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type ChromeProfile struct {
	ID          string `json:"id"`
	Browser     string `json:"browser"`
	UserDataDir string `json:"userDataDir"`
	ProfileDir  string `json:"profileDir"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email,omitempty"`
}

type browserDataRoot struct {
	Browser string
	Path    string
}

func candidateBrowserDataRoots() []browserDataRoot {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil
	}
	switch runtime.GOOS {
	case "darwin":
		base := filepath.Join(home, "Library", "Application Support")
		return []browserDataRoot{
			{Browser: "Google Chrome", Path: filepath.Join(base, "Google", "Chrome")},
			{Browser: "Brave", Path: filepath.Join(base, "BraveSoftware", "Brave-Browser")},
			{Browser: "Microsoft Edge", Path: filepath.Join(base, "Microsoft Edge")},
			{Browser: "Chromium", Path: filepath.Join(base, "Chromium")},
		}
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		return []browserDataRoot{
			{Browser: "Google Chrome", Path: filepath.Join(localAppData, "Google", "Chrome", "User Data")},
			{Browser: "Brave", Path: filepath.Join(localAppData, "BraveSoftware", "Brave-Browser", "User Data")},
			{Browser: "Microsoft Edge", Path: filepath.Join(localAppData, "Microsoft", "Edge", "User Data")},
			{Browser: "Chromium", Path: filepath.Join(localAppData, "Chromium", "User Data")},
		}
	default:
		cfg := filepath.Join(home, ".config")
		return []browserDataRoot{
			{Browser: "Google Chrome", Path: filepath.Join(cfg, "google-chrome")},
			{Browser: "Chromium", Path: filepath.Join(cfg, "chromium")},
			{Browser: "Brave", Path: filepath.Join(cfg, "BraveSoftware", "Brave-Browser")},
			{Browser: "Microsoft Edge", Path: filepath.Join(cfg, "microsoft-edge")},
		}
	}
}

func DiscoverChromeProfiles() []ChromeProfile {
	return discoverChromeProfilesFromRoots(candidateBrowserDataRoots())
}

func discoverChromeProfilesFromRoots(roots []browserDataRoot) []ChromeProfile {
	var out []ChromeProfile
	for _, root := range roots {
		info, err := os.Stat(root.Path)
		if err != nil || !info.IsDir() {
			continue
		}
		profiles := readChromeLocalStateProfiles(root.Browser, root.Path)
		if len(profiles) == 0 {
			defDir := filepath.Join(root.Path, "Default")
			if st, sErr := os.Stat(defDir); sErr == nil && st.IsDir() {
				profiles = append(profiles, ChromeProfile{
					ID:          root.Browser + "::Default",
					Browser:     root.Browser,
					UserDataDir: root.Path,
					ProfileDir:  "Default",
					DisplayName: "Default",
				})
			}
		}
		out = append(out, profiles...)
	}
	return out
}

func readChromeLocalStateProfiles(browserName, userDataDir string) []ChromeProfile {
	raw, err := os.ReadFile(filepath.Join(userDataDir, "Local State"))
	if err != nil || len(raw) == 0 {
		return nil
	}
	var parsed struct {
		Profile struct {
			InfoCache map[string]struct {
				Name     string `json:"name"`
				GaiaName string `json:"gaia_name"`
				UserName string `json:"user_name"`
			} `json:"info_cache"`
		} `json:"profile"`
	}
	if json.Unmarshal(raw, &parsed) != nil || len(parsed.Profile.InfoCache) == 0 {
		return nil
	}
	var profiles []ChromeProfile
	for dirName, meta := range parsed.Profile.InfoCache {
		if strings.TrimSpace(dirName) == "" {
			continue
		}
		if st, sErr := os.Stat(filepath.Join(userDataDir, dirName)); sErr != nil || !st.IsDir() {
			continue
		}
		display := strings.TrimSpace(meta.GaiaName)
		if display == "" {
			display = strings.TrimSpace(meta.Name)
		}
		if display == "" {
			display = dirName
		}
		email := strings.TrimSpace(meta.UserName)
		if !isValidUserEmail(email) {
			email = ""
		}
		profiles = append(profiles, ChromeProfile{
			ID:          browserName + "::" + dirName,
			Browser:     browserName,
			UserDataDir: userDataDir,
			ProfileDir:  dirName,
			DisplayName: display,
			Email:       email,
		})
	}
	sort.Slice(profiles, func(i, j int) bool {
		if profiles[i].ProfileDir == "Default" && profiles[j].ProfileDir != "Default" {
			return true
		}
		if profiles[j].ProfileDir == "Default" && profiles[i].ProfileDir != "Default" {
			return false
		}
		if (profiles[i].Email != "") != (profiles[j].Email != "") {
			return profiles[i].Email != ""
		}
		return profiles[i].ProfileDir < profiles[j].ProfileDir
	})
	return profiles
}

func resolveRequestedChromeProfile(requested string, profiles []ChromeProfile) *ChromeProfile {
	req := strings.TrimSpace(requested)
	if strings.EqualFold(req, "fresh") || strings.EqualFold(req, "guest") || strings.EqualFold(req, "none") {
		return nil
	}
	if len(profiles) == 0 {
		return nil
	}
	if req == "" || strings.EqualFold(req, "auto") {
		cp := profiles[0]
		return &cp
	}
	for _, p := range profiles {
		if strings.EqualFold(p.ID, req) || strings.EqualFold(p.ProfileDir, req) || (p.Email != "" && strings.EqualFold(p.Email, req)) {
			cp := p
			return &cp
		}
	}
	return nil
}

// shouldSeedExternalChromeProfile reports whether copying an existing Chrome
// profile into an isolated studio profile is safe on the given OS.
// On Windows, Chrome locks Network/Cookies and uses DPAPI/App-Bound encryption
// tied to Local State, so copying external profile files breaks isolated launch.
func shouldSeedExternalChromeProfile(goos string) bool {
	return goos != "windows"
}

// cleanStaleProfileLocks removes leftover Chromium singleton lock files in an
// isolated studio profile directory before launching a fresh browser instance.
func cleanStaleProfileLocks(profileDir string) {
	if strings.TrimSpace(profileDir) == "" {
		return
	}
	for _, name := range []string{"SingletonLock", "SingletonSocket", "SingletonCookie", "lockfile"} {
		_ = os.Remove(filepath.Join(profileDir, name))
	}
}

// seedProfileFromChrome copies lightweight session/cookie files from an existing
// Chrome profile into our isolated studio profile directory so the sign-in window
// opens already signed in while still supporting CDP remote debugging alongside
// the user's running Chrome browser.
func seedProfileFromChrome(src ChromeProfile, destUserDataDir string) error {
	if err := os.MkdirAll(destUserDataDir, 0o700); err != nil {
		return err
	}
	_ = copyFileIfExists(
		filepath.Join(src.UserDataDir, "Local State"),
		filepath.Join(destUserDataDir, "Local State"),
	)

	srcProfile := filepath.Join(src.UserDataDir, src.ProfileDir)
	dstProfile := filepath.Join(destUserDataDir, src.ProfileDir)
	if err := os.MkdirAll(dstProfile, 0o700); err != nil {
		return err
	}

	files := []string{
		"Cookies",
		"Cookies-journal",
		"Cookies-wal",
		"Cookies-shm",
		filepath.Join("Network", "Cookies"),
		filepath.Join("Network", "Cookies-journal"),
		filepath.Join("Network", "Cookies-wal"),
		filepath.Join("Network", "Cookies-shm"),
		filepath.Join("Network", "Trust Tokens"),
		filepath.Join("Network", "Trust Tokens-journal"),
		"Preferences",
		"Secure Preferences",
		"Web Data",
		"Account Web Data",
		"Login Data",
		"Login Data For Account",
	}
	for _, rel := range files {
		_ = copyFileIfExists(filepath.Join(srcProfile, rel), filepath.Join(dstProfile, rel))
	}

	// Copy Local Storage leveldb files (small, keeps Google/Gemini session state)
	srcLS := filepath.Join(srcProfile, "Local Storage", "leveldb")
	dstLS := filepath.Join(dstProfile, "Local Storage", "leveldb")
	if entries, err := os.ReadDir(srcLS); err == nil {
		_ = os.MkdirAll(dstLS, 0o700)
		for _, e := range entries {
			if e.IsDir() || e.Name() == "LOCK" {
				continue
			}
			_ = copyFileIfExists(filepath.Join(srcLS, e.Name()), filepath.Join(dstLS, e.Name()))
		}
	}
	return nil
}

const chromeSourceFileName = "chrome_source.json"

func saveChromeProfileSource(accountDir string, src *ChromeProfile) {
	path := filepath.Join(accountDir, chromeSourceFileName)
	if src == nil {
		_ = os.Remove(path)
		return
	}
	_ = os.MkdirAll(accountDir, 0o700)
	if raw, err := json.MarshalIndent(src, "", "  "); err == nil {
		_ = os.WriteFile(path, raw, 0o600)
	}
}

func loadChromeProfileSource(accountDir string) *ChromeProfile {
	raw, err := os.ReadFile(filepath.Join(accountDir, chromeSourceFileName))
	if err != nil || len(raw) == 0 {
		return nil
	}
	var src ChromeProfile
	if json.Unmarshal(raw, &src) != nil {
		return nil
	}
	if strings.TrimSpace(src.UserDataDir) == "" || strings.TrimSpace(src.ProfileDir) == "" {
		return nil
	}
	if st, err := os.Stat(filepath.Join(src.UserDataDir, src.ProfileDir)); err != nil || !st.IsDir() {
		return nil
	}
	return &src
}

func resolveAccountChromeSource(accountDir, email string, discovered []ChromeProfile) *ChromeProfile {
	if saved := loadChromeProfileSource(accountDir); saved != nil {
		return saved
	}
	wantEmail := strings.ToLower(strings.TrimSpace(email))
	if wantEmail == "" {
		return nil
	}
	for _, p := range discovered {
		if strings.ToLower(strings.TrimSpace(p.Email)) == wantEmail {
			cp := p
			saveChromeProfileSource(accountDir, &cp)
			return &cp
		}
	}
	return nil
}

func copyFileIfExists(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil || info.IsDir() {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
