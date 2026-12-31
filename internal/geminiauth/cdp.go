package geminiauth

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

type cdpTarget struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cdpCookie struct {
	Name           string  `json:"name"`
	Value          string  `json:"value"`
	Domain         string  `json:"domain"`
	Path           string  `json:"path"`
	Expires        float64 `json:"expires"`
	ExpirationDate float64 `json:"expirationDate,omitempty"`
	Secure         bool    `json:"secure"`
	HTTPOnly       bool    `json:"httpOnly,omitempty"`
	SameSite       string  `json:"sameSite,omitempty"`
}

type cdpClient struct {
	conn      net.Conn
	reader    *bufio.Reader
	mu        sync.Mutex
	nextID    int
	sessionID string
}

type cdpTargetInfo struct {
	TargetID         string `json:"targetId"`
	Type             string `json:"type"`
	Title            string `json:"title"`
	URL              string `json:"url"`
	BrowserContextID string `json:"browserContextId,omitempty"`
}

func isExecutableFile(p string) bool {
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		ext := strings.ToLower(filepath.Ext(p))
		return ext == ".exe" || ext == ".bat" || ext == ".cmd" || ext == ".com"
	}
	return info.Mode()&0o111 != 0
}

type EngineConfig struct {
	BrowserPath string `json:"browserPath"`
	ObscuraPath string `json:"obscuraPath"`
}

func loadEngineConfig(authRoot string) EngineConfig {
	raw, err := os.ReadFile(filepath.Join(authRoot, "engine.json"))
	if err != nil {
		return EngineConfig{}
	}
	var cfg EngineConfig
	_ = json.Unmarshal(raw, &cfg)
	return cfg
}

func saveEngineConfigFile(authRoot string, cfg EngineConfig) error {
	_ = os.MkdirAll(authRoot, 0o700)
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(authRoot, "engine.json"), raw, 0o600)
}

func FindObscuraBinary(studioRoot string) string {
	saved := loadEngineConfig(filepath.Join(studioRoot, "studio", "gemini-auth"))
	if v := strings.TrimSpace(saved.ObscuraPath); v != "" && isExecutableFile(v) {
		return v
	}
	for _, envKey := range []string{"OBSCURA_BIN", "OBSCURA_PATH"} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" && isExecutableFile(v) {
			return v
		}
	}
	for _, binName := range []string{"obscura", "obscura.exe", "obscura-plugin", "obscura-plugin.exe"} {
		if p, err := exec.LookPath(binName); err == nil {
			return p
		}
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".cargo", "bin", "obscura"),
		filepath.Join(home, ".cargo", "bin", "obscura-plugin"),
		filepath.Join(studioRoot, "bin", "obscura"),
		filepath.Join(studioRoot, "bin", "obscura-plugin"),
		filepath.Join(studioRoot, "studio", "bin", "obscura"),
		filepath.Join(home, ".local", "bin", "obscura"),
		filepath.Join(home, ".local", "bin", "obscura-plugin"),
		"/opt/homebrew/bin/obscura",
		"/opt/homebrew/bin/obscura-plugin",
		"/usr/local/bin/obscura",
		"/usr/local/bin/obscura-plugin",
		filepath.Join(home, ".gemini", "config", "plugins", "obscura-plugin", "bin", "obscura"),
		filepath.Join(home, ".gemini", "config", "plugins", "obscura-plugin", "obscura"),
	}
	for _, p := range candidates {
		if isExecutableFile(p) {
			return p
		}
	}
	pluginRoot := filepath.Join(home, ".gemini", "config", "plugins", "obscura-plugin")
	if info, err := os.Stat(pluginRoot); err == nil && info.IsDir() {
		var found string
		_ = filepath.WalkDir(pluginRoot, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || found != "" {
				return nil
			}
			if !d.IsDir() && (d.Name() == "obscura" || d.Name() == "obscura-plugin") && isExecutableFile(path) {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func FindHeadlessShellBinary(studioRoot string) string {
	binName := "chrome-headless-shell"
	if runtime.GOOS == "windows" {
		binName = "chrome-headless-shell.exe"
	}
	if custom := strings.TrimSpace(os.Getenv("GEMINI_HEADLESS_SHELL_PATH")); custom != "" && isExecutableFile(custom) {
		return custom
	}
	if p, err := exec.LookPath(binName); err == nil {
		return p
	}
	searchRoots := []string{
		filepath.Join(studioRoot, "studio", "bin", "chrome-headless-shell"),
		filepath.Join(studioRoot, "bin", "chrome-headless-shell"),
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchRoots = append(searchRoots,
			filepath.Join(home, "Library", "Caches", "ms-playwright"),
			filepath.Join(home, ".cache", "ms-playwright"),
		)
	}
	for _, root := range searchRoots {
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		var found string
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || found != "" {
				return nil
			}
			if !d.IsDir() && (d.Name() == binName || d.Name() == "headless_shell") && isExecutableFile(path) {
				found = path
				return filepath.SkipAll
			}
			return nil
		})
		if found != "" {
			return found
		}
	}
	return ""
}

func FindBrowserBinary(studioRoot string) string {
	saved := loadEngineConfig(filepath.Join(studioRoot, "studio", "gemini-auth"))
	if v := strings.TrimSpace(saved.BrowserPath); v != "" && isExecutableFile(v) {
		return v
	}
	if custom := strings.TrimSpace(os.Getenv("GEMINI_BROWSER_PATH")); custom != "" {
		if isExecutableFile(custom) {
			return custom
		}
	}
	home, _ := os.UserHomeDir()
	var candidates []string
	if runtime.GOOS == "windows" {
		programFiles := os.Getenv("ProgramFiles")
		programFilesX86 := os.Getenv("ProgramFiles(x86)")
		localAppData := os.Getenv("LOCALAPPDATA")
		for _, base := range []string{programFiles, programFilesX86, localAppData} {
			if strings.TrimSpace(base) == "" {
				continue
			}
			candidates = append(candidates,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
			)
		}
		candidates = append(candidates,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		)
	} else {
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			filepath.Join(home, "Applications", "Google Chrome.app", "Contents", "MacOS", "Google Chrome"),
			"/Applications/Google Chrome Canary.app/Contents/MacOS/Google Chrome Canary",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			filepath.Join(home, "Applications", "Brave Browser.app", "Contents", "MacOS", "Brave Browser"),
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Arc.app/Contents/MacOS/Arc",
			"/Applications/Vivaldi.app/Contents/MacOS/Vivaldi",
			"/Applications/Opera.app/Contents/MacOS/Opera",
		}
	}
	for _, p := range candidates {
		if isExecutableFile(p) {
			return p
		}
	}
	for _, bin := range []string{"chrome.exe", "msedge.exe", "brave.exe", "google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "brave-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(bin); err == nil {
			return p
		}
	}
	for _, pwRoot := range []string{filepath.Join(home, "Library", "Caches", "ms-playwright"), filepath.Join(home, ".cache", "ms-playwright")} {
		matches, _ := filepath.Glob(filepath.Join(pwRoot, "chromium-*", "chrome-*", "Google Chrome for Testing.app", "Contents", "MacOS", "Google Chrome for Testing"))
		for _, m := range matches {
			if isExecutableFile(m) {
				return m
			}
		}
		linuxMatches, _ := filepath.Glob(filepath.Join(pwRoot, "chromium-*", "chrome-linux", "chrome"))
		for _, m := range linuxMatches {
			if isExecutableFile(m) {
				return m
			}
		}
	}
	return ""
}

func BrowserDisplayName(browserPath string) string {
	lower := strings.ToLower(strings.TrimSpace(browserPath))
	switch {
	case lower == "":
		return ""
	case strings.Contains(lower, "chrome"):
		return "Google Chrome"
	case strings.Contains(lower, "msedge") || strings.Contains(lower, "edge"):
		return "Microsoft Edge"
	case strings.Contains(lower, "brave"):
		return "Brave"
	case strings.Contains(lower, "chromium"):
		return "Chromium"
	default:
		return "Browser"
	}
}

func FindGeminiDesktopApp() string {
	if custom := strings.TrimSpace(os.Getenv("GEMINI_DESKTOP_APP_PATH")); custom != "" {
		if _, err := os.Stat(custom); err == nil {
			return custom
		}
	}
	home, _ := os.UserHomeDir()
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			"/Applications/Gemini.app",
			"/Applications/Google Gemini.app",
			filepath.Join(home, "Applications", "Gemini.app"),
			filepath.Join(home, "Applications", "Google Gemini.app"),
			filepath.Join(home, "Applications", "Chrome Apps.localized", "Gemini.app"),
		}
		for _, p := range candidates {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				return p
			}
		}
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		programFiles := os.Getenv("ProgramFiles")
		programFilesX86 := os.Getenv("ProgramFiles(x86)")
		candidates = []string{
			filepath.Join(localAppData, "Programs", "Gemini", "Gemini.exe"),
			filepath.Join(localAppData, "Programs", "Google", "Gemini", "Gemini.exe"),
			filepath.Join(localAppData, "Google", "Gemini", "Gemini.exe"),
			filepath.Join(localAppData, "Gemini", "Gemini.exe"),
			filepath.Join(programFiles, "Google", "Gemini", "Gemini.exe"),
			filepath.Join(programFiles, "Gemini", "Gemini.exe"),
			filepath.Join(programFilesX86, "Google", "Gemini", "Gemini.exe"),
		}
		for _, p := range candidates {
			if p != "" && isExecutableFile(p) {
				return p
			}
		}
	default:
		candidates = []string{
			"/usr/bin/gemini-desktop",
			"/usr/local/bin/gemini-desktop",
			filepath.Join(home, ".local", "bin", "gemini-desktop"),
		}
		for _, p := range candidates {
			if isExecutableFile(p) {
				return p
			}
		}
	}
	return ""
}

func SaveCookiesFile(path string, cookies []cdpCookie) error {
	var filtered []cdpCookie
	for _, c := range cookies {
		if strings.Contains(c.Domain, "google.com") || strings.Contains(c.Domain, "gstatic.com") {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	raw, err := json.MarshalIndent(filtered, "", "  ")
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return os.WriteFile(path, raw, 0o600)
	}
	return nil
}

func LoadCookiesFile(path string) ([]cdpCookie, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cookies []cdpCookie
	if err := json.Unmarshal(raw, &cookies); err != nil {
		return nil, err
	}
	return cookies, nil
}

func allocateFreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("failed to resolve free TCP port")
	}
	return addr.Port, nil
}

func fetchCDPTargets(ctx context.Context, port int) ([]cdpTarget, error) {
	u := &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%d", port),
		Path:   "/json/list",
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}
	var targets []cdpTarget
	if err := json.Unmarshal(body, &targets); err != nil {
		return nil, err
	}
	return targets, nil
}

func fetchCDPVersionWS(ctx context.Context, port int) string {
	u := &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%d", port),
		Path:   "/json/version",
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ""
	}
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	var v struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if json.Unmarshal(body, &v) == nil {
		return strings.TrimSpace(v.WebSocketDebuggerURL)
	}
	return ""
}

func fetchCDPNewTarget(ctx context.Context, port int, targetURL string) *cdpTarget {
	u := &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%d", port),
		Path:   "/json/new",
	}
	if strings.TrimSpace(targetURL) != "" {
		u.RawQuery = targetURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), nil)
	if err != nil {
		return nil
	}
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	var t cdpTarget
	if json.Unmarshal(body, &t) == nil && t.WebSocketDebuggerURL != "" {
		return &t
	}
	return nil
}

func waitForPageTarget(ctx context.Context, port int) (*cdpTarget, error) {
	return waitForPageTargetWithExit(ctx, port, 20*time.Second, nil)
}

func waitForPageTargetWithExit(ctx context.Context, port int, timeout time.Duration, procDone <-chan error) (*cdpTarget, error) {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	deadline := time.Now().Add(timeout)
	var exitGraceDeadline time.Time
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if procDone != nil {
			select {
			case <-procDone:
				procDone = nil
				// On Windows, chrome.exe launcher may exit while handing off to the real browser process.
				grace := 1500 * time.Millisecond
				if runtime.GOOS == "windows" {
					grace = 8 * time.Second
				}
				exitGraceDeadline = time.Now().Add(grace)
			default:
			}
		}
		targets, err := fetchCDPTargets(ctx, port)
		if err == nil {
			for i := range targets {
				if targets[i].Type == "page" && targets[i].WebSocketDebuggerURL != "" {
					return &targets[i], nil
				}
			}
			for i := range targets {
				if targets[i].WebSocketDebuggerURL != "" {
					return &targets[i], nil
				}
			}
			if created := fetchCDPNewTarget(ctx, port, "about:blank"); created != nil {
				return created, nil
			}
		}
		if ws := fetchCDPVersionWS(ctx, port); ws != "" {
			if created := fetchCDPNewTarget(ctx, port, "about:blank"); created != nil {
				return created, nil
			}
			return &cdpTarget{Type: "page", WebSocketDebuggerURL: ws}, nil
		}
		if !exitGraceDeadline.IsZero() && time.Now().After(exitGraceDeadline) {
			return nil, fmt.Errorf("browser exited before DevTools port %d became ready", port)
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, fmt.Errorf("timed out waiting for browser DevTools target on port %d", port)
}

func dialCDP(ctx context.Context, wsURL string) (*cdpClient, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", u.Host)
	if err != nil {
		return nil, err
	}

	keyBytes := make([]byte, 16)
	_, _ = rand.Read(keyBytes)
	secKey := base64.StdEncoding.EncodeToString(keyBytes)

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}
	reqStr := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, u.Host, secKey,
	)
	if _, err := conn.Write([]byte(reqStr)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	reader := bufio.NewReaderSize(conn, 256*1024)
	statusLine, err := reader.ReadString('\n')
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return nil, fmt.Errorf("CDP websocket upgrade failed: %s", strings.TrimSpace(statusLine))
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}

	return &cdpClient{
		conn:   conn,
		reader: reader,
		nextID: 1,
	}, nil
}

func (c *cdpClient) Close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *cdpClient) writeFrame(opcode byte, payload []byte) error {
	var header []byte
	header = append(header, 0x80|opcode)
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, 0x80|byte(n))
	case n <= 65535:
		header = append(header, 0x80|126)
		ext := make([]byte, 2)
		binary.BigEndian.PutUint16(ext, uint16(n))
		header = append(header, ext...)
	default:
		header = append(header, 0x80|127)
		ext := make([]byte, 8)
		binary.BigEndian.PutUint64(ext, uint64(n))
		header = append(header, ext...)
	}
	mask := make([]byte, 4)
	_, _ = rand.Read(mask)
	header = append(header, mask...)

	masked := make([]byte, n)
	for i := 0; i < n; i++ {
		masked[i] = payload[i] ^ mask[i%4]
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (c *cdpClient) readMessage() ([]byte, error) {
	var full []byte
	for {
		head := make([]byte, 2)
		if _, err := io.ReadFull(c.reader, head); err != nil {
			return nil, err
		}
		fin := (head[0] & 0x80) != 0
		opcode := head[0] & 0x0F
		masked := (head[1] & 0x80) != 0
		length := uint64(head[1] & 0x7F)

		switch length {
		case 126:
			ext := make([]byte, 2)
			if _, err := io.ReadFull(c.reader, ext); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext))
		case 127:
			ext := make([]byte, 8)
			if _, err := io.ReadFull(c.reader, ext); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext)
		}

		var maskKey []byte
		if masked {
			maskKey = make([]byte, 4)
			if _, err := io.ReadFull(c.reader, maskKey); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, length)
		if length > 0 {
			if _, err := io.ReadFull(c.reader, payload); err != nil {
				return nil, err
			}
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}

		switch opcode {
		case 0x8:
			return nil, io.EOF
		case 0x9:
			_ = c.writeFrame(0xA, payload)
			continue
		case 0xA:
			continue
		case 0x0, 0x1, 0x2:
			full = append(full, payload...)
			if fin {
				return full, nil
			}
		}
	}
}

func (c *cdpClient) callRaw(ctx context.Context, sessionID, method string, params map[string]any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetDeadline(deadline)
	} else {
		_ = c.conn.SetDeadline(time.Now().Add(30 * time.Second))
	}

	id := c.nextID
	c.nextID++
	reqObj := map[string]any{
		"id":     id,
		"method": method,
	}
	if sessionID != "" {
		reqObj["sessionId"] = sessionID
	}
	if params != nil {
		reqObj["params"] = params
	}
	rawReq, err := json.Marshal(reqObj)
	if err != nil {
		return nil, err
	}
	if err := c.writeFrame(0x1, rawReq); err != nil {
		return nil, err
	}

	for {
		msg, err := c.readMessage()
		if err != nil {
			return nil, err
		}
		var env struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(msg, &env) != nil {
			continue
		}
		if env.ID != id {
			continue
		}
		if env.Error != nil {
			return nil, fmt.Errorf("CDP %s error (%d): %s", method, env.Error.Code, env.Error.Message)
		}
		return env.Result, nil
	}
}

func (c *cdpClient) CallBrowser(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	return c.callRaw(ctx, "", method, params)
}

func (c *cdpClient) Call(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	return c.callRaw(ctx, c.sessionID, method, params)
}

func (c *cdpClient) ListTargets(ctx context.Context) ([]cdpTargetInfo, error) {
	res, err := c.CallBrowser(ctx, "Target.getTargets", nil)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		TargetInfos []cdpTargetInfo `json:"targetInfos"`
	}
	if err := json.Unmarshal(res, &parsed); err != nil {
		return nil, err
	}
	return parsed.TargetInfos, nil
}

func (c *cdpClient) CreateTarget(ctx context.Context, targetURL string) (string, error) {
	return c.CreateTargetInContext(ctx, targetURL, "")
}

func (c *cdpClient) CreateTargetInContext(ctx context.Context, targetURL, browserContextID string) (string, error) {
	params := map[string]any{"url": targetURL}
	if strings.TrimSpace(browserContextID) != "" {
		params["browserContextId"] = strings.TrimSpace(browserContextID)
	}
	res, err := c.CallBrowser(ctx, "Target.createTarget", params)
	if err != nil {
		return "", err
	}
	var parsed struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(res, &parsed); err != nil {
		return "", err
	}
	if parsed.TargetID == "" {
		return "", fmt.Errorf("CDP Target.createTarget returned empty targetId")
	}
	return parsed.TargetID, nil
}

func (c *cdpClient) AttachToTarget(ctx context.Context, targetID string) (string, error) {
	res, err := c.CallBrowser(ctx, "Target.attachToTarget", map[string]any{
		"targetId": targetID,
		"flatten":  true,
	})
	if err != nil {
		return "", err
	}
	var parsed struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(res, &parsed); err != nil {
		return "", err
	}
	if parsed.SessionID == "" {
		return "", fmt.Errorf("CDP Target.attachToTarget returned empty sessionId")
	}
	c.sessionID = parsed.SessionID
	return parsed.SessionID, nil
}

func (c *cdpClient) ActivateTarget(ctx context.Context, targetID string) {
	if strings.TrimSpace(targetID) == "" {
		return
	}
	_, _ = c.CallBrowser(ctx, "Target.activateTarget", map[string]any{"targetId": targetID})
}

func (c *cdpClient) CloseTarget(ctx context.Context, targetID string) {
	if strings.TrimSpace(targetID) == "" {
		return
	}
	_, _ = c.CallBrowser(ctx, "Target.closeTarget", map[string]any{"targetId": targetID})
}

func (c *cdpClient) EvalString(ctx context.Context, expr string) (string, error) {
	res, err := c.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
		"awaitPromise":  true,
	})
	if err != nil {
		return "", err
	}
	var parsed struct {
		Result struct {
			Type  string `json:"type"`
			Value any    `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(res, &parsed); err != nil {
		return "", err
	}
	if parsed.ExceptionDetails != nil {
		return "", fmt.Errorf("JS exception: %s", parsed.ExceptionDetails.Text)
	}
	if parsed.Result.Value == nil {
		return "", nil
	}
	switch v := parsed.Result.Value.(type) {
	case string:
		return v, nil
	default:
		b, _ := json.Marshal(v)
		return string(b), nil
	}
}

func (c *cdpClient) GetCookies(ctx context.Context) ([]cdpCookie, error) {
	if res, err := c.Call(ctx, "Storage.getCookies", nil); err == nil {
		var parsed struct {
			Cookies []cdpCookie `json:"cookies"`
		}
		if json.Unmarshal(res, &parsed) == nil && len(parsed.Cookies) > 0 {
			return parsed.Cookies, nil
		}
	}
	res, err := c.Call(ctx, "Network.getAllCookies", nil)
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Cookies []cdpCookie `json:"cookies"`
	}
	if err := json.Unmarshal(res, &parsed); err != nil {
		return nil, err
	}
	return parsed.Cookies, nil
}

func normalizeSameSite(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "strict":
		return "Strict"
	case "lax":
		return "Lax"
	case "none", "no_restriction":
		return "None"
	default:
		return ""
	}
}

func buildSetCookieParams(ck cdpCookie, nowUnix float64) (map[string]any, bool) {
	name := strings.TrimSpace(ck.Name)
	if name == "" {
		return nil, false
	}
	exp := ck.Expires
	if exp <= 0 && ck.ExpirationDate > 0 {
		exp = ck.ExpirationDate
	}
	if exp > 0 && exp < nowUnix {
		return nil, false
	}
	path := ck.Path
	if path == "" {
		path = "/"
	}
	sameSite := normalizeSameSite(ck.SameSite)
	secure := ck.Secure || strings.HasPrefix(name, "__Secure-") || strings.HasPrefix(name, "__Host-") || sameSite == "None"
	params := map[string]any{
		"name":     name,
		"value":    ck.Value,
		"path":     path,
		"secure":   secure,
		"httpOnly": ck.HTTPOnly,
	}
	if sameSite != "" {
		params["sameSite"] = sameSite
	}
	if exp > 0 {
		params["expires"] = exp
	}
	if strings.HasPrefix(name, "__Host-") {
		host := strings.TrimPrefix(strings.TrimSpace(ck.Domain), ".")
		if host == "" {
			host = "gemini.google.com"
		}
		params["url"] = "https://" + host + "/"
		params["path"] = "/"
		params["secure"] = true
	} else {
		dom := strings.TrimSpace(ck.Domain)
		if dom == "" {
			dom = ".google.com"
		}
		host := strings.TrimPrefix(dom, ".")
		if host != "" {
			params["url"] = "https://" + host + "/"
		}
		if strings.HasPrefix(dom, ".") {
			params["domain"] = dom
		}
	}
	return params, true
}

func (c *cdpClient) ClearBrowserCookies(ctx context.Context) error {
	if c == nil {
		return nil
	}
	_, _ = c.Call(ctx, "Network.enable", nil)
	_, err := c.Call(ctx, "Network.clearBrowserCookies", nil)
	return err
}

func (c *cdpClient) SetCookies(ctx context.Context, cookies []cdpCookie) error {
	if len(cookies) == 0 {
		return nil
	}
	_, _ = c.Call(ctx, "Network.enable", nil)
	nowUnix := float64(time.Now().Unix())
	var lastErr error
	for _, ck := range cookies {
		params, ok := buildSetCookieParams(ck, nowUnix)
		if !ok {
			continue
		}
		if _, err := c.Call(ctx, "Network.setCookie", params); err != nil {
			lastErr = err
		}
	}
	return lastErr
}

func sanitizeHeadlessUA(ua string) string {
	return strings.ReplaceAll(strings.TrimSpace(ua), "HeadlessChrome/", "Chrome/")
}

func (c *cdpClient) ApplyStealth(ctx context.Context) {
	if ua, err := c.EvalString(ctx, "navigator.userAgent"); err == nil && strings.Contains(ua, "HeadlessChrome/") {
		cleanUA := sanitizeHeadlessUA(ua)
		_, _ = c.Call(ctx, "Network.enable", nil)
		_, _ = c.Call(ctx, "Network.setUserAgentOverride", map[string]any{
			"userAgent": cleanUA,
		})
	}
	_, _ = c.Call(ctx, "Page.enable", nil)
	_, _ = c.Call(ctx, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": `Object.defineProperty(navigator, 'webdriver', { get: () => undefined });`,
	})
}

func (c *cdpClient) Navigate(ctx context.Context, targetURL string) error {
	_, err := c.Call(ctx, "Page.navigate", map[string]any{
		"url": targetURL,
	})
	return err
}

func (c *cdpClient) BringToFront(ctx context.Context) {
	if c == nil {
		return
	}
	_, _ = c.Call(ctx, "Page.bringToFront", nil)
}

func (c *cdpClient) CloseBrowser(ctx context.Context) {
	if c == nil {
		return
	}
	_, _ = c.Call(ctx, "Browser.close", nil)
}
