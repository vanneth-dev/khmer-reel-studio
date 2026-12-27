package migration

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFreshInstallMigration(t *testing.T) {
	root := t.TempDir()

	res := RunSafeMigration(root)
	if res.DetectedLegacyDB {
		t.Fatalf("expected DetectedLegacyDB=false on empty fresh install, got true")
	}
	if res.CopiedAudioFiles != 0 {
		t.Fatalf("expected 0 audio files copied on fresh install, got %d", res.CopiedAudioFiles)
	}
	receipt := filepath.Join(root, "studio", ".migration-v1.json")
	if _, err := os.Stat(receipt); err != nil {
		t.Fatalf("expected migration receipt at %s: %v", receipt, err)
	}
}

func TestOldVersionUpgradePreservesData(t *testing.T) {
	root := t.TempDir()

	legacyAudioDir := filepath.Join(root, "audio")
	if err := os.MkdirAll(legacyAudioDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyAudioDir, "legacy-voice.mp3"), []byte("mp3-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("TZ=Asia/Phnom_Penh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "memory.json"), []byte(`{"learnedRules":["keep-me"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "studio"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "studio", "studio.db"), []byte("sqlite-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := RunSafeMigration(root)
	if !res.DetectedLegacyDB || !res.DetectedLegacyEnv || res.CopiedAudioFiles != 1 {
		t.Fatalf("expected legacy db/env detected and 1 audio file copied, got %+v", res)
	}

	copied := filepath.Join(root, "studio", "audio", "legacy-voice.mp3")
	got, err := os.ReadFile(copied)
	if err != nil || string(got) != "mp3-data" {
		t.Fatalf("expected copied legacy audio at %s, err=%v", copied, err)
	}
	if _, err := os.Stat(filepath.Join(legacyAudioDir, "legacy-voice.mp3")); err != nil {
		t.Fatalf("legacy audio file should be preserved, not deleted")
	}
	if _, err := os.Stat(filepath.Join(root, ".env")); err != nil {
		t.Fatalf(".env must be preserved")
	}
	if _, err := os.Stat(filepath.Join(root, "memory.json")); err != nil {
		t.Fatalf("memory.json must be preserved")
	}
	if _, err := os.Stat(filepath.Join(root, "studio", "studio.db")); err != nil {
		t.Fatalf("studio.db must be preserved")
	}

	second := RunSafeMigration(root)
	if second.MigratedAt != res.MigratedAt {
		t.Fatalf("expected idempotent second run to return existing receipt")
	}
}
