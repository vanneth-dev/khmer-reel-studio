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

type SynthesizedAudioChunk struct {
	Bytes    []byte
	MimeType string
}

const installAudioCaptureJS = `(() => {
	if (window.__krsAudioHooked) {
		window.__krsCapturedAudio = [];
		window.__krsMseChunks = [];
		return "RESET";
	}
	window.__krsAudioHooked = true;
	window.__krsCapturedAudio = [];
	window.__krsMseChunks = [];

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

	if (window.Audio && !window.Audio.__krsMutedWrapped) {
		const OrigAudio = window.Audio;
		const MutedAudio = function(...args) {
			const el = new OrigAudio(...args);
			try { el.muted = true; el.volume = 0; } catch (_) {}
			return el;
		};
		MutedAudio.prototype = OrigAudio.prototype;
		MutedAudio.__krsMutedWrapped = true;
		window.Audio = MutedAudio;
	}

	const origPlay = HTMLMediaElement.prototype.play;
	HTMLMediaElement.prototype.play = function() {
		try {
			this.muted = true;
			this.volume = 0;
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

	if (window.AudioNode && AudioNode.prototype.connect) {
		const origConnect = AudioNode.prototype.connect;
		AudioNode.prototype.connect = function(dest) {
			try {
				if (this.context && dest === this.context.destination && !this.__krsMuteGain) {
					if (!this.context.__krsSilentSink) {
						const g = this.context.createGain();
						g.gain.value = 0;
						g.__krsMuteGain = true;
						origConnect.call(g, this.context.destination);
						this.context.__krsSilentSink = g;
					}
					return origConnect.call(this, this.context.__krsSilentSink);
				}
			} catch (_) {}
			return origConnect.apply(this, arguments);
		};
	}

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
			{ re: /(SUQz[A-Za-z0-9+/=]{800,})/g, mime: "audio/mpeg" },
			{ re: /(\/\/[NMPuqtvsw][A-Za-z0-9+/=]{800,})/g, mime: "audio/mpeg" },
			{ re: /(T2dnUw[A-Za-z0-9+/=]{800,})/g, mime: "audio/ogg" },
			{ re: /(UklGR[A-Za-z0-9+/=]{800,})/g, mime: "audio/wav" },
			{ re: /(GkXf[A-Za-z0-9+/=]{800,})/g, mime: "audio/webm" }
		];
		for (const p of patterns) {
			let matched = false;
			for (const m of cleaned.matchAll(p.re)) {
				if (m && m[1]) {
					pushB64(m[1], p.mime, source);
					matched = true;
				}
			}
			if (matched) break;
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
		SourceBuffer.prototype.appendBuffer = function(data) {
			try {
				const bytes = data instanceof ArrayBuffer
					? new Uint8Array(data.slice(0))
					: new Uint8Array(data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength));
				if (bytes.byteLength > 0) {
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

const resetAudioCaptureForChunkJS = `(() => {` + deepQueryAllJS + `
	window.__krsCapturedAudio = [];
	window.__krsMseChunks = [];
	for (const a of deepQueryAll('audio')) {
		try {
			a.muted = true;
			a.volume = 0;
			a.pause();
			a.__krsRead = true;
			a.__krsFetching = true;
		} catch (_) {}
	}
	return "CLEARED";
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

func isKhmerCombiningRune(r rune) bool {
	if r == 0x17D2 { // Khmer Coeng (subscript sign)
		return true
	}
	return (r >= 0x17B4 && r <= 0x17D3) || r == 0x17DD
}

func splitLongTTSParagraph(paragraph string, maxRunes int) []string {
	text := strings.TrimSpace(paragraph)
	if text == "" {
		return nil
	}
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return []string{text}
	}

	var out []string
	start := 0
	for start < len(runes) {
		remaining := len(runes) - start
		if remaining <= maxRunes {
			part := strings.TrimSpace(string(runes[start:]))
			if part != "" {
				out = append(out, part)
			}
			break
		}

		limit := start + maxRunes
		cut := -1
		// Prefer splitting at Khmer full stop / sentence end in the second half of the window.
		minPreferred := start + maxRunes/2
		for i := limit; i >= minPreferred; i-- {
			r := runes[i-1]
			if r == '។' || r == '!' || r == '?' || r == '៖' {
				cut = i
				break
			}
			if r == '.' && (i == len(runes) || runes[i] == ' ') {
				cut = i
				break
			}
		}
		if cut == -1 {
			for i := limit; i >= minPreferred; i-- {
				if runes[i-1] == ' ' || runes[i-1] == ',' || runes[i-1] == ';' {
					cut = i
					break
				}
			}
		}
		if cut == -1 {
			cut = limit
			// Never cut right before a Khmer combining mark or right after Coeng.
			for cut > start+1 && (isKhmerCombiningRune(runes[cut]) || runes[cut-1] == 0x17D2) {
				cut--
			}
		}
		part := strings.TrimSpace(string(runes[start:cut]))
		if part != "" {
			out = append(out, part)
		}
		start = cut
		for start < len(runes) && runes[start] == ' ' {
			start++
		}
	}
	return out
}

// splitGeminiWebTTSChunks splits a long Khmer/English script into single-line
// paragraph/sentence chunks safe for Gemini Web's editor and Listen TTS limits.
func splitGeminiWebTTSChunks(scriptText string, maxRunes int) []string {
	if maxRunes <= 0 {
		maxRunes = 320
	}
	normalized := strings.ReplaceAll(strings.TrimSpace(scriptText), "\r\n", "\n")
	if normalized == "" {
		return nil
	}

	rawLines := strings.Split(normalized, "\n")
	var pieces []string
	for _, line := range rawLines {
		cleaned := strings.Join(strings.Fields(strings.TrimSpace(line)), " ")
		if cleaned == "" {
			continue
		}
		pieces = append(pieces, splitLongTTSParagraph(cleaned, maxRunes)...)
	}

	var chunks []string
	var cur strings.Builder
	curLen := 0
	for _, p := range pieces {
		pLen := len([]rune(p))
		if curLen > 0 && curLen+1+pLen > maxRunes {
			chunks = append(chunks, cur.String())
			cur.Reset()
			curLen = 0
		}
		if curLen > 0 {
			cur.WriteByte(' ')
			curLen++
		}
		cur.WriteString(p)
		curLen += pLen
	}
	if curLen > 0 {
		chunks = append(chunks, cur.String())
	}
	return chunks
}

func (m *Manager) synthesizeSingleChunkOnCDP(ctx context.Context, cdp *cdpClient, chunkText string) (SynthesizedAudioChunk, error) {
	_, _ = cdp.EvalString(ctx, resetAudioCaptureForChunkJS)

	const extractRespJS = `(() => {` + deepQueryAllJS + `
		const stopBtn = deepQueryAll('button[aria-label*="Stop" i]').find((b) => {
			const r = b.getBoundingClientRect();
			return r.width > 0 && r.height > 0;
		});
		const nodes = deepQueryAll('model-response message-content, .model-response-text, message-content.model-response-text, .response-content');
		let latest = "";
		if (nodes.length > 0) {
			latest = (nodes[nodes.length - 1].innerText || "").trim();
		}
		return JSON.stringify({ generating: !!stopBtn, count: nodes.length, text: latest });
	})()`

	beforeRaw, _ := cdp.EvalString(ctx, extractRespJS)
	var beforeSnap struct {
		Count int    `json:"count"`
		Text  string `json:"text"`
	}
	_ = json.Unmarshal([]byte(beforeRaw), &beforeSnap)

	// Keep prompt clean & single-line without XML tags so Gemini never echoes tag instructions in Khmer.
	prompt := "Repeat the exact text below word for word. Do not translate, explain, greet, or add anything before or after: " + chunkText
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
		return SynthesizedAudioChunk{}, fmt.Errorf("failed to submit TTS script to Gemini Desktop/Web (%s %v)", typedRes, err)
	}

	time.Sleep(250 * time.Millisecond)

	if checkGeminiSignedOut(ctx, cdp) {
		return SynthesizedAudioChunk{}, fmt.Errorf("Gemini Web session expired — open Gemini Sign-In and sign in again.")
	}

	clickSendJS := `(() => {` + deepQueryAllJS + `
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

	sentOK := false
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			time.Sleep(300 * time.Millisecond)
		}
		res, _ := cdp.EvalString(ctx, clickSendJS)
		if res == "CLICKED" {
			sentOK = true
			break
		}
	}
	if !sentOK {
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

	var lastText string
	stableTicks := 0
	for i := 0; i < 65; i++ {
		time.Sleep(800 * time.Millisecond)
		rawState, eErr := cdp.EvalString(ctx, extractRespJS)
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
		if state.Text == "" || (state.Count <= beforeSnap.Count && state.Text == beforeSnap.Text) {
			continue
		}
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

	if lastText == "" {
		return SynthesizedAudioChunk{}, fmt.Errorf("Gemini Desktop (Text to Speech) did not render a response bubble")
	}

	clickRes, _ := cdp.EvalString(ctx, clickListenButtonJS)
	if clickRes == "OPENED_MENU" {
		time.Sleep(450 * time.Millisecond)
		clickRes, _ = cdp.EvalString(ctx, clickListenMenuItemJS)
	}
	if clickRes != "CLICKED_DIRECT" && clickRes != "CLICKED_MENU" {
		return SynthesizedAudioChunk{}, fmt.Errorf("could not find Gemini Text to Speech control on response (%s)", clickRes)
	}

	var bestB64 string
	var bestMime string
	stableAudioTicks := 0
	for i := 0; i < 75; i++ {
		time.Sleep(450 * time.Millisecond)
		rawCap, cErr := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
			const arr = window.__krsCapturedAudio || [];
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
			const direct = arr.filter(i => i.source !== "mse-appendBuffer" && (i.size || 0) >= 800);
			const pool = direct.length > 0 ? direct : arr;
			let best = pool[0];
			for (const item of pool) {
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
				if stableAudioTicks >= 3 {
					break
				}
			}
		}
	}

	if bestB64 != "" {
		_, _ = cdp.EvalString(ctx, resetAudioCaptureForChunkJS)
		audioBytes, decErr := base64.StdEncoding.DecodeString(bestB64)
		if decErr != nil {
			audioBytes, decErr = base64.RawStdEncoding.DecodeString(strings.TrimRight(bestB64, "="))
		}
		if decErr == nil && len(audioBytes) > 400 {
			return SynthesizedAudioChunk{Bytes: audioBytes, MimeType: bestMime}, nil
		}
	}

	diag, _ := cdp.EvalString(ctx, `(() => {`+deepQueryAllJS+`
		const audios = deepQueryAll('audio').map(a => (a.currentSrc || a.src || '').slice(0, 80));
		const caps = (window.__krsCapturedAudio || []).map(c => ({ src: c.source, size: c.size, mime: c.mime }));
		const net = (window.__krsNetLog || []).slice(-8);
		return JSON.stringify({ audios, caps, net });
	})()`)
	return SynthesizedAudioChunk{}, fmt.Errorf("timed out capturing Gemini Desktop (Text to Speech) audio (click=%s, diag=%s)", clickRes, diag)
}

func (m *Manager) runTTSChunksOnEngine(ctx context.Context, useObscura, headless, skipLiveChrome bool, acc *db.GeminiAuthAccount, profileDir, cookiesFile string, textChunks []string) ([]SynthesizedAudioChunk, error) {
	cdp, eng, cleanup, err := m.openBrowserEngineForAccount(ctx, acc, useObscura, headless, false, skipLiveChrome, profileDir, cookiesFile)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	ready := false
	maxWait := 24
	waitStep := 600 * time.Millisecond
	if useObscura {
		maxWait = 16
		waitStep = 500 * time.Millisecond
	}
	for i := 0; i < maxWait; i++ {
		time.Sleep(waitStep)
		u, _, hasComposer := extractPageSessionInfo(ctx, cdp)
		if strings.Contains(u, "accounts.google.com") {
			if eng == "live-chrome" {
				m.clearLiveChromeTarget(acc.ID)
			}
			return nil, fmt.Errorf("Gemini Web session expired — open Gemini Sign-In and sign in again.")
		}
		if hasComposer {
			ready = true
			break
		}
	}
	if !ready {
		return nil, fmt.Errorf("Gemini Desktop / Web composer did not load in time")
	}

	_, _ = cdp.EvalString(ctx, installAudioCaptureJS)

	out := make([]SynthesizedAudioChunk, 0, len(textChunks))
	for idx, chunkText := range textChunks {
		chunkAudio, chunkErr := m.synthesizeSingleChunkOnCDP(ctx, cdp, chunkText)
		if chunkErr != nil {
			if eng == "live-chrome" && strings.Contains(strings.ToLower(chunkErr.Error()), "session expired") {
				m.clearLiveChromeTarget(acc.ID)
			}
			return nil, fmt.Errorf("chunk %d/%d failed: %w", idx+1, len(textChunks), chunkErr)
		}
		out = append(out, chunkAudio)
	}

	if cookies, ckErr := cdp.GetCookies(ctx); ckErr == nil && len(cookies) > 0 {
		_ = SaveCookiesFile(cookiesFile, cookies)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	acc.Status = "healthy"
	acc.LastCheckedAt = now
	acc.LastRefreshedAt = now
	acc.LastError = ""
	if m.db != nil {
		_ = m.db.UpsertGeminiAuthAccount(*acc)
	}
	return out, nil
}

func (m *Manager) SynthesizeSpeechChunksGeminiWeb(ctx context.Context, preferredID, scriptText string) ([]SynthesizedAudioChunk, *db.GeminiAuthAccount, error) {
	scriptText = strings.TrimSpace(scriptText)
	if scriptText == "" {
		return nil, nil, fmt.Errorf("script text cannot be empty")
	}
	textChunks := splitGeminiWebTTSChunks(scriptText, 320)
	if len(textChunks) == 0 {
		return nil, nil, fmt.Errorf("script text cannot be empty")
	}

	acc, err := m.ResolveHealthyAccount(preferredID)
	if err != nil {
		return nil, nil, err
	}

	unlock := m.lockProfile(acc.ID)
	defer unlock()

	profileDir := m.ensureProfileDir(acc)
	cookiesFile := m.cookiesPath(acc.ID)
	if st, statErr := os.Stat(cookiesFile); statErr != nil || time.Since(st.ModTime()) > 30*time.Minute {
		m.syncAccountChromeProfile(acc.ID, acc.Email, profileDir)
	}

	timeout := time.Duration(len(textChunks))*45*time.Second + 90*time.Second
	if timeout < 4*time.Minute {
		timeout = 4 * time.Minute
	}
	if timeout > 8*time.Minute {
		timeout = 8 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if m.canUseObscuraCDP() {
		if _, statErr := os.Stat(cookiesFile); statErr == nil {
			if chunks, oErr := m.runTTSChunksOnEngine(runCtx, true, true, false, acc, profileDir, cookiesFile, textChunks); oErr == nil {
				return chunks, acc, nil
			}
		}
	}

	chunks, cErr := m.runTTSChunksOnEngine(runCtx, false, true, false, acc, profileDir, cookiesFile, textChunks)
	if cErr == nil {
		return chunks, acc, nil
	}

	if strings.Contains(strings.ToLower(cErr.Error()), "session expired") ||
		strings.Contains(cErr.Error(), "composer did not load") ||
		strings.Contains(cErr.Error(), "timed out capturing") {
		m.clearLiveChromeTarget(acc.ID)
		if winChunks, winErr := m.runTTSChunksOnEngine(runCtx, false, false, true, acc, profileDir, cookiesFile, textChunks); winErr == nil {
			return winChunks, acc, nil
		}
	}
	return nil, acc, cErr
}

func (m *Manager) SynthesizeSpeechGeminiWeb(ctx context.Context, preferredID, scriptText string) ([]byte, string, *db.GeminiAuthAccount, error) {
	chunks, acc, err := m.SynthesizeSpeechChunksGeminiWeb(ctx, preferredID, scriptText)
	if err != nil {
		return nil, "", acc, err
	}
	if len(chunks) == 0 {
		return nil, "", acc, fmt.Errorf("no audio captured from Gemini Desktop (Text to Speech)")
	}
	return chunks[0].Bytes, chunks[0].MimeType, acc, nil
}
