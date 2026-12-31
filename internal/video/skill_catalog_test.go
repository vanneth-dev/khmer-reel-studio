package video

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSkillCatalogLiveAddAndDelete(t *testing.T) {
	tmpRoot := t.TempDir()
	skillDir := filepath.Join(tmpRoot, "skills", "khmer-video")
	refDir := filepath.Join(skillDir, "references")
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	skillPath := filepath.Join(skillDir, "SKILL.md")
	voicePath := filepath.Join(refDir, "khmer-voice-and-script.md")

	initialSkill := `| Code | Creative Style / Engine | Smart Best-Fit Engine Remark | Reference to Read |
| :---: | :--- | :--- | :--- |
| **R1–R2** | **Reels / Shorts (9:16)** (` + "`R1`" + ` 2D Sitcom, ` + "`R2`" + ` Anime Advice) | Remotion ($0) | ref |
| **Y10** | **YouTube Long (16:9)** (**` + "`Y10`" + ` History & Real 3D Map Doc**) | MapLibre ($0) | ref |
| **N1–N2** | **Khmer News Video (` + "`9:16`" + ` & ` + "`16:9`" + `)** (` + "`N1`" + ` Broadcast Desk, ` + "`N2`" + ` Breaking Flash) — dry voice | HyperFrames | ref |
| **T5–T7** | **Tools** (` + "`T5`" + ` Thumbnail + ` + "`post.txt`" + `, ` + "`T7`" + ` Raw Footage & ` + "`16:9 → 9:16`" + ` Auto-Reframe) | FFmpeg | ref |
`

	initialVoice := `# Khmer Voiceover

### Mandatory Genre-Matched Voice Style Directions (Pick the Exact Match)

- **A. History & Documentary (` + "`Y10`" + `, ` + "`N1–N2`" + `):**
  > Dignified native Cambodian documentary voice.

- **B. Casual Comedy (` + "`R1`" + `):**
  > Warm witty Phnom Penh older brother voice.

### Ultra-Human Khmer Voice Rules
- Keep it natural.
`

	if err := os.WriteFile(skillPath, []byte(initialSkill), 0o644); err != nil {
		t.Fatalf("write skill: %v", err)
	}
	if err := os.WriteFile(voicePath, []byte(initialVoice), 0o644); err != nil {
		t.Fatalf("write voice: %v", err)
	}

	// 1. Baseline load
	cat := LoadSkillCatalog(tmpRoot)
	if len(cat.VideoStyles) != 7 {
		t.Fatalf("expected 7 video styles, got %d: %+v", len(cat.VideoStyles), cat.VideoStyles)
	}
	if cat.VideoStyles[0].Code != "R1" || cat.VideoStyles[0].ID != "reel-9a-sitcom" {
		t.Fatalf("unexpected R1: %+v", cat.VideoStyles[0])
	}
	if cat.VideoStyles[2].Code != "Y10" || cat.VideoStyles[2].Category != "youtube" {
		t.Fatalf("unexpected Y10: %+v", cat.VideoStyles[2])
	}
	if cat.VideoStyles[3].Code != "N1" || cat.VideoStyles[3].Category != "news" {
		t.Fatalf("unexpected N1: %+v", cat.VideoStyles[3])
	}
	if cat.VideoStyles[5].Code != "T5" || cat.VideoStyles[5].Name != "Thumbnail + post.txt" {
		t.Fatalf("unexpected T5: %+v", cat.VideoStyles[5])
	}
	if len(cat.VoiceStyles) != 2 {
		t.Fatalf("expected 2 voice styles, got %d: %+v", len(cat.VoiceStyles), cat.VoiceStyles)
	}

	// 2. Add a new video style (R12) and delete R2; add a new voice style (C) and delete B
	updatedSkill := `| Code | Creative Style / Engine | Smart Best-Fit Engine Remark | Reference to Read |
| :---: | :--- | :--- | :--- |
| **R1–R12** | **Reels / Shorts (9:16)** (` + "`R1`" + ` 2D Sitcom, ` + "`R12`" + ` Podcast Clips) | Remotion ($0) | ref |
| **Y10** | **YouTube Long (16:9)** (**` + "`Y10`" + ` History & Real 3D Map Doc**) | MapLibre ($0) | ref |
`
	updatedVoice := `# Khmer Voiceover

### Mandatory Genre-Matched Voice Style Directions (Pick the Exact Match)

- **A. History & Documentary (` + "`Y10`" + `):**
  > Dignified native Cambodian documentary voice.

- **C. Tech Explainer (` + "`R12`" + `):**
  > Crisp energetic Phnom Penh tech mentor voice.
`
	if err := os.WriteFile(skillPath, []byte(updatedSkill), 0o644); err != nil {
		t.Fatalf("write updated skill: %v", err)
	}
	if err := os.WriteFile(voicePath, []byte(updatedVoice), 0o644); err != nil {
		t.Fatalf("write updated voice: %v", err)
	}

	cat2 := LoadSkillCatalog(tmpRoot)
	if len(cat2.VideoStyles) != 3 {
		t.Fatalf("expected 3 video styles after add/delete, got %d: %+v", len(cat2.VideoStyles), cat2.VideoStyles)
	}
	foundR12 := false
	for _, s := range cat2.VideoStyles {
		if s.Code == "R2" {
			t.Fatalf("expected deleted R2 to be gone, still present")
		}
		if s.Code == "R12" && s.Name == "Podcast Clips" && s.Category == "reels" {
			foundR12 = true
		}
	}
	if !foundR12 {
		t.Fatalf("expected newly added R12 Podcast Clips, got %+v", cat2.VideoStyles)
	}

	if len(cat2.VoiceStyles) != 2 {
		t.Fatalf("expected 2 voice styles after add/delete, got %d: %+v", len(cat2.VoiceStyles), cat2.VoiceStyles)
	}
	foundC := false
	for _, v := range cat2.VoiceStyles {
		if v.Name == "B. Casual Comedy (R1)" {
			t.Fatalf("expected deleted voice style B to be gone")
		}
		if v.Prompt == "Crisp energetic Phnom Penh tech mentor voice." {
			foundC = true
		}
	}
	if !foundC {
		t.Fatalf("expected newly added voice style C, got %+v", cat2.VoiceStyles)
	}
}

func TestLoadRealRepoSkillCatalog(t *testing.T) {
	// Verify the actual repo skill files parse cleanly
	repoRoot := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(repoRoot, "skills", "khmer-video", "SKILL.md")); err != nil {
		t.Skip("real repo SKILL.md not present at relative path")
	}
	cat := LoadSkillCatalog(repoRoot)
	if len(cat.VideoStyles) < 30 {
		t.Fatalf("expected >= 30 real video styles from SKILL.md, got %d", len(cat.VideoStyles))
	}
	foundR12 := false
	for _, s := range cat.VideoStyles {
		if s.Code == "R12" && s.ID == "khmer-3d-explainer-shorts" {
			foundR12 = true
		}
	}
	if !foundR12 {
		t.Fatalf("expected R12 (khmer-3d-explainer-shorts) in real SKILL.md catalog, got %+v", cat.VideoStyles)
	}
	if len(cat.VoiceStyles) < 3 {
		t.Fatalf("expected >= 3 real voice styles from khmer-voice-and-script.md, got %d", len(cat.VoiceStyles))
	}
	t.Logf("Parsed %d video styles (including R12) & %d voice styles live from Skill", len(cat.VideoStyles), len(cat.VoiceStyles))
}
