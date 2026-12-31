package geminiauth

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const ChromeRemoteDebuggingHintURL = "chrome://inspect/#remote-debugging"

var ErrLiveChromeUnavailable = errors.New(
	"Your running Chrome is not connected. Open Google Chrome, go to chrome://inspect/#remote-debugging, turn ON Remote Debugging, and try again.",
)

var ErrLiveChromePermissionDenied = errors.New(
	"Chrome Remote Debugging is ON, but macOS blocked Khmer Reel Studio from reading Chrome's DevToolsActivePort. Turn ON Khmer Reel Studio in System Settings → Privacy & Security → Full Disk Access, then restart Khmer Reel Studio.",
)

type LiveChromeEndpoint struct {
	Browser string `json:"browser"`
	Port    int    `json:"port"`
	WSURL   string `json:"wsUrl"`
	Source  string `json:"source"`
}

func DiscoverLiveChrome(ctx context.Context) (*LiveChromeEndpoint, error) {
	return discoverLiveChromeFromRoots(ctx, candidateBrowserDataRoots())
}

func discoverLiveChromeFromRoots(ctx context.Context, roots []browserDataRoot) (*LiveChromeEndpoint, error) {
	for _, envKey := range []string{"CHROME_REMOTE_DEBUGGING_URL", "GEMINI_CHROME_DEBUG_URL"} {
		if raw := strings.TrimSpace(os.Getenv(envKey)); raw != "" {
			if strings.HasPrefix(raw, "ws://") || strings.HasPrefix(raw, "wss://") {
				return &LiveChromeEndpoint{
					Browser: "Google Chrome",
					WSURL:   raw,
					Source:  "env",
				}, nil
			}
		}
	}

	sawPermissionDenied := false
	for _, root := range roots {
		ep, permDenied, ok := readDevToolsActivePort(root.Browser, root.Path)
		if ok {
			return ep, nil
		}
		if permDenied {
			sawPermissionDenied = true
		}
	}

	ports := []int{9222}
	if rawPort := strings.TrimSpace(os.Getenv("CHROME_DEBUG_PORT")); rawPort != "" {
		if p, err := strconv.Atoi(rawPort); err == nil && p > 0 && p != 9222 {
			ports = append([]int{p}, ports...)
		}
	}
	for _, port := range ports {
		if !isTCPPortReachable(port) {
			continue
		}
		if ws := fetchCDPVersionWS(ctx, port); ws != "" {
			return &LiveChromeEndpoint{
				Browser: "Google Chrome",
				Port:    port,
				WSURL:   ws,
				Source:  "remote_port",
			}, nil
		}
	}

	if sawPermissionDenied {
		return nil, ErrLiveChromePermissionDenied
	}
	return nil, ErrLiveChromeUnavailable
}

func readDevToolsActivePort(browserName, userDataDir string) (*LiveChromeEndpoint, bool, bool) {
	raw, err := os.ReadFile(filepath.Join(userDataDir, "DevToolsActivePort"))
	if err != nil {
		if errors.Is(err, os.ErrPermission) || strings.Contains(strings.ToLower(err.Error()), "operation not permitted") {
			return nil, true, false
		}
		return nil, false, false
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 2 {
		return nil, false, false
	}
	port, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || port <= 0 {
		return nil, false, false
	}
	wsPath := strings.TrimSpace(lines[1])
	if !strings.HasPrefix(wsPath, "/") {
		return nil, false, false
	}
	if !isTCPPortReachable(port) {
		return nil, false, false
	}
	return &LiveChromeEndpoint{
		Browser: browserName,
		Port:    port,
		WSURL:   fmt.Sprintf("ws://127.0.0.1:%d%s", port, wsPath),
		Source:  "devtools_active_port",
	}, false, true
}

func isTCPPortReachable(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 350*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func selectLiveChromeTarget(targets []cdpTargetInfo, matchSubstr string) *cdpTargetInfo {
	var fallback *cdpTargetInfo
	for i := range targets {
		t := &targets[i]
		if t.Type != "page" || strings.TrimSpace(t.TargetID) == "" {
			continue
		}
		if matchSubstr == "gemini.google.com" {
			if strings.Contains(t.URL, "gemini.google.com/app") && !strings.Contains(t.URL, "accounts.google.com") {
				return t
			}
			if strings.Contains(t.URL, "gemini.google.com") && fallback == nil {
				fallback = t
			}
			continue
		}
		if matchSubstr != "" && strings.Contains(t.URL, matchSubstr) {
			return t
		}
	}
	return fallback
}

type liveChromeTab struct {
	CDP              *cdpClient
	Endpoint         *LiveChromeEndpoint
	TargetID         string
	TargetURL        string
	BrowserContextID string
	Created          bool
}

func resolveDedicatedLiveChromeContext(targets []cdpTargetInfo, preferredTargetID, preferredContextID, matchSubstr string) (targetID, targetURL, contextID string) {
	if strings.TrimSpace(preferredTargetID) != "" {
		for i := range targets {
			if targets[i].Type == "page" && targets[i].TargetID == preferredTargetID {
				return targets[i].TargetID, targets[i].URL, strings.TrimSpace(targets[i].BrowserContextID)
			}
		}
	}
	if strings.TrimSpace(preferredContextID) != "" {
		return "", "", strings.TrimSpace(preferredContextID)
	}
	if existing := selectLiveChromeTarget(targets, matchSubstr); existing != nil {
		return "", "", strings.TrimSpace(existing.BrowserContextID)
	}
	return "", "", ""
}

func attachOrOpenDedicatedLiveChromeTabInContext(ctx context.Context, preferredTargetID, preferredContextID, openURL string, activate bool) (*liveChromeTab, error) {
	ep, err := DiscoverLiveChrome(ctx)
	if err != nil {
		return nil, err
	}
	cdp, err := dialCDP(ctx, ep.WSURL)
	if err != nil {
		return nil, ErrLiveChromeUnavailable
	}

	targets, err := cdp.ListTargets(ctx)
	if err != nil {
		cdp.Close()
		return nil, ErrLiveChromeUnavailable
	}

	targetID, targetURL, contextID := resolveDedicatedLiveChromeContext(targets, preferredTargetID, preferredContextID, "gemini.google.com")
	created := false
	if targetID == "" {
		var createdID string
		var cErr error
		if contextID != "" {
			createdID, cErr = cdp.CreateTargetInContext(ctx, openURL, contextID)
			if cErr != nil {
				contextID = ""
				createdID, cErr = cdp.CreateTarget(ctx, openURL)
			}
		} else {
			createdID, cErr = cdp.CreateTarget(ctx, openURL)
		}
		if cErr != nil {
			cdp.Close()
			return nil, fmt.Errorf("failed to open tab in your Chrome: %w", cErr)
		}
		targetID = createdID
		targetURL = openURL
		created = true
	}

	if _, err := cdp.AttachToTarget(ctx, targetID); err != nil {
		if created {
			cdp.CloseTarget(ctx, targetID)
		}
		cdp.Close()
		return nil, fmt.Errorf("failed to attach to tab in your Chrome: %w", err)
	}

	if activate {
		cdp.ActivateTarget(ctx, targetID)
		cdp.BringToFront(ctx)
		go bringProcessWindowToFront(0, ep.Browser)
	}

	return &liveChromeTab{
		CDP:              cdp,
		Endpoint:         ep,
		TargetID:         targetID,
		TargetURL:        targetURL,
		BrowserContextID: contextID,
		Created:          created,
	}, nil
}

func attachOrOpenDedicatedLiveChromeTab(ctx context.Context, preferredTargetID, openURL string, activate bool) (*cdpClient, *LiveChromeEndpoint, string, string, error) {
	tab, err := attachOrOpenDedicatedLiveChromeTabInContext(ctx, preferredTargetID, "", openURL, activate)
	if err != nil {
		return nil, nil, "", "", err
	}
	return tab.CDP, tab.Endpoint, tab.TargetID, tab.TargetURL, nil
}

func attachOrOpenLiveChromeTabWithMeta(ctx context.Context, matchSubstr, openURL string, activate bool) (*liveChromeTab, error) {
	ep, err := DiscoverLiveChrome(ctx)
	if err != nil {
		return nil, err
	}
	cdp, err := dialCDP(ctx, ep.WSURL)
	if err != nil {
		return nil, ErrLiveChromeUnavailable
	}

	targets, err := cdp.ListTargets(ctx)
	if err != nil {
		cdp.Close()
		return nil, ErrLiveChromeUnavailable
	}

	var targetID, targetURL, contextID string
	created := false
	if existing := selectLiveChromeTarget(targets, matchSubstr); existing != nil {
		targetID = existing.TargetID
		targetURL = existing.URL
		contextID = strings.TrimSpace(existing.BrowserContextID)
	} else {
		createdID, cErr := cdp.CreateTarget(ctx, openURL)
		if cErr != nil {
			cdp.Close()
			return nil, fmt.Errorf("failed to open tab in your Chrome: %w", cErr)
		}
		targetID = createdID
		targetURL = openURL
		created = true
	}

	if _, err := cdp.AttachToTarget(ctx, targetID); err != nil {
		if created {
			cdp.CloseTarget(ctx, targetID)
		}
		cdp.Close()
		return nil, fmt.Errorf("failed to attach to tab in your Chrome: %w", err)
	}

	if activate {
		cdp.ActivateTarget(ctx, targetID)
		cdp.BringToFront(ctx)
		go bringProcessWindowToFront(0, ep.Browser)
	}

	return &liveChromeTab{
		CDP:              cdp,
		Endpoint:         ep,
		TargetID:         targetID,
		TargetURL:        targetURL,
		BrowserContextID: contextID,
		Created:          created,
	}, nil
}

func listLiveChromeGeminiTargets(targets []cdpTargetInfo) []cdpTargetInfo {
	var appTargets []cdpTargetInfo
	var otherTargets []cdpTargetInfo
	for _, t := range targets {
		if t.Type != "page" || strings.TrimSpace(t.TargetID) == "" {
			continue
		}
		if !strings.Contains(t.URL, "gemini.google.com") || strings.Contains(t.URL, "accounts.google.com") {
			continue
		}
		if strings.Contains(t.URL, "gemini.google.com/app") {
			appTargets = append(appTargets, t)
		} else {
			otherTargets = append(otherTargets, t)
		}
	}
	return append(appTargets, otherTargets...)
}

func attachFirstVerifiedLiveChromeGeminiTab(
	ctx context.Context,
	verifyFn func(ctx context.Context, cdp *cdpClient) bool,
) (*liveChromeTab, error) {
	ep, err := DiscoverLiveChrome(ctx)
	if err != nil {
		return nil, err
	}
	cdp, err := dialCDP(ctx, ep.WSURL)
	if err != nil {
		return nil, ErrLiveChromeUnavailable
	}

	targets, err := cdp.ListTargets(ctx)
	if err != nil {
		cdp.Close()
		return nil, ErrLiveChromeUnavailable
	}

	candidates := listLiveChromeGeminiTargets(targets)
	for _, cand := range candidates {
		sessID, aErr := cdp.AttachToTarget(ctx, cand.TargetID)
		if aErr != nil {
			continue
		}
		if verifyFn == nil || verifyFn(ctx, cdp) {
			return &liveChromeTab{
				CDP:              cdp,
				Endpoint:         ep,
				TargetID:         cand.TargetID,
				TargetURL:        cand.URL,
				BrowserContextID: strings.TrimSpace(cand.BrowserContextID),
				Created:          false,
			}, nil
		}
		_, _ = cdp.CallBrowser(ctx, "Target.detachFromTarget", map[string]any{"sessionId": sessID})
		cdp.sessionID = ""
	}

	cdp.Close()
	return nil, fmt.Errorf("no signed-in Gemini tab found in live Chrome")
}

func attachOrOpenLiveChromeTab(ctx context.Context, matchSubstr, openURL string, activate bool) (*cdpClient, *LiveChromeEndpoint, string, string, error) {
	tab, err := attachOrOpenLiveChromeTabWithMeta(ctx, matchSubstr, openURL, activate)
	if err != nil {
		return nil, nil, "", "", err
	}
	return tab.CDP, tab.Endpoint, tab.TargetID, tab.TargetURL, nil
}
