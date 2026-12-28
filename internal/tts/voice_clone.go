package tts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/procutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type VoiceCloneRefItem struct {
	Name        string  `json:"name"`
	Label       string  `json:"label"`
	SizeBytes   int64   `json:"sizeBytes"`
	DurationSec float64 `json:"durationSec"`
}

type VoiceCloneStatus struct {
	OK          bool                `json:"ok"`
	Installed   bool                `json:"installed"`
	PythonPath  string              `json:"pythonPath,omitempty"`
	SeedVCDir   string              `json:"seedVcDir,omitempty"`
	RefsDir     string              `json:"refsDir"`
	References  []VoiceCloneRefItem `json:"references"`
	InstallHint string              `json:"installHint"`
}

func seedVCRefsDir(studioRoot string) string {
	return filepath.Join(studioRoot, "studio", "voice-refs")
}

func findSeedVCPaths(studioRoot string) (pyBin, scriptPath, seedDir string, ok bool) {
	absRoot, err := filepath.Abs(studioRoot)
	if err != nil {
		absRoot = studioRoot
	}
	seedDir = filepath.Join(absRoot, "tools", "seed-vc")
	scriptPath = filepath.Join(seedDir, "inference.py")
	if info, err := os.Stat(scriptPath); err != nil || info.IsDir() {
		return "", "", "", false
	}

	candidates := []string{
		filepath.Join(absRoot, ".venv-vc", "bin", "python"),
		filepath.Join(absRoot, ".venv-vc", "bin", "python3"),
		filepath.Join(absRoot, ".venv-vc", "Scripts", "python.exe"),
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c, scriptPath, seedDir, true
		}
	}
	return "", "", "", false
}

func listVoiceCloneRefs(studioRoot string) []VoiceCloneRefItem {
	refsDir := seedVCRefsDir(studioRoot)
	entries, err := os.ReadDir(refsDir)
	if err != nil {
		return []VoiceCloneRefItem{}
	}
	out := make([]VoiceCloneRefItem, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".wav" && ext != ".mp3" && ext != ".m4a" && ext != ".ogg" && ext != ".flac" {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		dur := 0.0
		if ext == ".wav" {
			if d, dErr := readWAVDuration(filepath.Join(refsDir, e.Name())); dErr == nil {
				dur = d
			}
		}
		label := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		out = append(out, VoiceCloneRefItem{
			Name:        e.Name(),
			Label:       label,
			SizeBytes:   info.Size(),
			DurationSec: dur,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func (h *Handler) buildVoiceCloneStatus() VoiceCloneStatus {
	pyBin, _, seedDir, installed := findSeedVCPaths(h.cfg.StudioRoot)
	hint := "bash scripts/install-voice-helper.sh"
	if runtime.GOOS == "windows" {
		hint = `.\scripts\install-voice-helper.ps1`
	}
	return VoiceCloneStatus{
		OK:          true,
		Installed:   installed,
		PythonPath:  pyBin,
		SeedVCDir:   seedDir,
		RefsDir:     seedVCRefsDir(h.cfg.StudioRoot),
		References:  listVoiceCloneRefs(h.cfg.StudioRoot),
		InstallHint: hint,
	}
}

func (h *Handler) handleVoiceCloneStatus(w http.ResponseWriter, r *http.Request) {
	httpjson.Write(w, http.StatusOK, h.buildVoiceCloneStatus())
}

func (h *Handler) handleVoiceCloneUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid multipart upload: "+err.Error())
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Reference audio file is required.")
		return
	}
	defer file.Close()

	rawName := strings.TrimSpace(r.FormValue("name"))
	if rawName == "" && header != nil {
		rawName = strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	}
	safeName := SanitizeBaseName(rawName)
	if safeName == "" {
		safeName = "khmer_human_ref"
	}

	ext := ".wav"
	if header != nil {
		if e := strings.ToLower(filepath.Ext(header.Filename)); e != "" {
			ext = e
		}
	}
	tmpIn, err := os.CreateTemp("", "vc-ref-*"+ext)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	tmpInPath := tmpIn.Name()
	defer os.Remove(tmpInPath)
	if _, err := io.Copy(tmpIn, io.LimitReader(file, 25<<20)); err != nil {
		tmpIn.Close()
		httpjson.Error(w, http.StatusInternalServerError, "Failed to read upload: "+err.Error())
		return
	}
	tmpIn.Close()

	refsDir := seedVCRefsDir(h.cfg.StudioRoot)
	if err := os.MkdirAll(refsDir, 0o755); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	targetName := safeName + ".wav"
	targetPath := filepath.Join(refsDir, targetName)

	ff := deps.FindFFmpeg(h.cfg.StudioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	// Normalize reference voice to clean 22.05kHz mono WAV (capped to 20s for optimal Seed-VC speed & stability).
	cmd := procutil.HideWindow(exec.CommandContext(r.Context(), ff,
		"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-i", tmpInPath,
		"-t", "20",
		"-af", "highpass=f=70,loudnorm=I=-16:TP=-1.5:LRA=11",
		"-ar", "22050", "-ac", "1", "-c:a", "pcm_s16le",
		targetPath,
	))
	if out, err := cmd.CombinedOutput(); err != nil {
		httpjson.Error(w, http.StatusBadRequest, fmt.Sprintf("Failed to process reference audio: %v (%s)", err, strings.TrimSpace(string(out))))
		return
	}

	status := h.buildVoiceCloneStatus()
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":       true,
		"uploaded": targetName,
		"status":   status,
	})
}

func (h *Handler) handleVoiceCloneDelete(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.TrimSpace(r.PathValue("name")))
	if name == "" || name == "." || name == "/" || strings.Contains(name, "..") {
		httpjson.Error(w, http.StatusBadRequest, "Invalid reference filename.")
		return
	}
	target := filepath.Join(seedVCRefsDir(h.cfg.StudioRoot), name)
	if err := os.Remove(target); err != nil {
		httpjson.Error(w, http.StatusNotFound, "Reference voice not found.")
		return
	}
	httpjson.Write(w, http.StatusOK, h.buildVoiceCloneStatus())
}

// applySeedVCConversion converts a synthesized WAV file into a real human speaker's
// timbre using local Plachtaa/seed-vc while preserving Khmer pronunciation and timing.
func (h *Handler) applySeedVCConversion(ctx context.Context, wavPath, refName string, steps int) error {
	refName = filepath.Base(strings.TrimSpace(refName))
	if refName == "" || refName == "." || refName == "/" {
		return errors.New("voice clone reference name is required")
	}

	pyBin, scriptPath, seedDir, ok := findSeedVCPaths(h.cfg.StudioRoot)
	if !ok {
		return errors.New("Seed-VC helper is not installed yet (run scripts/install-voice-helper.sh or scripts/install-voice-helper.ps1)")
	}

	refPath, err := filepath.Abs(filepath.Join(seedVCRefsDir(h.cfg.StudioRoot), refName))
	if err != nil {
		return err
	}
	if _, err := os.Stat(refPath); err != nil {
		return fmt.Errorf("reference voice %q not found in studio/voice-refs", refName)
	}

	absWavPath, err := filepath.Abs(wavPath)
	if err != nil {
		return err
	}

	if steps <= 0 {
		steps = 25
	}
	if steps < 10 {
		steps = 10
	}
	if steps > 50 {
		steps = 50
	}

	tmpOutDir, err := os.MkdirTemp("", "seed-vc-out-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpOutDir)

	args := []string{
		scriptPath,
		"--source", absWavPath,
		"--target", refPath,
		"--output", tmpOutDir,
		"--diffusion-steps", strconv.Itoa(steps),
		"--inference-cfg-rate", "0.7",
		"--f0-condition", "False",
		"--fp16", "False",
	}

	cmd := procutil.HideWindow(exec.CommandContext(ctx, pyBin, args...))
	cmd.Dir = seedDir
	cmd.Env = append(os.Environ(),
		"PYTORCH_ENABLE_MPS_FALLBACK=1",
		"HF_HUB_DISABLE_PROGRESS_BARS=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		return fmt.Errorf("Seed-VC conversion failed: %v (%s)", err, msg)
	}

	entries, err := os.ReadDir(tmpOutDir)
	if err != nil {
		return err
	}
	var convertedPath string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".wav") {
			convertedPath = filepath.Join(tmpOutDir, e.Name())
			break
		}
	}
	if convertedPath == "" {
		return errors.New("Seed-VC finished without producing a converted WAV file")
	}

	// Normalize converted WAV back to 24kHz mono studio loudness and replace wavPath cleanly.
	tmpNorm := absWavPath + ".vc.wav"
	defer os.Remove(tmpNorm)
	ff := deps.FindFFmpeg(h.cfg.StudioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, ff,
		"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-i", convertedPath,
		"-af", "highpass=f=70,alimiter=limit=0.95:attack=5:release=50",
		"-ar", "24000", "-ac", "1", "-c:a", "pcm_s16le",
		tmpNorm,
	))
	if ffOut, err := ffCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg normalize after Seed-VC failed: %v (%s)", err, strings.TrimSpace(string(ffOut)))
	}
	return os.Rename(tmpNorm, absWavPath)
}
