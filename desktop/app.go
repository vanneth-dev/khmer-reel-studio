package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gemini-tts-studio/go/pkg/studioapp"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type DesktopApp struct {
	ctx        context.Context
	studioRoot string
	studioURL  string
	httpSrv    *http.Server
	quitOnce   sync.Once
}

func resolveStudioRoot() string {
	if envRoot := os.Getenv("STUDIO_ROOT"); envRoot != "" {
		if abs, err := filepath.Abs(envRoot); err == nil {
			return abs
		}
	}

	if exe, err := os.Executable(); err == nil {
		if resolved, rErr := filepath.EvalSymlinks(exe); rErr == nil {
			exe = resolved
		}
		dir := filepath.Dir(exe)
		for i := 0; i < 8; i++ {
			if hasStudioMarkers(dir) {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for i := 0; i < 4; i++ {
			if hasStudioMarkers(dir) {
				return dir
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	fallback := filepath.Join(home, "KhmerReelStudio")
	_ = os.MkdirAll(fallback, 0o755)
	return fallback
}

func hasStudioMarkers(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "frontend", "dist", "index.html")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "studio", "studio.db")); err == nil {
		return true
	}
	return false
}

func (a *DesktopApp) startup(ctx context.Context) {
	a.ctx = ctx
	a.startTray(a.showWindow, a.checkAndNotifyUpdate, a.forceQuit)

	go func() {
		time.Sleep(6 * time.Second)
		a.checkBackgroundUpdate()
	}()
}

func (a *DesktopApp) domReady(ctx context.Context) {
	a.ctx = ctx
	go func() {
		client := &http.Client{Timeout: 800 * time.Millisecond}
		for i := 0; i < 60; i++ {
			resp, err := client.Get(a.studioURL + "/api/settings")
			if err == nil {
				_ = resp.Body.Close()
				if resp.StatusCode >= 200 && resp.StatusCode < 500 {
					js := fmt.Sprintf(
						"if (window.location.protocol !== 'http:' && window.location.protocol !== 'https:') { window.location.replace(%q); }",
						a.studioURL,
					)
					wailsRuntime.WindowExecJS(ctx, js)
					return
				}
			}
			time.Sleep(150 * time.Millisecond)
		}
	}()
}

func (a *DesktopApp) OpenStudio() {
	if a.ctx == nil {
		return
	}
	wailsRuntime.WindowExecJS(a.ctx, fmt.Sprintf("window.location.replace(%q);", a.studioURL))
}

func (a *DesktopApp) showWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowUnminimise(a.ctx)
		wailsRuntime.WindowShow(a.ctx)
		if runtime.GOOS == "darwin" {
			if exe, err := os.Executable(); err == nil {
				if idx := strings.Index(exe, ".app/Contents/MacOS/"); idx >= 0 {
					_ = exec.Command("open", exe[:idx+4]).Start()
				}
			}
		}
		return
	}
	openExternalURL(a.studioURL)
}

func (a *DesktopApp) checkBackgroundUpdate() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	current, latest, available, errMsg := studioapp.CheckUpdate(ctx)
	if errMsg == "" && available {
		log.Printf("Khmer Reel Studio update available: %s -> %s", current, latest)
	}
}

func (a *DesktopApp) checkAndNotifyUpdate() {
	openExternalURL(a.studioURL + "/settings")
}

func (a *DesktopApp) forceQuit() {
	a.quitOnce.Do(func() {
		if a.httpSrv != nil {
			shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = a.httpSrv.Shutdown(shutCtx)
			cancel()
		}
		os.Exit(0)
	})
}
