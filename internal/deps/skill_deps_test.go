package deps

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func writeFakePythonScript(t *testing.T, path, version string, hasPkgs bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	pkgCmd := "exit 1"
	if hasPkgs {
		pkgCmd = `echo "numpy 2.1.0, Pillow 11.0.0"; exit 0`
	}
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then\n  echo \"Python " + version + "\"\n  exit 0\nfi\n" + pkgCmd + "\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestFindPythonForStudioPrefersInterpreterWithPackages(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub test runs on Unix")
	}

	tmp := t.TempDir()
	noPkgPy := filepath.Join(tmp, "bin-a", "python3")
	withPkgPy := filepath.Join(tmp, "bin-b", "python3")
	writeFakePythonScript(t, noPkgPy, "3.15.0", false)
	writeFakePythonScript(t, withPkgPy, "3.12.9", true)

	// 1. First candidate lacks packages, second has packages -> picks second
	gotPath, gotVer, ready, detail := probePythonCandidates([]string{noPkgPy, withPkgPy})
	if gotPath != withPkgPy || gotVer != "3.12.9" || !ready || !strings.Contains(detail, "numpy") {
		t.Fatalf("expected second python with packages, got path=%q ver=%q ready=%v detail=%q", gotPath, gotVer, ready, detail)
	}

	// 2. None has packages -> falls back to first valid Python 3
	gotPath2, gotVer2, ready2, _ := probePythonCandidates([]string{noPkgPy})
	if gotPath2 != noPkgPy || gotVer2 != "3.15.0" || ready2 {
		t.Fatalf("expected fallback to first python without packages, got path=%q ver=%q ready=%v", gotPath2, gotVer2, ready2)
	}

	// 3. FindPythonForStudio checks <studioRoot>/.venv/bin/python3 first
	studioRoot := filepath.Join(tmp, "studio")
	venvPy := filepath.Join(studioRoot, ".venv", "bin", "python3")
	writeFakePythonScript(t, venvPy, "3.11.8", true)
	t.Setenv("PATH", filepath.Dir(noPkgPy)+string(os.PathListSeparator)+filepath.Dir(withPkgPy))

	p3, v3, ready3, _ := FindPythonForStudio(studioRoot)
	if p3 != venvPy || v3 != "3.11.8" || !ready3 {
		t.Fatalf("expected .venv python to win, got path=%q ver=%q ready=%v", p3, v3, ready3)
	}
}
