package tts

import (
	"strings"
	"testing"
)

func TestIsLikelyTruncatedSpeech(t *testing.T) {
	const rate = 24000
	bytesForSec := func(sec float64) int {
		return int(sec * float64(rate*2))
	}

	longScript := strings.Repeat("គណៈរដ្ឋមន្ត្រីកម្ពុជាអនុម័តយុទ្ធសាស្ត្រជាតិ។ ", 40) // ~1800 runes
	if !isLikelyTruncatedSpeech(longScript, bytesForSec(4.46), rate) {
		t.Fatal("expected 4.46s audio for 1800-char script to be detected as truncated")
	}
	if isLikelyTruncatedSpeech(longScript, bytesForSec(65.0), rate) {
		t.Fatal("expected 65s audio for 1800-char script to pass duration check")
	}

	shortScript := "សួស្តីបងប្អូន នេះជាព័ត៌មានខ្លី។"
	if isLikelyTruncatedSpeech(shortScript, bytesForSec(2.0), rate) {
		t.Fatal("expected short script not to trigger truncation guard")
	}
}

func TestCleanNewsTextForSpeech_SkillNormalization(t *testing.T) {
	raw := "🤖 កំណែថ្មីលឿនជាងមុន 100x និងសន្សំ 50% លើ AI & Cloud -> node_modules --force\n🔗 Source - https://example.com\n🗓 ថ្ងៃទី៣១\n#devnewskh"
	got := CleanNewsTextForSpeech(raw)
	for _, want := range []string{"100 ដង", "50 ភាគរយ", "និង", "node modules", "force"} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected cleaned speech to contain %q, got %q", want, got)
		}
	}
	for _, unwanted := range []string{"https://", "#devnewskh", "node_modules", "--force"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("expected cleaned speech not to contain %q, got %q", unwanted, got)
		}
	}
}

func TestStudioVoiceMasterFilter(t *testing.T) {
	f := studioVoiceMasterFilter(1.0)
	for _, want := range []string{"highpass=f=80", "acompressor=", "loudnorm=I=-16:TP=-1.5:LRA=9", "aresample=48000"} {
		if !strings.Contains(f, want) {
			t.Fatalf("expected master filter to include %q, got %q", want, f)
		}
	}
	if strings.Contains(f, "silenceremove") {
		t.Fatalf("master filter must never run silenceremove: %q", f)
	}
	if strings.Contains(f, "atempo=") {
		t.Fatalf("expected no atempo when speed=1.0, got %q", f)
	}
	fFast := studioVoiceMasterFilter(1.05)
	if !strings.Contains(fFast, "atempo=1.05") {
		t.Fatalf("expected atempo=1.05, got %q", fFast)
	}
}
