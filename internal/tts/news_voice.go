package tts

import (
	"context"
	"fmt"
	"khmer-reel-studio/go/internal/config"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	newsVoiceURLRE     = regexp.MustCompile(`https?://\S+`)
	newsVoiceHashtagRE = regexp.MustCompile(`#\S+`)
)

// CleanNewsTextForSpeech strips links, hashtags, metadata footers, and decorative emojis
// so the Khmer TTS engine reads the news story cleanly like a native Cambodian news anchor.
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
		cleaned := strings.TrimSpace(b.String())
		if cleaned != "" {
			kept = append(kept, cleaned)
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

// SynthesizeNewsAudio generates Khmer voiceover audio for a news post using the chosen (or default) Studio TTS voice and style.
// Returns the local audio file path, public /api/audio/<name> URL, and the TTS engine used.
func (h *Handler) SynthesizeNewsAudio(ctx context.Context, newsText, voiceOverride, styleOverride string) (string, string, string, error) {
	if h == nil {
		return "", "", "", fmt.Errorf("TTS handler is not configured")
	}
	speech := CleanNewsTextForSpeech(newsText)
	if speech == "" {
		return "", "", "", fmt.Errorf("news text is empty after cleaning for speech")
	}

	voice, model := config.DefaultVoiceModel(strings.TrimSpace(voiceOverride), "")
	style := strings.TrimSpace(styleOverride)
	if style == "" {
		style = config.ReelStyle
	}

	pcm, sampleRate, _, usedModel, err := h.synthesizePCMForVoice(ctx, model, voice, style, speech, "")
	if err != nil {
		return "", "", usedModel, err
	}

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

	mp3Name := fmt.Sprintf("news-voice-%s.mp3", stamp)
	mp3Path := filepath.Join(audioDir, mp3Name)
	if err := encodeMP3WithFFmpeg(ctx, h.cfg.StudioRoot, wavPath, mp3Path); err == nil {
		_ = os.Remove(wavPath)
		return mp3Path, "/api/audio/" + mp3Name, usedModel, nil
	}

	return wavPath, "/api/audio/" + wavName, usedModel, nil
}
