package tts

import (
	"context"
	"fmt"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/procutil"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	newsVoiceURLRE     = regexp.MustCompile(`https?://\S+`)
	newsVoiceHashtagRE = regexp.MustCompile(`#\S+`)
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
		"-c:a", "libopus",
		"-b:a", "64k",
		"-vbr", "on",
		"-compression_level", "10",
		"-application", "voip",
		oggPath,
	}
	if out, err := procutil.HideWindow(exec.CommandContext(ctx, ff, oggArgs...)).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg ogg/opus error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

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

	voice, model := config.DefaultVoiceModel(strings.TrimSpace(voiceOverride), "")
	style := strings.TrimSpace(styleOverride)
	if style == "" {
		style = config.ReelStyle
	}
	format := NormalizeNewsAudioFormat(formatOverride)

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
