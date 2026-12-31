package tts

import (
	"bytes"
	"context"
	"fmt"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/procutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	newsVoiceURLRE        = regexp.MustCompile(`https?://\S+`)
	newsVoiceHashtagRE    = regexp.MustCompile(`#\S+`)
	newsVoicePercentRE    = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)
	newsVoiceMultiplierRE = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)x\b`)
	newsVoiceCodeFlagRE   = regexp.MustCompile(`--([A-Za-z0-9-]+)`)
)

// NormalizeNewsAudioFormat returns a supported audio format ("ogg", "mp3", or "wav"), defaulting to "ogg".
func NormalizeNewsAudioFormat(raw string) string {
	switch strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), ".")) {
	case "mp3":
		return "mp3"
	case "wav":
		return "wav"
	default:
		return "ogg"
	}
}

func encodeOGGOpusWithFFmpeg(ctx context.Context, studioRoot, wavPath, oggPath string) error {
	ff := deps.FindFFmpeg(studioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	oggArgs := []string{
		"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-i", wavPath,
		"-ar", "48000", "-ac", "1",
		"-c:a", "libopus",
		"-b:a", "128k",
		"-vbr", "on",
		"-compression_level", "10",
		"-application", "audio",
		oggPath,
	}
	if out, err := procutil.HideWindow(exec.CommandContext(ctx, ff, oggArgs...)).CombinedOutput(); err != nil {
		// Retry with FFmpeg native opus encoder if libopus is unavailable
		nativeArgs := []string{
			"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
			"-i", wavPath,
			"-ar", "48000", "-ac", "1",
			"-c:a", "opus", "-strict", "-2",
			"-b:a", "128k",
			oggPath,
		}
		if out2, err2 := procutil.HideWindow(exec.CommandContext(ctx, ff, nativeArgs...)).CombinedOutput(); err2 != nil {
			return fmt.Errorf("ffmpeg ogg/opus error: %v (%s) | native opus: %v (%s)", err, strings.TrimSpace(string(out)), err2, strings.TrimSpace(string(out2)))
		}
	}
	return nil
}

// CleanNewsTextForSpeech strips links, hashtags, metadata footers, and decorative emojis,
// and applies the Khmer voice skill normalization (percents, multipliers, code tokens)
// so TTS reads naturally in modern Phnom Penh Khmer.
func CleanNewsTextForSpeech(raw string) string {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var kept []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		// Skip source URL line, date footer, and hashtag-only lines
		if strings.HasPrefix(t, "🔗") || strings.HasPrefix(t, "🗓") || strings.HasPrefix(t, "#") {
			continue
		}
		t = newsVoiceURLRE.ReplaceAllString(t, "")
		t = newsVoiceHashtagRE.ReplaceAllString(t, "")
		t = newsVoicePercentRE.ReplaceAllString(t, "$1 ភាគរយ")
		t = newsVoiceMultiplierRE.ReplaceAllString(t, "$1 ដង")
		t = newsVoiceCodeFlagRE.ReplaceAllString(t, "$1")
		t = strings.NewReplacer(
			"node_modules", "node modules",
			".gitignore", "file gitignore",
			"gitignore", "file gitignore",
			".env", "file env",
			"dotenv", "file env",
			"->", ", ",
			"→", ", ",
			" & ", " និង ",
			"_", " ",
		).Replace(t)
		// Remove decorative symbols/emojis while preserving Khmer, Latin, digits, and punctuation
		var b strings.Builder
		for _, r := range t {
			if (r >= 0x1780 && r <= 0x17FF) || // Khmer
				(r >= 0x19E0 && r <= 0x19FF) || // Khmer Symbols
				(r >= 0x20 && r <= 0x7E) || // ASCII
				r == '។' || r == '៖' || r == 'ៗ' || r == '«' || r == '»' || r == '—' || r == '–' {
				b.WriteRune(r)
			}
		}
		cleaned := strings.Join(strings.Fields(b.String()), " ")
		if cleaned != "" {
			kept = append(kept, cleaned)
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

const newsVoiceDryRule = "Pure dry spoken voice ONLY. STRICTLY ZERO sound effects, ZERO background music, ZERO chimes, ZERO outro jingles or stingers, ZERO laughter or chuckles, and ZERO extra sounds after the last word. Stop cleanly immediately after reading the final word."

const newsVoiceDefaultStyle = "Read ONLY the exact Khmer script below word-for-word without adding, improvising, or repeating any extra lines. Real native Cambodian speaker from Phnom Penh speaking modern everyday Phnom Penh Khmer directly into a close podcast studio mic—warm, clear, and naturally human, never like a stiff TV newsreader or AI narrator. STRICTLY 100% native non-tonal Phnom Penh Cambodian Khmer pronunciation, flat-syllable stress, authentic Cambodian chest resonance, natural Khmer vowel lengths, relaxed breathing with subtle micro-pauses between thoughts, and smooth same-voice transitions into English tech terms without breaking Cambodian chest resonance. " + newsVoiceDryRule

// BuildNewsVoiceStyle ensures every News VoiceOver prompt explicitly forbids sound effects,
// background music, broadcast chimes, and outro jingles.
func BuildNewsVoiceStyle(styleOverride string) string {
	style := strings.TrimSpace(styleOverride)
	if style == "" {
		return newsVoiceDefaultStyle
	}
	// Replace "broadcast" (which can trigger Gemini TTS to hallucinate a TV news outro chime)
	// and strip chuckle cues when using Studio Default Style.
	cleaned := strings.ReplaceAll(style, "broadcast", "studio spoken")
	cleaned = strings.ReplaceAll(cleaned, "Broadcast", "Studio spoken")
	if idx := strings.Index(cleaned, "After the funniest line"); idx > 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	}
	return strings.TrimSpace(cleaned) + " " + newsVoiceDryRule
}

// isLikelyTruncatedSpeech catches cases where Gemini Web Listen only captured the
// first headline chunk (e.g. 4s) for a long multi-paragraph script (1500+ chars).
func isLikelyTruncatedSpeech(spokenText string, pcmByteLen, sampleRate int) bool {
	if sampleRate <= 0 {
		return true
	}
	runeCount := len([]rune(strings.TrimSpace(spokenText)))
	if runeCount < 250 {
		return false
	}
	durationSec := float64(pcmByteLen) / float64(sampleRate*2)
	minExpectedSec := float64(runeCount) * 0.012
	return durationSec < minExpectedSec
}

func decodeAndStitchGeminiWebChunks(ctx context.Context, chunks []geminiauth.SynthesizedAudioChunk, spokenText string) ([]byte, int, error) {
	if len(chunks) == 0 {
		return nil, 0, fmt.Errorf("no Gemini Desktop (Text to Speech) audio chunks captured")
	}

	const targetRate = 24000
	bytesPerMs := (targetRate * 2) / 1000
	pauseBytes := make([]byte, 220*bytesPerMs)

	var stitched bytes.Buffer
	finalRate := targetRate
	for idx, ch := range chunks {
		pcm, rate, err := decodeAudioBytesToPCM(ctx, ch.Bytes, ch.MimeType)
		if err != nil {
			return nil, 0, fmt.Errorf("chunk %d/%d decode failed: %w", idx+1, len(chunks), err)
		}
		if rate > 0 {
			finalRate = rate
		}
		if len(pcm) == 0 {
			continue
		}
		if stitched.Len() > 0 {
			stitched.Write(pauseBytes)
		}
		stitched.Write(pcm)
	}

	merged := stitched.Bytes()
	if len(merged) == 0 {
		return nil, 0, fmt.Errorf("decoded Gemini Desktop (Text to Speech) audio was empty")
	}
	if isLikelyTruncatedSpeech(spokenText, len(merged), finalRate) {
		dur := float64(len(merged)) / float64(finalRate*2)
		return nil, 0, fmt.Errorf("Gemini Desktop (Text to Speech) audio appeared truncated (%.1fs for %d chars)", dur, len([]rune(strings.TrimSpace(spokenText))))
	}
	return merged, finalRate, nil
}

// applyNewsVoiceTailFade trims dead trailing digital silence from s16le mono PCM
// and applies a gentle 35ms fade-out so the voiceover ends cleanly without clicks or trailing noise.
func applyNewsVoiceTailFade(pcm []byte, sampleRate int) []byte {
	if len(pcm) < 4 || sampleRate <= 0 {
		return pcm
	}
	trimmed, _ := trimPCMLeadTrail(pcm, sampleRate)
	if len(trimmed) < 4 {
		return pcm
	}
	out := make([]byte, len(trimmed))
	copy(out, trimmed)
	numSamples := len(out) / 2
	fadeSamples := (sampleRate * 35) / 1000
	if fadeSamples > numSamples/4 {
		fadeSamples = numSamples / 4
	}
	for i := 0; i < fadeSamples; i++ {
		idx := numSamples - fadeSamples + i
		gain := float64(fadeSamples-1-i) / float64(fadeSamples)
		s := int16(uint16(out[idx*2]) | uint16(out[idx*2+1])<<8)
		faded := int16(float64(s) * gain)
		out[idx*2] = byte(faded)
		out[idx*2+1] = byte(uint16(faded) >> 8)
	}
	return out
}

// SynthesizeNewsAudio generates Khmer voiceover audio for a news post using the chosen (or default) Studio TTS voice, style, and format ("ogg" default, "mp3", or "wav").
// Returns the local audio file path, public /api/audio/<name> URL, and the TTS engine used.
func (h *Handler) SynthesizeNewsAudio(ctx context.Context, newsText, voiceOverride, styleOverride, formatOverride string) (string, string, string, error) {
	if h == nil {
		return "", "", "", fmt.Errorf("TTS handler is not configured")
	}
	speech := CleanNewsTextForSpeech(newsText)
	if speech == "" {
		return "", "", "", fmt.Errorf("news text is empty after cleaning for speech")
	}

	var voice, model string
	if strings.TrimSpace(voiceOverride) == "" {
		voice, model = h.resolveDefaultVoiceModel()
	} else {
		voice, model = config.DefaultVoiceModel(strings.TrimSpace(voiceOverride), "")
	}
	style := BuildNewsVoiceStyle(styleOverride)
	format := NormalizeNewsAudioFormat(formatOverride)

	pcm, sampleRate, _, usedModel, err := h.synthesizePCMForVoice(ctx, model, voice, style, speech, "")
	if err != nil {
		return "", "", usedModel, err
	}
	pcm = applyNewsVoiceTailFade(pcm, sampleRate)

	audioDir := h.cfg.OutputDir
	if strings.TrimSpace(audioDir) == "" {
		audioDir = filepath.Join(h.cfg.StudioRoot, "audio")
	}
	if err := os.MkdirAll(audioDir, 0o755); err != nil {
		return "", "", usedModel, err
	}

	stamp := time.Now().Format("20060102-150405")
	wavName := fmt.Sprintf("news-voice-%s.wav", stamp)
	wavPath := filepath.Join(audioDir, wavName)
	if err := encodeWAVWithFFmpeg(ctx, h.cfg.StudioRoot, pcm, sampleRate, 1.0, wavPath); err != nil {
		return "", "", usedModel, err
	}

	switch format {
	case "wav":
		return wavPath, "/api/audio/" + wavName, usedModel, nil
	case "mp3":
		mp3Name := fmt.Sprintf("news-voice-%s.mp3", stamp)
		mp3Path := filepath.Join(audioDir, mp3Name)
		if err := encodeMP3WithFFmpeg(ctx, h.cfg.StudioRoot, wavPath, mp3Path); err == nil {
			_ = os.Remove(wavPath)
			return mp3Path, "/api/audio/" + mp3Name, usedModel, nil
		}
		return wavPath, "/api/audio/" + wavName, usedModel, nil
	default: // "ogg" (Telegram native Voice Note with Opus codec)
		oggName := fmt.Sprintf("news-voice-%s.ogg", stamp)
		oggPath := filepath.Join(audioDir, oggName)
		if err := encodeOGGOpusWithFFmpeg(ctx, h.cfg.StudioRoot, wavPath, oggPath); err == nil {
			_ = os.Remove(wavPath)
			return oggPath, "/api/audio/" + oggName, usedModel, nil
		} else {
			log.Printf("[News Voice] OGG/Opus encode failed (%v), falling back to MP3", err)
		}
		// Fallback to MP3 if libopus is unavailable in FFmpeg build
		mp3Name := fmt.Sprintf("news-voice-%s.mp3", stamp)
		mp3Path := filepath.Join(audioDir, mp3Name)
		if err := encodeMP3WithFFmpeg(ctx, h.cfg.StudioRoot, wavPath, mp3Path); err == nil {
			_ = os.Remove(wavPath)
			return mp3Path, "/api/audio/" + mp3Name, usedModel, nil
		}
		return wavPath, "/api/audio/" + wavName, usedModel, nil
	}
}
