package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/procutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	Version   = "v1.0.0"
	RepoOwner = "vanneth-dev"
	RepoName  = "khmer-reel-studio"

	autoWorkerOnce  sync.Once
	applyMu         sync.Mutex
	beforeRestartMu sync.Mutex
	beforeRestartFn func()
)

type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type githubRelease struct {
	TagName     string         `json:"tag_name"`
	Name        string         `json:"name"`
	Body        string         `json:"body"`
	HTMLURL     string         `json:"html_url"`
	PublishedAt string         `json:"published_at"`
	Assets      []ReleaseAsset `json:"assets"`
}

type UpdateInfo struct {
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	Mode            string `json:"mode,omitempty"`
	BehindCount     int    `json:"behindCount,omitempty"`
	ReleaseName     string `json:"releaseName"`
	ReleaseNotes    string `json:"releaseNotes"`
	ReleaseURL      string `json:"releaseUrl"`
	PublishedAt     string `json:"publishedAt"`
	AssetName       string `json:"assetName"`
	AssetURL        string `json:"assetUrl"`
	AssetSize       int64  `json:"assetSize"`
	ChecksumURL     string `json:"checksumUrl"`
	Platform        string `json:"platform"`
	CheckedAt       string `json:"checkedAt"`
	Error           string `json:"error,omitempty"`
}

type ApplyResult struct {
	Updated        bool   `json:"updated"`
	Previous       string `json:"previousVersion"`
	NewVersion     string `json:"newVersion"`
	BackupZip      string `json:"backupZip,omitempty"`
	RestartPending bool   `json:"restartPending"`
	Message        string `json:"message"`
}

type PendingUpdateState struct {
	PreviousVersion  string `json:"previousVersion"`
	NewVersion       string `json:"newVersion"`
	BackupZip        string `json:"backupZip"`
	BinaryPath       string `json:"binaryPath"`
	BinaryBackupPath string `json:"binaryBackupPath"`
	CreatedAt        string `json:"createdAt"`
	Attempts         int    `json:"attempts"`
}

func Check(ctx context.Context) UpdateInfo {
	return CheckForRoot(ctx, "")
}

func CheckForRoot(ctx context.Context, studioRoot string) UpdateInfo {
	if isGitRepo(studioRoot) {
		return checkGitUpdate(ctx, studioRoot)
	}
	return checkGitHubRelease(ctx)
}

func extraToolDirs() []string {
	home, _ := os.UserHomeDir()
	var dirs []string
	switch runtime.GOOS {
	case "darwin":
		dirs = append(dirs,
			"/opt/homebrew/bin",
			"/usr/local/go/bin",
			"/usr/local/bin",
		)
		if home != "" {
			dirs = append(dirs,
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, ".volta", "bin"),
				filepath.Join(home, ".asdf", "shims"),
			)
			if matches, err := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin")); err == nil && len(matches) > 0 {
				dirs = append(dirs, matches[len(matches)-1])
			}
		}
	case "linux":
		dirs = append(dirs, "/usr/local/go/bin", "/usr/local/bin")
		if home != "" {
			dirs = append(dirs,
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".local", "bin"),
			)
			if matches, err := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin")); err == nil && len(matches) > 0 {
				dirs = append(dirs, matches[len(matches)-1])
			}
		}
	case "windows":
		dirs = append(dirs, `C:\Program Files\Go\bin`, `C:\Program Files\nodejs`)
		if home != "" {
			dirs = append(dirs, filepath.Join(home, "go", "bin"))
		}
	}
	return dirs
}

func augmentedToolEnv() []string {
	env := os.Environ()
	sep := string(os.PathListSeparator)
	curPath := os.Getenv("PATH")
	seen := make(map[string]bool)
	for _, p := range filepath.SplitList(curPath) {
		if p != "" {
			seen[p] = true
		}
	}
	var prefix []string
	for _, d := range extraToolDirs() {
		if d == "" || seen[d] {
			continue
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			prefix = append(prefix, d)
			seen[d] = true
		}
	}
	if len(prefix) == 0 {
		return env
	}
	newPath := strings.Join(prefix, sep)
	if curPath != "" {
		newPath = newPath + sep + curPath
	}
	out := make([]string, 0, len(env)+1)
	replaced := false
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") || (runtime.GOOS == "windows" && strings.HasPrefix(strings.ToUpper(kv), "PATH=")) {
			out = append(out, "PATH="+newPath)
			replaced = true
		} else {
			out = append(out, kv)
		}
	}
	if !replaced {
		out = append(out, "PATH="+newPath)
	}
	return out
}

func appendEnvFlag(env []string, key, flag string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	found := false
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			val := strings.TrimSpace(strings.TrimPrefix(kv, prefix))
			if !strings.Contains(val, flag) {
				if val != "" {
					val = val + " " + flag
				} else {
					val = flag
				}
			}
			out = append(out, prefix+val)
			found = true
		} else {
			out = append(out, kv)
		}
	}
	if !found {
		out = append(out, prefix+flag)
	}
	return out
}

func findToolBinary(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	candidates := []string{name}
	if runtime.GOOS == "windows" {
		candidates = append(candidates, name+".exe", name+".cmd")
	}
	for _, dir := range extraToolDirs() {
		for _, c := range candidates {
			p := filepath.Join(dir, c)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("%s not found in PATH or standard install directories", name)
}

func isGitRepo(root string) bool {
	if strings.TrimSpace(root) == "" {
		return false
	}
	if _, err := findToolBinary("git"); err != nil {
		return false
	}
	_, err := os.Stat(filepath.Join(root, ".git"))
	return err == nil
}

func runGitCmd(ctx context.Context, dir string, args ...string) (string, error) {
	gitBin, err := findToolBinary("git")
	if err != nil {
		gitBin = "git"
	}
	c := procutil.HideWindow(exec.CommandContext(ctx, gitBin, args...))
	c.Dir = dir
	c.Env = augmentedToolEnv()
	out, err := c.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func checkGitUpdate(ctx context.Context, root string) UpdateInfo {
	info := UpdateInfo{
		CurrentVersion: Version,
		Mode:           "git",
		Platform:       runtime.GOOS + "-" + runtime.GOARCH,
		CheckedAt:      time.Now().UTC().Format(time.RFC3339),
		ReleaseURL:     fmt.Sprintf("https://github.com/%s/%s/commits/main", RepoOwner, RepoName),
	}

	gitCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	localSHA, err := runGitCmd(gitCtx, root, "rev-parse", "--short", "HEAD")
	if err != nil {
		info.Error = "Could not read local Git commit: " + err.Error()
		return info
	}
	info.CurrentVersion = localSHA

	branch, err := runGitCmd(gitCtx, root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || branch == "" || branch == "HEAD" {
		branch = "main"
	}

	if _, fetchErr := runGitCmd(gitCtx, root, "fetch", "--quiet", "origin", branch); fetchErr != nil {
		info.Error = "Could not fetch updates from Git origin: " + fetchErr.Error()
		return info
	}

	upstream := "origin/" + branch
	remoteSHA, err := runGitCmd(gitCtx, root, "rev-parse", "--short", upstream)
	if err != nil {
		info.LatestVersion = localSHA
		return info
	}
	info.LatestVersion = remoteSHA

	behindStr, err := runGitCmd(gitCtx, root, "rev-list", "--count", "HEAD.."+upstream)
	if err == nil {
		info.BehindCount, _ = strconv.Atoi(strings.TrimSpace(behindStr))
	}
	info.UpdateAvailable = info.BehindCount > 0
	if info.UpdateAvailable {
		info.ReleaseName = fmt.Sprintf("%d new commit(s) on %s", info.BehindCount, upstream)
		if notes, nErr := runGitCmd(gitCtx, root, "log", "--oneline", "-n", "5", "HEAD.."+upstream); nErr == nil {
			info.ReleaseNotes = notes
		}
	}
	return info
}

func checkGitHubRelease(ctx context.Context) UpdateInfo {
	info := UpdateInfo{
		CurrentVersion: Version,
		Mode:           "release",
		Platform:       runtime.GOOS + "-" + runtime.GOARCH,
		CheckedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Khmer-Reel-Studio-Updater/"+Version)
	if tok := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	} else if tok := strings.TrimSpace(os.Getenv("GH_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		info.Error = "Unable to reach GitHub Releases: " + err.Error()
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		info.LatestVersion = Version
		info.ReleaseURL = fmt.Sprintf("https://github.com/%s/%s/releases", RepoOwner, RepoName)
		return info
	}
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return checkGitHubReleaseWebFallback(ctx, info)
	}
	if resp.StatusCode != http.StatusOK {
		info.Error = fmt.Sprintf("GitHub API returned HTTP %d", resp.StatusCode)
		return info
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		info.Error = "Failed to parse release metadata: " + err.Error()
		return info
	}

	info.LatestVersion = strings.TrimSpace(rel.TagName)
	info.ReleaseName = rel.Name
	info.ReleaseNotes = rel.Body
	info.ReleaseURL = rel.HTMLURL
	info.PublishedAt = rel.PublishedAt
	info.UpdateAvailable = isNewerVersion(info.LatestVersion, Version)

	asset, checksumURL := matchAsset(rel.Assets)
	if asset != nil {
		info.AssetName = asset.Name
		info.AssetURL = asset.BrowserDownloadURL
		info.AssetSize = asset.Size
	}
	info.ChecksumURL = checksumURL
	return info
}

// checkGitHubReleaseWebFallback resolves the latest release tag via github.com redirect
// when api.github.com returns HTTP 403/429 (unauthenticated rate limit).
func checkGitHubReleaseWebFallback(ctx context.Context, info UpdateInfo) UpdateInfo {
	webURL := fmt.Sprintf("https://github.com/%s/%s/releases/latest", RepoOwner, RepoName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, webURL, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("User-Agent", "Khmer-Reel-Studio-Updater/"+Version)

	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		info.Error = "Unable to reach GitHub Releases: " + err.Error()
		return info
	}
	defer resp.Body.Close()

	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if idx := strings.LastIndex(loc, "/releases/tag/"); idx >= 0 {
		tag := strings.TrimSpace(loc[idx+len("/releases/tag/"):])
		info.LatestVersion = tag
		info.ReleaseURL = loc
		info.UpdateAvailable = isNewerVersion(tag, Version)
		return info
	}

	// No published releases yet or non-tag redirect — treat as up to date without error.
	info.LatestVersion = Version
	info.ReleaseURL = fmt.Sprintf("https://github.com/%s/%s/releases", RepoOwner, RepoName)
	info.UpdateAvailable = false
	return info
}

func Apply(ctx context.Context) (ApplyResult, error) {
	return ApplyWithBackup(ctx, "")
}

func ApplyWithBackup(ctx context.Context, studioRoot string) (ApplyResult, error) {
	return ApplyWithOptions(ctx, studioRoot, false)
}

func ApplyWithOptions(ctx context.Context, studioRoot string, forceRebuild bool) (ApplyResult, error) {
	if !applyMu.TryLock() {
		return ApplyResult{}, errors.New("an update is already in progress")
	}
	defer applyMu.Unlock()

	if isGitRepo(studioRoot) {
		return applyGitUpdateWithBackup(ctx, studioRoot, forceRebuild)
	}
	info := Check(ctx)
	if info.Error != "" {
		return ApplyResult{}, errors.New(info.Error)
	}
	if !info.UpdateAvailable {
		return ApplyResult{
			Updated:    false,
			Previous:   Version,
			NewVersion: info.LatestVersion,
			Message:    "You are already on the latest version.",
		}, nil
	}
	if info.AssetURL == "" {
		return ApplyResult{}, fmt.Errorf("no downloadable package found for %s in release %s", info.Platform, info.LatestVersion)
	}

	exePath, err := os.Executable()
	if err != nil {
		return ApplyResult{}, err
	}
	if resolved, rErr := filepath.EvalSymlinks(exePath); rErr == nil {
		exePath = resolved
	}

	tmpDir, err := os.MkdirTemp("", "khmer-reel-update-*")
	if err != nil {
		return ApplyResult{}, err
	}
	defer os.RemoveAll(tmpDir)

	downloadPath := filepath.Join(tmpDir, info.AssetName)
	if err := downloadFile(ctx, info.AssetURL, downloadPath); err != nil {
		return ApplyResult{}, fmt.Errorf("download failed: %w", err)
	}

	if info.ChecksumURL != "" {
		if err := verifyChecksum(ctx, info.ChecksumURL, info.AssetName, downloadPath); err != nil {
			return ApplyResult{}, fmt.Errorf("checksum verification failed: %w", err)
		}
	}

	newBinPath, err := extractOrLocateBinary(downloadPath, tmpDir)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("extract failed: %w", err)
	}

	backupZip := ""
	if strings.TrimSpace(studioRoot) != "" {
		if zp, bErr := BackupStudioData(studioRoot); bErr == nil {
			backupZip = zp
		}
	}

	if err := replaceExecutable(exePath, newBinPath); err != nil {
		return ApplyResult{}, fmt.Errorf("install failed: %w", err)
	}

	if strings.TrimSpace(studioRoot) != "" {
		_ = writePendingUpdate(studioRoot, PendingUpdateState{
			PreviousVersion:  Version,
			NewVersion:       info.LatestVersion,
			BackupZip:        backupZip,
			BinaryPath:       exePath,
			BinaryBackupPath: exePath + ".old",
			CreatedAt:        time.Now().UTC().Format(time.RFC3339),
			Attempts:         0,
		})
	}

	go func() {
		time.Sleep(1200 * time.Millisecond)
		relaunchSelf(exePath)
	}()

	return ApplyResult{
		Updated:        true,
		Previous:       Version,
		NewVersion:     info.LatestVersion,
		BackupZip:      backupZip,
		RestartPending: true,
		Message:        fmt.Sprintf("Data backed up and updated to %s. Restarting Khmer Reel Studio...", info.LatestVersion),
	}, nil
}

func applyGitUpdateWithBackup(ctx context.Context, studioRoot string, forceRebuild bool) (ApplyResult, error) {
	info := checkGitUpdate(ctx, studioRoot)
	if info.Error != "" && !forceRebuild {
		return ApplyResult{}, errors.New(info.Error)
	}
	if !info.UpdateAvailable && !forceRebuild {
		return ApplyResult{
			Updated:    false,
			Previous:   info.CurrentVersion,
			NewVersion: info.LatestVersion,
			Message:    fmt.Sprintf("You are already on the latest version (%s).", info.CurrentVersion),
		}, nil
	}

	backupZip := ""
	if zp, bErr := BackupStudioData(studioRoot); bErr == nil {
		backupZip = zp
	}

	pulled := false
	if info.UpdateAvailable {
		if out, err := runGitCmd(ctx, studioRoot, "pull", "--ff-only"); err != nil {
			return ApplyResult{}, fmt.Errorf("git pull failed (%s): please commit or stash local changes first", strings.TrimSpace(out))
		}
		pulled = true
	}

	newSHA, _ := runGitCmd(ctx, studioRoot, "rev-parse", "--short", "HEAD")
	if newSHA == "" {
		newSHA = info.LatestVersion
	}
	if newSHA == "" {
		newSHA = info.CurrentVersion
	}

	toolEnv := augmentedToolEnv()

	// Rebuild frontend bundle if npm + node_modules exist
	feDir := filepath.Join(studioRoot, "frontend")
	if _, err := os.Stat(filepath.Join(feDir, "node_modules")); err == nil {
		npmBin, nErr := findToolBinary("npm")
		if nErr != nil {
			return ApplyResult{}, fmt.Errorf("frontend rebuild failed: %w", nErr)
		}
		feCmd := procutil.HideWindow(exec.CommandContext(ctx, npmBin, "run", "build"))
		feCmd.Dir = feDir
		feCmd.Env = toolEnv
		if out, fErr := feCmd.CombinedOutput(); fErr != nil {
			return ApplyResult{}, fmt.Errorf("frontend build failed: %s", strings.TrimSpace(string(out)))
		}
	}

	// Rebuild Go binary if go toolchain is available
	goBin, goErr := findToolBinary("go")
	if goErr != nil {
		return ApplyResult{
			Updated:        pulled,
			Previous:       info.CurrentVersion,
			NewVersion:     newSHA,
			BackupZip:      backupZip,
			RestartPending: false,
			Message:        fmt.Sprintf("Could not auto-rebuild (%s): %v", newSHA, goErr),
		}, nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return ApplyResult{}, err
	}
	if resolved, rErr := filepath.EvalSymlinks(exePath); rErr == nil {
		exePath = resolved
	}

	tmpDir, err := os.MkdirTemp("", "khmer-reel-rebuild-*")
	if err != nil {
		return ApplyResult{}, err
	}
	defer os.RemoveAll(tmpDir)

	binName := "khmer-reel-studio"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	builtBin := filepath.Join(tmpDir, binName)

	buildCmd := procutil.HideWindow(exec.CommandContext(ctx, goBin, "build", "-o", builtBin, "./cmd/server"))
	buildCmd.Dir = studioRoot
	buildCmd.Env = toolEnv
	lowerExePath := strings.ToLower(filepath.ToSlash(exePath))
	isDesktopBin := strings.Contains(lowerExePath, "/desktop/") ||
		strings.Contains(lowerExePath, "desktop") ||
		strings.Contains(lowerExePath, ".app/contents/macos/")
	if isDesktopBin {
		desktopDir := filepath.Join(studioRoot, "desktop")
		if _, sErr := os.Stat(filepath.Join(desktopDir, "go.mod")); sErr == nil {
			buildArgs := []string{"build", "-tags", "desktop,production"}
			if runtime.GOOS == "windows" {
				buildArgs = append(buildArgs, "-ldflags", "-H windowsgui")
			}
			buildArgs = append(buildArgs, "-o", builtBin, ".")
			buildCmd = procutil.HideWindow(exec.CommandContext(ctx, goBin, buildArgs...))
			buildCmd.Dir = desktopDir
			desktopEnv := toolEnv
			if runtime.GOOS == "darwin" {
				desktopEnv = appendEnvFlag(desktopEnv, "CGO_LDFLAGS", "-framework UniformTypeIdentifiers")
			}
			buildCmd.Env = desktopEnv
		}
	}
	if out, bErr := buildCmd.CombinedOutput(); bErr != nil {
		return ApplyResult{}, fmt.Errorf("rebuild failed (%s): %s", newSHA, strings.TrimSpace(string(out)))
	}

	// If running via `go run` (temporary go-build binary), don't replace temp binary
	if strings.Contains(exePath, "go-build") {
		msg := fmt.Sprintf("Backed up data and rebuilt (%s). Restart your dev server to use it.", newSHA)
		if pulled {
			msg = fmt.Sprintf("Backed up data, pulled %s → %s, and verified rebuild. Restart your dev server to use it.", info.CurrentVersion, newSHA)
		}
		return ApplyResult{
			Updated:        true,
			Previous:       info.CurrentVersion,
			NewVersion:     newSHA,
			BackupZip:      backupZip,
			RestartPending: false,
			Message:        msg,
		}, nil
	}

	if err := replaceExecutable(exePath, builtBin); err != nil {
		return ApplyResult{}, fmt.Errorf("rebuilt %s but failed to replace binary: %w", newSHA, err)
	}

	_ = writePendingUpdate(studioRoot, PendingUpdateState{
		PreviousVersion:  info.CurrentVersion,
		NewVersion:       newSHA,
		BackupZip:        backupZip,
		BinaryPath:       exePath,
		BinaryBackupPath: exePath + ".old",
		CreatedAt:        time.Now().UTC().Format(time.RFC3339),
		Attempts:         0,
	})

	go func() {
		time.Sleep(800 * time.Millisecond)
		relaunchSelf(exePath)
	}()

	msg := fmt.Sprintf("Backed up data, rebuilt (%s), and restarting Khmer Reel Studio...", newSHA)
	if pulled {
		msg = fmt.Sprintf("Backed up data, pulled %s → %s, rebuilt, and restarting Khmer Reel Studio...", info.CurrentVersion, newSHA)
	}
	return ApplyResult{
		Updated:        true,
		Previous:       info.CurrentVersion,
		NewVersion:     newSHA,
		BackupZip:      backupZip,
		RestartPending: true,
		Message:        msg,
	}, nil
}

func BackupStudioData(studioRoot string) (string, error) {
	if strings.TrimSpace(studioRoot) == "" {
		return "", errors.New("studio root is empty")
	}
	backupDir := filepath.Join(studioRoot, "studio", "backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", err
	}
	zipPath := filepath.Join(backupDir, "backup-"+time.Now().UTC().Format("20060102-150405")+".zip")
	f, err := os.Create(zipPath)
	if err != nil {
		return "", err
	}
	zw := zip.NewWriter(f)

	addPath := func(rel string) {
		abs := filepath.Join(studioRoot, rel)
		info, err := os.Stat(abs)
		if err != nil {
			return
		}
		if !info.IsDir() {
			_ = addFileToZip(zw, abs, filepath.ToSlash(rel))
			return
		}
		_ = filepath.Walk(abs, func(p string, fi os.FileInfo, walkErr error) error {
			if walkErr != nil || fi == nil || fi.IsDir() {
				return nil
			}
			relPath, rErr := filepath.Rel(studioRoot, p)
			if rErr != nil {
				return nil
			}
			_ = addFileToZip(zw, p, filepath.ToSlash(relPath))
			return nil
		})
	}

	addPath(filepath.Join("studio", "studio.db"))
	addPath("memory.json")
	addPath(".env")
	addPath(filepath.Join("studio", "gemini-auth"))

	if err := zw.Close(); err != nil {
		_ = f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	return zipPath, nil
}

func addFileToZip(zw *zip.Writer, absPath, zipName string) error {
	in, err := os.Open(absPath)
	if err != nil {
		return err
	}
	defer in.Close()
	w, err := zw.Create(zipName)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, in)
	return err
}

func pendingUpdatePath(studioRoot string) string {
	return filepath.Join(studioRoot, "studio", ".pending-update.json")
}

func writePendingUpdate(studioRoot string, st PendingUpdateState) error {
	p := pendingUpdatePath(studioRoot)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, raw, 0o644)
}

func VerifyPostUpdateOrRollback(studioRoot string) (bool, string) {
	if strings.TrimSpace(studioRoot) == "" {
		return false, ""
	}
	p := pendingUpdatePath(studioRoot)
	raw, err := os.ReadFile(p)
	if err != nil {
		return false, ""
	}
	var st PendingUpdateState
	if err := json.Unmarshal(raw, &st); err != nil {
		_ = os.Remove(p)
		return false, ""
	}
	if st.Attempts >= 1 {
		if st.BinaryBackupPath != "" && st.BinaryPath != "" {
			if _, statErr := os.Stat(st.BinaryBackupPath); statErr == nil {
				_ = os.Rename(st.BinaryBackupPath, st.BinaryPath)
			}
		}
		if st.BackupZip != "" {
			if _, statErr := os.Stat(st.BackupZip); statErr == nil {
				_ = unzip(st.BackupZip, studioRoot)
			}
		}
		_ = os.Remove(p)
		return true, fmt.Sprintf("Rolled back failed update %s to %s", st.NewVersion, st.PreviousVersion)
	}
	_ = os.Remove(p)
	return false, fmt.Sprintf("Verified healthy startup after update to %s", st.NewVersion)
}

func matchAsset(assets []ReleaseAsset) (*ReleaseAsset, string) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	var checksumURL string
	for _, a := range assets {
		lower := strings.ToLower(a.Name)
		if strings.Contains(lower, "checksum") || strings.HasSuffix(lower, ".sha256") {
			checksumURL = a.BrowserDownloadURL
		}
	}

	patterns := []string{
		fmt.Sprintf("%s-%s", goos, goarch),
		fmt.Sprintf("%s_%s", goos, goarch),
	}
	if goos == "darwin" {
		patterns = append(patterns, "macos-"+goarch, "macos-universal", "darwin-universal")
	}
	if goos == "windows" {
		patterns = append(patterns, "win-"+goarch, "windows")
	}

	for _, pat := range patterns {
		for i := range assets {
			lower := strings.ToLower(assets[i].Name)
			if strings.Contains(lower, "checksum") || strings.HasSuffix(lower, ".sha256") {
				continue
			}
			if strings.Contains(lower, pat) {
				return &assets[i], checksumURL
			}
		}
	}
	return nil, checksumURL
}

func downloadFile(ctx context.Context, url string, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Khmer-Reel-Studio-Updater/"+Version)
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d downloading update", resp.StatusCode)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

func verifyChecksum(ctx context.Context, checksumURL, assetName, filePath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Khmer-Reel-Studio-Updater/"+Version)
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var expected string
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == assetName {
			expected = strings.ToLower(fields[0])
			break
		}
	}
	if expected == "" {
		return nil
	}

	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expected {
		return fmt.Errorf("sha256 mismatch: expected %s, got %s", expected, actual)
	}
	return nil
}

func extractOrLocateBinary(archivePath, tmpDir string) (string, error) {
	lower := strings.ToLower(archivePath)
	if strings.HasSuffix(lower, ".zip") {
		extractDir := filepath.Join(tmpDir, "unzipped")
		if err := unzip(archivePath, extractDir); err != nil {
			return "", err
		}
		return findBinaryInDir(extractDir)
	}
	if strings.HasSuffix(lower, ".tar.gz") || strings.HasSuffix(lower, ".tgz") {
		extractDir := filepath.Join(tmpDir, "untarred")
		if err := untarGz(archivePath, extractDir); err != nil {
			return "", err
		}
		return findBinaryInDir(extractDir)
	}
	if err := os.Chmod(archivePath, 0o755); err != nil {
		return "", err
	}
	return archivePath, nil
}

func findBinaryInDir(root string) (string, error) {
	var best string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		name := strings.ToLower(info.Name())
		if runtime.GOOS == "windows" && strings.HasSuffix(name, ".exe") {
			best = path
			return filepath.SkipAll
		}
		if runtime.GOOS == "darwin" && strings.Contains(path, ".app/Contents/MacOS/") {
			best = path
			return filepath.SkipAll
		}
		if name == "khmer-reel-studio" || name == "khmer reel studio" {
			best = path
			return filepath.SkipAll
		}
		return nil
	})
	if best == "" {
		return "", errors.New("could not locate application binary inside update archive")
	}
	_ = os.Chmod(best, 0o755)
	return best, nil
}

func replaceExecutable(currentPath, newBinPath string) error {
	dir := filepath.Dir(currentPath)
	stagedPath := filepath.Join(dir, ".update-new-"+filepath.Base(currentPath))
	if err := copyFile(newBinPath, stagedPath, 0o755); err != nil {
		return err
	}
	backupPath := currentPath + ".old"
	_ = os.Remove(backupPath)
	if err := os.Rename(currentPath, backupPath); err != nil {
		_ = os.Remove(stagedPath)
		return err
	}
	if err := os.Rename(stagedPath, currentPath); err != nil {
		_ = os.Rename(backupPath, currentPath)
		return err
	}
	return nil
}

// RegisterBeforeRestart registers a cleanup hook invoked right before the app exits to relaunch.
func RegisterBeforeRestart(fn func()) {
	beforeRestartMu.Lock()
	beforeRestartFn = fn
	beforeRestartMu.Unlock()
}

func runBeforeRestart() {
	beforeRestartMu.Lock()
	fn := beforeRestartFn
	beforeRestartMu.Unlock()
	if fn != nil {
		fn()
	}
}

// CanSelfRestart checks whether the current executable can safely relaunch itself.
func CanSelfRestart() (exePath string, ok bool, reason string) {
	exe, err := os.Executable()
	if err != nil {
		return "", false, fmt.Sprintf("Cannot locate current executable: %v", err)
	}
	if resolved, rErr := filepath.EvalSymlinks(exe); rErr == nil {
		exe = resolved
	}
	if strings.Contains(exe, "go-build") {
		return exe, false, "Running in dev mode (go run) — restart your terminal process manually."
	}
	return exe, true, ""
}

// RestartSelf schedules a clean self-relaunch after delay using the same path as post-update restarts.
func RestartSelf(delay time.Duration) error {
	exePath, ok, reason := CanSelfRestart()
	if !ok {
		return errors.New(reason)
	}
	go func() {
		if delay > 0 {
			time.Sleep(delay)
		}
		relaunchSelf(exePath)
	}()
	return nil
}

func resolveRelaunchTarget(goos, exePath string) (kind string, target string) {
	if goos == "darwin" {
		if idx := strings.Index(exePath, ".app/Contents/MacOS/"); idx >= 0 {
			return "darwin_app", exePath[:idx+4]
		}
	}
	if goos == "windows" {
		return "windows_exe", exePath
	}
	return "unix_bin", exePath
}

func relaunchSelf(exePath string) {
	// Release tray icon, HTTP port, and local locks before spawning the new instance.
	runBeforeRestart()

	kind, target := resolveRelaunchTarget(runtime.GOOS, exePath)
	switch kind {
	case "darwin_app":
		_ = exec.Command("/bin/sh", "-c", `nohup /bin/sh -c 'sleep 1.2; open -n "$1"' _ "$1" </dev/null >/dev/null 2>&1 &`, "_", target).Run()
	case "windows_exe":
		cmd := procutil.HideWindow(exec.Command("cmd", "/C", fmt.Sprintf(`timeout /T 2 /NOBREAK > NUL && start "" %q`, target)))
		_ = cmd.Start()
	default:
		args := append([]string{"-c", `nohup /bin/sh -c 'sleep 1.2; exec "$@"' _ "$@" </dev/null >/dev/null 2>&1 &`, "_", target}, os.Args[1:]...)
		_ = exec.Command("/bin/sh", args...).Run()
	}
	os.Exit(0)
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func unzip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	cleanDest := filepath.Clean(dest) + string(os.PathSeparator)
	for _, f := range r.File {
		target := filepath.Join(dest, f.Name)
		if !strings.HasPrefix(filepath.Clean(target), cleanDest) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(target, 0o755)
			continue
		}
		_ = os.MkdirAll(filepath.Dir(target), 0o755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func untarGz(src, dest string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	cleanDest := filepath.Clean(dest) + string(os.PathSeparator)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		target := filepath.Join(dest, hdr.Name)
		if !strings.HasPrefix(filepath.Clean(target), cleanDest) {
			continue
		}
		if hdr.Typeflag == tar.TypeDir {
			_ = os.MkdirAll(target, 0o755)
			continue
		}
		if hdr.Typeflag == tar.TypeReg {
			_ = os.MkdirAll(filepath.Dir(target), 0o755)
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(out, tr)
			out.Close()
			if copyErr != nil {
				return copyErr
			}
		}
	}
	return nil
}

func isNewerVersion(latest, current string) bool {
	l := parseSemver(latest)
	c := parseSemver(current)
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parseSemver(raw string) [3]int {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "v"))
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		v, _ := strconv.Atoi(parts[i])
		out[i] = v
	}
	return out
}

// StartAutoUpdateWorker checks for updates in the background and automatically
// pulls/downloads, rebuilds, and restarts the app whenever a new version is found.
func StartAutoUpdateWorker(studioRoot string) {
	if strings.TrimSpace(os.Getenv("KHMER_REEL_DISABLE_AUTO_UPDATE")) == "1" {
		return
	}
	exePath, err := os.Executable()
	if err == nil && strings.Contains(exePath, "go-build") {
		return
	}
	autoWorkerOnce.Do(func() {
		go func() {
			runCheckAndApply := func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				info := CheckForRoot(ctx, studioRoot)
				if info.Error != "" || !info.UpdateAvailable {
					return
				}
				_, _ = ApplyWithOptions(ctx, studioRoot, false)
			}

			time.Sleep(25 * time.Second)
			runCheckAndApply()

			ticker := time.NewTicker(15 * time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				runCheckAndApply()
			}
		}()
	})
}
