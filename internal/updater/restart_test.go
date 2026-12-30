package updater

import (
	"strings"
	"testing"
)

func TestRegisterBeforeRestart(t *testing.T) {
	t.Cleanup(func() {
		RegisterBeforeRestart(nil)
	})

	called := 0
	RegisterBeforeRestart(func() {
		called++
	})
	runBeforeRestart()
	if called != 1 {
		t.Fatalf("expected beforeRestart hook to run once, got %d", called)
	}

	RegisterBeforeRestart(nil)
	runBeforeRestart()
	if called != 1 {
		t.Fatalf("expected nil hook to do nothing, got %d", called)
	}
}

func TestResolveRelaunchTarget(t *testing.T) {
	cases := []struct {
		name       string
		goos       string
		exePath    string
		wantKind   string
		wantTarget string
	}{
		{
			name:       "macOS app bundle",
			goos:       "darwin",
			exePath:    "/Applications/Khmer Reel Studio.app/Contents/MacOS/Khmer Reel Studio",
			wantKind:   "darwin_app",
			wantTarget: "/Applications/Khmer Reel Studio.app",
		},
		{
			name:       "macOS standalone binary",
			goos:       "darwin",
			exePath:    "/usr/local/bin/khmer-reel-studio",
			wantKind:   "unix_bin",
			wantTarget: "/usr/local/bin/khmer-reel-studio",
		},
		{
			name:       "Windows exe",
			goos:       "windows",
			exePath:    `C:\Program Files\Khmer Reel Studio\khmer-reel-studio.exe`,
			wantKind:   "windows_exe",
			wantTarget: `C:\Program Files\Khmer Reel Studio\khmer-reel-studio.exe`,
		},
		{
			name:       "Linux binary",
			goos:       "linux",
			exePath:    "/opt/khmer-reel-studio/khmer-reel-studio",
			wantKind:   "unix_bin",
			wantTarget: "/opt/khmer-reel-studio/khmer-reel-studio",
		},
	}

	for _, tc := range cases {
		gotKind, gotTarget := resolveRelaunchTarget(tc.goos, tc.exePath)
		if gotKind != tc.wantKind || gotTarget != tc.wantTarget {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tc.name, gotKind, gotTarget, tc.wantKind, tc.wantTarget)
		}
	}
}

func TestCanSelfRestart(t *testing.T) {
	exePath, ok, reason := CanSelfRestart()
	if exePath == "" {
		t.Fatalf("expected non-empty exePath")
	}
	if strings.Contains(exePath, "go-build") {
		if ok {
			t.Fatalf("expected ok=false when running from go-build (%s)", exePath)
		}
		if !strings.Contains(reason, "go run") {
			t.Fatalf("expected dev-mode reason, got %q", reason)
		}
		return
	}
	if !ok || reason != "" {
		t.Fatalf("expected ok=true with empty reason for regular binary (%s), got ok=%v reason=%q", exePath, ok, reason)
	}
}
