package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
)

const appLabel = "com.khmerreelstudio.app"

var backgroundRunningEnabled atomic.Bool

func init() {
	backgroundRunningEnabled.Store(true)
}

// SetBackgroundRunning updates the in-memory flag controlling whether closing the window hides to tray.
func SetBackgroundRunning(enabled bool) {
	backgroundRunningEnabled.Store(enabled)
}

// IsBackgroundRunning reports whether closing the desktop window should hide to tray instead of quitting.
func IsBackgroundRunning() bool {
	return backgroundRunningEnabled.Load()
}

type StatusInfo struct {
	Enabled    bool   `json:"enabled"`
	Platform   string `json:"platform"`
	TargetPath string `json:"targetPath"`
	BinaryPath string `json:"binaryPath"`
	Supported  bool   `json:"supported"`
}

func resolveBinary(studioRoot string) string {
	if exe, err := os.Executable(); err == nil {
		if resolved, rErr := filepath.EvalSymlinks(exe); rErr == nil {
			exe = resolved
		}
		if !strings.Contains(exe, "/go-build") && !strings.Contains(exe, `\go-build`) {
			return exe
		}
	}
	name := "khmer-reel-studio"
	if runtime.GOOS == "windows" {
		name = "khmer-reel-studio.exe"
	}
	absRoot, err := filepath.Abs(studioRoot)
	if err == nil {
		return filepath.Join(absRoot, name)
	}
	return filepath.Join(studioRoot, name)
}

func targetFilePath() (string, bool, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "LaunchAgents", appLabel+".plist"), true, nil
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "KhmerReelStudio.bat"), true, nil
	case "linux":
		cfgHome := os.Getenv("XDG_CONFIG_HOME")
		if cfgHome == "" {
			cfgHome = filepath.Join(home, ".config")
		}
		return filepath.Join(cfgHome, "autostart", "khmer-reel-studio.desktop"), true, nil
	default:
		return "", false, nil
	}
}

func Status(studioRoot string) StatusInfo {
	target, supported, err := targetFilePath()
	info := StatusInfo{
		Platform:   runtime.GOOS,
		TargetPath: target,
		BinaryPath: resolveBinary(studioRoot),
		Supported:  supported && err == nil,
	}
	if info.Supported {
		if _, statErr := os.Stat(target); statErr == nil {
			info.Enabled = true
		}
	}
	return info
}

func Enable(studioRoot string) (StatusInfo, error) {
	target, supported, err := targetFilePath()
	if err != nil || !supported {
		return Status(studioRoot), fmt.Errorf("auto-startup is not supported on %s", runtime.GOOS)
	}
	absRoot, err := filepath.Abs(studioRoot)
	if err != nil {
		absRoot = studioRoot
	}
	binPath := resolveBinary(absRoot)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return Status(studioRoot), err
	}

	var content string
	switch runtime.GOOS {
	case "darwin":
		logDir := filepath.Join(absRoot, "studio", "logs")
		_ = os.MkdirAll(logDir, 0o755)
		content = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
	</array>
	<key>WorkingDirectory</key>
	<string>%s</string>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>StandardOutPath</key>
	<string>%s</string>
	<key>StandardErrorPath</key>
	<string>%s</string>
	<key>EnvironmentVariables</key>
	<dict>
		<key>PATH</key>
		<string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin</string>
	</dict>
</dict>
</plist>
`, appLabel, binPath, absRoot, filepath.Join(logDir, "studio-autostart.log"), filepath.Join(logDir, "studio-autostart.err.log"))
	case "windows":
		content = fmt.Sprintf("@echo off\r\ncd /d \"%s\"\r\nstart \"\" /min \"%s\"\r\n", absRoot, binPath)
	case "linux":
		content = fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Khmer Reel Studio
Comment=Local AI Video, Voice TTS and Publishing Studio
Exec="%s"
Path=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, binPath, absRoot)
	}

	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		return Status(studioRoot), err
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("launchctl", "unload", target).Run()
		_ = exec.Command("launchctl", "load", "-w", target).Run()
	}
	return Status(studioRoot), nil
}

func Disable(studioRoot string) (StatusInfo, error) {
	target, supported, err := targetFilePath()
	if err != nil || !supported {
		return Status(studioRoot), fmt.Errorf("auto-startup is not supported on %s", runtime.GOOS)
	}
	if runtime.GOOS == "darwin" {
		_ = exec.Command("launchctl", "unload", "-w", target).Run()
	}
	if rmErr := os.Remove(target); rmErr != nil && !os.IsNotExist(rmErr) {
		return Status(studioRoot), rmErr
	}
	return Status(studioRoot), nil
}
