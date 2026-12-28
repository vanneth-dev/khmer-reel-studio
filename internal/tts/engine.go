package tts

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/procutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var rateRegex = regexp.MustCompile(`rate=(\d+)`)

var techAcronymFixes = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`\bCI/CD\b`), "C I C D"},
	{regexp.MustCompile(`\bUI/UX\b`), "U I U X"},
	{regexp.MustCompile(`\bHTTPS\b`), "H T T P S"},
	{regexp.MustCompile(`\bHTTP\b`), "H T T P"},
	{regexp.MustCompile(`\bJWT\b`), "J W T"},
	{regexp.MustCompile(`\bAPI\b`), "A P I"},
	{regexp.MustCompile(`\bSQL\b`), "S Q L"},
	{regexp.MustCompile(`\bSSH\b`), "S S H"},
	{regexp.MustCompile(`\bCLI\b`), "C L I"},
	{regexp.MustCompile(`\bURL\b`), "U R L"},
	{regexp.MustCompile(`\bDNS\b`), "D N S"},
	{regexp.MustCompile(`\bSDK\b`), "S D K"},
	{regexp.MustCompile(`\bORM\b`), "O R M"},
	{regexp.MustCompile(`\bVPS\b`), "V P S"},
	{regexp.MustCompile(`\bCPU\b`), "C P U"},
	{regexp.MustCompile(`\bGPU\b`), "G P U"},
	{regexp.MustCompile(`\bPR\b`), "P R"},
	{regexp.MustCompile(`\bUI\b`), "U I"},
	{regexp.MustCompile(`\bUX\b`), "U X"},
	{regexp.MustCompile(`\bOTP\b`), "O T P"},
	{regexp.MustCompile(`\bMFA\b`), "M F A"},
	{regexp.MustCompile(`\bSSO\b`), "S S O"},
	{regexp.MustCompile(`\bTTL\b`), "T T L"},
	{regexp.MustCompile(`\bTLS\b`), "T L S"},
	{regexp.MustCompile(`\bSSL\b`), "S S L"},
	{regexp.MustCompile(`\bTCP\b`), "T C P"},
	{regexp.MustCompile(`\bUDP\b`), "U D P"},
	{regexp.MustCompile(`\bNPM\b`), "N P M"},
	{regexp.MustCompile(`\bRSA\b`), "R S A"},
	{regexp.MustCompile(`\bUUID\b`), "U U I D"},
	{regexp.MustCompile(`\bRBAC\b`), "R B A C"},
	{regexp.MustCompile(`\bHMAC\b`), "H M A C"},
}

func expandTechAcronymsForSpeech(text string) string {
	out := text
	for _, f := range techAcronymFixes {
		out = f.re.ReplaceAllString(out, f.repl)
	}
	return out
}

func (h *Handler) resolveKeys(override string) []string {
	override = strings.TrimSpace(override)
	if override != "" {
		return append([]string{override}, h.cfg.APIKeys...)
	}
	return h.cfg.APIKeys
}

func findFFmpegBin() string {
	if p := deps.FindFFmpeg("."); p != "" {
		return p
	}
	return "ffmpeg"
}

var (
	mdBoldRe       = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	mdHeadingRe    = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	mdBulletRe     = regexp.MustCompile(`(?m)^\s*[-•*]\s+`)
	multiSpaceRe   = regexp.MustCompile(`[ \t]{2,}`)
	multiNewlineRe = regexp.MustCompile(`\n{3,}`)
)

// humanizeKhmerTextForEdge prepares Khmer + English scripts so Microsoft Edge Neural
// speaks with natural Cambodian sentence-final cadence and breathing pauses instead of
// rushing flatly through blocks of text.
func humanizeKhmerTextForEdge(text string) string {
	out := strings.TrimSpace(text)
	if out == "" {
		return ""
	}
	out = strings.ReplaceAll(out, "\r\n", "\n")
	out = mdBoldRe.ReplaceAllString(out, "$1")
	out = mdHeadingRe.ReplaceAllString(out, "")
	out = mdBulletRe.ReplaceAllString(out, "")
	out = strings.ReplaceAll(out, "`", "")
	// Turn em/en-dashes into soft comma pauses for natural conversational drop.
	out = strings.ReplaceAll(out, " — ", ", ")
	out = strings.ReplaceAll(out, " – ", ", ")
	out = strings.ReplaceAll(out, "—", ", ")
	out = strings.ReplaceAll(out, "…", "...")
	// Give Khmer full stops, colons, and expressive punctuation clean breathing room.
	out = strings.ReplaceAll(out, "។", "។\n")
	out = strings.ReplaceAll(out, "៖", "៖ ")
	out = strings.ReplaceAll(out, "!", "!\n")
	out = strings.ReplaceAll(out, "?", "?\n")
	out = multiSpaceRe.ReplaceAllString(out, " ")
	out = multiNewlineRe.ReplaceAllString(out, "\n\n")
	return strings.TrimSpace(out)
}

// edgeHumanStudioFilter shapes raw Edge Neural output into a warm, close-mic
// Phnom Penh studio vocal: adds chest warmth, cuts synthetic 3.5–4.5kHz vocoder
// buzz, softens sibilance, and applies gentle broadcast compression with zero pumping.
func edgeHumanStudioFilter(voice string) string {
	isFemale := strings.Contains(strings.ToLower(voice), "sreymom")
	if isFemale {
		return strings.Join([]string{
			"highpass=f=85",
			"equalizer=f=230:t=q:w=1.1:g=2.2",
			"equalizer=f=2800:t=q:w=1.3:g=1.4",
			"equalizer=f=4100:t=q:w=1.4:g=-2.4",
			"equalizer=f=7200:t=q:w=1.8:g=-1.6",
			"acompressor=threshold=-20dB:ratio=2.2:attack=12:release=140:makeup=1.5",
			"alimiter=limit=0.95:attack=5:release=50",
		}, ",")
	}
	return strings.Join([]string{
		"highpass=f=75",
		"equalizer=f=175:t=q:w=1.1:g=2.8",
		"equalizer=f=2400:t=q:w=1.3:g=1.4",
		"equalizer=f=3800:t=q:w=1.4:g=-2.6",
		"equalizer=f=6800:t=q:w=1.8:g=-1.8",
		"acompressor=threshold=-20dB:ratio=2.2:attack=12:release=140:makeup=1.5",
		"alimiter=limit=0.95:attack=5:release=50",
	}, ",")
}

func edgeTTSProsody(voice, style string) (rateArg, pitchArg, audioFilter string) {
	lower := strings.ToLower(strings.TrimSpace(style))
	isFemale := strings.Contains(strings.ToLower(voice), "sreymom")
	audioFilter = edgeHumanStudioFilter(voice)

	switch {
	case strings.Contains(lower, "storytell") || strings.Contains(lower, "intimate") || strings.Contains(lower, "calm") || strings.Contains(lower, "documentary"):
		if isFemale {
			return "-4%", "-1Hz", audioFilter
		}
		return "-5%", "-2Hz", audioFilter
	case strings.Contains(lower, "energetic") || strings.Contains(lower, "punchy") || strings.Contains(lower, "commercial") || strings.Contains(lower, "promo"):
		return "+6%", "+1Hz", audioFilter
	case strings.Contains(lower, "comedy") || strings.Contains(lower, "playful") || strings.Contains(lower, "witty"):
		return "+4%", "+1Hz", audioFilter
	case strings.Contains(lower, "news") || strings.Contains(lower, "formal") || strings.Contains(lower, "broadcast"):
		return "+0%", "-1Hz", audioFilter
	default:
		// Natural conversational Phnom Penh cadence (warmer & less stiff than default newsreader)
		if isFemale {
			return "+1%", "+0Hz", audioFilter
		}
		return "+2%", "-1Hz", audioFilter
	}
}

func hasEdgeTTSModule(ctx context.Context, bin string, prefixArgs ...string) bool {
	checkArgs := append(append([]string{}, prefixArgs...), "-c", "import edge_tts")
	return procutil.HideWindow(exec.CommandContext(ctx, bin, checkArgs...)).Run() == nil
}

func buildEdgeTTSCommand(ctx context.Context, args []string) *exec.Cmd {
	// 1. Standalone edge-tts binary in PATH or common macOS/Linux/Windows locations
	if bin, err := exec.LookPath("edge-tts"); err == nil {
		return procutil.HideWindow(exec.CommandContext(ctx, bin, args...))
	}
	home, _ := os.UserHomeDir()
	binCandidates := []string{
		filepath.Join(".venv", "Scripts", "edge-tts.exe"),
		filepath.Join(".venv", "bin", "edge-tts"),
	}
	if runtime.GOOS != "windows" {
		binCandidates = append(binCandidates,
			"/opt/homebrew/bin/edge-tts",
			"/usr/local/bin/edge-tts",
		)
		if home != "" {
			binCandidates = append(binCandidates, filepath.Join(home, ".local", "bin", "edge-tts"))
		}
	}
	for _, bp := range binCandidates {
		if info, err := os.Stat(bp); err == nil && !info.IsDir() {
			return procutil.HideWindow(exec.CommandContext(ctx, bp, args...))
		}
	}

	// 2. Python interpreters (verify edge_tts module is installed so macOS /usr/bin/python3 doesn't shadow Homebrew/venv)
	type pyCandidate struct {
		bin        string
		prefixArgs []string
	}
	var candidates []pyCandidate
	for _, vp := range []string{
		filepath.Join(".venv", "Scripts", "python.exe"),
		filepath.Join(".venv", "bin", "python3"),
		filepath.Join(".venv", "bin", "python"),
	} {
		if info, err := os.Stat(vp); err == nil && !info.IsDir() {
			candidates = append(candidates, pyCandidate{bin: vp})
		}
	}
	if runtime.GOOS == "windows" {
		if py, err := exec.LookPath("python"); err == nil {
			candidates = append(candidates, pyCandidate{bin: py})
		}
		if pyLauncher, err := exec.LookPath("py"); err == nil {
			candidates = append(candidates, pyCandidate{bin: pyLauncher, prefixArgs: []string{"-3"}})
		}
	} else {
		for _, p := range []string{"/opt/homebrew/bin/python3", "/usr/local/bin/python3"} {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				candidates = append(candidates, pyCandidate{bin: p})
			}
		}
	}
	if py3, err := exec.LookPath("python3"); err == nil {
		candidates = append(candidates, pyCandidate{bin: py3})
	}
	if py, err := exec.LookPath("python"); err == nil {
		candidates = append(candidates, pyCandidate{bin: py})
	}

	for _, c := range candidates {
		if hasEdgeTTSModule(ctx, c.bin, c.prefixArgs...) {
			fullArgs := append(append([]string{}, c.prefixArgs...), "-m", "edge_tts")
			return procutil.HideWindow(exec.CommandContext(ctx, c.bin, append(fullArgs, args...)...))
		}
	}
	if len(candidates) > 0 {
		c := candidates[0]
		fullArgs := append(append([]string{}, c.prefixArgs...), "-m", "edge_tts")
		return procutil.HideWindow(exec.CommandContext(ctx, c.bin, append(fullArgs, args...)...))
	}
	return procutil.HideWindow(exec.CommandContext(ctx, "python3", append([]string{"-m", "edge_tts"}, args...)...))
}

func buildEdgeTTSArgs(voice, rateArg, pitchArg, txtPath, mp3Path, srtPath string) []string {
	args := []string{"--voice", voice}
	rateArg = strings.TrimSpace(rateArg)
	if rateArg != "" && rateArg != "+0%" && rateArg != "0%" {
		args = append(args, "--rate="+rateArg)
	}
	pitchArg = strings.TrimSpace(pitchArg)
	if pitchArg != "" && pitchArg != "+0Hz" && pitchArg != "0Hz" {
		args = append(args, "--pitch="+pitchArg)
	}
	args = append(args,
		"--file", txtPath,
		"--write-media", mp3Path,
		"--write-subtitles", srtPath,
	)
	return args
}

func isRetryableEdgeTTSError(raw string) bool {
	lower := strings.ToLower(raw)
	for _, needle := range []string{
		"connectionclosedbeforeaudio",
		"close code 1006",
		"noaudioreceived",
		"clientconnectorerror",
		"serverdisconnectederror",
		"timeouterror",
		"timed out",
		"connection reset",
		"unexpected eof",
		"502",
		"503",
		"429",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

func summarizeEdgeTTSError(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "unknown error"
	}
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "connectionclosedbeforeaudio") || strings.Contains(lower, "close code 1006") {
		return "Microsoft Edge TTS closed the connection before sending audio (code 1006 — temporary server issue or IP rate-limit)"
	}
	if strings.Contains(lower, "noaudioreceived") {
		return "Microsoft Edge TTS returned no audio (temporary service issue or invalid text)"
	}
	lines := strings.Split(raw, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if idx := strings.Index(line, " See https://"); idx > 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if len(line) > 220 {
			line = line[:217] + "..."
		}
		return line
	}
	return raw
}

func callEdgeTTS(ctx context.Context, voice, text, style string) ([]byte, int, string, error) {
	tmpMP3, err := os.CreateTemp("", "edge-tts-*.mp3")
	if err != nil {
		return nil, 0, "", err
	}
	mp3Path := tmpMP3.Name()
	tmpMP3.Close()
	defer os.Remove(mp3Path)

	tmpSRT, err := os.CreateTemp("", "edge-tts-*.srt")
	if err != nil {
		return nil, 0, "", err
	}
	srtTmpPath := tmpSRT.Name()
	tmpSRT.Close()
	defer os.Remove(srtTmpPath)

	humanText := humanizeKhmerTextForEdge(text)
	if humanText == "" {
		humanText = text
	}

	tmpTxt, err := os.CreateTemp("", "edge-tts-*.txt")
	if err != nil {
		return nil, 0, "", err
	}
	txtPath := tmpTxt.Name()
	if _, err := tmpTxt.WriteString(humanText); err != nil {
		tmpTxt.Close()
		os.Remove(txtPath)
		return nil, 0, "", err
	}
	tmpTxt.Close()
	defer os.Remove(txtPath)

	rateArg, pitchArg, audioFilter := edgeTTSProsody(voice, style)
	edgeArgs := buildEdgeTTSArgs(voice, rateArg, pitchArg, txtPath, mp3Path, srtTmpPath)
	fallbackArgs := buildEdgeTTSArgs(voice, "+0%", "+0Hz", txtPath, mp3Path, srtTmpPath)

	const maxAttempts = 3
	backoffs := []time.Duration{600 * time.Millisecond, 1500 * time.Millisecond}
	var lastErr error
	var lastOut string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		curArgs := edgeArgs
		// On final retry, fall back to clean default prosody in case Edge rejects prosody flags.
		if attempt == maxAttempts {
			curArgs = fallbackArgs
		}
		cmd := buildEdgeTTSCommand(ctx, curArgs)
		out, runErr := cmd.CombinedOutput()
		if runErr == nil {
			lastErr = nil
			break
		}
		lastErr = runErr
		lastOut = strings.TrimSpace(string(out))
		if attempt < maxAttempts && ctx.Err() == nil && isRetryableEdgeTTSError(lastOut) {
			wait := backoffs[attempt-1]
			select {
			case <-ctx.Done():
				return nil, 0, "", fmt.Errorf("edge_tts canceled: %w", ctx.Err())
			case <-time.After(wait):
			}
			continue
		}
		break
	}
	if lastErr != nil {
		if lastOut != "" {
			return nil, 0, "", fmt.Errorf("edge_tts error: %s", summarizeEdgeTTSError(lastOut))
		}
		return nil, 0, "", fmt.Errorf("edge_tts error: %v", lastErr)
	}

	srtBytes, _ := os.ReadFile(srtTmpPath)

	const targetRate = 24000
	ffArgs := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", mp3Path,
	}
	if audioFilter != "" {
		ffArgs = append(ffArgs, "-af", audioFilter)
	}
	ffArgs = append(ffArgs, "-f", "s16le", "-ar", strconv.Itoa(targetRate), "-ac", "1", "pipe:1")
	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(), ffArgs...))
	var pcmBuf, errBuf bytes.Buffer
	ffCmd.Stdout = &pcmBuf
	ffCmd.Stderr = &errBuf
	if err := ffCmd.Run(); err != nil {
		return nil, 0, "", fmt.Errorf("ffmpeg decode error: %v (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	if pcmBuf.Len() == 0 {
		return nil, 0, "", errors.New("edge_tts returned empty audio")
	}
	return pcmBuf.Bytes(), targetRate, string(srtBytes), nil
}

func decodeAudioBytesToPCM(ctx context.Context, rawAudio []byte, mimeType string) ([]byte, int, error) {
	if len(rawAudio) == 0 {
		return nil, 0, errors.New("empty audio payload")
	}
	ext := ".mp3"
	lower := strings.ToLower(mimeType)
	switch {
	case strings.Contains(lower, "ogg"):
		ext = ".ogg"
	case strings.Contains(lower, "wav"):
		ext = ".wav"
	case strings.Contains(lower, "webm"):
		ext = ".webm"
	}
	tmpAudio, err := os.CreateTemp("", "gemini-desktop-tts-*"+ext)
	if err != nil {
		return nil, 0, err
	}
	tmpPath := tmpAudio.Name()
	if _, err := tmpAudio.Write(rawAudio); err != nil {
		tmpAudio.Close()
		os.Remove(tmpPath)
		return nil, 0, err
	}
	tmpAudio.Close()
	defer os.Remove(tmpPath)

	const targetRate = 24000
	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(),
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", tmpPath,
		"-f", "s16le", "-ar", strconv.Itoa(targetRate), "-ac", "1", "pipe:1",
	))
	var pcmBuf, errBuf bytes.Buffer
	ffCmd.Stdout = &pcmBuf
	ffCmd.Stderr = &errBuf
	if err := ffCmd.Run(); err != nil {
		return nil, 0, fmt.Errorf("ffmpeg decode error: %v (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	if pcmBuf.Len() == 0 {
		return nil, 0, errors.New("decoded audio was empty")
	}
	return pcmBuf.Bytes(), targetRate, nil
}

func (h *Handler) callGeminiTTS(ctx context.Context, model, voice, style, spokenText string, keys []string) ([]byte, int, error) {
	style = strings.TrimSpace(style)
	buildBody := func(includeStyle bool) ([]byte, error) {
		reqBody := map[string]any{
			"contents": []map[string]any{
				{"parts": []map[string]any{{"text": spokenText}}},
			},
			"generationConfig": map[string]any{
				"responseModalities": []string{"AUDIO"},
				"speechConfig": map[string]any{
					"voiceConfig": map[string]any{
						"prebuiltVoiceConfig": map[string]any{
							"voiceName": voice,
						},
					},
				},
			},
		}
		if includeStyle && style != "" {
			reqBody["systemInstruction"] = map[string]any{
				"parts": []map[string]any{
					{"text": "Speak ONLY the exact user text verbatim. NEVER speak, announce, or paraphrase these delivery instructions. Delivery style: " + style},
				},
			}
		}
		return json.Marshal(reqBody)
	}

	includeStyle := style != ""
	bodyBytes, err := buildBody(includeStyle)
	if err != nil {
		return nil, 0, err
	}

	var lastErr error
	for idx, key := range keys {
		url := fmt.Sprintf("%s/%s:generateContent?key=%s", h.cfg.GeminiBaseURL, model, key)
		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, 0, err
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := h.httpClient.Do(httpReq)
		if err != nil {
			lastErr = fmt.Errorf("request failed (key #%d): %w", idx+1, err)
			continue
		}

		respBytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("read response failed: %w", readErr)
			continue
		}

		if resp.StatusCode == http.StatusBadRequest && includeStyle {
			// Some TTS model variants reject systemInstruction; retry with pure script text only.
			includeStyle = false
			if retryBody, bErr := buildBody(false); bErr == nil {
				bodyBytes = retryBody
				retryReq, rErr := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
				if rErr == nil {
					retryReq.Header.Set("Content-Type", "application/json")
					if retryResp, dErr := h.httpClient.Do(retryReq); dErr == nil {
						respBytes, readErr = io.ReadAll(retryResp.Body)
						retryResp.Body.Close()
						resp.StatusCode = retryResp.StatusCode
						if readErr != nil {
							lastErr = fmt.Errorf("read response failed: %w", readErr)
							continue
						}
					}
				}
			}
		}

		if resp.StatusCode != http.StatusOK {
			msg := extractAPIError(respBytes, resp.StatusCode)
			lastErr = errors.New(msg)
			if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusForbidden {
				continue
			}
			return nil, 0, lastErr
		}

		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						InlineData *struct {
							MimeType string `json:"mimeType"`
							Data     string `json:"data"`
						} `json:"inlineData"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(respBytes, &parsed); err != nil {
			return nil, 0, fmt.Errorf("failed to parse Gemini response: %w", err)
		}

		for _, c := range parsed.Candidates {
			for _, p := range c.Content.Parts {
				if p.InlineData != nil && p.InlineData.Data != "" {
					raw, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
					if err != nil {
						return nil, 0, fmt.Errorf("failed to decode audio data: %w", err)
					}
					rate := 24000
					if m := rateRegex.FindStringSubmatch(p.InlineData.MimeType); len(m) == 2 {
						if v, err := strconv.Atoi(m[1]); err == nil && v > 0 {
							rate = v
						}
					}
					return raw, rate, nil
				}
			}
		}

		return nil, 0, errors.New("Gemini API returned no audio payload")
	}

	if lastErr == nil {
		lastErr = errors.New("all Gemini API attempts failed")
	}
	return nil, 0, lastErr
}

func extractAPIError(body []byte, status int) string {
	var apiErr struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Error.Message != "" {
		return fmt.Sprintf("Gemini API (%d): %s", status, apiErr.Error.Message)
	}
	return fmt.Sprintf("Gemini API returned HTTP %d", status)
}

func encodeWAV(ctx context.Context, pcm []byte, rate int, speed float64, wavPath string) error {
	tmpPCM, err := os.CreateTemp("", "gemini-tts-*.pcm")
	if err != nil {
		return err
	}
	tmpPath := tmpPCM.Name()
	defer os.Remove(tmpPath)

	if _, err := tmpPCM.Write(pcm); err != nil {
		tmpPCM.Close()
		return err
	}
	tmpPCM.Close()

	wavArgs := []string{"-y", "-hide_banner", "-loglevel", "error", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", tmpPath}
	if speed != 1.0 {
		wavArgs = append(wavArgs, "-filter:a", fmt.Sprintf("atempo=%.2f", speed))
	}
	wavArgs = append(wavArgs, wavPath)

	if out, err := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(), wavArgs...)).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg wav error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func encodeMP3FromWAV(ctx context.Context, wavPath, mp3Path string) error {
	mp3Args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", wavPath, "-codec:a", "libmp3lame", "-b:a", "192k", mp3Path}
	if out, err := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(), mp3Args...)).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg mp3 error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func readWAVDuration(path string) (float64, error) {
	wav, err := readWAVChunks(path)
	if err != nil {
		return 0, err
	}
	if wav.byteRate <= 0 {
		return 0, errors.New("invalid byte rate")
	}
	return float64(len(wav.pcm)) / float64(wav.byteRate), nil
}

func SanitizeBaseName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimSuffix(name, ".mp3")
	name = strings.TrimSuffix(name, ".wav")
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r), unicode.IsMark(r), unicode.IsDigit(r), r == '_', r == '-':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_-")
}
