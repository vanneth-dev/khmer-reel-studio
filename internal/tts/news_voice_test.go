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
