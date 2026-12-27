package updater

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupAndAutoRollback(t *testing.T) {
	root := t.TempDir()
	studioDir := filepath.Join(root, "studio")
	if err := os.MkdirAll(filepath.Join(studioDir, "gemini-auth"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(studioDir, "studio.db"), []byte("db-v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "memory.json"), []byte(`{"version":"v1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(studioDir, "gemini-auth", "state.json"), []byte(`{"ok":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	zipPath, err := BackupStudioData(root)
	if err != nil {
		t.Fatalf("BackupStudioData failed: %v", err)
	}
	if _, err := os.Stat(zipPath); err != nil {
		t.Fatalf("expected backup zip at %s: %v", zipPath, err)
	}

	binPath := filepath.Join(root, "khmer-reel-studio")
	oldBinPath := binPath + ".old"
	if err := os.WriteFile(binPath, []byte("broken-v2-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldBinPath, []byte("good-v1-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "memory.json"), []byte(`{"corrupted":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writePendingUpdate(root, PendingUpdateState{
		PreviousVersion:  "v1.0.0",
		NewVersion:       "v1.1.0",
		BackupZip:        zipPath,
		BinaryPath:       binPath,
		BinaryBackupPath: oldBinPath,
		Attempts:         1,
	}); err != nil {
		t.Fatal(err)
	}

	rolledBack, msg := VerifyPostUpdateOrRollback(root)
	if !rolledBack {
		t.Fatalf("expected rollback=true, got false (%s)", msg)
	}

	gotBin, err := os.ReadFile(binPath)
	if err != nil || string(gotBin) != "good-v1-binary" {
		t.Fatalf("expected restored v1 binary, got %q (err=%v)", string(gotBin), err)
	}
	gotMem, err := os.ReadFile(filepath.Join(root, "memory.json"))
	if err != nil || string(gotMem) != `{"version":"v1"}` {
		t.Fatalf("expected restored memory.json, got %q (err=%v)", string(gotMem), err)
	}
}
