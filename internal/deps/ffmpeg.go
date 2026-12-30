package deps

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func LocalBinDir(studioRoot string) string {
	return filepath.Join(studioRoot, "studio", "bin")
}

func FindFFmpeg(studioRoot string) string {
	binName := "ffmpeg"
	if runtime.GOOS == "windows" {
		binName = "ffmpeg.exe"
	}
	localCandidate := filepath.Join(LocalBinDir(studioRoot), binName)
	if info, err := os.Stat(localCandidate); err == nil && !info.IsDir() {
		return localCandidate
	}
	kitCandidate := filepath.Join(studioRoot, "studio", "cartoon-shorts-kit", ".bin", binName)
	if info, err := os.Stat(kitCandidate); err == nil && !info.IsDir() {
		return kitCandidate
	}
	if p, err := exec.LookPath(binName); err == nil {
		return p
	}
	extras := []string{"/opt/homebrew/bin/ffmpeg", "/usr/local/bin/ffmpeg", "/usr/bin/ffmpeg"}
	if runtime.GOOS == "windows" {
		extras = []string{
			`C:\ffmpeg\bin\ffmpeg.exe`,
			`C:\Program Files\ffmpeg\bin\ffmpeg.exe`,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Links", "ffmpeg.exe"),
		}
	}
	for _, extra := range extras {
		if extra != "" {
			if info, err := os.Stat(extra); err == nil && !info.IsDir() {
				return extra
			}
		}
	}
	return ""
}

func EnsurePathIncludesLocalBin(studioRoot string) {
	binDir := LocalBinDir(studioRoot)
	_ = os.MkdirAll(binDir, 0o755)
	cur := os.Getenv("PATH")
	if !strings.Contains(cur, binDir) {
		_ = os.Setenv("PATH", binDir+string(os.PathListSeparator)+cur)
	}
}

func InstallFFmpeg(ctx context.Context, studioRoot string) (string, error) {
	if existing := FindFFmpeg(studioRoot); existing != "" {
		EnsurePathIncludesLocalBin(studioRoot)
		return existing, nil
	}

	binDir := LocalBinDir(studioRoot)
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return "", err
	}

	if runtime.GOOS == "darwin" {
		if brewPath, err := exec.LookPath("brew"); err == nil {
			cmd := exec.CommandContext(ctx, brewPath, "install", "ffmpeg")
			if out, bErr := cmd.CombinedOutput(); bErr == nil {
				if found := FindFFmpeg(studioRoot); found != "" {
					return found, nil
				}
			} else {
				_ = out
			}
		}
	}

	downloadURL, err := staticFFmpegURL()
	if err != nil {
		return "", err
	}

	tmpDir, err := os.MkdirTemp("", "krs-ffmpeg-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	archivePath := filepath.Join(tmpDir, "ffmpeg.zip")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Khmer-Reel-Studio-Installer/1.0")
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not download FFmpeg: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("FFmpeg download returned HTTP %d", resp.StatusCode)
	}

	outFile, err := os.Create(archivePath)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(outFile, resp.Body); err != nil {
		outFile.Close()
		return "", err
	}
	outFile.Close()

	binName := "ffmpeg"
	probeName := "ffprobe"
	if runtime.GOOS == "windows" {
		binName = "ffmpeg.exe"
		probeName = "ffprobe.exe"
	}
	destPath := filepath.Join(binDir, binName)
	if err := extractSingleBinaryFromZip(archivePath, binName, destPath); err != nil {
		return "", err
	}
	_ = os.Chmod(destPath, 0o755)
	// Also extract ffprobe if present in the same archive (required by qa_video.py / verify_sync.py).
	probeDest := filepath.Join(binDir, probeName)
	if pErr := extractSingleBinaryFromZip(archivePath, probeName, probeDest); pErr == nil {
		_ = os.Chmod(probeDest, 0o755)
	}
	EnsurePathIncludesLocalBin(studioRoot)
	return destPath, nil
}

func staticFFmpegURL() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "https://evermeet.cx/ffmpeg/getrelease/zip", nil
	case "windows":
		return "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip", nil
	default:
		return "", errors.New("automatic FFmpeg download is available on macOS and Windows; on Linux install via your package manager (e.g. apt install ffmpeg)")
	}
}

func extractSingleBinaryFromZip(zipPath, targetName, destPath string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	lowerTarget := strings.ToLower(targetName)
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if strings.ToLower(filepath.Base(f.Name)) == lowerTarget {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(out, rc)
			out.Close()
			return copyErr
		}
	}
	return fmt.Errorf("could not locate %s inside downloaded archive", targetName)
}
