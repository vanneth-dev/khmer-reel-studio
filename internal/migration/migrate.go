package migration

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

type Receipt struct {
	MigratedAt        string   `json:"migratedAt"`
	CopiedAudioFiles  int      `json:"copiedAudioFiles"`
	DetectedLegacyDB  bool     `json:"detectedLegacyDb"`
	DetectedLegacyEnv bool     `json:"detectedLegacyEnv"`
	Notes             []string `json:"notes,omitempty"`
}

func RunSafeMigration(studioRoot string) Receipt {
	receiptPath := filepath.Join(studioRoot, "studio", ".migration-v1.json")
	if raw, err := os.ReadFile(receiptPath); err == nil {
		var existing Receipt
		if json.Unmarshal(raw, &existing) == nil && existing.MigratedAt != "" {
			return existing
		}
	}

	receipt := Receipt{
		MigratedAt: time.Now().UTC().Format(time.RFC3339),
	}

	studioDir := filepath.Join(studioRoot, "studio")
	_ = os.MkdirAll(filepath.Join(studioDir, "audio"), 0o755)
	_ = os.MkdirAll(filepath.Join(studioDir, "projects"), 0o755)
	_ = os.MkdirAll(filepath.Join(studioDir, "backups"), 0o755)

	if _, err := os.Stat(filepath.Join(studioDir, "studio.db")); err == nil {
		receipt.DetectedLegacyDB = true
		receipt.Notes = append(receipt.Notes, "Preserved existing studio/studio.db")
	}
	if _, err := os.Stat(filepath.Join(studioRoot, ".env")); err == nil {
		receipt.DetectedLegacyEnv = true
		receipt.Notes = append(receipt.Notes, "Preserved legacy .env settings")
	}

	legacyAudioDir := filepath.Join(studioRoot, "audio")
	targetAudioDir := filepath.Join(studioDir, "audio")
	if entries, err := os.ReadDir(legacyAudioDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			src := filepath.Join(legacyAudioDir, entry.Name())
			dst := filepath.Join(targetAudioDir, entry.Name())
			if _, statErr := os.Stat(dst); os.IsNotExist(statErr) {
				if copyFileIfMissing(src, dst) == nil {
					receipt.CopiedAudioFiles++
				}
			}
		}
		if receipt.CopiedAudioFiles > 0 {
			receipt.Notes = append(receipt.Notes, "Migrated legacy audio files into studio/audio")
		}
	}

	if data, err := json.MarshalIndent(receipt, "", "  "); err == nil {
		_ = os.WriteFile(receiptPath, data, 0o644)
	}
	if receipt.CopiedAudioFiles > 0 || receipt.DetectedLegacyDB {
		log.Printf("Studio migration check complete: preserved existing user data (copied %d legacy audio files)", receipt.CopiedAudioFiles)
	}
	return receipt
}

func copyFileIfMissing(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
