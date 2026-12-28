package geminiauth

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// UploadTikTokVideoViaBrowserSession uploads an MP4 video to TikTok Studio using
// saved browser session cookies via chrome-headless-shell (zero Dock icon, zero OAuth keys needed).
func UploadTikTokVideoViaBrowserSession(ctx context.Context, studioRoot, sessionCookiesJSON, videoPath, caption string) (string, error) {
	absVideo, err := filepath.Abs(strings.TrimSpace(videoPath))
	if err != nil {
		return "", fmt.Errorf("invalid video path: %w", err)
	}
	if st, statErr := os.Stat(absVideo); statErr != nil || st.IsDir() || st.Size() == 0 {
		return "", fmt.Errorf("video file not found or empty: %s", absVideo)
	}

	var saved []CapturedBrowserCookie
	if err := json.Unmarshal([]byte(sessionCookiesJSON), &saved); err != nil || len(saved) == 0 {
		return "", fmt.Errorf("TikTok browser session cookies are missing — reconnect TikTok in Channels")
	}

	cdpCookies := make([]cdpCookie, 0, len(saved))
	for _, c := range saved {
		if strings.TrimSpace(c.Name) == "" {
			continue
		}
		cdpCookies = append(cdpCookies, cdpCookie{
			Name:     c.Name,
			Value:    c.Value,
			Domain:   c.Domain,
			Path:     c.Path,
			Expires:  c.Expires,
			Secure:   c.Secure,
			HTTPOnly: c.HTTPOnly,
		})
	}

	browserPath := FindHeadlessShellBinary(studioRoot)
	usingHeadlessShell := browserPath != ""
	if browserPath == "" {
		browserPath = FindBrowserBinary(studioRoot)
	}
	if browserPath == "" {
		return "", fmt.Errorf("no Chrome/headless browser found for TikTok upload")
	}

	profileDir := filepath.Join(studioRoot, "studio", "tiktok-auth", "upload-profile")
	_ = os.MkdirAll(profileDir, 0o700)
	cleanStaleProfileLocks(profileDir)

	port, err := allocateFreePort()
	if err != nil {
		return "", err
	}

	runCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()

	args := []string{
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--disable-blink-features=AutomationControlled",
		"--user-data-dir=" + profileDir,
		"--remote-debugging-address=127.0.0.1",
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--no-first-run",
		"--no-default-browser-check",
		"--window-size=1280,900",
		"--disable-gpu",
	}
	if !usingHeadlessShell {
		args = append(args, "--headless=new")
	}
	args = append(args, "about:blank")

	cmd := exec.CommandContext(runCtx, browserPath, args...)
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to launch browser for TikTok upload: %w", err)
	}
	doneCh := make(chan error, 1)
	go func() { doneCh <- cmd.Wait() }()
	defer func() {
		cancel()
		select {
		case <-doneCh:
		case <-time.After(3 * time.Second):
		}
	}()

	target, err := waitForPageTargetWithExit(runCtx, port, 20*time.Second, doneCh)
	if err != nil {
		return "", fmt.Errorf("TikTok upload browser failed to start: %w", err)
	}
	cdp, err := dialCDP(runCtx, target.WebSocketDebuggerURL)
	if err != nil {
		return "", err
	}
	defer cdp.Close()

	cdp.ApplyStealth(runCtx)
	if err := cdp.SetCookies(runCtx, cdpCookies); err != nil {
		return "", fmt.Errorf("failed to load TikTok session cookies: %w", err)
	}

	uploadURL := "https://www.tiktok.com/tiktokstudio/upload?from=webapp"
	if err := cdp.Navigate(runCtx, uploadURL); err != nil {
		return "", fmt.Errorf("failed to open TikTok Studio upload page: %w", err)
	}

	// Wait for the video file input to appear (or detect expired session redirect to /login)
	fileNodeID := 0
	for i := 0; i < 35; i++ {
		time.Sleep(1 * time.Second)
		curURL, _ := cdp.EvalString(runCtx, "location.href")
		if strings.Contains(curURL, "/login") {
			return "", fmt.Errorf("TikTok browser session expired — please reconnect TikTok in Channels")
		}
		docRes, dErr := cdp.Call(runCtx, "DOM.getDocument", map[string]any{"depth": -1, "pierce": true})
		if dErr != nil {
			continue
		}
		var doc struct {
			Root struct {
				NodeID int `json:"nodeId"`
			} `json:"root"`
		}
		if json.Unmarshal(docRes, &doc) != nil || doc.Root.NodeID == 0 {
			continue
		}
		qRes, qErr := cdp.Call(runCtx, "DOM.querySelector", map[string]any{
			"nodeId":   doc.Root.NodeID,
			"selector": `input[type="file"]`,
		})
		if qErr != nil {
			continue
		}
		var q struct {
			NodeID int `json:"nodeId"`
		}
		if json.Unmarshal(qRes, &q) == nil && q.NodeID > 0 {
			fileNodeID = q.NodeID
			break
		}
	}
	if fileNodeID == 0 {
		return "", fmt.Errorf("TikTok upload input did not load — reconnect TikTok or add TikTok OAuth credentials in Channels")
	}

	if _, err := cdp.Call(runCtx, "DOM.setFileInputFiles", map[string]any{
		"nodeId": fileNodeID,
		"files":  []string{absVideo},
	}); err != nil {
		return "", fmt.Errorf("failed to attach MP4 to TikTok uploader: %w", err)
	}

	// Wait for TikTok to process the uploaded video and render the caption box + Post button
	captionReady := false
	for i := 0; i < 60; i++ {
		time.Sleep(1500 * time.Millisecond)
		state, _ := cdp.EvalString(runCtx, `(() => {`+deepQueryAllJS+`
			const ed = deepQueryAll('[contenteditable="true"], .public-DraftEditor-content, [data-e2e="caption-editor"] [contenteditable="true"]').find((el) => {
				const r = el.getBoundingClientRect();
				return r.width > 40 && r.height > 15;
			});
			const postBtn = deepQueryAll('button[data-e2e="post_video_button"], button').find((b) => {
				const txt = (b.innerText || '').trim().toLowerCase();
				const r = b.getBoundingClientRect();
				return r.width > 40 && r.height > 20 && (b.getAttribute('data-e2e') === 'post_video_button' || txt === 'post');
			});
			const uploading = (document.body.innerText || '').toLowerCase().includes('uploading');
			return JSON.stringify({ hasEd: !!ed, hasPost: !!postBtn, postDisabled: postBtn ? (postBtn.disabled || postBtn.getAttribute('aria-disabled') === 'true') : true, uploading });
		})()`)
		var st struct {
			HasEd        bool `json:"hasEd"`
			HasPost      bool `json:"hasPost"`
			PostDisabled bool `json:"postDisabled"`
			Uploading    bool `json:"uploading"`
		}
		if json.Unmarshal([]byte(state), &st) == nil && st.HasEd && st.HasPost && !st.PostDisabled && !st.Uploading {
			captionReady = true
			break
		}
	}
	if !captionReady {
		return "", fmt.Errorf("TikTok video upload timed out before Post button became ready")
	}

	// Fill caption
	cleanCaption := strings.TrimSpace(caption)
	if len([]rune(cleanCaption)) > 2100 {
		cleanCaption = string([]rune(cleanCaption)[:2100])
	}
	if cleanCaption != "" {
		capJSON, _ := json.Marshal(cleanCaption)
		_, _ = cdp.EvalString(runCtx, fmt.Sprintf(`(() => {`+deepQueryAllJS+`
			const text = %s;
			const ed = deepQueryAll('[contenteditable="true"], .public-DraftEditor-content').find((el) => {
				const r = el.getBoundingClientRect();
				return r.width > 40 && r.height > 15;
			});
			if (!ed) return "NO_ED";
			ed.focus();
			try {
				const sel = window.getSelection();
				const range = document.createRange();
				range.selectNodeContents(ed);
				sel.removeAllRanges();
				sel.addRange(range);
				document.execCommand('insertText', false, text);
			} catch (e) {}
			ed.dispatchEvent(new InputEvent('input', { bubbles: true, data: text }));
			return "OK";
		})()`, string(capJSON)))
		time.Sleep(800 * time.Millisecond)
	}

	// Click Post button
	clickRes, _ := cdp.EvalString(runCtx, `(() => {`+deepQueryAllJS+`
		const postBtn = deepQueryAll('button[data-e2e="post_video_button"], button').find((b) => {
			const txt = (b.innerText || '').trim().toLowerCase();
			const r = b.getBoundingClientRect();
			return r.width > 40 && r.height > 20 && !b.disabled && b.getAttribute('aria-disabled') !== 'true' &&
				(b.getAttribute('data-e2e') === 'post_video_button' || txt === 'post');
		});
		if (!postBtn) return "NO_POST";
		postBtn.click();
		return "CLICKED";
	})()`)
	if clickRes != "CLICKED" {
		return "", fmt.Errorf("could not click TikTok Post button (%s)", clickRes)
	}

	// Wait for publish confirmation or redirect to content manager
	for i := 0; i < 30; i++ {
		time.Sleep(1500 * time.Millisecond)
		check, _ := cdp.EvalString(runCtx, `(() => {
			const txt = (document.body.innerText || '').toLowerCase();
			const u = location.href || '';
			if (u.includes('/tiktokstudio/content') || txt.includes('your video has been uploaded') || txt.includes('manage your posts') || txt.includes('video published')) {
				return "DONE";
			}
			// Handle "Post now" confirmation modal if TikTok asks
			const confirmBtn = Array.from(document.querySelectorAll('button')).find((b) => {
				const t = (b.innerText || '').trim().toLowerCase();
				return t === 'post now' || t === 'continue to post';
			});
			if (confirmBtn) { confirmBtn.click(); return "CONFIRMED"; }
			return "WAIT";
		})()`)
		if check == "DONE" {
			return "https://www.tiktok.com/tiktokstudio/content", nil
		}
	}

	return "https://www.tiktok.com/tiktokstudio/content", nil
}
