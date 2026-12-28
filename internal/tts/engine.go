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
	percentRe      = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)
	dollarRe       = regexp.MustCompile(`\$(\d+(?:,\d+)*(?:\.\d+)?)`)
	khmerToASCIIRe = regexp.MustCompile(`([\x{1780}-\x{17FF}])([A-Za-z0-9])`)
	asciiToKhmerRe = regexp.MustCompile(`([A-Za-z0-9])([\x{1780}-\x{17FF}])`)
	srtTimeLineRe  = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2},\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2},\d{3})(.*)$`)
)

var khmerLoanwordFixes = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)\bUI/UX\b`), "យូអាយ យូអ៊ិច"},
	{regexp.MustCompile(`(?i)\bCI/CD\b`), "ស៊ីអាយ ស៊ីឌី"},
	{regexp.MustCompile(`(?i)\bWi-?Fi\b`), "វ៉ាយហ្វាយ"},
	{regexp.MustCompile(`\bAI\b`), "អេអាយ"},
	{regexp.MustCompile(`\bAPI\b`), "អេភីអាយ"},
	{regexp.MustCompile(`\bCPU\b`), "ស៊ីភីយូ"},
	{regexp.MustCompile(`\bGPU\b`), "ជីភីយូ"},
	{regexp.MustCompile(`\bRAM\b`), "រ៉េម"},
	{regexp.MustCompile(`\bPDF\b`), "ភីឌីអេហ្វ"},
	{regexp.MustCompile(`\bURL\b`), "យូអាអិល"},
	{regexp.MustCompile(`\bSQL\b`), "អេសឃ្យូអិល"},
	{regexp.MustCompile(`\bCLI\b`), "ស៊ីអិលអាយ"},
	{regexp.MustCompile(`\bVPS\b`), "វីភីអេស"},
	{regexp.MustCompile(`\bSDK\b`), "អេសឌីខេ"},
}

func hasKhmerRune(s string) bool {
	for _, r := range s {
		if r >= 0x1780 && r <= 0x17FF {
			return true
		}
	}
	return false
}

// humanizeKhmerTextForEdge prepares Khmer + English scripts so Microsoft Edge Neural
// speaks with natural Cambodian sentence-final cadence, clean loanword pronunciation,
// and breathing pauses instead of rushing flatly through blocks of text.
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

	if hasKhmerRune(out) {
		out = percentRe.ReplaceAllString(out, "$1 ភាគរយ")
		out = dollarRe.ReplaceAllString(out, "$1 ដុល្លារ")
		out = khmerToASCIIRe.ReplaceAllString(out, "$1 $2")
		out = asciiToKhmerRe.ReplaceAllString(out, "$1 $2")
		for _, f := range khmerLoanwordFixes {
			out = f.re.ReplaceAllString(out, f.repl)
		}
	}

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

type edgeSpeechSegment struct {
	Text    string
	PauseMs int
	Kind    string // "hook", "question", "closing", "statement"
}

func classifyEdgeSegment(text string, idx, total int) string {
	trimmed := strings.TrimSpace(text)
	if strings.HasSuffix(trimmed, "?") || strings.Contains(trimmed, "មែនអត់") || strings.Contains(trimmed, "យ៉ាងម៉េច") {
		return "question"
	}
	if strings.HasSuffix(trimmed, "!") || (idx == 0 && total > 1 && len([]rune(trimmed)) <= 90) {
		return "hook"
	}
	if idx == total-1 && total > 2 {
		return "closing"
	}
	return "statement"
}

// splitEdgeSpeechSegments breaks a humanized script into natural spoken sentences
// with human-paced pause durations so each line can receive subtle micro-prosody.
func splitEdgeSpeechSegments(humanText string) []edgeSpeechSegment {
	humanText = strings.TrimSpace(humanText)
	if humanText == "" {
		return nil
	}

	paragraphs := strings.Split(humanText, "\n\n")
	var raw []edgeSpeechSegment
	for pIdx, para := range paragraphs {
		lines := strings.Split(strings.TrimSpace(para), "\n")
		for lIdx, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			pause := 310
			switch {
			case strings.HasSuffix(line, "?"):
				pause = 370
			case strings.HasSuffix(line, "!"):
				pause = 300
			case strings.HasSuffix(line, "។"):
				pause = 340
			default:
				pause = 240
			}
			if lIdx == len(lines)-1 && pIdx < len(paragraphs)-1 {
				pause = 520
			}
			raw = append(raw, edgeSpeechSegment{Text: line, PauseMs: pause})
		}
	}

	if len(raw) == 0 {
		return []edgeSpeechSegment{{Text: humanText, PauseMs: 0, Kind: "statement"}}
	}

	// Cap total Edge TTS calls on very long scripts (<= 16 segments) to prevent rate-limit drops.
	const maxSegments = 16
	if len(raw) > maxSegments {
		var merged []edgeSpeechSegment
		for _, seg := range raw {
			if len(merged) == 0 {
				merged = append(merged, seg)
				continue
			}
			last := &merged[len(merged)-1]
			if len([]rune(last.Text))+len([]rune(seg.Text)) < 220 {
				last.Text = last.Text + "\n" + seg.Text
				last.PauseMs = seg.PauseMs
			} else {
				merged = append(merged, seg)
			}
		}
		raw = merged
	}

	for i := range raw {
		raw[i].Kind = classifyEdgeSegment(raw[i].Text, i, len(raw))
		if i == len(raw)-1 {
			raw[i].PauseMs = 0
		}
	}
	return raw
}

func parseSignedUnit(s, suffix string) int {
	s = strings.TrimSpace(strings.TrimSuffix(s, suffix))
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatSignedUnit(v int, suffix string) string {
	if v >= 0 {
		return fmt.Sprintf("+%d%s", v, suffix)
	}
	return fmt.Sprintf("%d%s", v, suffix)
}

// segmentEdgeProsody applies subtle, natural human variation on top of the base style
// prosody so consecutive Khmer sentences don't sound metronomic.
func segmentEdgeProsody(baseRate, basePitch string, seg edgeSpeechSegment, idx int) (string, string) {
	r := parseSignedUnit(baseRate, "%")
	p := parseSignedUnit(basePitch, "Hz")

	switch seg.Kind {
	case "hook":
		r += 3
		p += 2
	case "question":
		r -= 1
		p += 2
	case "closing":
		r -= 2
		p -= 1
	default:
		// Gentle natural cadence wave across consecutive statements.
		switch idx % 3 {
		case 1:
			r += 2
			p += 1
		case 2:
			r -= 1
			p -= 1
		}
	}

	r = clampInt(r, -12, 14)
	p = clampInt(p, -5, 5)
	return formatSignedUnit(r, "%"), formatSignedUnit(p, "Hz")
}

// edgeHumanStudioFilter shapes raw Edge Neural output into a warm, close-mic
// Phnom Penh studio vocal: adds chest warmth, cuts synthetic 3.5–4.5kHz vocoder
// buzz, softens sibilance, adds a barely audible 18ms studio room reflection to
// remove dry vacuum sterility, and applies gentle broadcast compression.
func edgeHumanStudioFilter(voice string) string {
	isFemale := strings.Contains(strings.ToLower(voice), "sreymom")
	if isFemale {
		return strings.Join([]string{
			"highpass=f=85",
			"equalizer=f=230:t=q:w=1.1:g=2.2",
			"equalizer=f=2800:t=q:w=1.3:g=1.4",
			"equalizer=f=4100:t=q:w=1.4:g=-2.4",
			"equalizer=f=7200:t=q:w=1.8:g=-1.6",
			"aecho=0.85:0.88:18:0.05",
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
		"aecho=0.85:0.88:18:0.05",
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

func parseSRTTimeMs(ts string) (int64, bool) {
	parts := strings.Split(strings.TrimSpace(ts), ",")
	if len(parts) != 2 {
		return 0, false
	}
	hms := strings.Split(parts[0], ":")
	if len(hms) != 3 {
		return 0, false
	}
	h, err1 := strconv.ParseInt(hms[0], 10, 64)
	m, err2 := strconv.ParseInt(hms[1], 10, 64)
	s, err3 := strconv.ParseInt(hms[2], 10, 64)
	ms, err4 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, false
	}
	return ((h*60+m)*60+s)*1000 + ms, true
}

func formatSRTTimeMs(totalMs int64) string {
	if totalMs < 0 {
		totalMs = 0
	}
	h := totalMs / 3600000
	totalMs %= 3600000
	m := totalMs / 60000
	totalMs %= 60000
	s := totalMs / 1000
	ms := totalMs % 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}

func shiftAndAppendSRT(dst *strings.Builder, cueIndex *int, rawSRT string, offsetMs int64) {
	rawSRT = strings.TrimSpace(strings.ReplaceAll(rawSRT, "\r\n", "\n"))
	if rawSRT == "" {
		return
	}
	blocks := strings.Split(rawSRT, "\n\n")
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}
		timeIdx := -1
		for i, line := range lines {
			if srtTimeLineRe.MatchString(strings.TrimSpace(line)) {
				timeIdx = i
				break
			}
		}
		if timeIdx < 0 {
			continue
		}
		m := srtTimeLineRe.FindStringSubmatch(strings.TrimSpace(lines[timeIdx]))
		startMs, ok1 := parseSRTTimeMs(m[1])
		endMs, ok2 := parseSRTTimeMs(m[2])
		if !ok1 || !ok2 {
			continue
		}
		textLines := lines[timeIdx+1:]
		if len(textLines) == 0 {
			continue
		}
		if dst.Len() > 0 {
			dst.WriteString("\n\n")
		}
		*cueIndex++
		dst.WriteString(strconv.Itoa(*cueIndex))
		dst.WriteByte('\n')
		dst.WriteString(formatSRTTimeMs(startMs + offsetMs))
		dst.WriteString(" --> ")
		dst.WriteString(formatSRTTimeMs(endMs + offsetMs))
		dst.WriteString(m[3])
		for _, tl := range textLines {
			dst.WriteByte('\n')
			dst.WriteString(tl)
		}
	}
}

// trimPCMLeadTrail trims dead digital padding from an s16le 24kHz mono segment
// while keeping a natural 35ms lead/tail margin so stitched pauses feel organic.
func trimPCMLeadTrail(pcm []byte, sampleRate int) (trimmed []byte, trimmedLeadMs int64) {
	if len(pcm) < 4 {
		return pcm, 0
	}
	const ampThreshold = 140
	numSamples := len(pcm) / 2
	firstNonSilent := 0
	for i := 0; i < numSamples; i++ {
		v := int(int16(uint16(pcm[i*2]) | uint16(pcm[i*2+1])<<8))
		if v < 0 {
			v = -v
		}
		if v >= ampThreshold {
			firstNonSilent = i
			break
		}
	}
	lastNonSilent := numSamples - 1
	for i := numSamples - 1; i >= firstNonSilent; i-- {
		v := int(int16(uint16(pcm[i*2]) | uint16(pcm[i*2+1])<<8))
		if v < 0 {
			v = -v
		}
		if v >= ampThreshold {
			lastNonSilent = i
			break
		}
	}
	marginSamples := (sampleRate * 35) / 1000
	start := firstNonSilent - marginSamples
	if start < 0 {
		start = 0
	}
	end := lastNonSilent + marginSamples
	if end >= numSamples {
		end = numSamples - 1
	}
	if end <= start {
		return pcm, 0
	}
	leadMs := int64(start) * 1000 / int64(sampleRate)
	return pcm[start*2 : (end+1)*2], leadMs
}

func runSingleEdgeTTSSegment(ctx context.Context, voice, text, rateArg, pitchArg string, targetRate int) ([]byte, string, error) {
	tmpMP3, err := os.CreateTemp("", "edge-tts-*.mp3")
	if err != nil {
		return nil, "", err
	}
	mp3Path := tmpMP3.Name()
	tmpMP3.Close()
	defer os.Remove(mp3Path)

	tmpSRT, err := os.CreateTemp("", "edge-tts-*.srt")
	if err != nil {
		return nil, "", err
	}
	srtTmpPath := tmpSRT.Name()
	tmpSRT.Close()
	defer os.Remove(srtTmpPath)

	tmpTxt, err := os.CreateTemp("", "edge-tts-*.txt")
	if err != nil {
		return nil, "", err
	}
	txtPath := tmpTxt.Name()
	if _, err := tmpTxt.WriteString(text); err != nil {
		tmpTxt.Close()
		os.Remove(txtPath)
		return nil, "", err
	}
	tmpTxt.Close()
	defer os.Remove(txtPath)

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
				return nil, "", fmt.Errorf("edge_tts canceled: %w", ctx.Err())
			case <-time.After(wait):
			}
			continue
		}
		break
	}
	if lastErr != nil {
		if lastOut != "" {
			return nil, "", fmt.Errorf("edge_tts error: %s", summarizeEdgeTTSError(lastOut))
		}
		return nil, "", fmt.Errorf("edge_tts error: %v", lastErr)
	}

	srtBytes, _ := os.ReadFile(srtTmpPath)

	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(),
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", mp3Path,
		"-f", "s16le", "-ar", strconv.Itoa(targetRate), "-ac", "1", "pipe:1",
	))
	var pcmBuf, errBuf bytes.Buffer
	ffCmd.Stdout = &pcmBuf
	ffCmd.Stderr = &errBuf
	if err := ffCmd.Run(); err != nil {
		return nil, "", fmt.Errorf("ffmpeg decode error: %v (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	if pcmBuf.Len() == 0 {
		return nil, "", errors.New("edge_tts returned empty audio")
	}
	return pcmBuf.Bytes(), string(srtBytes), nil
}

func applyStudioFilterToPCM(ctx context.Context, rawPCM []byte, sampleRate int, audioFilter string) ([]byte, error) {
	if strings.TrimSpace(audioFilter) == "" || len(rawPCM) == 0 {
		return rawPCM, nil
	}
	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, findFFmpegBin(),
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "s16le", "-ar", strconv.Itoa(sampleRate), "-ac", "1", "-i", "pipe:0",
		"-af", audioFilter,
		"-f", "s16le", "-ar", strconv.Itoa(sampleRate), "-ac", "1", "pipe:1",
	))
	ffCmd.Stdin = bytes.NewReader(rawPCM)
	var outBuf, errBuf bytes.Buffer
	ffCmd.Stdout = &outBuf
	ffCmd.Stderr = &errBuf
	if err := ffCmd.Run(); err != nil {
		return nil, fmt.Errorf("ffmpeg studio filter error: %v (%s)", err, strings.TrimSpace(errBuf.String()))
	}
	if outBuf.Len() == 0 {
		return rawPCM, nil
	}
	return outBuf.Bytes(), nil
}

func callEdgeTTS(ctx context.Context, voice, text, style string) ([]byte, int, string, error) {
	humanText := humanizeKhmerTextForEdge(text)
	if humanText == "" {
		humanText = text
	}

	baseRate, basePitch, audioFilter := edgeTTSProsody(voice, style)
	segments := splitEdgeSpeechSegments(humanText)
	if len(segments) == 0 {
		segments = []edgeSpeechSegment{{Text: humanText, PauseMs: 0, Kind: "statement"}}
	}

	const targetRate = 24000
	bytesPerMs := (targetRate * 2) / 1000 // 48 bytes/ms for s16le mono 24kHz

	var stitchedPCM bytes.Buffer
	var mergedSRT strings.Builder
	cueIndex := 0
	var offsetMs int64

	for i, seg := range segments {
		segRate, segPitch := baseRate, basePitch
		if len(segments) > 1 {
			segRate, segPitch = segmentEdgeProsody(baseRate, basePitch, seg, i)
		}
		pcm, srt, err := runSingleEdgeTTSSegment(ctx, voice, seg.Text, segRate, segPitch, targetRate)
		if err != nil {
			return nil, 0, "", err
		}

		var leadTrimMs int64
		if len(segments) > 1 {
			pcm, leadTrimMs = trimPCMLeadTrail(pcm, targetRate)
		}
		shiftAndAppendSRT(&mergedSRT, &cueIndex, srt, offsetMs-leadTrimMs)

		stitchedPCM.Write(pcm)
		offsetMs += int64(len(pcm)) / int64(bytesPerMs)

		if seg.PauseMs > 0 {
			pauseBytes := seg.PauseMs * bytesPerMs
			stitchedPCM.Write(make([]byte, pauseBytes))
			offsetMs += int64(seg.PauseMs)
		}

		// Brief spacing between multi-segment Edge requests to avoid IP burst rate-limiting.
		if i < len(segments)-1 && ctx.Err() == nil {
			select {
			case <-ctx.Done():
				return nil, 0, "", fmt.Errorf("edge_tts canceled: %w", ctx.Err())
			case <-time.After(80 * time.Millisecond):
			}
		}
	}

	finalPCM, err := applyStudioFilterToPCM(ctx, stitchedPCM.Bytes(), targetRate, audioFilter)
	if err != nil {
		return nil, 0, "", err
	}
	return finalPCM, targetRate, mergedSRT.String(), nil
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
