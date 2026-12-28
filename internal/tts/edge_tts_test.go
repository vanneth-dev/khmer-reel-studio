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
	in := "**សួស្តីបងប្អូន!** ថ្ងៃនេះ — យើងនិយាយពី `AI` 100% តម្លៃ $50។ តើល្អអត់?"
	got := humanizeKhmerTextForEdge(in)
	if strings.Contains(got, "**") || strings.Contains(got, "`") {
		t.Fatalf("expected markdown artifacts removed, got %q", got)
	}
	if !strings.Contains(got, "អេអាយ") {
		t.Fatalf("expected AI normalized to spoken Khmer, got %q", got)
	}
	if !strings.Contains(got, "100 ភាគរយ") || !strings.Contains(got, "50 ដុល្លារ") {
		t.Fatalf("expected percent and dollar normalized to Khmer, got %q", got)
	}
	if !strings.Contains(got, "។\n") || !strings.Contains(got, "!\n") {
		t.Fatalf("expected natural Khmer breath breaks, got %q", got)
	}
	if !strings.Contains(got, ", ") {
		t.Fatalf("expected em-dash converted to soft comma pause, got %q", got)
	}
}

func TestSplitAndSegmentEdgeProsody(t *testing.T) {
	text := humanizeKhmerTextForEdge("សួស្តីបងប្អូន! តើថ្ងៃនេះសប្បាយចិត្តអត់? យើងមករៀន AI ទាំងអស់គ្នា។ អរគុណច្រើន។")
	segs := splitEdgeSpeechSegments(text)
	if len(segs) != 4 {
		t.Fatalf("expected 4 segments, got %d: %+v", len(segs), segs)
	}
	if segs[0].Kind != "hook" || segs[1].Kind != "question" || segs[3].Kind != "closing" {
		t.Fatalf("unexpected segment kinds: %+v", segs)
	}
	if segs[3].PauseMs != 0 || segs[1].PauseMs <= 0 {
		t.Fatalf("unexpected segment pauses: %+v", segs)
	}

	hookRate, hookPitch := segmentEdgeProsody("+2%", "-1Hz", segs[0], 0)
	if hookRate != "+5%" || hookPitch != "+1Hz" {
		t.Fatalf("unexpected hook micro-prosody: rate=%s pitch=%s", hookRate, hookPitch)
	}
	qRate, qPitch := segmentEdgeProsody("+2%", "-1Hz", segs[1], 1)
	if qRate != "+1%" || qPitch != "+1Hz" {
		t.Fatalf("unexpected question micro-prosody: rate=%s pitch=%s", qRate, qPitch)
	}
	closeRate, closePitch := segmentEdgeProsody("+2%", "-1Hz", segs[3], 3)
	if closeRate != "+0%" || closePitch != "-2Hz" {
		t.Fatalf("unexpected closing micro-prosody: rate=%s pitch=%s", closeRate, closePitch)
	}
}

func TestShiftAndAppendSRT(t *testing.T) {
	var b strings.Builder
	cue := 0
	s1 := "1\n00:00:00,100 --> 00:00:01,250\nសួស្តីបងប្អូន\n"
	s2 := "1\n00:00:00,050 --> 00:00:01,500\nតើល្អអត់?\n"
	shiftAndAppendSRT(&b, &cue, s1, 0)
	shiftAndAppendSRT(&b, &cue, s2, 1600)
	got := b.String()
	if cue != 2 {
		t.Fatalf("expected 2 cues, got %d", cue)
	}
	if !strings.Contains(got, "00:00:01,650 --> 00:00:03,100") {
		t.Fatalf("expected shifted timestamp in merged SRT, got:\n%s", got)
	}
}

func TestEdgeTTSProsodyStyles(t *testing.T) {
	rate, pitch, filter := edgeTTSProsody("km-KH-PisethNeural", "")
	if rate != "+2%" || pitch != "-1Hz" {
		t.Fatalf("unexpected default Piseth prosody: rate=%s pitch=%s", rate, pitch)
	}
	if !strings.Contains(filter, "equalizer=f=175") || !strings.Contains(filter, "equalizer=f=3800") || !strings.Contains(filter, "aecho=") {
		t.Fatalf("expected warm male vocal + room filter, got %q", filter)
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
