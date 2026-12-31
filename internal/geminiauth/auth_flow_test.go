package geminiauth

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestShouldSeedExternalChromeProfile(t *testing.T) {
	if shouldSeedExternalChromeProfile("windows") {
		t.Fatal("expected Windows to never seed external Chrome profiles")
	}
	if !shouldSeedExternalChromeProfile("darwin") {
		t.Fatal("expected macOS to allow seeding external Chrome profiles")
	}
}

func TestCleanStaleProfileLocks(t *testing.T) {
	dir := t.TempDir()
	for _, lock := range []string{"SingletonLock", "SingletonSocket", "SingletonCookie", "lockfile"} {
		if err := os.WriteFile(filepath.Join(dir, lock), []byte("lock"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	keepFile := filepath.Join(dir, "Preferences")
	if err := os.WriteFile(keepFile, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}

	cleanStaleProfileLocks(dir)

	for _, lock := range []string{"SingletonLock", "SingletonSocket", "SingletonCookie", "lockfile"} {
		if _, err := os.Stat(filepath.Join(dir, lock)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be removed", lock)
		}
	}
	if _, err := os.Stat(keepFile); err != nil {
		t.Fatalf("expected Preferences to remain intact: %v", err)
	}
}

func TestSaveCookiesFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cookies.json")
	cookies := []cdpCookie{
		{Name: "__Secure-1PSID", Value: "abc123", Domain: ".google.com", Path: "/", Secure: true},
		{Name: "other", Value: "skip", Domain: ".example.com", Path: "/"},
	}
	if err := SaveCookiesFile(path, cookies); err != nil {
		t.Fatalf("SaveCookiesFile failed: %v", err)
	}
	loaded, err := LoadCookiesFile(path)
	if err != nil {
		t.Fatalf("LoadCookiesFile failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].Name != "__Secure-1PSID" {
		t.Fatalf("unexpected loaded cookies: %+v", loaded)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("expected temp cookie file to be cleaned up")
	}
}

func TestSelectGeminiPageTarget(t *testing.T) {
	targets := []cdpTarget{
		{Type: "background_page", URL: "https://gemini.google.com/app", WebSocketDebuggerURL: "ws://1"},
		{Type: "page", URL: "https://accounts.google.com/signin", WebSocketDebuggerURL: "ws://2"},
		{Type: "page", URL: "https://gemini.google.com/u/0/app", WebSocketDebuggerURL: "ws://3"},
	}
	got := selectGeminiPageTarget(targets)
	if got == nil || got.WebSocketDebuggerURL != "ws://3" {
		t.Fatalf("expected gemini app page target ws://3, got %+v", got)
	}
}

func TestFriendlyAuthError(t *testing.T) {
	msg, code := friendlyAuthError("timed out waiting for browser DevTools target on port 51234")
	if code != "launch_failed" {
		t.Fatalf("expected launch_failed, got %q", code)
	}
	if strings.Contains(strings.ToLower(msg), "devtools") || strings.Contains(strings.ToLower(msg), "cdp") {
		t.Fatalf("expected zero developer jargon in user message, got %q", msg)
	}

	msg2, code2 := friendlyAuthError("Session not authenticated yet.")
	if code2 != "browser_closed" || msg2 == "" {
		t.Fatalf("expected browser_closed with friendly message, got code=%q msg=%q", code2, msg2)
	}
}

func TestWaitForPageTargetWithExit_MockCDP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/json/list" {
			_ = json.NewEncoder(w).Encode([]cdpTarget{
				{Type: "page", URL: "https://gemini.google.com/app", WebSocketDebuggerURL: "ws://127.0.0.1/page/1"},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}

	// Simulate launcher process exiting immediately while CDP is live.
	procDone := make(chan error, 1)
	procDone <- nil

	target, err := waitForPageTargetWithExit(context.Background(), port, 5*time.Second, procDone)
	if err != nil {
		t.Fatalf("expected CDP target to resolve despite launcher exit, got err=%v", err)
	}
	if target == nil || target.URL != "https://gemini.google.com/app" {
		t.Fatalf("unexpected target: %+v", target)
	}
}

func writeTestWSFrame(w io.Writer, payload []byte) error {
	var header []byte
	header = append(header, 0x81)
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, byte(n))
	case n <= 65535:
		header = append(header, 126)
		ext := make([]byte, 2)
		binary.BigEndian.PutUint16(ext, uint16(n))
		header = append(header, ext...)
	default:
		header = append(header, 127)
		ext := make([]byte, 8)
		binary.BigEndian.PutUint64(ext, uint64(n))
		header = append(header, ext...)
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

func readTestWSFrame(r *bufio.Reader) ([]byte, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, err
	}
	masked := (head[1] & 0x80) != 0
	length := uint64(head[1] & 0x7F)
	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err := io.ReadFull(r, ext); err != nil {
			return nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err := io.ReadFull(r, ext); err != nil {
			return nil, err
		}
		length = binary.BigEndian.Uint64(ext)
	}
	var maskKey []byte
	if masked {
		maskKey = make([]byte, 4)
		if _, err := io.ReadFull(r, maskKey); err != nil {
			return nil, err
		}
	}
	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return payload, nil
}

func TestFullLoginLifecycle_MockCDP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	mux := http.NewServeMux()
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]cdpTarget{
			{
				ID:                   "page-1",
				Type:                 "page",
				URL:                  "https://gemini.google.com/app",
				WebSocketDebuggerURL: fmt.Sprintf("ws://127.0.0.1:%d/devtools/page/1", port),
			},
		})
	})
	mux.HandleFunc("/devtools/page/1", func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "hijack unsupported", http.StatusInternalServerError)
			return
		}
		secKey := r.Header.Get("Sec-WebSocket-Key")
		h := sha1.Sum([]byte(secKey + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(h[:])

		conn, rw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()

		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
		_ = rw.Flush()

		for {
			raw, err := readTestWSFrame(rw.Reader)
			if err != nil {
				return
			}
			var req struct {
				ID     int            `json:"id"`
				Method string         `json:"method"`
				Params map[string]any `json:"params"`
			}
			if json.Unmarshal(raw, &req) != nil {
				continue
			}

			var result any
			switch req.Method {
			case "Storage.getCookies", "Network.getAllCookies":
				result = map[string]any{
					"cookies": []cdpCookie{
						{
							Name:    "__Secure-1PSID",
							Value:   "mock-psid",
							Domain:  ".google.com",
							Path:    "/",
							Expires: float64(time.Now().Add(72 * time.Hour).Unix()),
							Secure:  true,
						},
						{
							Name:    "__Secure-1PSIDTS",
							Value:   "mock-psidts",
							Domain:  ".google.com",
							Path:    "/",
							Expires: float64(time.Now().Add(72 * time.Hour).Unix()),
							Secure:  true,
						},
					},
				}
			case "Runtime.evaluate":
				expr, _ := req.Params["expression"].(string)
				if strings.Contains(expr, "hasComposer") {
					result = map[string]any{
						"result": map[string]any{
							"type":  "string",
							"value": `{"url":"https://gemini.google.com/app","email":"creator@gmail.com","hasComposer":true}`,
						},
					}
				} else {
					result = map[string]any{
						"result": map[string]any{
							"type":  "string",
							"value": "Gemini 2.5 Pro",
						},
					}
				}
			default:
				result = map[string]any{}
			}
			respBytes, _ := json.Marshal(map[string]any{
				"id":     req.ID,
				"result": result,
			})
			if err := writeTestWSFrame(conn, respBytes); err != nil {
				return
			}
		}
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	studioRoot := t.TempDir()
	socialDB := db.NewSocialDB(filepath.Join(studioRoot, "studio.db"))
	socialDB.InitGeminiAuthSchema()
	defer socialDB.Close()

	mgr := NewManager(config.AppConfig{StudioRoot: studioRoot}, socialDB, nil)
	acc, err := mgr.CreateAccount("Test Creator", true)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mgr.mu.Lock()
	mgr.loginSessions[acc.ID] = &LoginSession{
		AccountID: acc.ID,
		Mode:      "chrome",
		Stage:     "waiting_signin",
		Status:    "waiting_browser",
		StartedAt: time.Now().UTC().Format(time.RFC3339),
		cancel:    cancel,
	}
	mgr.mu.Unlock()

	cdp, err := dialCDP(ctx, fmt.Sprintf("ws://127.0.0.1:%d/devtools/page/1", port))
	if err != nil {
		t.Fatalf("dialCDP failed: %v", err)
	}
	defer cdp.Close()

	mgr.monitorLiveChromeAuthLoop(ctx, acc.ID, cdp, true, "ctx-profile-7")

	_, savedCtxID := mgr.getLiveChromeState(acc.ID)
	if savedCtxID != "ctx-profile-7" {
		t.Fatalf("expected live chrome context ctx-profile-7 to be recorded, got %q", savedCtxID)
	}

	sess := mgr.GetLoginSession(acc.ID)
	if sess == nil || sess.Status != "authenticated" || sess.Stage != "authenticated" {
		t.Fatalf("expected authenticated session, got %+v", sess)
	}

	updated, err := socialDB.GetGeminiAuthAccount(acc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "healthy" || updated.Email != "creator@gmail.com" || !updated.HasRefreshToken {
		t.Fatalf("unexpected account state: %+v", updated)
	}

	savedCookies, err := LoadCookiesFile(mgr.cookiesPath(acc.ID))
	if err != nil || len(savedCookies) != 2 {
		t.Fatalf("expected 2 persisted cookies, got %d err=%v", len(savedCookies), err)
	}
}

func TestSelectLiveChromeTarget(t *testing.T) {
	targets := []cdpTargetInfo{
		{TargetID: "t1", Type: "page", URL: "https://www.youtube.com/"},
		{TargetID: "t2", Type: "page", URL: "https://gemini.google.com/"},
		{TargetID: "t3", Type: "page", URL: "https://gemini.google.com/app"},
		{TargetID: "t4", Type: "page", URL: "https://www.tiktok.com/login"},
	}

	gotGemini := selectLiveChromeTarget(targets, "gemini.google.com")
	if gotGemini == nil || gotGemini.TargetID != "t3" {
		t.Fatalf("expected t3 (gemini.google.com/app), got %+v", gotGemini)
	}

	gotTikTok := selectLiveChromeTarget(targets, "tiktok.com")
	if gotTikTok == nil || gotTikTok.TargetID != "t4" {
		t.Fatalf("expected t4 (tiktok.com), got %+v", gotTikTok)
	}

	gotMissing := selectLiveChromeTarget(targets, "example.com")
	if gotMissing != nil {
		t.Fatalf("expected nil for missing host, got %+v", gotMissing)
	}
}

func TestDiscoverLiveChromeFromDevToolsActivePort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot bind localhost listener in sandbox: %v", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	rootDir := t.TempDir()
	content := fmt.Sprintf("%d\n/devtools/browser/test-guid\n", port)
	if err := os.WriteFile(filepath.Join(rootDir, "DevToolsActivePort"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	ep, err := discoverLiveChromeFromRoots(context.Background(), []browserDataRoot{
		{Browser: "Google Chrome", Path: rootDir},
	})
	if err != nil {
		t.Fatalf("expected live chrome endpoint, got err=%v", err)
	}
	if ep.Browser != "Google Chrome" || ep.Port != port || ep.WSURL != fmt.Sprintf("ws://127.0.0.1:%d/devtools/browser/test-guid", port) {
		t.Fatalf("unexpected endpoint: %+v", ep)
	}
}

func TestRealChromeLaunchE2E(t *testing.T) {
	if os.Getenv("GEMINI_E2E_LAUNCH") != "1" {
		t.Skip("set GEMINI_E2E_LAUNCH=1 to run real browser launch E2E check")
	}
	studioRoot := t.TempDir()
	socialDB := db.NewSocialDB(filepath.Join(studioRoot, "studio.db"))
	socialDB.InitGeminiAuthSchema()
	defer socialDB.Close()

	mgr := NewManager(config.AppConfig{StudioRoot: studioRoot}, socialDB, nil)
	if mgr.FindBrowser() == "" {
		t.Skip("no local Chrome/Edge browser found")
	}
	acc, err := mgr.CreateAccount("E2E Check", true)
	if err != nil {
		t.Fatal(err)
	}

	sess, err := mgr.StartLoginWithMode(acc.ID, "chrome", "")
	if err != nil {
		t.Fatalf("StartLoginWithMode failed: %v", err)
	}
	defer mgr.CancelLogin(acc.ID)

	if sess.Status != "waiting_browser" {
		t.Fatalf("expected waiting_browser, got %+v", sess)
	}

	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		cur := mgr.GetLoginSession(acc.ID)
		if cur != nil {
			if cur.Status == "error" {
				t.Fatalf("real Chrome launch failed: stage=%s err=%s", cur.Stage, cur.Error)
			}
			if cur.Stage == "waiting_signin" || cur.Status == "authenticated" {
				t.Logf("E2E Chrome launch verified: stage=%s url=%s", cur.Stage, cur.CurrentURL)
				return
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for Chrome sign-in window to reach waiting_signin stage (last=%+v)", mgr.GetLoginSession(acc.ID))
}

func TestRealDesktopAppAuthE2E(t *testing.T) {
	if os.Getenv("GEMINI_E2E_DESKTOP") != "1" {
		t.Skip("set GEMINI_E2E_DESKTOP=1 to run real Gemini Desktop App E2E check")
	}
	desktopPath := FindGeminiDesktopApp()
	running := isGeminiDesktopAppRunning()
	t.Logf("FindGeminiDesktopApp=%q running=%v", desktopPath, running)
	if desktopPath == "" {
		t.Fatal("expected Gemini Desktop App to be detected")
	}

	studioRoot := t.TempDir()
	socialDB := db.NewSocialDB(filepath.Join(studioRoot, "studio.db"))
	socialDB.InitGeminiAuthSchema()
	defer socialDB.Close()

	mgr := NewManager(config.AppConfig{StudioRoot: studioRoot}, socialDB, nil)
	snap := mgr.StatusSnapshot()
	t.Logf("StatusSnapshot: desktopAppInstalled=%v desktopAppRunning=%v browserName=%v",
		snap["desktopAppInstalled"], snap["desktopAppRunning"], snap["browserName"])

	acc, err := mgr.CreateAccount("Desktop E2E", true)
	if err != nil {
		t.Fatal(err)
	}

	sess, err := mgr.StartLoginWithMode(acc.ID, "desktop", "")
	if err != nil {
		t.Fatalf("StartLoginWithMode(desktop) failed: %v", err)
	}
	defer mgr.CancelLogin(acc.ID)
	t.Logf("Initial session: mode=%s stage=%s status=%s output=%q", sess.Mode, sess.Stage, sess.Status, sess.Output)

	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		cur := mgr.GetLoginSession(acc.ID)
		if cur != nil {
			if cur.Status == "error" {
				t.Fatalf("Desktop E2E failed: stage=%s err=%s", cur.Stage, cur.Error)
			}
			if cur.Stage == "waiting_signin" || cur.Status == "authenticated" {
				t.Logf("Desktop E2E verified: stage=%s status=%s url=%s output=%q", cur.Stage, cur.Status, cur.CurrentURL, cur.Output)
				return
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for desktop sign-in stage (last=%+v)", mgr.GetLoginSession(acc.ID))
}

func TestGeminiSignedOutSignalDetection(t *testing.T) {
	cases := []struct {
		name string
		sig  geminiSignedOutSignals
		want bool
	}{
		{
			name: "signed out via ServiceLogin link without account avatar",
			sig:  geminiSignedOutSignals{HasSignInLink: true, HasSignInButton: false, HasAccountUI: false},
			want: true,
		},
		{
			name: "signed out via Sign in button without account avatar",
			sig:  geminiSignedOutSignals{HasSignInLink: false, HasSignInButton: true, HasAccountUI: false},
			want: true,
		},
		{
			name: "signed in with Google Account avatar even if promo link exists",
			sig:  geminiSignedOutSignals{HasSignInLink: true, HasSignInButton: true, HasAccountUI: true},
			want: false,
		},
		{
			name: "no sign in controls visible",
			sig:  geminiSignedOutSignals{HasSignInLink: false, HasSignInButton: false, HasAccountUI: false},
			want: false,
		},
	}
	for _, tc := range cases {
		if got := isGeminiSignedOutSignal(tc.sig); got != tc.want {
			t.Errorf("%s: isGeminiSignedOutSignal(%+v) = %v, want %v", tc.name, tc.sig, got, tc.want)
		}
	}

	if !isSignInControlText("Sign in") || !isSignInControlText("  SIGN IN  ") || !isSignInControlText("ចូលគណនី") {
		t.Error("expected English and Khmer sign-in button labels to match")
	}
	if isSignInControlText("Sign in to another account") || isSignInControlText("Send") {
		t.Error("unexpected match for non-signin control text")
	}
}

func TestResolveDedicatedLiveChromeContext(t *testing.T) {
	targets := []cdpTargetInfo{
		{TargetID: "t-default", Type: "page", URL: "https://example.com", BrowserContextID: "ctx-default"},
		{TargetID: "t-prof7", Type: "page", URL: "https://gemini.google.com/app", BrowserContextID: "ctx-prof7"},
		{TargetID: "t-saved", Type: "page", URL: "https://gemini.google.com/app/123", BrowserContextID: "ctx-saved"},
	}

	tid, turl, cid := resolveDedicatedLiveChromeContext(targets, "t-saved", "ctx-prof7", "gemini.google.com")
	if tid != "t-saved" || turl != "https://gemini.google.com/app/123" || cid != "ctx-saved" {
		t.Fatalf("expected preferred target reuse, got tid=%q turl=%q cid=%q", tid, turl, cid)
	}

	tid, turl, cid = resolveDedicatedLiveChromeContext(targets, "missing", "ctx-prof7", "gemini.google.com")
	if tid != "" || turl != "" || cid != "ctx-prof7" {
		t.Fatalf("expected preferred context fallback, got tid=%q turl=%q cid=%q", tid, turl, cid)
	}

	tid, turl, cid = resolveDedicatedLiveChromeContext(targets, "", "", "gemini.google.com")
	if tid != "" || turl != "" || cid != "ctx-prof7" {
		t.Fatalf("expected existing Gemini tab context fallback, got tid=%q turl=%q cid=%q", tid, turl, cid)
	}
}

func TestListLiveChromeGeminiTargets(t *testing.T) {
	targets := []cdpTargetInfo{
		{TargetID: "bg", Type: "background_page", URL: "https://gemini.google.com/app"},
		{TargetID: "signin", Type: "page", URL: "https://accounts.google.com/ServiceLogin?continue=https://gemini.google.com/app"},
		{TargetID: "other", Type: "page", URL: "https://gemini.google.com/updates"},
		{TargetID: "app", Type: "page", URL: "https://gemini.google.com/app/chat-1"},
	}
	got := listLiveChromeGeminiTargets(targets)
	if len(got) != 2 {
		t.Fatalf("expected 2 gemini page targets, got %d: %+v", len(got), got)
	}
	if got[0].TargetID != "app" || got[1].TargetID != "other" {
		t.Fatalf("expected /app target first, got %+v", got)
	}
}

func TestBuildSetCookieParams_HostOnlyAndDomain(t *testing.T) {
	now := float64(1800000000)

	hostOnly, ok := buildSetCookieParams(cdpCookie{
		Name:    "NID",
		Value:   "val",
		Domain:  "gemini.google.com",
		Expires: now + 3600,
	}, now)
	if !ok {
		t.Fatal("expected valid host-only cookie")
	}
	if hostOnly["url"] != "https://gemini.google.com/" {
		t.Fatalf("expected host-only url, got %v", hostOnly["url"])
	}
	if _, hasDomain := hostOnly["domain"]; hasDomain {
		t.Fatalf("expected no domain field on host-only cookie, got %v", hostOnly["domain"])
	}

	domainCookie, ok := buildSetCookieParams(cdpCookie{
		Name:    "__Secure-1PSID",
		Value:   "val",
		Domain:  ".google.com",
		Expires: now + 3600,
	}, now)
	if !ok {
		t.Fatal("expected valid domain cookie")
	}
	if domainCookie["domain"] != ".google.com" || domainCookie["url"] != "https://google.com/" {
		t.Fatalf("expected domain=.google.com and url=https://google.com/, got %+v", domainCookie)
	}

	hostPrefix, ok := buildSetCookieParams(cdpCookie{
		Name:    "__Host-1PLSID",
		Value:   "val",
		Domain:  "gemini.google.com",
		Path:    "/app",
		Expires: now + 3600,
	}, now)
	if !ok {
		t.Fatal("expected valid __Host- cookie")
	}
	if hostPrefix["url"] != "https://gemini.google.com/" || hostPrefix["path"] != "/" || hostPrefix["secure"] != true {
		t.Fatalf("unexpected __Host- params: %+v", hostPrefix)
	}
	if _, hasDomain := hostPrefix["domain"]; hasDomain {
		t.Fatalf("expected no domain field on __Host- cookie, got %v", hostPrefix["domain"])
	}
}

func TestManagerLiveChromeStatePerAccount(t *testing.T) {
	mgr := &Manager{}
	mgr.setLiveChromeState("acc-1", "tab-1", "ctx-1")
	mgr.setLiveChromeState("acc-2", "tab-2", "ctx-2")

	tid1, cid1 := mgr.getLiveChromeState("acc-1")
	tid2, cid2 := mgr.getLiveChromeState("acc-2")
	if tid1 != "tab-1" || cid1 != "ctx-1" || tid2 != "tab-2" || cid2 != "ctx-2" {
		t.Fatalf("unexpected per-account state: acc-1=(%q,%q) acc-2=(%q,%q)", tid1, cid1, tid2, cid2)
	}

	mgr.clearLiveChromeTarget("acc-1")
	tid1, cid1 = mgr.getLiveChromeState("acc-1")
	if tid1 != "" || cid1 != "ctx-1" {
		t.Fatalf("expected clearLiveChromeTarget to preserve contextID, got (%q,%q)", tid1, cid1)
	}

	mgr.clearLiveChromeState("acc-1")
	tid1, cid1 = mgr.getLiveChromeState("acc-1")
	if tid1 != "" || cid1 != "" {
		t.Fatalf("expected clearLiveChromeState to clear both, got (%q,%q)", tid1, cid1)
	}
}

func TestRealAskGeminiE2E(t *testing.T) {
	if os.Getenv("GEMINI_E2E_ASK") != "1" {
		t.Skip("set GEMINI_E2E_ASK=1 to run real Gemini Web Ask E2E check")
	}
	studioRoot := strings.TrimSpace(os.Getenv("GEMINI_E2E_STUDIO_ROOT"))
	if studioRoot == "" {
		wd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		studioRoot = filepath.Clean(filepath.Join(wd, "..", ".."))
	}
	dbPath := filepath.Join(studioRoot, "studio", "studio.db")
	socialDB := db.NewSocialDB(dbPath)
	socialDB.InitGeminiAuthSchema()
	defer socialDB.Close()

	mgr := NewManager(config.AppConfig{StudioRoot: studioRoot}, socialDB, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	reply, acc, err := mgr.AskGeminiWeb(ctx, "", "Reply with only the word OK.")
	if err != nil {
		t.Fatalf("AskGeminiWeb failed (account=%v): %v", acc, err)
	}
	t.Logf("AskGeminiWeb succeeded! email=%s reply=%q", acc.Email, reply)
}

func TestSetCookies_RealHeadlessShell(t *testing.T) {
	if os.Getenv("GEMINI_E2E_COOKIES") != "1" {
		t.Skip("set GEMINI_E2E_COOKIES=1 to run real headless shell cookie test")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	studioRoot := filepath.Clean(filepath.Join(wd, "..", ".."))
	mgr := NewManager(config.AppConfig{StudioRoot: studioRoot}, nil, nil)
	profileDir := t.TempDir()
	cookiesFile := filepath.Join(t.TempDir(), "cookies.json")
	future := float64(time.Now().Add(24 * time.Hour).Unix())
	want := []cdpCookie{
		{Name: "__Secure-1PSID", Value: "test-psid", Domain: ".google.com", Path: "/", Secure: true, HTTPOnly: true, SameSite: "None", Expires: future},
		{Name: "SID", Value: "test-sid", Domain: ".google.com", Path: "/", Secure: false, HTTPOnly: false, SameSite: "Lax", Expires: future},
		{Name: "NID", Value: "test-nid", Domain: "gemini.google.com", Path: "/", Secure: true, HTTPOnly: true, SameSite: "None", Expires: future},
		{Name: "__Host-1PLSID", Value: "test-host", Domain: "gemini.google.com", Path: "/", Secure: true, HTTPOnly: true, SameSite: "None", Expires: future},
	}
	if err := SaveCookiesFile(cookiesFile, want); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cdp, eng, cleanup, err := mgr.openStudioChromeEngineWithImages(ctx, true, false, profileDir, cookiesFile)
	if err != nil {
		t.Fatalf("openStudioChromeEngineWithImages failed: %v", err)
	}
	defer cleanup()
	got, err := cdp.GetCookies(ctx)
	if err != nil {
		t.Fatalf("GetCookies failed: %v", err)
	}
	found := map[string]string{}
	for _, c := range got {
		found[c.Name] = c.Domain
	}
	t.Logf("engine=%s cookies_found=%v", eng, found)
	for _, w := range want {
		if _, ok := found[w.Name]; !ok {
			t.Errorf("missing injected cookie %s (got=%v)", w.Name, found)
		}
	}
}
