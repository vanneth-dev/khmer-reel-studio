package deps

import (
	"testing"
)

func TestCheckSkillDependencies(t *testing.T) {
	studioRoot := t.TempDir()
	items := CheckSkillDependencies(studioRoot, "")
	if len(items) != 7 {
		t.Fatalf("expected 7 skill dependencies, got %d", len(items))
	}

	seen := map[string]bool{}
	reqCount := 0
	recCount := 0
	for _, it := range items {
		if it.ID == "" || it.Name == "" || it.NameKm == "" {
			t.Errorf("dependency missing metadata: %+v", it)
		}
		if seen[it.ID] {
			t.Errorf("duplicate dependency id: %s", it.ID)
		}
		seen[it.ID] = true
		switch it.Category {
		case "required":
			reqCount++
		case "recommended":
			recCount++
		default:
			t.Errorf("unexpected category %q for %s", it.Category, it.ID)
		}
	}

	if reqCount != 5 || recCount != 2 {
		t.Fatalf("expected 5 required and 2 recommended deps, got %d required and %d recommended", reqCount, recCount)
	}
}
