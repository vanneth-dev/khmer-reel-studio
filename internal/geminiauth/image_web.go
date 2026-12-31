package geminiauth

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/db"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

func (m *Manager) runImageGenOnEngine(ctx context.Context, headless bool, acc *db.GeminiAuthAccount, profileDir, cookiesFile, prompt string) ([]byte, string, error) {
	cdp, _, cleanup, err := m.openBrowserEngineForAccount(ctx, acc, false, headless, true, false, profileDir, cookiesFile)
	if err != nil {
		return nil, "", err
	}
	defer cleanup()

	ready := false
	for i := 0; i < 40; i++ {
		u, _, hasComposer := extractPageSessionInfo(ctx, cdp)
		if strings.Contains(u, "accounts.google.com") {
			errMsg := "Session expired during image generation — please Login in Browser again."
			if !headless {
				acc.Status = "expired"
				acc.LastError = errMsg
				_ = m.db.UpsertGeminiAuthAccount(*acc)
			}
			return nil, "", fmt.Errorf("%s", errMsg)
		}
		if hasComposer {
			ready = true
			break
		}
		time.Sleep(350 * time.Millisecond)
	}
	if !ready {
		return nil, "", fmt.Errorf("Gemini web composer did not load in time")
	}

	// Snapshot existing image URLs before sending so we never pick an avatar or prior response image.
	_, _ = cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
		const set = new Set();
		for (const img of deepQueryAll('img')) {
			const s = img.currentSrc || img.src || '';
			if (s) set.add(s);
		}
		window.__krsBeforeImgSrcs = set;
		window.__krsImgFetchState = null;
		return String(set.size);
	})()`)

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
			'[contenteditable][aria-label*="prompt" i]',
			'textarea[placeholder*="Ask" i]',
			'textarea',
			'[role="textbox"]',
			'[contenteditable]'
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
		return nil, "", fmt.Errorf("failed to type image prompt into Gemini Web (%s %v)", typedRes, err)
	}

	time.Sleep(250 * time.Millisecond)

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

	sent := false
	for attempt := 0; attempt < 6; attempt++ {
		if attempt > 0 {
			time.Sleep(300 * time.Millisecond)
		}
		if res, _ := cdp.EvalString(ctx, clickSendBtnJS); res == "CLICKED" {
			sent = true
			break
		}
	}
	if !sent {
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
	}

	const pollImageJS = `(() => {` + deepQueryAllJS + `
		const stopBtn = deepQueryAll('button[aria-label*="Stop" i]').find((b) => {
			const r = b.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		});
		const before = window.__krsBeforeImgSrcs || new Set();
		const responses = deepQueryAll('model-response, .response-container, [data-message-author-role="model"]');
		const scope = responses.length > 0 ? responses[responses.length - 1] : document;

		const isGeneratedCandidate = (img) => {
			if (!img || !img.complete) return false;
			const src = img.currentSrc || img.src || '';
			if (!src || before.has(src)) return false;
			if (/googleusercontent\.com\/a\//i.test(src) || /gstatic\.com\/images\/branding/i.test(src) || /avatar|profile|favicon|emoji/i.test(src)) {
				return false;
			}
			const w = img.naturalWidth || 0;
			const h = img.naturalHeight || 0;
			return w >= 380 && h >= 220;
		};

		let candidates = deepQueryAll('generated-image img, single-image img, img', scope).filter(isGeneratedCandidate);
		if (candidates.length === 0) {
			candidates = deepQueryAll('generated-image img, single-image img, img').filter(isGeneratedCandidate);
		}
		if (candidates.length === 0) {
			return JSON.stringify({ generating: !!stopBtn, found: false });
		}

		// Pick the largest newly generated image
		let best = candidates[candidates.length - 1];
		let bestArea = (best.naturalWidth || 0) * (best.naturalHeight || 0);
		for (const c of candidates) {
			const area = (c.naturalWidth || 0) * (c.naturalHeight || 0);
			if (area >= bestArea) {
				best = c;
				bestArea = area;
			}
		}

		const src = best.currentSrc || best.src || '';
		let b64 = '';
		let mime = 'image/jpeg';

		// Strategy A: data URL directly
		if (src.startsWith('data:image/')) {
			const comma = src.indexOf(',');
			if (comma > 0) {
				b64 = src.slice(comma + 1);
				const semi = src.indexOf(';');
				if (semi > 5) mime = src.slice(5, semi);
			}
		}

		// Strategy B: draw onto canvas to get clean JPEG bytes immediately
		if (!b64) {
			try {
				const canvas = document.createElement('canvas');
				canvas.width = best.naturalWidth;
				canvas.height = best.naturalHeight;
				const ctx = canvas.getContext('2d');
				ctx.drawImage(best, 0, 0);
				const dataUrl = canvas.toDataURL('image/jpeg', 0.92);
				const comma = dataUrl.indexOf(',');
				if (comma > 0) {
					b64 = dataUrl.slice(comma + 1);
					mime = 'image/jpeg';
				}
			} catch (_) {}
		}

		// Strategy C: trigger async in-page credentialed fetch if canvas was CORS-tainted
		if (!b64 && (src.startsWith('http') || src.startsWith('blob:'))) {
			if (!window.__krsImgFetchState || window.__krsImgFetchState.src !== src) {
				window.__krsImgFetchState = { src, status: 'pending', b64: '', mime: '' };
				fetch(src, { credentials: 'include' })
					.then((r) => {
						if (!r.ok) throw new Error('HTTP ' + r.status);
						return r.blob();
					})
					.then((blob) => new Promise((resolve, reject) => {
						const reader = new FileReader();
						reader.onloadend = () => resolve({ dataUrl: String(reader.result || ''), mime: blob.type || 'image/jpeg' });
						reader.onerror = () => reject(new Error('readAsDataURL failed'));
						reader.readAsDataURL(blob);
					}))
					.then((res) => {
						const comma = res.dataUrl.indexOf(',');
						if (comma > 0) {
							window.__krsImgFetchState = { src, status: 'ok', b64: res.dataUrl.slice(comma + 1), mime: res.mime };
						} else {
							window.__krsImgFetchState = { src, status: 'err', b64: '', mime: '' };
						}
					})
					.catch(() => {
						window.__krsImgFetchState = { src, status: 'err', b64: '', mime: '' };
					});
			} else if (window.__krsImgFetchState.status === 'ok' && window.__krsImgFetchState.b64) {
				b64 = window.__krsImgFetchState.b64;
				mime = window.__krsImgFetchState.mime || 'image/jpeg';
			}
		}

		return JSON.stringify({
			generating: !!stopBtn,
			found: true,
			src,
			width: best.naturalWidth || 0,
			height: best.naturalHeight || 0,
			b64,
			mime,
			fetchStatus: window.__krsImgFetchState ? window.__krsImgFetchState.status : ''
		});
	})()`

	var foundSrc string
	stableEmptyTicks := 0
	for i := 0; i < 160; i++ {
		time.Sleep(600 * time.Millisecond)
		raw, eErr := cdp.EvalString(ctx, pollImageJS)
		if eErr != nil || raw == "" {
			continue
		}
		var st struct {
			Generating  bool   `json:"generating"`
			Found       bool   `json:"found"`
			Src         string `json:"src"`
			Width       int    `json:"width"`
			Height      int    `json:"height"`
			B64         string `json:"b64"`
			Mime        string `json:"mime"`
			FetchStatus string `json:"fetchStatus"`
		}
		if json.Unmarshal([]byte(raw), &st) != nil {
			continue
		}
		if st.Found {
			foundSrc = st.Src
			if len(st.B64) >= 2000 {
				imgBytes, decErr := base64.StdEncoding.DecodeString(st.B64)
				if decErr != nil {
					imgBytes, decErr = base64.RawStdEncoding.DecodeString(strings.TrimRight(st.B64, "="))
				}
				if decErr == nil && len(imgBytes) > 2000 {
					imgBytes, st.Mime = normalizeWebImageToJPEG(ctx, imgBytes, st.Mime)
					m.markAccountHealthy(ctx, cdp, acc, cookiesFile)
					return imgBytes, st.Mime, nil
				}
			}
			// If in-page fetch failed on an https URL, download directly from Go with session cookies
			if st.FetchStatus == "err" && strings.HasPrefix(st.Src, "http") {
				if dlBytes, dlMime, dlErr := m.downloadWithCDPCookies(ctx, cdp, st.Src); dlErr == nil && len(dlBytes) > 2000 {
					dlBytes, dlMime = normalizeWebImageToJPEG(ctx, dlBytes, dlMime)
					m.markAccountHealthy(ctx, cdp, acc, cookiesFile)
					return dlBytes, dlMime, nil
				}
			}
			continue
		}

		// If Gemini finished responding without rendering any image, wait a few extra ticks before exiting early
		if !st.Generating && i >= 18 {
			stableEmptyTicks++
			if stableEmptyTicks >= 10 {
				break
			}
		} else {
			stableEmptyTicks = 0
		}
	}

	if strings.HasPrefix(foundSrc, "http") {
		if dlBytes, dlMime, dlErr := m.downloadWithCDPCookies(ctx, cdp, foundSrc); dlErr == nil && len(dlBytes) > 2000 {
			dlBytes, dlMime = normalizeWebImageToJPEG(ctx, dlBytes, dlMime)
			m.markAccountHealthy(ctx, cdp, acc, cookiesFile)
			return dlBytes, dlMime, nil
		}
	}

	return nil, "", fmt.Errorf("Gemini Web did not return a generated image in time")
}

func (m *Manager) markAccountHealthy(ctx context.Context, cdp *cdpClient, acc *db.GeminiAuthAccount, cookiesFile string) {
	if cookies, cErr := cdp.GetCookies(ctx); cErr == nil && len(cookies) > 0 {
		_ = SaveCookiesFile(cookiesFile, cookies)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	acc.Status = "healthy"
	acc.LastCheckedAt = now
	acc.LastRefreshedAt = now
	acc.LastError = ""
	_ = m.db.UpsertGeminiAuthAccount(*acc)
}

func (m *Manager) downloadWithCDPCookies(ctx context.Context, cdp *cdpClient, imgURL string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imgURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://gemini.google.com/")
	if cookies, cErr := cdp.GetCookies(ctx); cErr == nil && len(cookies) > 0 {
		var parts []string
		for _, c := range cookies {
			if strings.Contains(c.Domain, "google") && c.Name != "" && c.Value != "" {
				parts = append(parts, c.Name+"="+c.Value)
			}
		}
		if len(parts) > 0 {
			req.Header.Set("Cookie", strings.Join(parts, "; "))
		}
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("image download HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
	if err != nil || len(raw) == 0 {
		return nil, "", fmt.Errorf("empty downloaded image")
	}
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if ct == "" {
		ct = http.DetectContentType(raw)
	}
	return raw, ct, nil
}

// normalizeWebImageToJPEG converts WebP (which Go stdlib image.Decode cannot decode) to JPEG using ffmpeg when available.
func normalizeWebImageToJPEG(ctx context.Context, raw []byte, mime string) ([]byte, string) {
	isWebP := len(raw) >= 12 && string(raw[0:4]) == "RIFF" && string(raw[8:12]) == "WEBP"
	if !isWebP && !strings.Contains(strings.ToLower(mime), "webp") {
		return raw, mime
	}
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		return raw, mime
	}
	convCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(convCtx, ffmpegPath,
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "webp_pipe", "-i", "pipe:0",
		"-frames:v", "1", "-q:v", "2",
		"-f", "image2pipe", "-vcodec", "mjpeg", "pipe:1",
	)
	cmd.Stdin = bytes.NewReader(raw)
	var out bytes.Buffer
	cmd.Stdout = &out
	if runErr := cmd.Run(); runErr == nil && out.Len() > 1000 {
		return out.Bytes(), "image/jpeg"
	}
	return raw, mime
}

func (m *Manager) GenerateImageGeminiWeb(ctx context.Context, preferredID, prompt string) ([]byte, string, *db.GeminiAuthAccount, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, "", nil, fmt.Errorf("image prompt cannot be empty")
	}
	acc, err := m.ResolveHealthyAccount(preferredID)
	if err != nil {
		return nil, "", nil, err
	}

	unlock := m.lockProfile(acc.ID)
	defer unlock()

	profileDir := m.ensureProfileDir(acc)
	cookiesFile := m.cookiesPath(acc.ID)
	if st, statErr := os.Stat(cookiesFile); statErr != nil || time.Since(st.ModTime()) > 30*time.Minute {
		m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
	}

	runCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	imgBytes, mime, cErr := m.runImageGenOnEngine(runCtx, true, acc, profileDir, cookiesFile, prompt)
	if cErr == nil && len(imgBytes) > 0 {
		return imgBytes, mime, acc, nil
	}

	if cErr != nil && (strings.Contains(cErr.Error(), "Session expired") ||
		strings.Contains(cErr.Error(), "composer did not load") ||
		strings.Contains(cErr.Error(), "browser exited before DevTools port") ||
		strings.Contains(cErr.Error(), "timed out waiting for browser DevTools")) {
		m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
		winBytes, winMime, winErr := m.runImageGenOnEngine(runCtx, false, acc, profileDir, cookiesFile, prompt)
		if winErr == nil && len(winBytes) > 0 {
			return winBytes, winMime, acc, nil
		}
		cErr = winErr
	}

	if cErr != nil {
		m.appendErrorLog("gemini-web-image", acc.Email, cErr.Error())
	}
	return nil, "", acc, cErr
}
