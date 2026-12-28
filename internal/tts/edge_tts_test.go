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

func TestHumanizeKhmerTextForEdge(t *testing.T) {
	in := "**សួស្តីបងប្អូន!** ថ្ងៃនេះ — យើងនិយាយពី `AI`។ តើល្អអត់?"
	got := humanizeKhmerTextForEdge(in)
	if strings.Contains(got, "**") || strings.Contains(got, "`") {
		t.Fatalf("expected markdown artifacts removed, got %q", got)
	}
	if !strings.Contains(got, "។\n") || !strings.Contains(got, "!\n") {
		t.Fatalf("expected natural Khmer breath breaks, got %q", got)
	}
	if !strings.Contains(got, ", ") {
		t.Fatalf("expected em-dash converted to soft comma pause, got %q", got)
	}
}

func TestEdgeTTSProsodyStyles(t *testing.T) {
	rate, pitch, filter := edgeTTSProsody("km-KH-PisethNeural", "")
	if rate != "+2%" || pitch != "-1Hz" {
		t.Fatalf("unexpected default Piseth prosody: rate=%s pitch=%s", rate, pitch)
	}
	if !strings.Contains(filter, "equalizer=f=175") || !strings.Contains(filter, "equalizer=f=3800") {
		t.Fatalf("expected warm male vocal filter, got %q", filter)
	}

	storyRate, storyPitch, _ := edgeTTSProsody("km-KH-PisethNeural", "Warm storyteller intimate podcast")
	if storyRate != "-5%" || storyPitch != "-2Hz" {
		t.Fatalf("unexpected storyteller prosody: rate=%s pitch=%s", storyRate, storyPitch)
	}

	hookRate, hookPitch, _ := edgeTTSProsody("km-KH-PisethNeural", "Energetic Reels Hook punchy")
	if hookRate != "+6%" || hookPitch != "+1Hz" {
		t.Fatalf("unexpected hook prosody: rate=%s pitch=%s", hookRate, hookPitch)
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
