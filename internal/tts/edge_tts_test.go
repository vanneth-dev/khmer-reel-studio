package tts

import (
	"slices"
	"strings"
	"testing"
)

func TestBuildEdgeTTSArgsOmitsDefaults(t *testing.T) {
	args := buildEdgeTTSArgs("km-KH-PisethNeural", "+0%", "+0Hz", "/tmp/in.txt", "/tmp/out.mp3", "/tmp/out.srt")
	for _, arg := range args {
		if strings.HasPrefix(arg, "--rate=") || strings.HasPrefix(arg, "--pitch=") {
			t.Fatalf("expected default rate/pitch to be omitted, got args=%v", args)
		}
	}
	if !slices.Contains(args, "km-KH-PisethNeural") {
		t.Fatalf("expected voice in args, got %v", args)
	}

	custom := buildEdgeTTSArgs("km-KH-PisethNeural", "+10%", "-2Hz", "/tmp/in.txt", "/tmp/out.mp3", "/tmp/out.srt")
	if !slices.Contains(custom, "--rate=+10%") || !slices.Contains(custom, "--pitch=-2Hz") {
		t.Fatalf("expected non-default rate/pitch in args, got %v", custom)
	}
}

func TestIsRetryableEdgeTTSError(t *testing.T) {
	traceback := `Traceback (most recent call last):
  File "communicate.py", line 69, in check_response
edge_tts.exceptions.ConnectionClosedBeforeAudio: The service closed the connection before sending any audio (close code 1006, received: turn.start, response).`
	if !isRetryableEdgeTTSError(traceback) {
		t.Fatalf("expected ConnectionClosedBeforeAudio to be retryable")
	}
	if isRetryableEdgeTTSError("No module named edge_tts") {
		t.Fatalf("expected missing module error not to be retryable")
	}
}

func TestSummarizeEdgeTTSError(t *testing.T) {
	traceback := `Traceback (most recent call last):
  File "communicate.py", line 69, in check_response
edge_tts.exceptions.ConnectionClosedBeforeAudio: The service closed the connection before sending any audio (close code 1006, received: turn.start, response). See https://github.com/rany2/edge-tts/blob/master/TROUBLESHOOTING.md`
	got := summarizeEdgeTTSError(traceback)
	if strings.Contains(got, "Traceback") {
		t.Fatalf("expected traceback to be stripped, got %q", got)
	}
	if !strings.Contains(got, "code 1006") {
		t.Fatalf("expected concise 1006 summary, got %q", got)
	}
}
