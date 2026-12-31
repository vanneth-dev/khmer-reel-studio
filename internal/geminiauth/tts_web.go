package geminiauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"khmer-reel-studio/go/internal/db"
	"os"
	"strings"
	"time"
)

const installAudioCaptureJS = `(() => {
	if (window.__krsAudioHooked) {
		window.__krsCapturedAudio = [];
		return "RESET";
	}
	window.__krsAudioHooked = true;
	window.__krsCapturedAudio = [];

	const pushB64 = (b64, mime, source) => {
		if (!b64 || b64.length < 500) return;
		window.__krsCapturedAudio.push({
			b64,
			mime: mime || "audio/mpeg",
			source: source || "unknown",
			size: b64.length
		});
	};

	const arrayBufToB64 = (buf) => {
		const bytes = new Uint8Array(buf);
		let bin = "";
		const chunk = 0x8000;
		for (let i = 0; i < bytes.length; i += chunk) {
			bin += String.fromCharCode.apply(null, bytes.subarray(i, i + chunk));
		}
		return btoa(bin);
	};

	const blobToPush = (blob, source) => {
		if (!blob || !blob.size || blob.size < 400) return;
		const reader = new FileReader();
		reader.onloadend = () => {
			const res = String(reader.result || "");
			const idx = res.indexOf(",");
			if (idx > 0) {
				pushB64(res.slice(idx + 1), blob.type || "audio/mpeg", source);
			}
		};
		reader.readAsDataURL(blob);
	};

	const origCreateObjURL = URL.createObjectURL.bind(URL);
	URL.createObjectURL = function(obj) {
		try {
			if (obj instanceof Blob) {
				const t = (obj.type || "").toLowerCase();
				if (t.startsWith("audio/") || t.includes("ogg") || t.includes("mpeg") || t.includes("mp3") || t.includes("wav") || (t === "" && obj.size > 4000)) {
					blobToPush(obj, "createObjectURL");
				}
			}
		} catch (_) {}
		return origCreateObjURL(obj);
	};

	const origPlay = HTMLMediaElement.prototype.play;
	HTMLMediaElement.prototype.play = function() {
		try {
			const src = this.currentSrc || this.src || "";
			if (src.startsWith("data:audio/")) {
				const idx = src.indexOf(",");
				if (idx > 0) {
					const mime = src.slice(5, src.indexOf(";")) || "audio/mpeg";
					pushB64(src.slice(idx + 1), mime, "media-data-url");
				}
			} else if (src.startsWith("blob:") || src.startsWith("http")) {
				fetch(src).then(r => r.blob()).then(b => blobToPush(b, "media-play-fetch")).catch(() => {});
			}
		} catch (_) {}
		return origPlay.apply(this, arguments);
	};

	if (window.AudioContext && AudioContext.prototype.decodeAudioData) {
		const origDecode = AudioContext.prototype.decodeAudioData;
		AudioContext.prototype.decodeAudioData = function(buf, ok, fail) {
			try {
				if (buf && buf.byteLength > 400) {
					pushB64(arrayBufToB64(buf.slice(0)), "audio/mpeg", "decodeAudioData");
				}
			} catch (_) {}
			return origDecode.apply(this, arguments);
		};
	}

	window.__krsNetLog = [];
	const logNet = (url, ct, size) => {
		try {
			window.__krsNetLog.push({ url: String(url || "").slice(0, 140), ct: String(ct || ""), size: size || 0 });
			if (window.__krsNetLog.length > 30) window.__krsNetLog.shift();
		} catch (_) {}
	};

	const normalizeB64 = (s) => s
		.replace(/\\\//g, "/")
		.replace(/\\u003d/gi, "=")
		.replace(/\\u002b/gi, "+")
		.replace(/\\u002f/gi, "/")
		.replace(/-/g, "+")
		.replace(/_/g, "/");

	const scanBatchTextForAudio = (txt, source) => {
		if (!txt || txt.length < 800) return;
		const cleaned = normalizeB64(txt);
		const patterns = [
			{ re: /(SUQz[A-Za-z0-9+/=]{800,})/, mime: "audio/mpeg" },
			{ re: /(\/\/[NMPuqtvsw][A-Za-z0-9+/=]{800,})/, mime: "audio/mpeg" },
			{ re: /(T2dnUw[A-Za-z0-9+/=]{800,})/, mime: "audio/ogg" },
			{ re: /(UklGR[A-Za-z0-9+/=]{800,})/, mime: "audio/wav" },
			{ re: /(GkXf[A-Za-z0-9+/=]{800,})/, mime: "audio/webm" }
		];
		for (const p of patterns) {
			const m = cleaned.match(p.re);
			if (m && m[1]) {
				pushB64(m[1], p.mime, source);
				break;
			}
		}
	};

	const origFetch = window.fetch.bind(window);
	window.fetch = async function(...args) {
		const url = String((args[0] && args[0].url) || args[0] || "");
		const resp = await origFetch(...args);
		try {
			const ct = (resp.headers.get("content-type") || "").toLowerCase();
			const cl = Number(resp.headers.get("content-length") || 0);
			if (ct.startsWith("audio/") || (ct.includes("octet-stream") && /(audio|tts|readaloud|speech)/i.test(url))) {
				logNet(url, ct, cl);
				resp.clone().blob().then(b => blobToPush(b, "fetch-audio")).catch(() => {});
			} else if (url.includes("batchexecute") || url.includes("tts") || url.includes("readaloud") || url.includes("XqA3Ic")) {
				logNet(url, ct, cl);
				resp.clone().text().then(txt => scanBatchTextForAudio(txt, "fetch-batchexecute")).catch(() => {});
			}
		} catch (_) {}
		return resp;
	};

	if (window.XMLHttpRequest) {
		const origOpen = XMLHttpRequest.prototype.open;
		const origSend = XMLHttpRequest.prototype.send;
		XMLHttpRequest.prototype.open = function(method, url) {
			this.__krsUrl = String(url || "");
			return origOpen.apply(this, arguments);
		};
		XMLHttpRequest.prototype.send = function() {
			this.addEventListener("load", function() {
				try {
					const ct = (this.getResponseHeader("content-type") || "").toLowerCase();
					const u = this.__krsUrl || "";
					if ((ct.startsWith("audio/") || (ct.includes("octet-stream") && /(audio|tts|readaloud|speech)/i.test(u))) && this.response instanceof ArrayBuffer) {
						logNet(u, ct, this.response.byteLength);
						pushB64(arrayBufToB64(this.response), ct || "audio/mpeg", "xhr-audio");
					} else if (u.includes("batchexecute") || u.includes("tts") || u.includes("readaloud") || u.includes("XqA3Ic")) {
						logNet(u, ct, typeof this.responseText === "string" ? this.responseText.length : 0);
						if (typeof this.responseText === "string") {
							scanBatchTextForAudio(this.responseText, "xhr-batchexecute");
						}
					}
				} catch (_) {}
			});
			return origSend.apply(this, arguments);
		};
	}

	if (window.SourceBuffer && SourceBuffer.prototype.appendBuffer) {
		const origAppend = SourceBuffer.prototype.appendBuffer;
		window.__krsMseChunks = [];
		SourceBuffer.prototype.appendBuffer = function(data) {
			try {
				const bytes = data instanceof ArrayBuffer
					? new Uint8Array(data.slice(0))
					: new Uint8Array(data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength));
				if (bytes.byteLength > 200) {
					window.__krsMseChunks.push(bytes);
					const total = window.__krsMseChunks.reduce((acc, c) => acc + c.byteLength, 0);
					if (total > 1200) {
						const merged = new Uint8Array(total);
						let off = 0;
						for (const c of window.__krsMseChunks) {
							merged.set(c, off);
							off += c.byteLength;
						}
						pushB64(arrayBufToB64(merged.buffer), "audio/mpeg", "mse-appendBuffer");
					}
				}
			} catch (_) {}
			return origAppend.apply(this, arguments);
		};
	}

	return "HOOKED";
})()`

const clickListenButtonJS = `(() => {` + deepQueryAllJS + `
	const isVisible = (el) => {
		if (!el) return false;
		const r = el.getBoundingClientRect();
		return r.width > 0 && r.height > 0;
	};
	const responses = deepQueryAll('model-response, .response-container');
	const scope = responses.length > 0 ? responses[responses.length - 1] : document;

	const findListen = (root) => {
		const selectors = [
			'tts-control button',
			'button[aria-label*="Listen" i]',
			'button[aria-label*="Read aloud" i]',
			'button[mattooltip*="Listen" i]',
			'button[data-test-id*="tts" i]',
			'button[aria-label*="ស្តាប់"]'
		];
		for (const sel of selectors) {
			const matches = deepQueryAll(sel, root);
			for (let i = matches.length - 1; i >= 0; i--) {
				const el = matches[i];
				if (el && !el.disabled && isVisible(el)) return el;
			}
		}
		return null;
	};

	const direct = findListen(scope) || findListen(document);
	if (direct) {
		direct.scrollIntoView({ block: 'center' });
		direct.click();
		return "CLICKED_DIRECT";
	}

	const moreBtns = deepQueryAll('button[aria-label*="More" i], button[data-test-id="more-menu-button"]', scope);
	for (let i = moreBtns.length - 1; i >= 0; i--) {
		if (isVisible(moreBtns[i]) && !moreBtns[i].disabled) {
			moreBtns[i].click();
			return "OPENED_MENU";
		}
	}
	return "NOT_FOUND";
})()`

const clickListenMenuItemJS = `(() => {` + deepQueryAllJS + `
	const items = deepQueryAll('[role="menuitem"], .mat-mdc-menu-item, button');
	for (const el of items) {
		const label = ((el.getAttribute('aria-label') || '') + ' ' + (el.innerText || '')).toLowerCase();
		if (label.includes('listen') || label.includes('read aloud') || label.includes('ស្តាប់')) {
			el.click();
			return "CLICKED_MENU";
		}
	}
	return "MENU_NOT_FOUND";
})()`

func (m *Manager) runTTSOnEngine(ctx context.Context, useObscura bool, acc *db.GeminiAuthAccount, profileDir, cookiesFile, scriptText string) ([]byte, string, error) {
	cdp, _, cleanup, err := m.openBrowserEngineForAccount(ctx, acc, useObscura, true, false, false, profileDir, cookiesFile)
	if err != nil {
		return nil, "", err
	}
	defer cleanup()

	ready := false
	maxWait := 18
	waitStep := 1 * time.Second
	if useObscura {
		maxWait = 12
		waitStep = 600 * time.Millisecond
	}
	for i := 0; i < maxWait; i++ {
		time.Sleep(waitStep)
		u, _, hasComposer := extractPageSessionInfo(ctx, cdp)
		if strings.Contains(u, "accounts.google.com") {
			acc.Status = "expired"
			acc.LastError = "Session expired during TTS request — please Login in Browser again."
			_ = m.db.UpsertGeminiAuthAccount(*acc)
			return nil, "", fmt.Errorf("%s", acc.LastError)
		}
		if hasComposer {
			ready = true
			break
		}
	}
	if !ready {
		return nil, "", fmt.Errorf("Gemini Desktop / Web composer did not load in time")
	}

	_, _ = cdp.EvalString(ctx, installAudioCaptureJS)

	prompt := "Output ONLY the exact text between <script> and </script> verbatim. Do not add any greeting, confirmation, explanation, quotes, or extra words.\n\n<script>\n" + scriptText + "\n</script>"
	promptJSON, _ := json.Marshal(prompt)
	submitJS := fmt.Sprintf(`(() => {`+deepQueryAllJS+`
		const text = %s;
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const editor = deepQueryAll('rich-textarea .ql-editor, rich-textarea [contenteditable="true"], div[role="textbox"][contenteditable="true"], textarea').find((el) => isVisible(el));
		if (!editor) return "NO_EDITOR";
		editor.focus();
		if (editor.tagName === 'TEXTAREA' || editor.tagName === 'INPUT') {
			const setter = Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, 'value')?.set;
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
		return nil, "", fmt.Errorf("failed to submit TTS script to Gemini Desktop/Web (%s %v)", typedRes, err)
	}

	clickSendJS := `(() => {` + deepQueryAllJS + `
		const isVisible = (el) => {
			if (!el) return false;
			const r = el.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		};
		const sendBtn = deepQueryAll(
			'button[aria-label*="Send" i], button[aria-label*="Submit" i], button.send-button, button[data-test-id="send-button"], .send-button-container button'
		).find((b) => isVisible(b) && !b.disabled && b.getAttribute('aria-disabled') !== 'true');
		if (sendBtn) {
			sendBtn.click();
			return "CLICKED";
		}
		const editor = deepQueryAll('rich-textarea .ql-editor, div[role="textbox"], textarea').find((el) => isVisible(el));
		if (editor) {
			editor.focus();
			editor.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', code: 'Enter', keyCode: 13, which: 13, bubbles: true, cancelable: true }));
			editor.dispatchEvent(new KeyboardEvent('keyup', { key: 'Enter', code: 'Enter', keyCode: 13, which: 13, bubbles: true }));
			return "ENTER";
		}
		return "NO_SEND";
	})()`

	sentOK := false
	for attempt := 0; attempt < 4; attempt++ {
		time.Sleep(450 * time.Millisecond)
		res, _ := cdp.EvalString(ctx, clickSendJS)
		if res == "CLICKED" || res == "ENTER" {
			sentOK = true
			break
		}
	}
	if !sentOK {
		return nil, "", fmt.Errorf("failed to click Send button on Gemini Desktop/Web for Listen TTS")
	}

	var lastText string
	stableTicks := 0
	for i := 0; i < 80; i++ {
		time.Sleep(1200 * time.Millisecond)
		rawState, eErr := cdp.EvalString(ctx, `(() => {
			const stopBtn = document.querySelector('button[aria-label*="Stop"], button[aria-label*="stop"]');
			const nodes = document.querySelectorAll('model-response message-content, .model-response-text, message-content.model-response-text, .response-content');
			let latest = "";
			if (nodes.length > 0) {
				latest = (nodes[nodes.length - 1].innerText || "").trim();
			}
			return JSON.stringify({ generating: !!stopBtn, text: latest });
		})()`)
		if eErr != nil || rawState == "" {
			continue
		}
		var state struct {
			Generating bool   `json:"generating"`
			Text       string `json:"text"`
		}
		if json.Unmarshal([]byte(rawState), &state) != nil {
			continue
		}
		if state.Text != "" {
			if state.Text == lastText && !state.Generating {
				stableTicks++
				if stableTicks >= 2 {
					break
				}
			} else {
				lastText = state.Text
				stableTicks = 0
			}
		}
	}

	if lastText == "" {
		return nil, "", fmt.Errorf("Gemini Desktop/Web did not render a response bubble for Listen TTS")
	}

	clickRes, _ := cdp.EvalString(ctx, clickListenButtonJS)
	if clickRes == "OPENED_MENU" {
		time.Sleep(450 * time.Millisecond)
		clickRes, _ = cdp.EvalString(ctx, clickListenMenuItemJS)
	}
	if clickRes != "CLICKED_DIRECT" && clickRes != "CLICKED_MENU" {
		return nil, "", fmt.Errorf("could not find Gemini Listen button on response (%s)", clickRes)
	}

	var bestB64 string
	var bestMime string
	stableAudioTicks := 0
	for i := 0; i < 90; i++ {
		time.Sleep(450 * time.Millisecond)
		rawCap, cErr := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
			const arr = window.__krsCapturedAudio || [];
			// Also inspect any <audio> tags directly in case they loaded outside our hooks
			for (const a of deepQueryAll('audio')) {
				const src = a.currentSrc || a.src || "";
				if (src.startsWith("data:audio/") && !a.__krsRead) {
					a.__krsRead = true;
					const idx = src.indexOf(",");
					if (idx > 0) {
						const mime = src.slice(5, src.indexOf(";")) || "audio/mpeg";
						arr.push({ b64: src.slice(idx + 1), mime, source: "dom-audio-data", size: src.length - idx - 1 });
					}
				} else if ((src.startsWith("blob:") || src.startsWith("http")) && !a.__krsFetching) {
					a.__krsFetching = true;
					fetch(src).then(r => r.blob()).then(b => {
						if (!b || b.size < 400) return;
						const reader = new FileReader();
						reader.onloadend = () => {
							const res = String(reader.result || "");
							const idx = res.indexOf(",");
							if (idx > 0) arr.push({ b64: res.slice(idx + 1), mime: b.type || "audio/mpeg", source: "dom-audio-fetch", size: res.length - idx - 1 });
						};
						reader.readAsDataURL(b);
					}).catch(() => {});
				}
			}
			if (!arr.length) return "";
			let best = arr[0];
			for (const item of arr) {
				if ((item.size || 0) > (best.size || 0)) best = item;
			}
			return JSON.stringify(best);
		})()`)
		if cErr != nil || rawCap == "" {
			continue
		}
		var capItem struct {
			B64  string `json:"b64"`
			Mime string `json:"mime"`
			Size int    `json:"size"`
		}
		if json.Unmarshal([]byte(rawCap), &capItem) == nil && len(capItem.B64) >= 500 {
			if len(capItem.B64) > len(bestB64) {
				bestB64 = capItem.B64
				bestMime = capItem.Mime
				stableAudioTicks = 0
			} else if bestB64 != "" {
				stableAudioTicks++
				if stableAudioTicks >= 2 {
					break
				}
			}
		}
	}

	if bestB64 != "" {
		audioBytes, decErr := base64.StdEncoding.DecodeString(bestB64)
		if decErr != nil {
			audioBytes, decErr = base64.RawStdEncoding.DecodeString(strings.TrimRight(bestB64, "="))
		}
		if decErr == nil && len(audioBytes) > 400 {
			if cookies, ckErr := cdp.GetCookies(ctx); ckErr == nil && len(cookies) > 0 {
				_ = SaveCookiesFile(cookiesFile, cookies)
			}
			now := time.Now().UTC().Format(time.RFC3339)
			acc.Status = "healthy"
			acc.LastCheckedAt = now
			acc.LastRefreshedAt = now
			acc.LastError = ""
			_ = m.db.UpsertGeminiAuthAccount(*acc)
			return audioBytes, bestMime, nil
		}
	}

	diag, _ := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
		const audios = deepQueryAll('audio').map(a => (a.currentSrc || a.src || '').slice(0, 80));
		const caps = (window.__krsCapturedAudio || []).map(c => ({ src: c.source, size: c.size, mime: c.mime }));
		const net = (window.__krsNetLog || []).slice(-8);
		return JSON.stringify({ audios, caps, net });
	})()`)
	return nil, "", fmt.Errorf("timed out capturing Gemini Desktop/Web Listen audio (click=%s, diag=%s)", clickRes, diag)
}

func (m *Manager) SynthesizeSpeechGeminiWeb(ctx context.Context, preferredID, scriptText string) ([]byte, string, *db.GeminiAuthAccount, error) {
	scriptText = strings.TrimSpace(scriptText)
	if scriptText == "" {
		return nil, "", nil, fmt.Errorf("script text cannot be empty")
	}
	acc, err := m.ResolveHealthyAccount(preferredID)
	if err != nil {
		return nil, "", nil, err
	}

	unlock := m.lockProfile(acc.ID)
	defer unlock()

	profileDir := m.ensureProfileDir(acc)
	m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
	cookiesFile := m.cookiesPath(acc.ID)
	runCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()

	if m.canUseObscuraCDP() {
		if _, statErr := os.Stat(cookiesFile); statErr == nil {
			if audioBytes, mime, oErr := m.runTTSOnEngine(runCtx, true, acc, profileDir, cookiesFile, scriptText); oErr == nil {
				return audioBytes, mime, acc, nil
			}
		}
	}

	audioBytes, mime, cErr := m.runTTSOnEngine(runCtx, false, acc, profileDir, cookiesFile, scriptText)
	if cErr != nil {
		return nil, "", acc, cErr
	}
	return audioBytes, mime, acc, nil
}
