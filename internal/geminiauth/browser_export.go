package geminiauth

import (
	"context"
	"encoding/json"
	"time"
)

// OpenURLInDefaultBrowser opens the given URL in the OS default web browser.
func OpenURLInDefaultBrowser(rawURL string) error {
	return openDefaultBrowserURL(rawURL)
}

// BringWindowToFront attempts to focus a browser window by PID or title hint.
func BringWindowToFront(pid int, titleHint string) {
	bringProcessWindowToFront(pid, titleHint)
}

// CleanIsolatedProfileLocks removes stale Chromium singleton lock files in an isolated profile directory.
func CleanIsolatedProfileLocks(profileDir string) {
	cleanStaleProfileLocks(profileDir)
}

// AllocateLocalPort returns an available localhost TCP port.
func AllocateLocalPort() (int, error) {
	return allocateFreePort()
}

// BrowserSessionCapture holds a minimal CDP browser session handle for guided sign-in flows.
type BrowserSessionCapture struct {
	Port int
}

// CapturedBrowserCookie is an exported cookie record captured via CDP.
type CapturedBrowserCookie struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Expires  float64 `json:"expires"`
	Secure   bool    `json:"secure"`
	HTTPOnly bool    `json:"httpOnly,omitempty"`
}

// WaitForBrowserPage waits for a CDP page target on the given localhost port.
func WaitForBrowserPage(ctx context.Context, port int, timeout time.Duration, procDone <-chan error) (string, string, error) {
	t, err := waitForPageTargetWithExit(ctx, port, timeout, procDone)
	if err != nil {
		return "", "", err
	}
	return t.URL, t.WebSocketDebuggerURL, nil
}

// InspectBrowserPages returns current page URLs and WebSocket debugger URLs from CDP.
func InspectBrowserPages(ctx context.Context, port int) ([]struct {
	URL   string
	WSURL string
}, error) {
	targets, err := fetchCDPTargets(ctx, port)
	if err != nil {
		return nil, err
	}
	var out []struct {
		URL   string
		WSURL string
	}
	for _, t := range targets {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" {
			out = append(out, struct {
				URL   string
				WSURL string
			}{URL: t.URL, WSURL: t.WebSocketDebuggerURL})
		}
	}
	return out, nil
}

// CaptureCookiesAndEval connects to a CDP page target, optionally focuses it, reads cookies matching domainFilter, and evaluates a JS expression.
func CaptureCookiesAndEval(ctx context.Context, wsURL, jsExpr string, focus, closeBrowser bool) ([]CapturedBrowserCookie, string, error) {
	cdp, err := dialCDP(ctx, wsURL)
	if err != nil {
		return nil, "", err
	}
	defer cdp.Close()
	if focus {
		cdp.BringToFront(ctx)
	}
	rawCookies, err := cdp.GetCookies(ctx)
	if err != nil {
		return nil, "", err
	}
	evalOut := ""
	if jsExpr != "" {
		evalOut, _ = cdp.EvalString(ctx, jsExpr)
	}
	if closeBrowser {
		cdp.CloseBrowser(ctx)
	}
	out := make([]CapturedBrowserCookie, 0, len(rawCookies))
	for _, c := range rawCookies {
		exp := c.Expires
		if exp <= 0 && c.ExpirationDate > 0 {
			exp = c.ExpirationDate
		}
		out = append(out, CapturedBrowserCookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  exp,
			Secure:   c.Secure,
			HTTPOnly: c.HTTPOnly,
		})
	}
	return out, evalOut, nil
}

// MarshalCookiesCompact serializes captured cookies into a compact JSON string for encrypted storage.
func MarshalCookiesCompact(cookies []CapturedBrowserCookie) string {
	raw, err := json.Marshal(cookies)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

// LiveChromeSession is an attached tab session inside the user's running Chrome browser.
type LiveChromeSession struct {
	cdp        *cdpClient
	Endpoint   *LiveChromeEndpoint
	TargetID   string
	InitialURL string
}

// OpenOrReuseLiveChromeTab attaches to an existing tab matching matchSubstr in the user's
// running Chrome, or opens openURL in a new tab inside that same Chrome window.
func OpenOrReuseLiveChromeTab(ctx context.Context, matchSubstr, openURL string, activate bool) (*LiveChromeSession, error) {
	cdp, ep, targetID, targetURL, err := attachOrOpenLiveChromeTab(ctx, matchSubstr, openURL, activate)
	if err != nil {
		return nil, err
	}
	return &LiveChromeSession{
		cdp:        cdp,
		Endpoint:   ep,
		TargetID:   targetID,
		InitialURL: targetURL,
	}, nil
}

// Close detaches from the Chrome tab without closing the user's Chrome browser.
func (s *LiveChromeSession) Close() {
	if s != nil && s.cdp != nil {
		s.cdp.Close()
	}
}

// CaptureCookiesAndEval reads cookies and evaluates jsExpr on the attached live Chrome tab.
func (s *LiveChromeSession) CaptureCookiesAndEval(ctx context.Context, jsExpr string) ([]CapturedBrowserCookie, string, error) {
	if s == nil || s.cdp == nil {
		return nil, "", ErrLiveChromeUnavailable
	}
	rawCookies, err := s.cdp.GetCookies(ctx)
	if err != nil {
		return nil, "", err
	}
	evalOut := ""
	if jsExpr != "" {
		evalOut, _ = s.cdp.EvalString(ctx, jsExpr)
	}
	out := make([]CapturedBrowserCookie, 0, len(rawCookies))
	for _, c := range rawCookies {
		exp := c.Expires
		if exp <= 0 && c.ExpirationDate > 0 {
			exp = c.ExpirationDate
		}
		out = append(out, CapturedBrowserCookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  exp,
			Secure:   c.Secure,
			HTTPOnly: c.HTTPOnly,
		})
	}
	return out, evalOut, nil
}
