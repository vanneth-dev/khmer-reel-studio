package geminiauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	keepAliveInterval = 15 * time.Minute
	geminiAppURL      = "https://gemini.google.com/app"
)

type LoginSession struct {
	AccountID  string `json:"accountId"`
	Mode       string `json:"mode,omitempty"`
	Stage      string `json:"stage,omitempty"`
	Status     string `json:"status"`
	CurrentURL string `json:"currentUrl,omitempty"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
	StartedAt  string `json:"startedAt"`
	EndedAt    string `json:"endedAt,omitempty"`
	cancel     context.CancelFunc
}

type warmEngine struct {
	cdp      *cdpClient
	eng      string
	cleanup  func()
	lastUsed time.Time
}

type Manager struct {
	cfg        config.AppConfig
	db         *db.SocialDB
	httpClient *http.Client
	authRoot   string

	mu                 sync.Mutex
	loginSessions      map[string]*LoginSession
	profileLocks       map[string]*sync.Mutex
	warmEngines        map[string]*warmEngine
	liveTargetIDs      map[string]string
	liveContextIDs     map[string]string
	workerStarted      bool
	lastSweepAt        string
	obscuraCDPDisabled bool
	obscuraDisabledBin string
}

func NewManager(cfg config.AppConfig, socialDB *db.SocialDB, httpClient *http.Client) *Manager {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	authRoot := filepath.Join(cfg.StudioRoot, "studio", "gemini-auth")
	_ = os.MkdirAll(authRoot, 0o700)
	return &Manager{
		cfg:            cfg,
		db:             socialDB,
		httpClient:     httpClient,
		authRoot:       authRoot,
		loginSessions:  make(map[string]*LoginSession),
		profileLocks:   make(map[string]*sync.Mutex),
		warmEngines:    make(map[string]*warmEngine),
		liveTargetIDs:  make(map[string]string),
		liveContextIDs: make(map[string]string),
	}
}

func (m *Manager) getLiveChromeState(accountID string) (targetID, contextID string) {
	if m == nil || strings.TrimSpace(accountID) == "" {
		return "", ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.liveTargetIDs[accountID], m.liveContextIDs[accountID]
}

func (m *Manager) setLiveChromeState(accountID, targetID, contextID string) {
	if m == nil || strings.TrimSpace(accountID) == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.liveTargetIDs == nil {
		m.liveTargetIDs = make(map[string]string)
	}
	if m.liveContextIDs == nil {
		m.liveContextIDs = make(map[string]string)
	}
	if strings.TrimSpace(targetID) != "" {
		m.liveTargetIDs[accountID] = strings.TrimSpace(targetID)
	} else {
		delete(m.liveTargetIDs, accountID)
	}
	if strings.TrimSpace(contextID) != "" {
		m.liveContextIDs[accountID] = strings.TrimSpace(contextID)
	}
}

func (m *Manager) clearLiveChromeTarget(accountID string) {
	if m == nil || strings.TrimSpace(accountID) == "" {
		return
	}
	m.mu.Lock()
	delete(m.liveTargetIDs, accountID)
	m.mu.Unlock()
}

func (m *Manager) clearLiveChromeState(accountID string) {
	if m == nil || strings.TrimSpace(accountID) == "" {
		return
	}
	m.mu.Lock()
	delete(m.liveTargetIDs, accountID)
	delete(m.liveContextIDs, accountID)
	m.mu.Unlock()
}

func (m *Manager) closeWarmEngine(accountID string) {
	m.mu.Lock()
	we, ok := m.warmEngines[accountID]
	if ok {
		delete(m.warmEngines, accountID)
	}
	m.mu.Unlock()
	if ok && we != nil && we.cleanup != nil {
		we.cleanup()
	}
}

func (m *Manager) evictIdleWarmEngines(maxIdle time.Duration) {
	now := time.Now()
	var toClose []*warmEngine
	m.mu.Lock()
	for id, we := range m.warmEngines {
		if we == nil || now.Sub(we.lastUsed) >= maxIdle {
			delete(m.warmEngines, id)
			if we != nil {
				toClose = append(toClose, we)
			}
		}
	}
	m.mu.Unlock()
	for _, we := range toClose {
		if we.cleanup != nil {
			we.cleanup()
		}
	}
}

// acquireWarmEngine reuses an already-running headless Chrome CDP session for this account
// so subsequent Gemini Web requests skip the 8-15s cold browser startup.
func (m *Manager) acquireWarmEngine(ctx context.Context, acc *db.GeminiAuthAccount, profileDir, cookiesFile string) (*cdpClient, string, error) {
	accountID := ""
	if acc != nil {
		accountID = acc.ID
	}
	m.mu.Lock()
	we := m.warmEngines[accountID]
	m.mu.Unlock()

	if we != nil && we.cdp != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		curURL, pingErr := we.cdp.EvalString(pingCtx, "location.href")
		cancel()
		if pingErr == nil {
			// Fast in-SPA "New chat" reset (~150ms) instead of full 5s page reload when already on /app
			if strings.Contains(curURL, "gemini.google.com/app") {
				resetRes, _ := we.cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
					const btn = deepQueryAll('button[aria-label*="New chat" i], a[aria-label*="New chat" i], a[href="/app"], [data-test-id="new-chat-button"]').find((el) => {
						const r = el.getBoundingClientRect();
						return r.width > 0 && r.height > 0 && !el.disabled;
					});
					if (btn) { btn.click(); return "CLICKED"; }
					return "NO_BTN";
				})()`)
				if resetRes == "CLICKED" {
					time.Sleep(250 * time.Millisecond)
					m.mu.Lock()
					we.lastUsed = time.Now()
					m.mu.Unlock()
					return we.cdp, we.eng + "-warm-spa", nil
				}
			}
			// Fallback: navigate cleanly on the already-warm renderer
			if navErr := we.cdp.Navigate(ctx, geminiAppURL); navErr == nil {
				m.mu.Lock()
				we.lastUsed = time.Now()
				m.mu.Unlock()
				return we.cdp, we.eng + "-warm", nil
			}
		}
		m.closeWarmEngine(accountID)
	}

	// Launch persistent headless Chrome using a background context so it stays warm across requests
	cdp, eng, cleanup, err := m.openBrowserEngineForAccount(context.Background(), acc, false, true, false, false, profileDir, cookiesFile)
	if err != nil {
		return nil, "", err
	}
	m.mu.Lock()
	m.warmEngines[accountID] = &warmEngine{
		cdp:      cdp,
		eng:      eng,
		cleanup:  cleanup,
		lastUsed: time.Now(),
	}
	m.mu.Unlock()
	return cdp, eng, nil
}

func (m *Manager) lockProfile(id string) func() {
	m.mu.Lock()
	l, ok := m.profileLocks[id]
	if !ok {
		l = &sync.Mutex{}
		m.profileLocks[id] = l
	}
	m.mu.Unlock()
	l.Lock()
	return l.Unlock
}

func (m *Manager) FindBrowser() string {
	return FindBrowserBinary(m.cfg.StudioRoot)
}

func (m *Manager) FindObscura() string {
	return FindObscuraBinary(m.cfg.StudioRoot)
}

func (m *Manager) SaveEngineConfig(browserPath, obscuraPath string) error {
	cfg := EngineConfig{
		BrowserPath: strings.TrimSpace(browserPath),
		ObscuraPath: strings.TrimSpace(obscuraPath),
	}
	m.mu.Lock()
	m.obscuraCDPDisabled = false
	m.obscuraDisabledBin = ""
	m.mu.Unlock()
	return saveEngineConfigFile(m.authRoot, cfg)
}

func (m *Manager) canUseObscuraCDP() bool {
	if strings.TrimSpace(os.Getenv("GEMINI_ENABLE_OBSCURA_CDP")) != "1" {
		return false
	}
	bin := m.FindObscura()
	if bin == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return !(m.obscuraCDPDisabled && m.obscuraDisabledBin == bin)
}

func (m *Manager) syncAccountChromeProfile(accountID, email, profileDir string) {
	if !shouldSeedExternalChromeProfile(runtime.GOOS) {
		return
	}
	accountDir := filepath.Join(m.authRoot, accountID)
	src := resolveAccountChromeSource(accountDir, email, DiscoverChromeProfiles())
	if src == nil {
		return
	}
	if err := seedProfileFromChrome(*src, profileDir); err == nil {
		saveProfileDirName(profileDir, src.ProfileDir)
	}
}

func (m *Manager) disableObscuraCDP(bin string) {
	m.mu.Lock()
	m.obscuraCDPDisabled = true
	m.obscuraDisabledBin = bin
	m.mu.Unlock()
}

func saveProfileDirName(profileDir, name string) {
	name = strings.TrimSpace(name)
	marker := filepath.Join(profileDir, ".profile-dir")
	if name == "" {
		_ = os.Remove(marker)
		return
	}
	_ = os.WriteFile(marker, []byte(name+"\n"), 0o600)
}

func hasProfileCookies(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "Network", "Cookies")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "Cookies")); err == nil {
		return true
	}
	return false
}

func detectProfileDirName(profileDir string) string {
	if raw, err := os.ReadFile(filepath.Join(profileDir, ".profile-dir")); err == nil {
		if name := strings.TrimSpace(string(raw)); name != "" {
			return name
		}
	}
	if hasProfileCookies(filepath.Join(profileDir, "Default")) {
		return ""
	}
	entries, err := os.ReadDir(profileDir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "Profile ") {
			continue
		}
		if hasProfileCookies(filepath.Join(profileDir, name)) {
			return name
		}
	}
	return ""
}

func (m *Manager) cookiesPath(id string) string {
	return filepath.Join(m.authRoot, id, "cookies.json")
}

func (m *Manager) appendErrorLog(scope, account, errMsg string) {
	if strings.TrimSpace(errMsg) == "" {
		return
	}
	root := strings.TrimSpace(m.cfg.StudioRoot)
	if root == "" {
		return
	}
	logPath := filepath.Join(root, "studio", "logs", "error.log")
	_ = os.MkdirAll(filepath.Dir(logPath), 0o755)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	line := fmt.Sprintf("%s [%s] account=%s error=%s\n",
		time.Now().Format(time.RFC3339),
		scope,
		account,
		strings.ReplaceAll(strings.TrimSpace(errMsg), "\n", " | "),
	)
	_, _ = f.WriteString(line)
}

func newAccountID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "gem-" + hex.EncodeToString(b)
}

func (m *Manager) ListAccounts() ([]db.GeminiAuthAccount, error) {
	return m.db.ListGeminiAuthAccounts()
}

func (m *Manager) CreateAccount(label string, autoKeepAlive bool) (*db.GeminiAuthAccount, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "Gemini Pro Account"
	}
	existing, _ := m.db.ListGeminiAuthAccounts()
	id := newAccountID()
	profileDir := filepath.Join(m.authRoot, id, "browser-profile")
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		return nil, fmt.Errorf("failed to create browser profile dir: %w", err)
	}
	acc := db.GeminiAuthAccount{
		ID:            id,
		Label:         label,
		ProfileDir:    profileDir,
		IsActive:      len(existing) == 0,
		AutoKeepAlive: autoKeepAlive,
		Status:        "needs_login",
	}
	if err := m.db.UpsertGeminiAuthAccount(acc); err != nil {
		return nil, err
	}
	return &acc, nil
}

func (m *Manager) UpdateAccount(id, label string, autoKeepAlive *bool) (*db.GeminiAuthAccount, error) {
	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(label) != "" {
		acc.Label = strings.TrimSpace(label)
	}
	if autoKeepAlive != nil {
		acc.AutoKeepAlive = *autoKeepAlive
	}
	if err := m.db.UpsertGeminiAuthAccount(*acc); err != nil {
		return nil, err
	}
	return acc, nil
}

func (m *Manager) SetActive(id string) error {
	if _, err := m.db.GetGeminiAuthAccount(id); err != nil {
		return err
	}
	return m.db.SetActiveGeminiAuthAccount(id)
}

func (m *Manager) DeleteAccount(id string) error {
	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return err
	}
	m.CancelLogin(id)
	m.closeWarmEngine(id)
	m.clearLiveChromeState(id)
	if err := m.db.DeleteGeminiAuthAccount(id); err != nil {
		return err
	}
	accountRoot := filepath.Join(m.authRoot, id)
	if strings.HasPrefix(accountRoot, m.authRoot) {
		_ = os.RemoveAll(accountRoot)
	}
	if acc.IsActive {
		if rest, rErr := m.db.ListGeminiAuthAccounts(); rErr == nil && len(rest) > 0 {
			_ = m.db.SetActiveGeminiAuthAccount(rest[0].ID)
		}
	}
	return nil
}

func (m *Manager) CancelLogin(id string) {
	m.mu.Lock()
	sess, ok := m.loginSessions[id]
	var cancelFn context.CancelFunc
	if ok && sess.cancel != nil {
		cancelFn = sess.cancel
	}
	m.mu.Unlock()
	if cancelFn != nil {
		cancelFn()
	}
}

func (m *Manager) GetLoginSession(id string) *LoginSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	sess, ok := m.loginSessions[id]
	if !ok {
		return nil
	}
	cp := *sess
	cp.cancel = nil
	return &cp
}

func evaluateSessionCookies(cookies []cdpCookie) (hasAuth bool, hasRotation bool, earliestExpiry time.Time) {
	for _, c := range cookies {
		if !strings.Contains(c.Domain, "google.com") {
			continue
		}
		expSec := c.Expires
		if expSec <= 0 && c.ExpirationDate > 0 {
			expSec = c.ExpirationDate
		}
		if c.Name == "__Secure-1PSID" || c.Name == "SID" || c.Name == "__Secure-3PSID" {
			if strings.TrimSpace(c.Value) != "" {
				hasAuth = true
				if expSec > 0 {
					exp := time.Unix(int64(expSec), 0).UTC()
					if earliestExpiry.IsZero() || exp.Before(earliestExpiry) {
						earliestExpiry = exp
					}
				}
			}
		}
		if c.Name == "__Secure-1PSIDTS" || c.Name == "__Secure-3PSIDTS" {
			if strings.TrimSpace(c.Value) != "" {
				hasRotation = true
			}
		}
	}
	return hasAuth, hasRotation, earliestExpiry
}

func isValidUserEmail(email string) bool {
	e := strings.ToLower(strings.TrimSpace(email))
	if e == "" || !strings.Contains(e, "@") {
		return false
	}
	blocked := []string{"googlers@google.com", "noreply@", "no-reply@", "@example.com"}
	for _, b := range blocked {
		if strings.Contains(e, b) {
			return false
		}
	}
	return true
}

func extractPageSessionInfo(ctx context.Context, cdp *cdpClient) (pageURL string, email string, hasComposer bool) {
	raw, err := cdp.EvalString(ctx, `(() => {
		const url = location.href || "";
		let email = "";
		const isBlocked = (e) => /googlers@google\.com|noreply|no-reply|example\.com/i.test(e);
		const deepQueryAll = (selector, root = document, out = []) => {
			try {
				for (const el of root.querySelectorAll(selector)) out.push(el);
			} catch (_) {}
			try {
				for (const el of root.querySelectorAll('*')) {
					if (el.shadowRoot) deepQueryAll(selector, el.shadowRoot, out);
				}
			} catch (_) {}
			return out;
		};
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const els = deepQueryAll('[aria-label*="@"], a[aria-label*="Google Account"], img[alt*="@"], [data-email]');
		for (const el of els) {
			const txt = (el.getAttribute('data-email') || el.getAttribute('aria-label') || el.getAttribute('alt') || '');
			const m = txt.match(/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/);
			if (m && !isBlocked(m[0])) { email = m[0]; break; }
		}
		if (!email && window.WIZ_global_data) {
			const s = JSON.stringify(window.WIZ_global_data);
			const all = s.match(/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g) || [];
			for (const cand of all) {
				if (!isBlocked(cand)) { email = cand; break; }
			}
		}
		const composerSelectors = [
			'rich-textarea .ql-editor',
			'rich-textarea [contenteditable="true"]',
			'div[role="textbox"][contenteditable="true"]',
			'[contenteditable="true"][aria-label*="Ask" i]',
			'[contenteditable="true"][aria-label*="prompt" i]',
			'[contenteditable="true"][data-placeholder*="Ask" i]',
			'textarea[placeholder*="Ask" i]',
			'textarea[aria-label*="Ask" i]',
			'textarea',
			'[role="textbox"]',
			'[contenteditable="true"]'
		];
		let hasComposer = false;
		for (const sel of composerSelectors) {
			const matches = deepQueryAll(sel);
			if (matches.some(isVisible)) {
				hasComposer = true;
				break;
			}
		}
		return JSON.stringify({ url, email, hasComposer });
	})()`)
	if err != nil || raw == "" {
		return "", "", false
	}
	var parsed struct {
		URL         string `json:"url"`
		Email       string `json:"email"`
		HasComposer bool   `json:"hasComposer"`
	}
	if json.Unmarshal([]byte(raw), &parsed) == nil {
		em := strings.TrimSpace(parsed.Email)
		if !isValidUserEmail(em) {
			em = ""
		}
		return parsed.URL, em, parsed.HasComposer
	}
	return "", "", false
}

func extractActiveModel(ctx context.Context, cdp *cdpClient) string {
	raw, err := cdp.EvalString(ctx, `(() => {
		const knownRe = /\b(neon|helium|thinking|fast|flash|pro|ultra|gemini\s*\d[\w.\s-]{0,16})\b/i;
		const ignoreRe = /^(new chat|upgrade|gemini|sign in|send|stop|attach|upload|tools|tasks?|share|help|settings|menu|close)$/i;
		const selectors = [
			'[data-test-id*="model" i]',
			'[data-test-id*="mode-switcher" i]',
			'[data-test-id="bard-mode-menu-button"]',
			'bard-mode-switcher button',
			'[aria-label*="model" i]',
			'[aria-label*="mode" i]',
			'button[aria-haspopup="menu"]',
			'button[aria-haspopup="listbox"]',
			'[role="combobox"]'
		];
		const seen = new Set();
		let fallback = "";
		for (const sel of selectors) {
			const nodes = document.querySelectorAll(sel);
			for (const el of nodes) {
				if (seen.has(el)) continue;
				seen.add(el);
				const rect = el.getBoundingClientRect();
				if (rect.width === 0 || rect.height === 0) continue;
				const txt = (el.innerText || el.textContent || '').replace(/\s+/g, ' ').trim();
				if (!txt || txt.length > 36 || ignoreRe.test(txt)) continue;
				if (knownRe.test(txt)) {
					return txt;
				}
				if (!fallback && sel.includes('model')) {
					fallback = txt;
				}
			}
		}
		return fallback;
	})()`)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(raw)
}

func (m *Manager) ensureProfileDir(acc *db.GeminiAuthAccount) string {
	dir := strings.TrimSpace(acc.ProfileDir)
	if dir == "" || !strings.HasSuffix(dir, "browser-profile") {
		dir = filepath.Join(m.authRoot, acc.ID, "browser-profile")
		acc.ProfileDir = dir
	}
	_ = os.MkdirAll(dir, 0o700)
	return dir
}

func (m *Manager) openHeadlessEngine(ctx context.Context, useObscura bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	return m.openBrowserEngineWithImages(ctx, useObscura, true, false, profileDir, cookiesFile)
}

func (m *Manager) openBrowserEngine(ctx context.Context, useObscura, headless bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	return m.openBrowserEngineWithImages(ctx, useObscura, headless, false, profileDir, cookiesFile)
}

func (m *Manager) openBrowserEngineWithImages(ctx context.Context, useObscura, headless, enableImages bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	return m.openBrowserEngineForAccount(ctx, nil, useObscura, headless, enableImages, false, profileDir, cookiesFile)
}

func verifyLiveChromeTabAuth(ctx context.Context, cdp *cdpClient, accountEmail string) bool {
	if cdp == nil {
		return false
	}
	wantEmail := strings.TrimSpace(accountEmail)
	for i := 0; i < 20; i++ {
		if ctx.Err() != nil {
			return false
		}
		pageURL, pageEmail, hasComposer := extractPageSessionInfo(ctx, cdp)
		if strings.Contains(pageURL, "accounts.google.com") {
			return false
		}
		if strings.Contains(pageURL, "gemini.google.com") {
			if checkGeminiSignedOut(ctx, cdp) {
				return false
			}
			if wantEmail != "" && pageEmail != "" && !strings.EqualFold(pageEmail, wantEmail) {
				return false
			}
			cookies, _ := cdp.GetCookies(ctx)
			hasAuth, _, _ := evaluateSessionCookies(cookies)
			if hasAuth && (hasComposer || pageEmail != "") {
				return true
			}
			if hasComposer && !hasAuth && i >= 2 {
				return false
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	return false
}

func (m *Manager) openBrowserEngineForAccount(ctx context.Context, acc *db.GeminiAuthAccount, useObscura, headless, enableImages, skipLiveChrome bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	accountID := ""
	accountEmail := ""
	if acc != nil {
		accountID = acc.ID
		accountEmail = acc.Email
	}

	if !skipLiveChrome {
		preferredID, preferredCtx := m.getLiveChromeState(accountID)

		liveCtx, liveCancel := context.WithTimeout(ctx, 2*time.Second)
		tab, liveErr := attachOrOpenDedicatedLiveChromeTabInContext(liveCtx, preferredID, preferredCtx, geminiAppURL, false)
		liveCancel()
		if liveErr == nil && tab != nil && tab.CDP != nil {
			trimmedURL := strings.TrimRight(strings.TrimSpace(tab.TargetURL), "/")
			if !tab.Created && trimmedURL != geminiAppURL {
				if navErr := tab.CDP.Navigate(ctx, geminiAppURL); navErr != nil {
					tab.CDP.Close()
					goto studioFallback
				}
			}

			verifyCtx, verifyCancel := context.WithTimeout(ctx, 7*time.Second)
			authed := verifyLiveChromeTabAuth(verifyCtx, tab.CDP, accountEmail)
			verifyCancel()
			if authed {
				m.setLiveChromeState(accountID, tab.TargetID, tab.BrowserContextID)
				return tab.CDP, "live-chrome", func() {
					tab.CDP.Close()
				}, nil
			}

			m.clearLiveChromeTarget(accountID)
			if tab.Created {
				closeCtx, closeCancel := context.WithTimeout(context.Background(), 2*time.Second)
				tab.CDP.CloseTarget(closeCtx, tab.TargetID)
				closeCancel()
			}
			tab.CDP.Close()
			log.Printf("Gemini Web: live Chrome tab was signed out or mismatched for %s — falling back to Studio Chrome with saved cookies", accountEmail)
		}
	}

studioFallback:
	// Tier 2: Zero-TCC automatic Studio Chrome using the saved account profile & cookies.json.
	// Never requires macOS Full Disk Access and never breaks after app rebuilds/updates.
	return m.openStudioChromeEngineWithImages(ctx, headless, enableImages, profileDir, cookiesFile)
}

func (m *Manager) openExistingVerifiedLiveChromeTab(ctx context.Context, acc *db.GeminiAuthAccount) (*cdpClient, string, func(), error) {
	accountID := ""
	accountEmail := ""
	if acc != nil {
		accountID = acc.ID
		accountEmail = acc.Email
	}
	scanCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tab, err := attachFirstVerifiedLiveChromeGeminiTab(scanCtx, func(vCtx context.Context, cdp *cdpClient) bool {
		checkCtx, checkCancel := context.WithTimeout(vCtx, 3*time.Second)
		defer checkCancel()
		return verifyLiveChromeTabAuth(checkCtx, cdp, accountEmail)
	})
	if err != nil || tab == nil || tab.CDP == nil {
		return nil, "", nil, fmt.Errorf("no signed-in Gemini tab found in Chrome")
	}
	trimmedURL := strings.TrimRight(strings.TrimSpace(tab.TargetURL), "/")
	if trimmedURL != geminiAppURL {
		if navErr := tab.CDP.Navigate(ctx, geminiAppURL); navErr != nil {
			tab.CDP.Close()
			return nil, "", nil, navErr
		}
	}
	m.setLiveChromeState(accountID, tab.TargetID, tab.BrowserContextID)
	return tab.CDP, "live-chrome-existing", func() {
		tab.CDP.Close()
	}, nil
}

func (m *Manager) openStudioChromeEngine(ctx context.Context, headless bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	return m.openStudioChromeEngineWithImages(ctx, headless, false, profileDir, cookiesFile)
}

func (m *Manager) openStudioChromeEngineWithImages(ctx context.Context, headless, enableImages bool, profileDir, cookiesFile string) (*cdpClient, string, func(), error) {
	savedCookies, _ := LoadCookiesFile(cookiesFile)
	hasSavedAuth, _, _ := evaluateSessionCookies(savedCookies)

	browserPath := ""
	usingHeadlessShell := false
	if headless && hasSavedAuth {
		if shellPath := FindHeadlessShellBinary(m.cfg.StudioRoot); shellPath != "" {
			browserPath = shellPath
			usingHeadlessShell = true
		}
	}
	if browserPath == "" {
		browserPath = m.FindBrowser()
	}
	if browserPath == "" {
		return nil, "", nil, fmt.Errorf("no Chrome/Chromium browser binary found")
	}
	runCtx, cancel := context.WithCancel(ctx)

	launchChrome := func(targetProfileDir string, useHeadless bool) (*exec.Cmd, chan error, int, error) {
		p, pErr := allocateFreePort()
		if pErr != nil {
			return nil, nil, 0, pErr
		}
		cleanStaleProfileLocks(targetProfileDir)
		args := []string{
			"--no-sandbox",
			"--disable-dev-shm-usage",
			"--disable-blink-features=AutomationControlled",
			"--disable-component-update",
			"--disable-background-networking",
			"--no-service-autorun",
			"--user-data-dir=" + targetProfileDir,
			"--remote-debugging-address=127.0.0.1",
			fmt.Sprintf("--remote-debugging-port=%d", p),
			"--no-first-run",
			"--no-default-browser-check",
			"--window-size=1280,900",
		}
		if useHeadless {
			if !usingHeadlessShell {
				args = append(args, "--headless=new")
			}
			args = append(args,
				"--disable-gpu",
				"--disable-extensions",
				"--autoplay-policy=no-user-gesture-required",
			)
			if !enableImages {
				args = append(args, "--blink-settings=imagesEnabled=false")
			}
		} else {
			args = append(args, "--window-position=-2400,-2400")
		}
		if targetProfileDir == profileDir {
			if sub := detectProfileDirName(profileDir); sub != "" {
				args = append(args, "--profile-directory="+sub)
			}
		}
		args = append(args, "about:blank")
		c := exec.CommandContext(runCtx, browserPath, args...)
		if sErr := c.Start(); sErr != nil {
			return nil, nil, 0, sErr
		}
		ch := make(chan error, 1)
		go func() { ch <- c.Wait() }()
		return c, ch, p, nil
	}

	var tempProfileDir string
	launchProfileDir := profileDir
	if usingHeadlessShell {
		if tmpDir, mkErr := os.MkdirTemp("", "krs-hs-*"); mkErr == nil {
			tempProfileDir = tmpDir
			launchProfileDir = tmpDir
		}
	}

	_, doneCh, activePort, err := launchChrome(launchProfileDir, headless)
	if err != nil {
		cancel()
		if tempProfileDir != "" {
			_ = os.RemoveAll(tempProfileDir)
		}
		return nil, "", nil, err
	}
	cleanup := func() {
		cancel()
		select {
		case <-doneCh:
		case <-time.After(3 * time.Second):
		}
		if tempProfileDir != "" {
			_ = os.RemoveAll(tempProfileDir)
		}
	}

	target, err := waitForPageTargetWithExit(runCtx, activePort, 20*time.Second, doneCh)
	if err != nil && strings.Contains(err.Error(), "browser exited before DevTools port") && tempProfileDir == "" {
		if tmpDir, mkErr := os.MkdirTemp("", "krs-cdp-*"); mkErr == nil {
			tempProfileDir = tmpDir
			if _, retryDone, retryPort, retryStartErr := launchChrome(tempProfileDir, headless); retryStartErr == nil {
				doneCh = retryDone
				activePort = retryPort
				target, err = waitForPageTargetWithExit(runCtx, activePort, 20*time.Second, doneCh)
			}
		}
	}
	if err != nil {
		cleanup()
		return nil, "", nil, err
	}
	cdp, err := dialCDP(runCtx, target.WebSocketDebuggerURL)
	if err != nil {
		cleanup()
		return nil, "", nil, err
	}
	cdp.ApplyStealth(runCtx)

	if len(savedCookies) > 0 {
		_ = cdp.SetCookies(runCtx, savedCookies)
	}
	if err := cdp.Navigate(runCtx, geminiAppURL); err != nil {
		cdp.Close()
		cleanup()
		return nil, "", nil, err
	}
	engName := "chrome-headless"
	if !headless {
		engName = "chrome-window"
	}
	return cdp, engName, func() {
		cdp.Close()
		cleanup()
	}, nil
}

func friendlyAuthError(raw string) (string, string) {
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(lower, "full disk access") || strings.Contains(lower, "macos blocked") || strings.Contains(lower, "chrome_macos_permission_required"):
		return ErrLiveChromePermissionDenied.Error(), "chrome_macos_permission_required"
	case strings.Contains(lower, "remote-debugging") || strings.Contains(lower, "running chrome") || strings.Contains(lower, "chrome_remote_debugging_required"):
		return ErrLiveChromeUnavailable.Error(), "chrome_remote_debugging_required"
	case strings.Contains(lower, "no chrome") || strings.Contains(lower, "browser binary"):
		return "Google Chrome or Microsoft Edge was not found on this computer. Please install Chrome and try again.", "browser_missing"
	case strings.Contains(lower, "timed out waiting for browser") || strings.Contains(lower, "devtools") || strings.Contains(lower, "exited before"):
		return "The sign-in window took too long to respond. Click Try Again to open a fresh sign-in window.", "launch_failed"
	case strings.Contains(lower, "closed before") || strings.Contains(lower, "not authenticated yet"):
		return "The sign-in tab closed before Google sign-in finished. Click Try Again and complete sign-in inside your Chrome tab.", "browser_closed"
	case strings.Contains(lower, "timed out") || strings.Contains(lower, "canceled"):
		return "Sign-in was canceled or timed out. Click Try Again whenever you're ready.", "timeout"
	default:
		return "Could not complete Google sign-in. Click Try Again or use the backup option below.", "launch_failed"
	}
}

func selectGeminiPageTarget(targets []cdpTarget) *cdpTarget {
	var fallback *cdpTarget
	for i := range targets {
		t := &targets[i]
		if t.Type != "page" || strings.TrimSpace(t.WebSocketDebuggerURL) == "" {
			continue
		}
		if strings.Contains(t.URL, "gemini.google.com") && !strings.Contains(t.URL, "accounts.google.com") {
			return t
		}
		if strings.Contains(t.URL, "gemini.google.com") && fallback == nil {
			fallback = t
		}
	}
	if fallback != nil {
		return fallback
	}
	for i := range targets {
		t := &targets[i]
		if t.Type == "page" && strings.TrimSpace(t.WebSocketDebuggerURL) != "" {
			return t
		}
	}
	return nil
}

func buildLoginChromeArgs(profileDir string, port int, mode string, chosenChrome *ChromeProfile) []string {
	args := []string{
		"--user-data-dir=" + profileDir,
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-blink-features=AutomationControlled",
		"--window-position=120,80",
		"--window-size=1140,840",
	}
	if chosenChrome != nil && strings.TrimSpace(chosenChrome.ProfileDir) != "" {
		args = append(args, "--profile-directory="+chosenChrome.ProfileDir)
	}
	if mode == "desktop" || runtime.GOOS != "windows" {
		args = append(args, "--app="+geminiAppURL)
	} else {
		args = append(args, "--new-window", geminiAppURL)
	}
	return args
}

func (m *Manager) StartBrowserLogin(id string, chromeProfile ...string) (*LoginSession, error) {
	reqProfile := ""
	if len(chromeProfile) > 0 {
		reqProfile = strings.TrimSpace(chromeProfile[0])
	}
	return m.StartLoginWithMode(id, "chrome", reqProfile)
}

func (m *Manager) StartLoginWithMode(id, mode, chromeProfile string) (*LoginSession, error) {
	// Release any warm CDP handle for this account before starting interactive login
	m.closeWarmEngine(id)
	m.clearLiveChromeState(id)
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "desktop" {
		mode = "chrome"
	}

	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return nil, err
	}
	profileDir := m.ensureProfileDir(acc)
	if absDir, absErr := filepath.Abs(profileDir); absErr == nil {
		profileDir = absDir
		acc.ProfileDir = absDir
	}
	_ = m.db.UpsertGeminiAuthAccount(*acc)

	m.CancelLogin(id)

	checkCtx, checkCancel := context.WithTimeout(context.Background(), 2*time.Second)
	liveEp, liveErr := DiscoverLiveChrome(checkCtx)
	checkCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	if liveErr == nil && liveEp != nil {
		sess := &LoginSession{
			AccountID: id,
			Mode:      mode,
			Stage:     "launching",
			Status:    "waiting_browser",
			Output:    fmt.Sprintf("Opening Gemini in your %s...", liveEp.Browser),
			StartedAt: time.Now().UTC().Format(time.RFC3339),
			cancel:    cancel,
		}
		m.mu.Lock()
		m.loginSessions[id] = sess
		m.mu.Unlock()

		go m.runLiveChromeLoginFlow(ctx, cancel, id, liveEp)
		cp := *sess
		cp.cancel = nil
		return &cp, nil
	}

	// Tier 2: Zero-TCC automatic Chrome sign-in window (no macOS Full Disk Access needed)
	browserPath := m.FindBrowser()
	if browserPath == "" {
		cancel()
		msg, _ := friendlyAuthError("no Chrome browser binary found")
		return nil, fmt.Errorf("%s", msg)
	}
	openMsg := "Opening Google Chrome sign-in window..."
	if name := BrowserDisplayName(browserPath); name != "" {
		openMsg = fmt.Sprintf("Opening %s sign-in window...", name)
	}
	sess := &LoginSession{
		AccountID: id,
		Mode:      mode,
		Stage:     "launching",
		Status:    "waiting_browser",
		Output:    openMsg,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
		cancel:    cancel,
	}
	m.mu.Lock()
	m.loginSessions[id] = sess
	m.mu.Unlock()

	go m.runStudioChromeLoginFlow(ctx, cancel, id, mode, profileDir, browserPath)
	cp := *sess
	cp.cancel = nil
	return &cp, nil
}

func (m *Manager) runStudioChromeLoginFlow(ctx context.Context, cancel context.CancelFunc, id, mode, profileDir, browserPath string) {
	unlock := m.lockProfile(id)
	defer unlock()
	defer cancel()

	cleanStaleProfileLocks(profileDir)
	port, err := allocateFreePort()
	if err != nil {
		userMsg, code := friendlyAuthError(err.Error())
		m.finishLogin(id, "error", userMsg, userMsg, code)
		return
	}
	var chosenProfile *ChromeProfile
	if sub := detectProfileDirName(profileDir); sub != "" {
		chosenProfile = &ChromeProfile{ProfileDir: sub}
	}
	args := buildLoginChromeArgs(profileDir, port, mode, chosenProfile)
	cmd := exec.CommandContext(ctx, browserPath, args...)
	if err := cmd.Start(); err != nil {
		userMsg, code := friendlyAuthError(err.Error())
		m.finishLogin(id, "error", userMsg, userMsg, code)
		return
	}
	pid := 0
	if cmd.Process != nil {
		pid = cmd.Process.Pid
	}
	doneCh := make(chan error, 1)
	go func() { doneCh <- cmd.Wait() }()

	initTarget, initErr := waitForPageTargetWithExit(ctx, port, 14*time.Second, doneCh)
	if initErr != nil {
		userMsg, code := friendlyAuthError(initErr.Error())
		m.finishLogin(id, "error", userMsg, userMsg, code)
		return
	}
	go bringProcessWindowToFront(pid, "Gemini")
	cdp, dErr := dialCDP(ctx, initTarget.WebSocketDebuggerURL)
	if dErr != nil {
		userMsg, code := friendlyAuthError(dErr.Error())
		m.finishLogin(id, "error", userMsg, userMsg, code)
		return
	}
	defer func() {
		cdp.CloseBrowser(ctx)
		cdp.Close()
		select {
		case <-doneCh:
		case <-time.After(4 * time.Second):
		}
	}()
	cdp.BringToFront(ctx)

	m.updateLoginProgress(id, "waiting_signin", "Sign-in window is open — sign in to your Google account and this screen will connect automatically.", initTarget.URL)
	m.monitorLiveChromeAuthLoop(ctx, id, cdp, false, "")
}

func (m *Manager) runLiveChromeLoginFlow(
	ctx context.Context,
	cancel context.CancelFunc,
	id string,
	liveEp *LiveChromeEndpoint,
) {
	unlock := m.lockProfile(id)
	defer unlock()
	defer cancel()

	tab, err := attachOrOpenLiveChromeTabWithMeta(ctx, "gemini.google.com", geminiAppURL, true)
	if err != nil {
		userMsg, code := friendlyAuthError(err.Error())
		m.finishLogin(id, "error", userMsg, userMsg, code)
		return
	}
	defer tab.CDP.Close()

	browserName := "Google Chrome"
	if tab.Endpoint != nil && tab.Endpoint.Browser != "" {
		browserName = tab.Endpoint.Browser
	} else if liveEp != nil && liveEp.Browser != "" {
		browserName = liveEp.Browser
	}

	m.updateLoginProgress(
		id,
		"waiting_signin",
		fmt.Sprintf("Gemini tab is open in your %s — sign in to your Google account and this screen will connect automatically.", browserName),
		tab.TargetURL,
	)

	m.monitorLiveChromeAuthLoop(ctx, id, tab.CDP, true, tab.BrowserContextID)
}

func (m *Manager) monitorLiveChromeAuthLoop(ctx context.Context, id string, cdp *cdpClient, liveChrome bool, browserContextID string) {
	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()

	missedTicks := 0

	checkOnce := func() bool {
		pageURL, email, hasComposer := extractPageSessionInfo(ctx, cdp)
		if pageURL == "" {
			missedTicks++
			return false
		}
		missedTicks = 0

		m.mu.Lock()
		if s, ok := m.loginSessions[id]; ok {
			s.CurrentURL = pageURL
		}
		m.mu.Unlock()

		if !strings.Contains(pageURL, "gemini.google.com") || strings.Contains(pageURL, "accounts.google.com") {
			return false
		}
		if checkGeminiSignedOut(ctx, cdp) {
			return false
		}

		cookies, cErr := cdp.GetCookies(ctx)
		if cErr != nil {
			return false
		}
		hasAuth, hasRot, earliestExp := evaluateSessionCookies(cookies)
		signedInReady := hasAuth && (hasComposer || email != "" || hasRot)
		if !signedInReady {
			return false
		}

		if liveChrome {
			m.setLiveChromeState(id, "", browserContextID)
		}

		activeModel := extractActiveModel(ctx, cdp)
		m.updateLoginProgress(id, "capturing", "Google sign-in detected — saving your session securely...", pageURL)
		_ = SaveCookiesFile(m.cookiesPath(id), cookies)
		now := time.Now().UTC()
		if cur, gErr := m.db.GetGeminiAuthAccount(id); gErr == nil {
			if email != "" {
				cur.Email = email
			}
			if activeModel != "" {
				cur.ActiveModel = activeModel
			}
			cur.Status = "healthy"
			cur.HasRefreshToken = hasRot || hasAuth
			if !earliestExp.IsZero() {
				cur.ExpiresAt = earliestExp.Format(time.RFC3339)
			}
			cur.LastCheckedAt = now.Format(time.RFC3339)
			cur.LastRefreshedAt = now.Format(time.RFC3339)
			cur.LastError = ""
			_ = m.db.UpsertGeminiAuthAccount(*cur)
		}

		msg := "Connected to Gemini using your Chrome! Your session is saved privately on this computer."
		if email != "" {
			msg = fmt.Sprintf("Connected as %s using your Chrome! Your session is saved privately on this computer.", email)
		}
		m.finishLogin(id, "authenticated", msg, "", "")
		return true
	}

	// Check immediately in case the user is already signed in inside their Chrome tab.
	if checkOnce() {
		return
	}

	for {
		select {
		case <-ticker.C:
			if checkOnce() {
				return
			}
			if missedTicks >= 4 {
				m.handleLoginWindowClosed(id)
				return
			}
		case <-ctx.Done():
			userMsg, code := friendlyAuthError("timeout")
			m.finishLogin(id, "error", userMsg, userMsg, code)
			return
		}
	}
}

func (m *Manager) handleLoginWindowClosed(id string) {
	m.updateLoginProgress(id, "verifying", "Checking if your Google sign-in completed...", "")
	checked, cErr := m.checkAccountLocked(id)
	if cErr == nil && checked != nil && (checked.Status == "healthy" || checked.Status == "expiring") {
		msg := "Connected to Gemini! Your session is saved and verified."
		if checked.Email != "" {
			msg = fmt.Sprintf("Connected as %s! Your session is saved and verified.", checked.Email)
		}
		m.finishLogin(id, "authenticated", msg, "", "")
		return
	}
	userMsg, code := friendlyAuthError("closed before")
	m.finishLogin(id, "error", userMsg, userMsg, code)
}

func (m *Manager) updateLoginProgress(id, stage, output, currentURL string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.loginSessions[id]; ok {
		if stage != "" {
			s.Stage = stage
		}
		if output != "" {
			s.Output = output
		}
		if currentURL != "" {
			s.CurrentURL = currentURL
		}
	}
}

func (m *Manager) finishLogin(id, status, output, errMsg, errorCode string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.loginSessions[id]; ok {
		s.Status = status
		switch status {
		case "authenticated":
			s.Stage = "authenticated"
		case "error":
			s.Stage = "error"
		}
		if output != "" {
			s.Output = output
		}
		s.Error = errMsg
		s.ErrorCode = errorCode
		s.EndedAt = time.Now().UTC().Format(time.RFC3339)
		s.cancel = nil
	}
}

func (m *Manager) CheckAccount(id string, autoRefresh bool) (*db.GeminiAuthAccount, error) {
	unlock := m.lockProfile(id)
	defer unlock()
	return m.checkAccountLocked(id)
}

func (m *Manager) probeSession(ctx context.Context, acc *db.GeminiAuthAccount, useObscura bool, profileDir, cookiesFile string) (pageURL, email, activeModel string, hasComposer, hasAuth, hasRot bool, earliestExp time.Time, cookies []cdpCookie, engine string, err error) {
	cdp, eng, cleanup, openErr := m.openBrowserEngineForAccount(ctx, acc, useObscura, true, false, false, profileDir, cookiesFile)
	if openErr != nil {
		return "", "", "", false, false, false, time.Time{}, nil, eng, openErr
	}
	defer cleanup()

	maxPolls := 10
	pollDelay := 1200 * time.Millisecond
	if useObscura {
		maxPolls = 8
		pollDelay = 600 * time.Millisecond
	}

	for attempt := 0; attempt < maxPolls; attempt++ {
		time.Sleep(pollDelay)
		pageURL, email, hasComposer = extractPageSessionInfo(ctx, cdp)
		cookies, _ = cdp.GetCookies(ctx)
		hasAuth, hasRot, earliestExp = evaluateSessionCookies(cookies)

		if strings.Contains(pageURL, "accounts.google.com") {
			break
		}
		if hasAuth && hasComposer {
			activeModel = extractActiveModel(ctx, cdp)
			break
		}
	}
	return pageURL, email, activeModel, hasComposer, hasAuth, hasRot, earliestExp, cookies, eng, nil
}

func (m *Manager) checkAccountLocked(id string) (*db.GeminiAuthAccount, error) {
	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	acc.LastCheckedAt = now.Format(time.RFC3339)

	profileDir := m.ensureProfileDir(acc)
	m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
	cookiesFile := m.cookiesPath(id)
	entries, _ := os.ReadDir(profileDir)
	_, cookieStatErr := os.Stat(cookiesFile)
	if len(entries) == 0 && cookieStatErr != nil {
		acc.Status = "needs_login"
		acc.HasRefreshToken = false
		acc.ExpiresAt = ""
		acc.LastError = "No browser session stored yet — click Login in Browser."
		_ = m.db.UpsertGeminiAuthAccount(*acc)
		return acc, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var pageURL, email, activeModel string
	var hasComposer, hasAuth, hasRot bool
	var earliestExp time.Time
	var cookies []cdpCookie
	var probeErr error

	if m.canUseObscuraCDP() && cookieStatErr == nil {
		pageURL, email, activeModel, hasComposer, hasAuth, hasRot, earliestExp, cookies, _, probeErr = m.probeSession(ctx, acc, true, profileDir, cookiesFile)
	}
	if probeErr != nil || !hasComposer {
		cURL, cEmail, cModel, cComp, cAuth, cRot, cExp, cCookies, _, cErr := m.probeSession(ctx, acc, false, profileDir, cookiesFile)
		if cErr == nil {
			pageURL, email, activeModel, hasComposer, hasAuth, hasRot, earliestExp, cookies, probeErr = cURL, cEmail, cModel, cComp, cAuth, cRot, cExp, cCookies, nil
		} else if probeErr == nil {
			probeErr = cErr
		}
	}

	if probeErr != nil {
		acc.Status = "error"
		acc.LastError = probeErr.Error()
		_ = m.db.UpsertGeminiAuthAccount(*acc)
		return acc, nil
	}

	if len(cookies) > 0 && hasAuth {
		_ = SaveCookiesFile(cookiesFile, cookies)
	}
	if isValidUserEmail(email) {
		acc.Email = email
	} else if !isValidUserEmail(acc.Email) {
		acc.Email = ""
	}
	if activeModel != "" {
		acc.ActiveModel = activeModel
	}
	acc.HasRefreshToken = hasRot || hasAuth
	if !earliestExp.IsZero() {
		acc.ExpiresAt = earliestExp.Format(time.RFC3339)
	}

	if strings.Contains(pageURL, "accounts.google.com") || !hasAuth {
		acc.Status = "expired"
		acc.LastError = "Session expired or signed out — click Login in Browser to reconnect."
	} else if !hasComposer {
		acc.Status = "expiring"
		acc.LastError = "Auth cookies found, but Gemini composer did not finish loading — try Keep Alive or Re-login."
	} else {
		if !earliestExp.IsZero() && time.Until(earliestExp) < 24*time.Hour {
			acc.Status = "expiring"
		} else {
			acc.Status = "healthy"
		}
		acc.LastRefreshedAt = now.Format(time.RFC3339)
		acc.LastError = ""
	}

	_ = m.db.UpsertGeminiAuthAccount(*acc)
	return acc, nil
}

func (m *Manager) RefreshAccount(id string) (*db.GeminiAuthAccount, error) {
	acc, err := m.CheckAccount(id, true)
	if err != nil {
		return nil, err
	}
	if acc.Status != "healthy" && acc.Status != "expiring" {
		return acc, fmt.Errorf("%s", acc.LastError)
	}
	return acc, nil
}

func (m *Manager) checkAccountQuiet(id string) (*db.GeminiAuthAccount, error) {
	unlock := m.lockProfile(id)
	defer unlock()
	return m.checkAccountQuietLocked(id)
}

func (m *Manager) checkAccountQuietLocked(id string) (*db.GeminiAuthAccount, error) {
	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	acc.LastCheckedAt = now.Format(time.RFC3339)

	cookiesFile := m.cookiesPath(id)
	cookies, cErr := LoadCookiesFile(cookiesFile)
	if cErr != nil || len(cookies) == 0 {
		profileDir := m.ensureProfileDir(acc)
		entries, _ := os.ReadDir(profileDir)
		if len(entries) == 0 {
			acc.Status = "needs_login"
			acc.HasRefreshToken = false
			acc.ExpiresAt = ""
			acc.LastError = "No browser session stored yet — click Login in Browser."
			_ = m.db.UpsertGeminiAuthAccount(*acc)
		}
		return acc, nil
	}

	hasAuth, hasRot, earliestExp := evaluateSessionCookies(cookies)
	acc.HasRefreshToken = hasRot || hasAuth
	if !earliestExp.IsZero() {
		acc.ExpiresAt = earliestExp.Format(time.RFC3339)
	}
	if !hasAuth {
		acc.Status = "expired"
		acc.LastError = "Session expired or signed out — click Login in Browser to reconnect."
	} else if !earliestExp.IsZero() && time.Until(earliestExp) < 0 {
		acc.Status = "expired"
		acc.LastError = "Session expired — click Login in Browser to reconnect."
	} else if !earliestExp.IsZero() && time.Until(earliestExp) < 24*time.Hour {
		acc.Status = "expiring"
		acc.LastError = ""
	} else {
		acc.Status = "healthy"
		acc.LastError = ""
	}
	_ = m.db.UpsertGeminiAuthAccount(*acc)
	return acc, nil
}

func (m *Manager) CheckAll(autoRefresh bool) ([]db.GeminiAuthAccount, error) {
	accounts, err := m.db.ListGeminiAuthAccounts()
	if err != nil {
		return nil, err
	}
	out := make([]db.GeminiAuthAccount, 0, len(accounts))
	for _, a := range accounts {
		if !autoRefresh && a.Status == "needs_login" {
			out = append(out, a)
			continue
		}
		if autoRefresh && !a.AutoKeepAlive {
			out = append(out, a)
			continue
		}
		var updated *db.GeminiAuthAccount
		var cErr error
		if autoRefresh {
			updated, cErr = m.checkAccountQuiet(a.ID)
		} else {
			updated, cErr = m.CheckAccount(a.ID, false)
		}
		if cErr == nil && updated != nil {
			out = append(out, *updated)
		} else {
			out = append(out, a)
		}
	}
	m.mu.Lock()
	m.lastSweepAt = time.Now().UTC().Format(time.RFC3339)
	m.mu.Unlock()
	return out, nil
}

func (m *Manager) StartKeepAliveWorker() {
	m.mu.Lock()
	if m.workerStarted {
		m.mu.Unlock()
		return
	}
	m.workerStarted = true
	m.mu.Unlock()

	go func() {
		// Wait until needed instead of spawning extra Chrome icons in the Dock on app startup.
		ticker := time.NewTicker(keepAliveInterval)
		defer ticker.Stop()
		for range ticker.C {
			m.evictIdleWarmEngines(2 * time.Minute)
		}
	}()
}

func (m *Manager) ResolveHealthyAccount(preferredID string) (*db.GeminiAuthAccount, error) {
	accounts, err := m.db.ListGeminiAuthAccounts()
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		return nil, fmt.Errorf("no Gemini Web account connected yet — open Gemini Auth page and click Login in Browser")
	}

	var ordered []db.GeminiAuthAccount
	if strings.TrimSpace(preferredID) != "" {
		for _, a := range accounts {
			if a.ID == preferredID {
				ordered = append(ordered, a)
			}
		}
	}
	for _, a := range accounts {
		if a.ID != preferredID {
			ordered = append(ordered, a)
		}
	}

	for _, candidate := range ordered {
		if candidate.Status == "healthy" || candidate.Status == "expiring" {
			cp := candidate
			return &cp, nil
		}
	}
	for _, candidate := range ordered {
		checked, cErr := m.CheckAccount(candidate.ID, true)
		if cErr == nil && checked != nil && (checked.Status == "healthy" || checked.Status == "expiring") {
			return checked, nil
		}
	}
	return nil, fmt.Errorf("no healthy Gemini Web session available — open Gemini Auth page and click Login in Browser")
}

func SanitizeKhmerEnglish(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= 0x0E00 && r <= 0x0E7F) || (r >= 0x0E80 && r <= 0x0EFF) || (r >= 0x1000 && r <= 0x109F) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (m *Manager) autoProjectPath() string {
	root := strings.TrimSpace(m.cfg.StudioRoot)
	if root == "" {
		if wd, err := os.Getwd(); err == nil {
			root = wd
		}
	}
	if abs, err := filepath.Abs(root); err == nil {
		return abs
	}
	return root
}

func (m *Manager) prepareGeminiPrompt(prompt string) (string, string) {
	projectPath := m.autoProjectPath()
	var b strings.Builder
	b.WriteString("STRICT LANGUAGE RULE: Respond ONLY in Khmer (Unicode U+1780-U+17FF) and English. NEVER use Lao, Thai, Burmese, or any other non-Khmer script anywhere in your output.\n")
	if projectPath != "" {
		b.WriteString(fmt.Sprintf("Project Source Path (auto-detected): %s\n", projectPath))
	}
	b.WriteString("\n")
	b.WriteString(strings.TrimSpace(prompt))
	return b.String(), projectPath
}

func geminiTasksURL() string {
	return strings.TrimSuffix(geminiAppURL, "/app") + "/tasks"
}

func isGeminiTaskURL(rawURL string) bool {
	u := strings.ToLower(strings.TrimSpace(rawURL))
	if u == "" {
		return false
	}
	if idx := strings.Index(u, "://"); idx >= 0 {
		u = u[idx+3:]
		if slash := strings.Index(u, "/"); slash >= 0 {
			u = u[slash:]
		} else {
			return false
		}
	}
	if q := strings.IndexAny(u, "?#"); q >= 0 {
		u = u[:q]
	}
	for _, seg := range strings.Split(u, "/") {
		if seg == "tasks" || seg == "task" {
			return true
		}
	}
	return false
}

type geminiTaskModeState struct {
	URL         string `json:"url"`
	InTaskURL   bool   `json:"inTaskUrl"`
	InTaskUI    bool   `json:"inTaskUi"`
	HasComposer bool   `json:"hasComposer"`
	MatchedHint string `json:"matchedHint"`
	DOMSummary  string `json:"domSummary,omitempty"`
}

const deepQueryAllJS = `
	const deepQueryAll = (selector, root = document, out = []) => {
		try {
			for (const el of root.querySelectorAll(selector)) out.push(el);
		} catch (_) {}
		try {
			for (const el of root.querySelectorAll('*')) {
				if (el.shadowRoot) deepQueryAll(selector, el.shadowRoot, out);
				if (el.tagName === 'IFRAME') {
					try {
						if (el.contentDocument) deepQueryAll(selector, el.contentDocument, out);
					} catch (_) {}
				}
			}
		} catch (_) {}
		return out;
	};
`

func detectGeminiTaskMode(ctx context.Context, cdp *cdpClient) geminiTaskModeState {
	raw, err := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
		const url = location.href || "";
		const path = (location.pathname || "").toLowerCase();
		const inTaskUrl = /(?:^|\/)tasks?(?:\/|$)/.test(path);
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const isEditableVisible = (el) => {
			if (!isVisible(el)) return false;
			if (el.disabled || el.readOnly) return false;
			const tag = (el.tagName || '').toUpperCase();
			if (tag === 'TEXTAREA') return true;
			if (tag === 'INPUT') {
				const t = (el.type || 'text').toLowerCase();
				return t === 'text' || t === 'search';
			}
			if (el.isContentEditable) return true;
			const ce = (el.getAttribute('contenteditable') || '').toLowerCase();
			if (ce === 'true' || ce === 'plaintext-only' || ce === '') {
				if (el.hasAttribute('contenteditable')) return true;
			}
			return el.getAttribute('role') === 'textbox';
		};
		const composerSelectors = [
			'rich-textarea .ql-editor',
			'rich-textarea [contenteditable]',
			'div[role="textbox"]',
			'[contenteditable][aria-label*="Ask" i]',
			'[contenteditable][aria-label*="task" i]',
			'[contenteditable][aria-label*="prompt" i]',
			'[contenteditable][data-placeholder*="Ask" i]',
			'textarea[placeholder*="Ask" i]',
			'textarea[aria-label*="Ask" i]',
			'textarea',
			'[role="textbox"]',
			'[contenteditable]',
			'input[type="text"][placeholder*="Ask" i]',
			'input[type="text"][placeholder*="task" i]'
		];
		let hasComposer = false;
		for (const sel of composerSelectors) {
			if (deepQueryAll(sel).some(isEditableVisible)) {
				hasComposer = true;
				break;
			}
		}

		let inTaskUi = false;
		let matchedHint = "";

		const activeSelectors = [
			'[aria-current="page"]',
			'[aria-selected="true"]',
			'[aria-pressed="true"]',
			'[aria-checked="true"]',
			'[data-selected="true"]',
			'[data-active="true"]',
			'[data-state="active"]',
			'[data-state="on"]',
			'.mat-mdc-button-toggle-checked',
			'.mdc-tab--active',
			'a.active',
			'button.active',
			'.selected',
			'[data-test-id*="task" i]'
		];
		for (const sel of activeSelectors) {
			for (const el of deepQueryAll(sel)) {
				if (!isVisible(el)) continue;
				const href = (el.getAttribute('href') || '').toLowerCase();
				const txt = ((el.innerText || el.textContent || '') + ' ' + (el.getAttribute('aria-label') || '')).replace(/\s+/g, ' ').trim().toLowerCase();
				if (href.includes('/tasks') || href.includes('/task') || /^(tasks?|new task|my tasks|active tasks?)$/.test(txt)) {
					inTaskUi = true;
					matchedHint = txt || href || sel;
					break;
				}
			}
			if (inTaskUi) break;
		}

		if (!inTaskUi) {
			for (const h of deepQueryAll('h1, h2, [role="heading"]')) {
				if (!isVisible(h)) continue;
				const txt = (h.innerText || h.textContent || '').replace(/\s+/g, ' ').trim().toLowerCase();
				if (txt === 'tasks' || txt === 'new task' || txt === 'my tasks') {
					inTaskUi = true;
					matchedHint = 'heading:' + txt;
					break;
				}
			}
		}

		let domSummary = "";
		if (!hasComposer || (!inTaskUrl && !inTaskUi)) {
			const btns = [];
			for (const b of deepQueryAll('button, [role="tab"], [role="radio"], h1, h2')) {
				if (!isVisible(b)) continue;
				const t = (b.innerText || b.getAttribute('aria-label') || '').replace(/\s+/g, ' ').trim();
				if (t && t.length <= 40 && btns.length < 12) btns.push(t);
			}
			const eds = [];
			for (const e of deepQueryAll('textarea, input, [contenteditable], [role="textbox"]')) {
				const r = e.getBoundingClientRect();
				if (eds.length < 6) {
					eds.push(e.tagName.toLowerCase() + '(ce=' + e.getAttribute('contenteditable') + ',w=' + Math.round(r.width) + ',h=' + Math.round(r.height) + ')');
				}
			}
			domSummary = 'title=' + JSON.stringify(document.title || '') + ' btns=' + JSON.stringify(btns) + ' inputs=' + JSON.stringify(eds);
		}

		return JSON.stringify({
			url,
			inTaskUrl,
			inTaskUi,
			hasComposer,
			matchedHint,
			domSummary
		});
	})()`)
	if err != nil || raw == "" {
		return geminiTaskModeState{}
	}
	var st geminiTaskModeState
	if json.Unmarshal([]byte(raw), &st) != nil {
		return geminiTaskModeState{}
	}
	if isGeminiTaskURL(st.URL) {
		st.InTaskURL = true
	}
	return st
}

func fillTaskProjectPath(ctx context.Context, cdp *cdpClient, projectPath string) {
	if strings.TrimSpace(projectPath) == "" {
		return
	}
	projectPathJSON, _ := json.Marshal(projectPath)
	fillJS := fmt.Sprintf(`(() => {`+deepQueryAllJS+`
		const projectPath = %s;
		const inputs = deepQueryAll('input[placeholder*="folder" i], input[placeholder*="path" i], input[placeholder*="project" i], input[placeholder*="source" i]');
		for (const inp of inputs) {
			const r = inp.getBoundingClientRect();
			if (r.width > 0 && r.height > 0 && !inp.value) {
				inp.focus();
				inp.value = projectPath;
				inp.dispatchEvent(new Event('input', { bubbles: true }));
				inp.dispatchEvent(new Event('change', { bubbles: true }));
				return "FILLED";
			}
		}
		return "NONE";
	})()`, string(projectPathJSON))
	_, _ = cdp.EvalString(ctx, fillJS)
}

func activateGeminiTaskMode(ctx context.Context, cdp *cdpClient, projectPath string) (geminiTaskModeState, error) {
	clickTaskNavJS := `(() => {` + deepQueryAllJS + `
		const isVisible = (el) => {
			if (!el || el.disabled) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const triggerClick = (el) => {
			const target = el.closest('button, a, label, [role="tab"], [role="radio"], [role="button"], [role="switch"], [role="option"]') || el;
			try { target.scrollIntoView({ block: 'center', inline: 'center' }); } catch (_) {}
			try { target.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, cancelable: true })); } catch (_) {}
			try { target.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true })); } catch (_) {}
			try { target.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, cancelable: true })); } catch (_) {}
			try { target.click(); } catch (_) {}
			return target.tagName.toLowerCase();
		};

		// Priority 1: Gemini Neon "Chat | Task" pill toggle (exact "task" element whose container also has "chat")
		const allNodes = deepQueryAll('button, a, label, span, div, [role="tab"], [role="radio"], [role="button"], [role="switch"], [role="option"]');
		for (const el of allNodes) {
			if (!isVisible(el)) continue;
			if (el.children && el.children.length > 2) continue;
			const text = (el.innerText || el.textContent || '').replace(/\s+/g, ' ').trim().toLowerCase();
			if (text !== 'task' && text !== 'tasks') continue;
			let p = el.parentElement;
			let nearChat = false;
			for (let depth = 0; depth < 4 && p; depth++, p = p.parentElement) {
				const pText = (p.innerText || p.textContent || '').replace(/\s+/g, ' ').trim().toLowerCase();
				if (pText.length <= 60 && /\bchat\b/.test(pText) && /\btasks?\b/.test(pText)) {
					nearChat = true;
					break;
				}
			}
			if (nearChat) {
				const tag = triggerClick(el);
				return "CLICKED_LABEL:task_pill:" + tag;
			}
		}

		// Priority 2: Direct href pointing to /tasks or /task
		for (const el of deepQueryAll('a[href*="/tasks"], a[href*="/task"]')) {
			if (isVisible(el)) {
				triggerClick(el);
				return "CLICKED_HREF";
			}
		}

		// Priority 3: Explicit Tasks nav/tab/radio/toggle button (exact label match, never random text)
		const navCandidates = deepQueryAll(
			'a, button, label, [role="tab"], [role="radio"], [role="button"], [role="menuitem"], mat-list-item, .nav-item, [data-test-id*="task" i]'
		);
		for (const el of navCandidates) {
			if (!isVisible(el)) continue;
			const text = (el.innerText || el.textContent || '').replace(/\s+/g, ' ').trim().toLowerCase();
			const aria = (el.getAttribute('aria-label') || '').replace(/\s+/g, ' ').trim().toLowerCase();
			if (
				text === 'tasks' || text === 'task' || text === 'new task' ||
				aria === 'tasks' || aria === 'task' || aria === 'new task' ||
				aria.startsWith('tasks ') || aria.endsWith(' tasks')
			) {
				triggerClick(el);
				return "CLICKED_LABEL:" + (text || aria);
			}
		}

		// Priority 4: Sidebar may be collapsed — expand main navigation menu
		const menuSelectors = [
			'button[aria-label*="Main menu" i]',
			'button[aria-label*="Expand menu" i]',
			'button[aria-label*="Open menu" i]',
			'button[aria-label*="Navigation" i]',
			'button[data-test-id*="side-nav" i]',
			'button[aria-expanded="false"][aria-label*="menu" i]'
		];
		for (const sel of menuSelectors) {
			const btn = deepQueryAll(sel).find(isVisible);
			if (btn) {
				triggerClick(btn);
				return "EXPANDED_MENU";
			}
		}

		return "NOT_FOUND";
	})()`

	clickNewTaskJS := `(() => {` + deepQueryAllJS + `
		const isVisible = (el) => {
			if (!el || el.disabled) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		for (const el of deepQueryAll('a, button, [role="button"]')) {
			if (!isVisible(el)) continue;
			const label = ((el.innerText || el.textContent || '') + ' ' + (el.getAttribute('aria-label') || '')).replace(/\s+/g, ' ').trim().toLowerCase();
			if (label === 'new task' || label === 'create task' || label === 'start a task' || label === 'get started' || label === 'continue' || label.includes('new task')) {
				el.click();
				return "CLICKED_NEW_TASK:" + label;
			}
		}
		return "NO_NEW_TASK";
	})()`

	navigatedDirect := false
	clickedTaskLabel := ""
	for attempt := 0; attempt < 8; attempt++ {
		st := detectGeminiTaskMode(ctx, cdp)
		if strings.Contains(st.URL, "accounts.google.com") {
			return st, fmt.Errorf("Session expired during request — please Login in Browser again.")
		}
		if st.InTaskURL || st.InTaskUI || clickedTaskLabel != "" {
			if !st.HasComposer {
				if res, _ := cdp.EvalString(ctx, clickNewTaskJS); strings.HasPrefix(res, "CLICKED_NEW_TASK") {
					time.Sleep(1200 * time.Millisecond)
					st = detectGeminiTaskMode(ctx, cdp)
				}
			}
			if st.HasComposer {
				if !st.InTaskUI && clickedTaskLabel != "" {
					st.InTaskUI = true
					st.MatchedHint = clickedTaskLabel
				}
				fillTaskProjectPath(ctx, cdp, projectPath)
				return st, nil
			}
			// If direct navigation to /tasks landed on a page with no composer, return to /app.
			if st.InTaskURL && navigatedDirect && attempt >= 3 {
				_ = cdp.Navigate(ctx, geminiAppURL)
				clickedTaskLabel = ""
				time.Sleep(1500 * time.Millisecond)
				continue
			}
			time.Sleep(1000 * time.Millisecond)
			continue
		}

		action, _ := cdp.EvalString(ctx, clickTaskNavJS)
		switch {
		case strings.HasPrefix(action, "CLICKED_"):
			clickedTaskLabel = action
			time.Sleep(1500 * time.Millisecond)
			afterClick := detectGeminiTaskMode(ctx, cdp)
			if (afterClick.InTaskURL || afterClick.InTaskUI) && afterClick.HasComposer {
				fillTaskProjectPath(ctx, cdp, projectPath)
				return afterClick, nil
			}
			if strings.HasPrefix(action, "CLICKED_LABEL:task") && afterClick.HasComposer {
				afterClick.InTaskUI = true
				afterClick.MatchedHint = action
				fillTaskProjectPath(ctx, cdp, projectPath)
				return afterClick, nil
			}
		case action == "EXPANDED_MENU":
			time.Sleep(700 * time.Millisecond)
		default:
			if !navigatedDirect && attempt >= 2 {
				navigatedDirect = true
				if navErr := cdp.Navigate(ctx, geminiTasksURL()); navErr == nil {
					for wait := 0; wait < 6; wait++ {
						time.Sleep(800 * time.Millisecond)
						cur := detectGeminiTaskMode(ctx, cdp)
						if strings.Contains(cur.URL, "accounts.google.com") {
							return cur, fmt.Errorf("Session expired during request — please Login in Browser again.")
						}
						if (cur.InTaskURL || cur.InTaskUI) && cur.HasComposer {
							fillTaskProjectPath(ctx, cdp, projectPath)
							return cur, nil
						}
					}
					continue
				}
			}
			time.Sleep(800 * time.Millisecond)
		}
	}

	finalState := detectGeminiTaskMode(ctx, cdp)
	if (finalState.InTaskURL || finalState.InTaskUI || clickedTaskLabel != "") && finalState.HasComposer {
		if finalState.MatchedHint == "" {
			finalState.MatchedHint = clickedTaskLabel
		}
		fillTaskProjectPath(ctx, cdp, projectPath)
		return finalState, nil
	}
	return finalState, fmt.Errorf(
		"Gemini Tasks mode could not be activated (url=%q, inTaskUrl=%v, inTaskUi=%v, hasComposer=%v, clicked=%q, dom=%s) — refusing to fall back to simple chat. Make sure your Gemini account has Tasks available and re-login if needed",
		finalState.URL, finalState.InTaskURL, finalState.InTaskUI, finalState.HasComposer, clickedTaskLabel, finalState.DOMSummary,
	)
}

func (m *Manager) runPromptOnExistingLiveChrome(ctx context.Context, acc *db.GeminiAuthAccount, cookiesFile, prompt, projectPath string) (string, error) {
	cdp, eng, cleanup, err := m.openExistingVerifiedLiveChromeTab(ctx, acc)
	if err != nil {
		return "", err
	}
	defer cleanup()
	return m.runPromptWithCDP(ctx, cdp, eng, false, false, false, false, acc, cookiesFile, prompt, projectPath)
}

func (m *Manager) runPromptOnEngine(ctx context.Context, useObscura, headless bool, acc *db.GeminiAuthAccount, profileDir, cookiesFile, prompt, projectPath string) (string, error) {
	return m.runPromptOnEngineWithMode(ctx, useObscura, headless, false, false, acc, profileDir, cookiesFile, prompt, projectPath)
}

func (m *Manager) runPromptOnEngineWithMode(ctx context.Context, useObscura, headless, useTaskMode, skipLiveChrome bool, acc *db.GeminiAuthAccount, profileDir, cookiesFile, prompt, projectPath string) (string, error) {
	var (
		cdp       *cdpClient
		eng       string
		cleanup   func()
		err       error
		usingWarm bool
	)
	if !useObscura && headless && !skipLiveChrome && runtime.GOOS != "darwin" {
		cdp, eng, err = m.acquireWarmEngine(ctx, acc, profileDir, cookiesFile)
		usingWarm = true
	} else {
		cdp, eng, cleanup, err = m.openBrowserEngineForAccount(ctx, acc, useObscura, headless, false, skipLiveChrome, profileDir, cookiesFile)
	}
	if err != nil {
		return "", err
	}
	if cleanup != nil {
		defer cleanup()
	}
	return m.runPromptWithCDP(ctx, cdp, eng, useObscura, headless, useTaskMode, usingWarm, acc, cookiesFile, prompt, projectPath)
}

func (m *Manager) runPromptWithCDP(ctx context.Context, cdp *cdpClient, eng string, useObscura, headless, useTaskMode, usingWarm bool, acc *db.GeminiAuthAccount, cookiesFile, prompt, projectPath string) (string, error) {
	dropWarmOnErr := func() {
		if usingWarm {
			m.closeWarmEngine(acc.ID)
		}
	}
	failIfSignedOut := func() error {
		if !checkGeminiSignedOut(ctx, cdp) {
			return nil
		}
		const errMsg = "Gemini Web session expired — open Gemini Sign-In and sign in again."
		if eng == "live-chrome" {
			m.clearLiveChromeTarget(acc.ID)
		}
		if !headless {
			acc.Status = "expired"
			acc.LastError = errMsg
			if m.db != nil {
				_ = m.db.UpsertGeminiAuthAccount(*acc)
			}
		}
		dropWarmOnErr()
		return fmt.Errorf("%s", errMsg)
	}

	ready := false
	maxWait := 40
	waitStep := 350 * time.Millisecond
	if useObscura {
		maxWait = 28
		waitStep = 300 * time.Millisecond
	}
	for i := 0; i < maxWait; i++ {
		u, _, hasComposer := extractPageSessionInfo(ctx, cdp)
		if strings.Contains(u, "accounts.google.com") {
			errMsg := "Session expired during request — please Login in Browser again."
			if !headless {
				acc.Status = "expired"
				acc.LastError = errMsg
				_ = m.db.UpsertGeminiAuthAccount(*acc)
			}
			return "", fmt.Errorf("%s", errMsg)
		}
		if hasComposer {
			ready = true
			break
		}
		time.Sleep(waitStep)
	}
	if !ready {
		dropWarmOnErr()
		return "", fmt.Errorf("Gemini web composer did not load in time")
	}

	// Only enter slow Gemini Tasks mode when explicitly requested; standard /app chat is 5-10x faster.
	if useTaskMode {
		taskState, taskErr := activateGeminiTaskMode(ctx, cdp, projectPath)
		if taskErr != nil {
			if strings.Contains(taskState.URL, "accounts.google.com") {
				if !headless {
					acc.Status = "expired"
					acc.LastError = taskErr.Error()
					_ = m.db.UpsertGeminiAuthAccount(*acc)
				}
				return "", taskErr
			}
			log.Printf("Gemini Web (%s): Tasks mode unavailable (%v) — falling back to standard Gemini Web Chat", eng, taskErr)
			if !taskState.HasComposer || !strings.Contains(taskState.URL, "/app") {
				_ = cdp.Navigate(ctx, geminiAppURL)
				for i := 0; i < 16; i++ {
					time.Sleep(400 * time.Millisecond)
					u, _, hasComp := extractPageSessionInfo(ctx, cdp)
					if strings.Contains(u, "accounts.google.com") {
						return "", fmt.Errorf("Session expired during request — please Login in Browser again.")
					}
					if hasComp {
						break
					}
				}
			}
		} else {
			log.Printf("Gemini Web (%s): verified Tasks mode (url=%s, hint=%s)", eng, taskState.URL, taskState.MatchedHint)
		}
	}

	if acc.ActiveModel == "" {
		if detectedModel := extractActiveModel(ctx, cdp); detectedModel != "" {
			acc.ActiveModel = detectedModel
			_ = m.db.UpsertGeminiAuthAccount(*acc)
		}
	}

	const extractGeminiResponsesJS = `(() => {` + deepQueryAllJS + `
		const stopBtn = deepQueryAll('button[aria-label*="Stop" i]').find((b) => {
			const r = b.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		});
		const selectors = [
			'model-response message-content',
			'.model-response-text',
			'message-content.model-response-text',
			'.response-content',
			'[data-test-id*="task-response" i]',
			'[data-message-author-role="model"]',
			'.markdown',
			'message-content',
			'model-response',
			'response-container .response-container-content',
			'structured-content-container',
			'turn-container model-response',
			'[data-turn-role="model"]'
		];
		const readText = (node) => {
			if (!node) return '';
			return (node.innerText || node.textContent || '').trim();
		};
		let nodes = [];
		for (const sel of selectors) {
			const found = deepQueryAll(sel).filter((el) => readText(el).length > 0);
			if (found.length > 0) {
				nodes = found;
				break;
			}
		}
		let latest = "";
		for (let idx = nodes.length - 1; idx >= 0; idx--) {
			const txt = readText(nodes[idx]);
			if (txt) { latest = txt; break; }
		}
		return JSON.stringify({ generating: !!stopBtn, count: nodes.length, text: latest });
	})()`

	// Snapshot existing response count & text BEFORE sending so we never return an old reply
	beforeRaw, _ := cdp.EvalString(ctx, extractGeminiResponsesJS)
	var beforeSnap struct {
		Count int    `json:"count"`
		Text  string `json:"text"`
	}
	_ = json.Unmarshal([]byte(beforeRaw), &beforeSnap)

	promptJSON, _ := json.Marshal(prompt)
	submitJS := fmt.Sprintf(`(() => {`+deepQueryAllJS+`
		const text = %s;
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const editorSelectors = [
			'rich-textarea .ql-editor',
			'rich-textarea [contenteditable]',
			'div[role="textbox"]',
			'[contenteditable][aria-label*="Ask" i]',
			'[contenteditable][aria-label*="task" i]',
			'[contenteditable][aria-label*="prompt" i]',
			'textarea[placeholder*="Ask" i]',
			'textarea[aria-label*="Ask" i]',
			'textarea',
			'[role="textbox"]',
			'[contenteditable]',
			'input[type="text"][placeholder*="Ask" i]',
			'input[type="text"][placeholder*="task" i]'
		];
		let editor = null;
		for (const sel of editorSelectors) {
			editor = deepQueryAll(sel).find((el) => isVisible(el) && !el.disabled && !el.readOnly);
			if (editor) break;
		}
		if (!editor) return "NO_EDITOR";
		editor.focus();
		if (editor.tagName === 'TEXTAREA' || editor.tagName === 'INPUT') {
			const proto = editor.tagName === 'TEXTAREA' ? window.HTMLTextAreaElement.prototype : window.HTMLInputElement.prototype;
			const setter = Object.getOwnPropertyDescriptor(proto, 'value')?.set;
			if (setter) setter.call(editor, text); else editor.value = text;
			editor.dispatchEvent(new InputEvent('input', { bubbles: true, data: text }));
			editor.dispatchEvent(new Event('change', { bubbles: true }));
		} else {
			try {
				const sel = window.getSelection();
				const range = document.createRange();
				range.selectNodeContents(editor);
				sel.removeAllRanges();
				sel.addRange(range);
				document.execCommand('insertText', false, text);
			} catch (e) {}
			if (!(editor.innerText || '').trim()) {
				editor.textContent = text;
				editor.dispatchEvent(new InputEvent('input', { bubbles: true, inputType: 'insertText', data: text }));
			}
			editor.dispatchEvent(new Event('change', { bubbles: true }));
		}
		return "TYPED";
	})()`, string(promptJSON))

	typedRes, err := cdp.EvalString(ctx, submitJS)
	if err != nil || typedRes != "TYPED" {
		dropWarmOnErr()
		return "", fmt.Errorf("failed to type prompt into Gemini Web (%s %v)", typedRes, err)
	}

	// Give Angular/Quill a brief beat to register the input and enable the Send button
	time.Sleep(250 * time.Millisecond)

	if err := failIfSignedOut(); err != nil {
		return "", err
	}

	clickSendBtnJS := `(() => {` + deepQueryAllJS + `
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const sendBtn = deepQueryAll(
			'button[aria-label*="Send" i], button[aria-label*="Submit" i], button[aria-label*="ផ្ញើ" i], button.send-button, button[data-test-id="send-button"], .send-button-container button'
		).find((b) => isVisible(b) && !b.disabled && b.getAttribute('aria-disabled') !== 'true');
		if (sendBtn) {
			sendBtn.click();
			return "CLICKED";
		}
		return "NO_BTN";
	})()`

	sentMethod := ""
	for attempt := 0; attempt < 6; attempt++ {
		if attempt > 0 {
			time.Sleep(300 * time.Millisecond)
		}
		res, _ := cdp.EvalString(ctx, clickSendBtnJS)
		if res == "CLICKED" {
			sentMethod = "CLICKED"
			break
		}
	}
	if sentMethod == "" {
		// Real CDP keyboard Enter (unlike synthetic JS KeyboardEvent, Chrome's Input domain triggers Angular/Quill submit)
		_, _ = cdp.Call(ctx, "Input.dispatchKeyEvent", map[string]any{
			"type":                  "rawKeyDown",
			"key":                   "Enter",
			"code":                  "Enter",
			"windowsVirtualKeyCode": 13,
			"nativeVirtualKeyCode":  13,
		})
		_, _ = cdp.Call(ctx, "Input.dispatchKeyEvent", map[string]any{
			"type":                  "keyUp",
			"key":                   "Enter",
			"code":                  "Enter",
			"windowsVirtualKeyCode": 13,
			"nativeVirtualKeyCode":  13,
		})
		sentMethod = "CDP_ENTER"
	}

	var lastText string
	stableTicks := 0
	for i := 0; i < 300; i++ {
		time.Sleep(300 * time.Millisecond)
		if (i == 12 || i == 30 || i == 60) && lastText == "" {
			if err := failIfSignedOut(); err != nil {
				return "", err
			}
		}
		rawState, eErr := cdp.EvalString(ctx, extractGeminiResponsesJS)
		if eErr != nil || rawState == "" {
			continue
		}
		var state struct {
			Generating bool   `json:"generating"`
			Count      int    `json:"count"`
			Text       string `json:"text"`
		}
		if json.Unmarshal([]byte(rawState), &state) != nil {
			continue
		}
		// Never return an old response that was already on the page before we clicked Send
		if state.Text == "" || (state.Count <= beforeSnap.Count && state.Text == beforeSnap.Text) {
			continue
		}
		if state.Text == lastText && !state.Generating {
			stableTicks++
			if stableTicks >= 2 {
				if cookies, cErr := cdp.GetCookies(ctx); cErr == nil && len(cookies) > 0 {
					_ = SaveCookiesFile(cookiesFile, cookies)
				}
				now := time.Now().UTC().Format(time.RFC3339)
				acc.Status = "healthy"
				acc.LastCheckedAt = now
				acc.LastRefreshedAt = now
				acc.LastError = ""
				_ = m.db.UpsertGeminiAuthAccount(*acc)
				return SanitizeKhmerEnglish(state.Text), nil
			}
		} else {
			lastText = state.Text
			stableTicks = 0
		}
	}

	if lastText != "" {
		return SanitizeKhmerEnglish(lastText), nil
	}
	diag, _ := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
		const ed = deepQueryAll('rich-textarea .ql-editor, div[role="textbox"], textarea')[0];
		const main = document.querySelector('main, chat-window, [role="main"]') || document.body;
		const mainTxt = (main ? (main.innerText || '') : '').replace(/\s+/g, ' ').trim().slice(0, 260);
		const tags = Array.from(new Set(deepQueryAll('*').map((e) => e.tagName.toLowerCase()).filter((t) => t.includes('-')))).slice(0, 25);
		return JSON.stringify({ url: location.href, editorLen: ed ? (ed.innerText || ed.value || '').trim().length : -1, title: document.title, mainTxt, tags });
	})()`)
	dropWarmOnErr()
	return "", fmt.Errorf("timed out waiting for Gemini Web response (sent=%s, diag=%s)", sentMethod, diag)
}

type geminiSignedOutSignals struct {
	HasSignInLink   bool `json:"hasSignInLink"`
	HasSignInButton bool `json:"hasSignInButton"`
	HasAccountUI    bool `json:"hasAccountUI"`
}

func isGeminiSignedOutSignal(sig geminiSignedOutSignals) bool {
	if sig.HasAccountUI {
		return false
	}
	return sig.HasSignInLink || sig.HasSignInButton
}

func isSignInControlText(text string) bool {
	t := strings.ToLower(strings.TrimSpace(text))
	return t == "sign in" || t == "ចូលគណនី"
}

func checkGeminiSignedOut(ctx context.Context, cdp *cdpClient) bool {
	if cdp == nil {
		return false
	}
	const checkJS = `(() => {` + deepQueryAllJS + `
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const hasAccountUI = deepQueryAll(
			'a[aria-label*="Google Account" i], img[alt*="Google Account" i], button[aria-label*="Google Account" i], a[aria-label*="គណនី Google"], button[aria-label*="គណនី Google"], a[href*="accounts.google.com/SignOutOptions"], a[aria-label*="@"], button[aria-label*="@"], img[alt*="@"]'
		).some((el) => isVisible(el));
		const hasSignInLink = deepQueryAll(
			'a[href*="accounts.google.com/ServiceLogin"], a[href*="accounts.google.com/v3/signin"]'
		).some((el) => isVisible(el));
		const hasSignInButton = deepQueryAll('button, a').some((el) => {
			if (!isVisible(el)) return false;
			const txt = (el.innerText || el.textContent || '').trim().toLowerCase();
			return txt === 'sign in' || txt === 'ចូលគណនី';
		});
		return JSON.stringify({ hasSignInLink, hasSignInButton, hasAccountUI });
	})()`
	raw, err := cdp.EvalString(ctx, checkJS)
	if err != nil || strings.TrimSpace(raw) == "" {
		return false
	}
	var sig geminiSignedOutSignals
	if err := json.Unmarshal([]byte(raw), &sig); err != nil {
		return false
	}
	return isGeminiSignedOutSignal(sig)
}

func (m *Manager) recordChatHistory(acc *db.GeminiAuthAccount, prompt, reply string, callErr error) {
	if m == nil || m.db == nil {
		return
	}
	title := strings.TrimSpace(prompt)
	if idx := strings.IndexAny(title, "\r\n"); idx > 0 {
		title = strings.TrimSpace(title[:idx])
	}
	if len([]rune(title)) > 96 {
		title = string([]rune(title)[:96]) + "..."
	}
	category := "gemini_web"
	lower := strings.ToLower(prompt)
	if strings.Contains(lower, "titlekhmer") || strings.Contains(lower, "topic ideas") {
		category = "topic_research"
	}
	sourceModel := "Gemini Web Auth"
	accountLabel := ""
	if acc != nil {
		if strings.TrimSpace(acc.ActiveModel) != "" {
			sourceModel = strings.TrimSpace(acc.ActiveModel)
		}
		accountLabel = strings.TrimSpace(acc.Label)
		if accountLabel == "" {
			accountLabel = strings.TrimSpace(acc.Email)
		}
	}
	status := "ok"
	errMsg := ""
	if callErr != nil {
		status = "error"
		errMsg = callErr.Error()
	}
	_ = m.db.InsertAIChatHistory(db.AIChatHistoryEntry{
		ProjectRemark: "Khmer Reel Studio Project",
		Category:      category,
		Title:         title,
		Prompt:        prompt,
		Response:      reply,
		SourceModel:   sourceModel,
		AccountLabel:  accountLabel,
		Status:        status,
		ErrorMessage:  errMsg,
	})
}

func (m *Manager) AskGeminiWeb(ctx context.Context, preferredID, prompt string) (string, *db.GeminiAuthAccount, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "", nil, fmt.Errorf("prompt cannot be empty")
	}
	acc, err := m.ResolveHealthyAccount(preferredID)
	if err != nil {
		return "", nil, err
	}

	unlock := m.lockProfile(acc.ID)
	defer unlock()

	profileDir := m.ensureProfileDir(acc)
	cookiesFile := m.cookiesPath(acc.ID)
	// Avoid slow Chrome profile copy on every request if cookies were refreshed recently
	if st, statErr := os.Stat(cookiesFile); statErr != nil || time.Since(st.ModTime()) > 30*time.Minute {
		m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
	}
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	fullPrompt, projectPath := m.prepareGeminiPrompt(prompt)

	if m.canUseObscuraCDP() {
		if _, statErr := os.Stat(cookiesFile); statErr == nil {
			reply, oErr := m.runPromptOnEngine(runCtx, true, true, acc, profileDir, cookiesFile, fullPrompt, projectPath)
			if oErr == nil {
				m.recordChatHistory(acc, prompt, reply, nil)
				return reply, acc, nil
			}
			m.appendErrorLog("gemini-web-obscura", acc.Email, oErr.Error())
		}
	}

	reply, cErr := m.runPromptOnEngine(runCtx, false, true, acc, profileDir, cookiesFile, fullPrompt, projectPath)
	if cErr == nil {
		m.recordChatHistory(acc, prompt, reply, nil)
		return reply, acc, nil
	}

	if strings.Contains(strings.ToLower(cErr.Error()), "session expired") ||
		strings.Contains(cErr.Error(), "composer did not load") ||
		strings.Contains(cErr.Error(), "browser exited before DevTools port") ||
		strings.Contains(cErr.Error(), "timed out waiting for browser DevTools") {
		m.clearLiveChromeTarget(acc.ID)
		hasValidCookies := false
		if savedCookies, loadErr := LoadCookiesFile(cookiesFile); loadErr == nil {
			hasValidCookies, _, _ = evaluateSessionCookies(savedCookies)
		}
		if !hasValidCookies {
			m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
		}
		winReply, winErr := m.runPromptOnEngineWithMode(runCtx, false, false, false, true, acc, profileDir, cookiesFile, fullPrompt, projectPath)
		if winErr == nil {
			m.recordChatHistory(acc, prompt, winReply, nil)
			return winReply, acc, nil
		}
		cErr = winErr
		if strings.Contains(strings.ToLower(cErr.Error()), "session expired") {
			if existingReply, existingErr := m.runPromptOnExistingLiveChrome(runCtx, acc, cookiesFile, fullPrompt, projectPath); existingErr == nil {
				m.recordChatHistory(acc, prompt, existingReply, nil)
				return existingReply, acc, nil
			}
		}
	}

	if strings.Contains(strings.ToLower(cErr.Error()), "session expired") {
		acc.Status = "expired"
		acc.LastError = cErr.Error()
		if m.db != nil {
			_ = m.db.UpsertGeminiAuthAccount(*acc)
		}
	}

	m.appendErrorLog("gemini-web-chrome", acc.Email, cErr.Error())
	m.recordChatHistory(acc, prompt, "", cErr)
	return "", acc, cErr
}

func (m *Manager) ImportCookies(id, rawInput string) (*db.GeminiAuthAccount, error) {
	acc, err := m.db.GetGeminiAuthAccount(id)
	if err != nil {
		return nil, err
	}
	rawInput = strings.TrimSpace(rawInput)
	if rawInput == "" {
		return nil, fmt.Errorf("paste your Cookie header or JSON cookies from gemini.google.com")
	}
	var cookies []cdpCookie
	if strings.HasPrefix(rawInput, "[") {
		if err := json.Unmarshal([]byte(rawInput), &cookies); err != nil {
			return nil, fmt.Errorf("invalid JSON cookie array: %w", err)
		}
		for i := range cookies {
			if cookies[i].Domain == "" {
				cookies[i].Domain = ".google.com"
			}
			if cookies[i].Path == "" {
				cookies[i].Path = "/"
			}
			if cookies[i].Expires <= 0 && cookies[i].ExpirationDate > 0 {
				cookies[i].Expires = cookies[i].ExpirationDate
			}
			cookies[i].Secure = true
		}
	} else {
		cleaned := strings.TrimPrefix(rawInput, "Cookie:")
		cleaned = strings.TrimPrefix(cleaned, "cookie:")
		for _, part := range strings.Split(cleaned, ";") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			k, v, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k == "" || v == "" {
				continue
			}
			cookies = append(cookies, cdpCookie{
				Name:   k,
				Value:  v,
				Domain: ".google.com",
				Path:   "/",
				Secure: true,
			})
		}
	}
	hasAuth, _, _ := evaluateSessionCookies(cookies)
	if !hasAuth {
		return nil, fmt.Errorf("missing required Google session cookies (__Secure-1PSID or SID) — copy the full Cookie header from gemini.google.com/app")
	}
	m.ensureProfileDir(acc)
	if err := SaveCookiesFile(m.cookiesPath(id), cookies); err != nil {
		return nil, err
	}
	return m.CheckAccount(id, false)
}

func (m *Manager) OpenDesktopApp(id string) error {
	if isRunningInDocker() {
		return fmt.Errorf("desktop app window requires running Khmer Reel Studio natively on your Mac/PC (double-click Start Khmer Reel Studio.command)")
	}
	if appPath := FindGeminiDesktopApp(); appPath != "" {
		var cmd *exec.Cmd
		if runtime.GOOS == "darwin" && strings.HasSuffix(appPath, ".app") {
			cmd = exec.Command("open", "-a", appPath)
		} else {
			cmd = exec.Command(appPath)
		}
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("failed to launch Gemini Desktop App: %w", err)
		}
		go func() {
			_ = cmd.Wait()
		}()
		return nil
	}

	return openDefaultBrowserURL(geminiAppURL)
}

func (m *Manager) OpenDefaultBrowserLogin() error {
	if isRunningInDocker() {
		return fmt.Errorf("opening your default browser requires running Khmer Reel Studio natively on your computer")
	}
	return openDefaultBrowserURL(geminiAppURL)
}

func (m *Manager) OpenPrivacySettings() error {
	return openOSPrivacySettings()
}

func isRunningInDocker() bool {
	_, err := os.Stat("/.dockerenv")
	return err == nil
}

func (m *Manager) StatusSnapshot() map[string]any {
	accounts, _ := m.db.ListGeminiAuthAccounts()
	browserPath := m.FindBrowser()
	obscuraPath := m.FindObscura()
	desktopAppPath := FindGeminiDesktopApp()
	desktopAppRunning := isGeminiDesktopAppRunning()
	liveCtx, liveCancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	liveEp, liveErr := DiscoverLiveChrome(liveCtx)
	liveCancel()
	liveChromeConnected := liveEp != nil
	liveChromePermissionDenied := liveErr != nil && strings.Contains(strings.ToLower(liveErr.Error()), "full disk access")
	liveChromeBrowser := ""
	liveChromePort := 0
	if liveEp != nil {
		liveChromeBrowser = liveEp.Browser
		liveChromePort = liveEp.Port
	}
	fastEngine := "live-chrome"
	healthyCount := 0
	for _, a := range accounts {
		if a.Status == "healthy" || a.Status == "expiring" {
			healthyCount++
		}
	}
	m.mu.Lock()
	started := m.workerStarted
	lastSweep := m.lastSweepAt
	m.mu.Unlock()

	savedCfg := loadEngineConfig(m.authRoot)
	var profiles []ChromeProfile
	if shouldSeedExternalChromeProfile(runtime.GOOS) {
		profiles = DiscoverChromeProfiles()
	}
	return map[string]any{
		"ok":                         true,
		"platform":                   runtime.GOOS,
		"inDocker":                   isRunningInDocker(),
		"browserInstalled":           browserPath != "",
		"browserName":                BrowserDisplayName(browserPath),
		"browserPath":                browserPath,
		"liveChromeConnected":        liveChromeConnected,
		"liveChromePermissionDenied": liveChromePermissionDenied,
		"liveChromeBrowser":          liveChromeBrowser,
		"liveChromePort":             liveChromePort,
		"liveChromeHintUrl":          ChromeRemoteDebuggingHintURL,
		"desktopAppInstalled":        desktopAppPath != "",
		"desktopAppRunning":          desktopAppRunning,
		"desktopAppPath":             desktopAppPath,
		"obscuraInstalled":           obscuraPath != "",
		"obscuraPath":                obscuraPath,
		"savedBrowserPath":           savedCfg.BrowserPath,
		"savedObscuraPath":           savedCfg.ObscuraPath,
		"fastEngine":                 fastEngine,
		"keepAliveRunning":           started,
		"keepAliveIntervalMin":       int(keepAliveInterval.Minutes()),
		"lastSweepAt":                lastSweep,
		"healthyCount":               healthyCount,
		"totalCount":                 len(accounts),
		"accounts":                   accounts,
		"chromeProfiles":             profiles,
	}
}
