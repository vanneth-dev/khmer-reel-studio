package video

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSRTCuesFileAndBuildRenderSegments(t *testing.T) {
	tmp := t.TempDir()
	srtPath := filepath.Join(tmp, "captions.srt")
	srtContent := `1
00:00:00,000 --> 00:00:04,500
សួស្តីអ្នកទាំងអស់គ្នា

2
00:00:04,500 --> 00:00:10,000
ថ្ងៃនេះយើងនិយាយពី AI Coding
`
	if err := os.WriteFile(srtPath, []byte(srtContent), 0o600); err != nil {
		t.Fatal(err)
	}

	cues := parseSRTCuesFile(srtPath)
	if len(cues) != 2 {
		t.Fatalf("expected 2 cues, got %d", len(cues))
	}
	if cues[0].Text != "សួស្តីអ្នកទាំងអស់គ្នា" {
		t.Fatalf("unexpected cue 0 text: %q", cues[0].Text)
	}

	var pkg geminiVideoPackage
	pkg.Title = "តើកូដដ័រខ្មែរគួរប្រើ AI អ្វីខ្លះ?"
	pkg.Scenes = []struct {
		Heading      string  `json:"heading"`
		Caption      string  `json:"caption"`
		VisualPrompt string  `json:"visualPrompt"`
		DurationSec  float64 `json:"durationSec"`
	}{
		{Heading: "ឈុតទី១", Caption: "បើកឆាក", DurationSec: 5},
		{Heading: "ឈុតទី២", Caption: "ឧបករណ៍ AI", DurationSec: 5},
	}

	segments := buildRenderSegments(pkg, cues, 10.0)
	if len(segments) < 2 {
		t.Fatalf("expected at least 2 segments, got %d", len(segments))
	}
	var sum float64
	for _, s := range segments {
		sum += s.DurationSec
	}
	if sum < 9.9 || sum > 10.1 {
		t.Fatalf("expected total duration ~10.0s, got %.3f", sum)
	}
	htmlOut := buildFrameHTML(1080, 1920, pkg.Title, segments[0])
	if !strings.Contains(htmlOut, "សួស្តីអ្នកទាំងអស់គ្នា") || !strings.Contains(htmlOut, "ឈុតទី១") {
		t.Fatalf("rendered frame HTML missing expected Khmer scene/subtitle text")
	}
}
