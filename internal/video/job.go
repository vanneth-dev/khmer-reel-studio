package video

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/procutil"
	"khmer-reel-studio/go/internal/tts"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type VideoGenRequest struct {
	VoiceStyle         string `json:"voiceStyle"`
	Topic              string `json:"topic"`
	Script             string `json:"script"`
	SourceBaseName     string `json:"sourceBaseName"`
	Format             string `json:"format"`
	Duration           string `json:"duration"`
	VisualStyle        string `json:"visualStyle"`
	Theme              string `json:"theme"`
	Voice              string `json:"voice"`
	Model              string `json:"model"`
	Agent              string `json:"agent"`
	AgentModel         string `json:"agentModel,omitempty"`
	AgentEffort        string `json:"agentEffort,omitempty"`
	ProjectName        string `json:"projectName"`
	UseWebAuth         bool   `json:"useWebAuth"`
	DisableWebFallback bool   `json:"disableWebFallback,omitempty"`
	GeminiAccountID    string `json:"geminiAccountId"`
}

type VideoJob struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Agent      string `json:"agent"`
	ProjectDir string `json:"projectDir"`
	VideoFile  string `json:"videoFile,omitempty"`
	Log        string `json:"log"`
	Error      string `json:"error,omitempty"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt,omitempty"`

	cancel context.CancelFunc
}

type VideoJobManager struct {
	mu   sync.RWMutex
	jobs map[string]*VideoJob
}

func NewJobManager() *VideoJobManager {
	return &VideoJobManager{jobs: make(map[string]*VideoJob)}
}

func (m *VideoJobManager) Get(id string) (*VideoJob, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	j, ok := m.jobs[id]
	if !ok {
		return nil, false
	}
	cp := *j
	cp.cancel = nil
	return &cp, true
}

func (m *VideoJobManager) CancelJob(id string) bool {
	m.mu.Lock()
	j, ok := m.jobs[id]
	var fn context.CancelFunc
	if ok && j.Status == "running" {
		fn = j.cancel
		j.Status = "canceled"
		j.FinishedAt = time.Now().Format("15:04:05")
	}
	m.mu.Unlock()
	if fn != nil {
		fn()
		return true
	}
	return false
}

type cappedLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	max int
	cb  func(string)
}

func (c *cappedLogBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	c.buf.Write(p)
	if c.buf.Len() > c.max {
		b := c.buf.Bytes()
		c.buf.Reset()
		c.buf.Write(b[len(b)-c.max:])
	}
	snap := c.buf.String()
	c.mu.Unlock()
	if c.cb != nil {
		c.cb(snap)
	}
	return len(p), nil
}

func newJobID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (h *Handler) StartJob(req VideoGenRequest) (*VideoJob, error) {
	reqAgent := strings.ToLower(strings.TrimSpace(req.Agent))
	useWeb := req.UseWebAuth || reqAgent == "gemini-web" || reqAgent == "none" || (reqAgent == "" && strings.TrimSpace(req.GeminiAccountID) != "")
	var chosen config.LocalAgent
	var webAccountID string
	var webAccountLabel string

	if useWeb {
		if h.geminiAuth == nil {
			return nil, fmt.Errorf("Gemini Web Session manager is not initialized")
		}
		if h.geminiAuth.FindObscura() == "" && h.geminiAuth.FindBrowser() == "" {
			return nil, fmt.Errorf("no Obscura or Chrome/Chromium browser found — install Obscura or Google Chrome")
		}
		acc, err := h.geminiAuth.ResolveHealthyAccount(req.GeminiAccountID)
		if err != nil {
			return nil, err
		}
		webAccountID = acc.ID
		webAccountLabel = acc.Label
		if acc.Email != "" {
			webAccountLabel = fmt.Sprintf("%s (%s)", acc.Label, acc.Email)
		}
		chosen = config.LocalAgent{
			ID:    "gemini-web",
			Label: "Gemini Web Session",
		}
	} else {
		queue, err := memory.ResolveLocalAgentQueue(h.cfg, reqAgent)
		if err == nil {
			for _, a := range queue {
				if a.SupportsVideo {
					chosen = a
					break
				}
			}
		}
		// Auto-fallback to connected Gemini Web Session when no local CLI agent is installed
		if chosen.ID == "" && !req.DisableWebFallback && h.geminiAuth != nil && (h.geminiAuth.FindObscura() != "" || h.geminiAuth.FindBrowser() != "") {
			if acc, webErr := h.geminiAuth.ResolveHealthyAccount(req.GeminiAccountID); webErr == nil && acc != nil {
				useWeb = true
				webAccountID = acc.ID
				webAccountLabel = acc.Label
				if acc.Email != "" {
					webAccountLabel = fmt.Sprintf("%s (%s)", acc.Label, acc.Email)
				}
				chosen = config.LocalAgent{
					ID:    "gemini-web",
					Label: "Gemini Web Session",
				}
			}
		}
		if chosen.ID == "" {
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("no local agentic CLI installed on this PC — connect one in Settings or use Gemini Web Session")
		}
	}

	parent, slug := resolveProjectParentAndSlug(h.cfg.VideoOutputDir, req)
	projectDir := filepath.Join(h.cfg.VideoOutputDir, parent, slug)
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create project folder: %w", err)
	}

	audioDir := filepath.Join(projectDir, "public", "audio")
	assetsDir := filepath.Join(projectDir, "assets")
	outputDir := filepath.Join(projectDir, "output")
	_ = os.MkdirAll(audioDir, 0o755)
	_ = os.MkdirAll(assetsDir, 0o755)
	_ = os.MkdirAll(outputDir, 0o755)

	hasVoiceover := false
	if base := tts.SanitizeBaseName(req.SourceBaseName); base != "" {
		mp3Src := filepath.Join(h.cfg.OutputDir, base, base+".mp3")
		if _, err := os.Stat(mp3Src); err != nil {
			mp3Src = filepath.Join(h.cfg.OutputDir, base+".mp3")
		}
		if copyFileSimple(mp3Src, filepath.Join(audioDir, "voiceover.mp3")) == nil {
			hasVoiceover = true
		}
		srtSrc := filepath.Join(h.cfg.OutputDir, base, base+".srt")
		if _, err := os.Stat(srtSrc); err != nil {
			srtSrc = filepath.Join(h.cfg.OutputDir, base+".srt")
		}
		_ = copyFileSimple(srtSrc, filepath.Join(assetsDir, "captions.srt"))
	}

	if strings.TrimSpace(req.Script) != "" {
		_ = os.WriteFile(filepath.Join(assetsDir, "script.txt"), []byte(strings.TrimSpace(req.Script)+"\n"), 0o644)
	}

	startMsg := fmt.Sprintf("Starting full video generation via local agent [%s] in %s...\n", chosen.ID, projectDir)
	if useWeb {
		startMsg = fmt.Sprintf("Starting direct Gemini Web Session job [%s] (No CLI · No API Key) in %s...\n", webAccountLabel, projectDir)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Minute)
	job := &VideoJob{
		ID:         newJobID(),
		Status:     "running",
		Agent:      chosen.ID,
		ProjectDir: projectDir,
		Log:        startMsg,
		StartedAt:  time.Now().Format("15:04:05"),
		cancel:     cancel,
	}

	h.jobs.mu.Lock()
	h.jobs.jobs[job.ID] = job
	h.jobs.mu.Unlock()

	if useWeb {
		go h.runGeminiWebVideoJob(ctx, job, req, webAccountID, projectDir, slug, hasVoiceover)
	} else {
		prompt := buildFullVideoPrompt(req, projectDir, hasVoiceover)
		prompt += fmt.Sprintf("Studio root: %q. Use skills/khmer-video and .video-template under that root.\n", h.cfg.StudioRoot)
		go h.runVideoJobProcess(ctx, job, chosen, req.AgentModel, req.AgentEffort, projectDir, prompt)
	}

	cp := *job
	cp.cancel = nil
	return &cp, nil
}

type geminiVideoPackage struct {
	Title       string `json:"title"`
	EnglishSlug string `json:"englishSlug"`
	Script      string `json:"script"`
	Scenes      []struct {
		Heading      string  `json:"heading"`
		Caption      string  `json:"caption"`
		VisualPrompt string  `json:"visualPrompt"`
		DurationSec  float64 `json:"durationSec"`
	} `json:"scenes"`
	Post string `json:"post"`
}

func extractJSONObject(raw string) string {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		return raw[start : end+1]
	}
	return ""
}

func appendLineToFile(path, line string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}

func (h *Handler) appendStudioErrorLog(jobID, projectDir, errMsg string) {
	if strings.TrimSpace(errMsg) == "" {
		return
	}
	logPath := filepath.Join(h.cfg.StudioRoot, "studio", "logs", "error.log")
	entry := fmt.Sprintf("%s [video-job:%s] dir=%s error=%s\n",
		time.Now().Format(time.RFC3339),
		jobID,
		projectDir,
		strings.ReplaceAll(strings.TrimSpace(errMsg), "\n", " | "),
	)
	appendLineToFile(logPath, entry)
}

func (h *Handler) appendJobLog(jobID, line string) {
	formatted := fmt.Sprintf("[%s] %s\n", time.Now().Format("15:04:05"), line)
	var projectDir string
	h.jobs.mu.Lock()
	if j, ok := h.jobs.jobs[jobID]; ok {
		j.Log += formatted
		projectDir = j.ProjectDir
	}
	h.jobs.mu.Unlock()
	if projectDir != "" {
		appendLineToFile(filepath.Join(projectDir, "job.log"), formatted)
	}
}

func (h *Handler) runGeminiWebVideoJob(ctx context.Context, job *VideoJob, req VideoGenRequest, accountID, projectDir, slug string, hasVoiceover bool) {
	defer func() {
		if job.cancel != nil {
			job.cancel()
		}
	}()

	format := req.Format
	if format == "" {
		format = "9:16"
	}
	dur := req.Duration
	if dur == "" {
		dur = "45-60s"
	}
	style := req.VisualStyle
	if style == "" {
		style = "Khmer Reel"
	}

	var promptBuilder strings.Builder
	promptBuilder.WriteString("You are a Khmer video director. Return ONLY valid JSON (no markdown fences, no title header, no commentary).\n")
	promptBuilder.WriteString("STRICT LANGUAGE RULE: Use ONLY Khmer (Unicode U+1780-U+17FF) and English. NEVER include Lao, Thai, Burmese, or any other non-Khmer script anywhere in the title, script, captions, or post.\n")
	promptBuilder.WriteString(`Exact JSON schema: {"title":"Khmer title","englishSlug":"short-english-kebab-case-filename-from-topic","script":"Clean spoken Khmer narration script with zero stage directions or brackets","scenes":[{"heading":"Scene title","caption":"Short Khmer subtitle line","visualPrompt":"Detailed visual scene prompt","durationSec":6}],"post":"Ready-to-publish Khmer social media caption with hashtags"}` + "\n\n")
	promptBuilder.WriteString(fmt.Sprintf("Topic: %s\nStyle: %s\nFormat: %s\nTarget Duration: %s\n", req.Topic, style, format, dur))
	if strings.TrimSpace(req.Script) != "" {
		promptBuilder.WriteString("Use and polish this draft script:\n")
		promptBuilder.WriteString(strings.TrimSpace(req.Script))
		promptBuilder.WriteString("\n")
	}

	h.appendJobLog(job.ID, "Sending video brief to Gemini Pro Task session (Khmer & English only)...")
	reply, usedAcc, err := h.geminiAuth.AskGeminiWeb(ctx, accountID, promptBuilder.String())
	if err != nil {
		h.finishVideoJob(job.ID, "error", "", "Gemini Web Session failed: "+err.Error())
		return
	}
	accTag := usedAcc.Label
	if usedAcc.Email != "" {
		accTag = usedAcc.Email
	}
	h.appendJobLog(job.ID, fmt.Sprintf("Received response from Gemini Tasks session (%s) — %d chars.", accTag, len(reply)))

	var pkg geminiVideoPackage
	if jsonBlock := extractJSONObject(reply); jsonBlock != "" {
		_ = json.Unmarshal([]byte(jsonBlock), &pkg)
	}
	if strings.TrimSpace(pkg.Script) == "" {
		if strings.TrimSpace(req.Script) != "" {
			pkg.Script = strings.TrimSpace(req.Script)
		} else {
			pkg.Script = strings.TrimSpace(reply)
		}
	}
	if strings.TrimSpace(pkg.Title) == "" {
		pkg.Title = strings.TrimSpace(req.Topic)
	}
	if strings.TrimSpace(pkg.Post) == "" {
		pkg.Post = pkg.Title + "\n\n#KhmerReel #KhmerTech"
	}

	pkg.Title = stripDisallowedScripts(pkg.Title)
	pkg.Script = stripDisallowedScripts(pkg.Script)
	pkg.Post = stripDisallowedScripts(pkg.Post)
	for i := range pkg.Scenes {
		pkg.Scenes[i].Heading = stripDisallowedScripts(pkg.Scenes[i].Heading)
		pkg.Scenes[i].Caption = stripDisallowedScripts(pkg.Scenes[i].Caption)
	}

	if strings.TrimSpace(req.ProjectName) == "" && strings.TrimSpace(req.SourceBaseName) == "" {
		betterSlug := slugifyEnglishTopic(pkg.EnglishSlug)
		if betterSlug == "" && strings.HasPrefix(slug, "video_") {
			betterSlug = slugifyEnglishTopic(pkg.Title)
		}
		if betterSlug != "" && betterSlug != slug {
			newDir, newSlug := uniqueProjectDir(filepath.Dir(projectDir), betterSlug)
			if err := os.Rename(projectDir, newDir); err == nil {
				projectDir = newDir
				slug = newSlug
				h.jobs.mu.Lock()
				if j, ok := h.jobs.jobs[job.ID]; ok {
					j.ProjectDir = newDir
				}
				h.jobs.mu.Unlock()
				h.appendJobLog(job.ID, fmt.Sprintf("Named project & video from English topic: %s", slug))
			}
		}
	}

	assetsDir := filepath.Join(projectDir, "assets")
	outputDir := filepath.Join(projectDir, "output")
	audioDir := filepath.Join(projectDir, "public", "audio")

	_ = os.WriteFile(filepath.Join(assetsDir, "script.txt"), []byte(strings.TrimSpace(pkg.Script)+"\n"), 0o644)
	if sbBytes, mErr := json.MarshalIndent(pkg, "", "  "); mErr == nil {
		_ = os.WriteFile(filepath.Join(assetsDir, "storyboard.json"), sbBytes, 0o644)
	}
	_ = os.WriteFile(filepath.Join(outputDir, "post.txt"), []byte(strings.TrimSpace(pkg.Post)+"\n"), 0o644)
	h.appendJobLog(job.ID, "Saved assets/script.txt, assets/storyboard.json, and output/post.txt.")

	voiceoverPath := filepath.Join(audioDir, "voiceover.mp3")
	srtPath := filepath.Join(outputDir, "captions.srt")

	if !hasVoiceover {
		ttsVoice, ttsModel := config.DefaultVoiceModel(req.Voice, req.Model)
		ttsAttempts := []struct {
			model string
			voice string
		}{
			{model: ttsModel, voice: ttsVoice},
		}
		if ttsModel != "edge-neural-khmer" {
			ttsAttempts = append(ttsAttempts, struct {
				model string
				voice string
			}{model: "edge-neural-khmer", voice: "km-KH-PisethNeural"})
		}

		ttsURL := &url.URL{
			Scheme: "http",
			Host:   "127.0.0.1:" + h.cfg.Port,
			Path:   "/api/generate",
		}
		for idx, attempt := range ttsAttempts {
			if idx > 0 {
				h.appendJobLog(job.ID, fmt.Sprintf("Retrying Khmer voiceover with automatic backup %s (%s)...", attempt.model, attempt.voice))
			} else {
				h.appendJobLog(job.ID, fmt.Sprintf("Generating Khmer voiceover via %s (%s)...", attempt.model, attempt.voice))
			}
			ttsBody, _ := json.Marshal(map[string]any{
				"text":      pkg.Script,
				"model":     attempt.model,
				"voice":     attempt.voice,
				"style":     "",
				"speed":     1.0,
				"enableSfx": false,
				"filename":  slug,
			})
			httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ttsURL.String(), bytes.NewReader(ttsBody))
			httpReq.Header.Set("Content-Type", "application/json")
			resp, ttsErr := (&http.Client{Timeout: 3 * time.Minute}).Do(httpReq)
			if ttsErr != nil {
				h.appendJobLog(job.ID, "TTS request warning: "+ttsErr.Error())
				continue
			}
			rawTTS, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
			resp.Body.Close()
			var ttsRes struct {
				BaseName string `json:"baseName"`
				Mp3File  string `json:"mp3File"`
				SrtFile  string `json:"srtFile"`
				Error    string `json:"error"`
			}
			if json.Unmarshal(rawTTS, &ttsRes) == nil && ttsRes.Error == "" {
				base := tts.SanitizeBaseName(ttsRes.BaseName)
				if base == "" {
					base = slug
				}
				mp3Src := filepath.Join(h.cfg.OutputDir, base, base+".mp3")
				if _, sErr := os.Stat(mp3Src); sErr != nil {
					mp3Src = filepath.Join(h.cfg.OutputDir, base+".mp3")
				}
				if copyFileSimple(mp3Src, voiceoverPath) == nil {
					hasVoiceover = true
					h.appendJobLog(job.ID, "Voiceover staged at public/audio/voiceover.mp3.")
				}
				srtSrc := filepath.Join(h.cfg.OutputDir, base, base+".srt")
				if _, sErr := os.Stat(srtSrc); sErr != nil {
					srtSrc = filepath.Join(h.cfg.OutputDir, base+".srt")
				}
				if copyFileSimple(srtSrc, srtPath) == nil {
					_ = copyFileSimple(srtSrc, filepath.Join(assetsDir, "captions.srt"))
					h.appendJobLog(job.ID, "Subtitles staged at output/captions.srt.")
				}
				if hasVoiceover {
					break
				}
			} else if ttsRes.Error != "" {
				h.appendJobLog(job.ID, "TTS returned warning: "+ttsRes.Error)
			}
		}
	}

	mp4File := filepath.Join(outputDir, slug+".mp4")
	thumbFile := filepath.Join(outputDir, "thumbnail.png")
	ffmpegPath := deps.FindFFmpeg(h.cfg.StudioRoot)
	if ffmpegPath != "" && hasVoiceover {
		preferredBrowser := ""
		if h.geminiAuth != nil {
			preferredBrowser = h.geminiAuth.FindBrowser()
		}
		renderErr := renderSceneVideoWithBrowser(
			ctx,
			preferredBrowser,
			ffmpegPath,
			format,
			pkg,
			voiceoverPath,
			srtPath,
			mp4File,
			thumbFile,
			func(msg string) { h.appendJobLog(job.ID, msg) },
		)
		if renderErr == nil {
			h.appendJobLog(job.ID, "Rendered scene video with burned-in Khmer captions at "+mp4File)
		} else {
			h.appendJobLog(job.ID, "Scene renderer fallback ("+renderErr.Error()+") — using FFmpeg fallback...")
			size := "1080x1920"
			if format == "16:9" {
				size = "1920x1080"
			}
			_, hasSRT := os.Stat(srtPath)
			hasSubFilter := hasSRT == nil && ffmpegHasFilter(ffmpegPath, "subtitles")
			var ffArgs []string
			if hasSubFilter {
				escapedSRT := strings.ReplaceAll(srtPath, "\\", "\\\\")
				escapedSRT = strings.ReplaceAll(escapedSRT, ":", "\\:")
				escapedSRT = strings.ReplaceAll(escapedSRT, "'", "\\'")
				ffArgs = []string{
					"-y",
					"-f", "lavfi",
					"-i", fmt.Sprintf("color=c=#0F172A:s=%s:r=30", size),
					"-i", voiceoverPath,
					"-vf", fmt.Sprintf("subtitles='%s':force_style='FontName=Kantumruy Pro,FontSize=20,PrimaryColour=&H00FFFFFF,OutlineColour=&H00000000,Outline=2,Alignment=2,MarginV=80'", escapedSRT),
					"-c:v", "libx264",
					"-preset", "fast",
					"-pix_fmt", "yuv420p",
					"-c:a", "aac",
					"-b:a", "192k",
					"-shortest",
					mp4File,
				}
			} else {
				ffArgs = []string{
					"-y",
					"-f", "lavfi",
					"-i", fmt.Sprintf("color=c=#0F172A:s=%s:r=30", size),
					"-i", voiceoverPath,
					"-c:v", "libx264",
					"-preset", "fast",
					"-pix_fmt", "yuv420p",
					"-c:a", "aac",
					"-b:a", "192k",
					"-shortest",
					mp4File,
				}
			}
			ffOut, runErr := procutil.HideWindow(exec.CommandContext(ctx, ffmpegPath, ffArgs...)).CombinedOutput()
			if runErr != nil {
				h.appendJobLog(job.ID, "FFmpeg render warning: "+string(ffOut))
				mp4File = ""
			} else {
				h.appendJobLog(job.ID, "Rendered video at "+mp4File)
				_ = procutil.HideWindow(exec.CommandContext(ctx, ffmpegPath, "-y", "-i", mp4File, "-frames:v", "1", thumbFile)).Run()
			}
		}
	} else if !hasVoiceover {
		h.appendJobLog(job.ID, "Script, storyboard, and post.txt are ready (no audio file staged for MP4 render).")
		mp4File = ""
	} else {
		h.appendJobLog(job.ID, "ffmpeg not found on PATH — script, storyboard, audio, and post.txt saved.")
		mp4File = ""
	}

	h.appendJobLog(job.ID, "Direct Gemini Web Session job completed.")
	h.finishVideoJob(job.ID, "done", mp4File, "")
}

func stripDisallowedScripts(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= 0x0E00 && r <= 0x0E7F) || (r >= 0x0E80 && r <= 0x0EFF) || (r >= 0x1000 && r <= 0x109F) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func ffmpegHasFilter(ffmpegPath, filterName string) bool {
	out, err := procutil.HideWindow(exec.Command(ffmpegPath, "-hide_banner", "-filters")).CombinedOutput()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == filterName {
			return true
		}
	}
	return false
}

func (h *Handler) runVideoJobProcess(ctx context.Context, job *VideoJob, agent config.LocalAgent, agentModel, agentEffort, projectDir, prompt string) {
	defer func() {
		if job.cancel != nil {
			job.cancel()
		}
	}()

	model := strings.TrimSpace(agentModel)
	if strings.EqualFold(model, "auto") {
		model = ""
	}
	effortFlag := ""
	switch strings.ToLower(strings.TrimSpace(agentEffort)) {
	case "low":
		effortFlag = "low"
	case "medium":
		effortFlag = "medium"
	case "high", "xhigh", "extra", "max":
		effortFlag = "high"
	}

	var cmd *exec.Cmd
	switch agent.ID {
	case "agy":
		args := []string{
			"--dangerously-skip-permissions",
			"--output-format", "text",
		}
		if effortFlag != "" {
			args = append(args, "--effort", effortFlag)
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Env = memory.AgyCommandEnv(ctx)
	case "codex":
		args := []string{
			"exec",
			"--dangerously-bypass-approvals-and-sandbox",
			"--skip-git-repo-check",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-")
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Stdin = strings.NewReader(prompt)
	case "claude":
		args := []string{
			"--dangerously-skip-permissions",
			"-p",
			"--output-format", "text",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		if effortFlag != "" {
			args = append(args, "--effort", effortFlag)
		}
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Stdin = strings.NewReader(prompt)
	case "gemini":
		args := []string{"--yolo"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "opencode":
		args := []string{"run"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "cursor-agent":
		args := []string{"-p", "--force", "--output-format", "text"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "aider":
		args := []string{"--yes-always", "--no-auto-commits"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "--message", prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "goose":
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path,
			"run",
			"--text", prompt,
		))
	case "copilot":
		args := []string{}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt, "--allow-all-tools")
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "qwen":
		args := []string{"--yolo"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
	case "kiro-cli":
		cmd = procutil.HideWindow(exec.CommandContext(ctx, agent.Path,
			"chat",
			"--no-interactive",
			"--trust-all-tools",
			prompt,
		))
	default:
		h.finishVideoJob(job.ID, "error", "", "unsupported agent: "+agent.ID)
		return
	}
	cmd.Dir = projectDir

	logBuf := &cappedLogBuffer{
		max: 32 * 1024,
		cb: func(text string) {
			h.jobs.mu.Lock()
			if j, ok := h.jobs.jobs[job.ID]; ok {
				j.Log = text
			}
			h.jobs.mu.Unlock()
		},
	}
	_, _ = logBuf.Write([]byte(fmt.Sprintf("[%s] Running %s in %s...\n", time.Now().Format("15:04:05"), agent.ID, projectDir)))
	cmd.Stdout = logBuf
	cmd.Stderr = logBuf

	err := cmd.Run()
	if ctx.Err() == context.Canceled {
		h.finishVideoJob(job.ID, "canceled", "", "Canceled by user.")
		return
	}
	if err != nil {
		h.finishVideoJob(job.ID, "error", "", err.Error())
		return
	}

	mp4File := ""
	var newestMod int64
	for _, scanDir := range []string{filepath.Join(projectDir, "output"), projectDir} {
		if entries, rErr := os.ReadDir(scanDir); rErr == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".mp4") {
					if info, iErr := e.Info(); iErr == nil && info.ModTime().Unix() >= newestMod {
						newestMod = info.ModTime().Unix()
						mp4File = filepath.Join(scanDir, e.Name())
					}
				}
			}
		}
		if mp4File != "" {
			break
		}
	}
	h.finishVideoJob(job.ID, "done", mp4File, "")
}

func (h *Handler) finishVideoJob(id, status, videoFile, errMsg string) {
	var projectDir string
	var errLine string
	h.jobs.mu.Lock()
	if j, ok := h.jobs.jobs[id]; ok {
		if j.Status == "canceled" && status != "canceled" {
			h.jobs.mu.Unlock()
			return
		}
		projectDir = j.ProjectDir
		if strings.TrimSpace(errMsg) != "" && !strings.Contains(j.Log, errMsg) {
			errLine = fmt.Sprintf("[%s] ERROR: %s\n", time.Now().Format("15:04:05"), strings.TrimSpace(errMsg))
			j.Log += errLine
		}
		j.Status = status
		j.VideoFile = videoFile
		j.Error = errMsg
		j.FinishedAt = time.Now().Format("15:04:05")
	}
	h.jobs.mu.Unlock()

	if projectDir != "" && errLine != "" {
		appendLineToFile(filepath.Join(projectDir, "job.log"), errLine)
	}
	if strings.TrimSpace(errMsg) != "" {
		h.appendStudioErrorLog(id, projectDir, errMsg)
	}
}

func buildFullVideoPrompt(req VideoGenRequest, projectDir string, hasVoiceover bool) string {
	format := req.Format
	if format == "" {
		format = "9:16"
	}
	dur := req.Duration
	if dur == "" {
		dur = "45-60s"
	}
	style := req.VisualStyle
	if style == "" {
		style = "AI recommendation"
	}
	theme := req.Theme
	if theme == "" {
		theme = "AI recommendation"
	}
	voice, model := config.DefaultVoiceModel(req.Voice, req.Model)
	direction := strings.TrimSpace(req.VoiceStyle)
	if direction == "" && voice == config.ReelVoice {
		direction = config.ReelStyle
	}
	var b strings.Builder
	b.WriteString("AUTO MODE (skip pre-flight questions and script approval, execute end-to-end now).\n")
	fmt.Fprintf(&b, "Use the khmer-video skill in this project directory (%s).\n", projectDir)
	b.WriteString("Choose the animation and kit by subject when AI recommendation is selected. Explain the choice in the final summary.\n")
	if hasVoiceover {
		b.WriteString("public/audio/voiceover.mp3 (and assets/captions.srt if present) are ALREADY staged cleanly — use Voiceover-to-Video Mode (skip TTS).\n")
	} else {
		b.WriteString(fmt.Sprintf("Generate a clean dry voiceover via http://127.0.0.1:8787/api/generate using model=%q, voice=%q, style=%q, speed=1, enableSfx=false. Keep performance directions out of the spoken script and captions.\n", model, voice, direction))
	}
	if t := strings.TrimSpace(req.Topic); t != "" {
		fmt.Fprintf(&b, "Topic: %s\n", t)
	}
	if strings.TrimSpace(req.Script) != "" {
		b.WriteString("Script is saved in assets/script.txt — use it directly (clean TTS hygiene).\n")
	}
	b.WriteString(fmt.Sprintf("Video Format: %s @ 30fps (Fast Reels Mode, --concurrency=6) | Target Length: %s | Visual Style: %s | Visual Kit: %s\n", format, dur, style, theme))
	styleLower := strings.ToLower(strings.TrimSpace(style))
	isNonBlenderUtility := strings.Contains(styleLower, "raw-footage") ||
		strings.Contains(styleLower, "auto-edit") ||
		strings.Contains(styleLower, "auto-reframe") ||
		strings.Contains(styleLower, "voice-only") ||
		strings.Contains(styleLower, "camera")
	if styleLower == "cambodia-folktale-25d" || styleLower == "cartoon-3d-world" {
		b.WriteString("BLENDER MCP PRIMARY + ANIMATED SHORTS KIT WORKFLOW (2D-in-3D): Follow skills/khmer-video/references/cartoon-3d-world.md §1.5 and skills/khmer-video/references/blender-3d-production.md. Use the official blender_blender MCP tools in 4 phases (1. get_objects_summary + layout blockout; 2. materials & lighting; 3. character cards/Rigify; 4. camera/anim + GPU check + viewport inspection via get_screenshot_of_area_as_image / render_thumbnail_to_path BEFORE full render — never call read_factory_settings()). Generate a 3-panel style preview (assets/preview_3panel.png via --preview-3panel or 3 Blender viewport snapshots: Close-Up | Hero 3D Prop | Wide Set) + scene script table (assets/script_table.md) + clean copy-paste TTS script (assets/script.txt) before full render. Use low-poly 3D twilight-to-dawn Cambodian village sets (wooden stilt houses with warm glowing yellow windows #FFD166, full moon, plank fences, wooden stump pedestals, sugar palms, terracotta ground), crisp dark-outlined 2D-card characters with articulated limbs/expressions, chunky 3D hero props + comic popups (Zzz, alarm clock, sound bursts), and bold white black-outlined Kantumruy Pro Khmer captions inside the 9:16 safe zone. Prefer connected Blender MCP (EEVEE Next on GPU) and fall back to render_cartoon3d.py (Three.js/Remotion -> native25d). After render, generate and visually inspect a 4x4 contact sheet (--contact-sheet tmp_contact_sheet.jpg) and delete it after QA.")
		if styleLower == "cambodia-folktale-25d" {
			b.WriteString(" Keep original Khmer 2.5D Tales branding: world=\"cambodia_village\" (or \"cambodia_night_market\"), timeOfDay=\"golden_hour\", badge=\"ភូមិសប្បាយ\", badgeColor=\"#0F766E\", original cast (po_sok in royal-blue jacket + teal krama, a_mao in ochre polka shirt + straw hat — never copy other channels' names or orange badge), and Cambodian 3D props (stilt_house, sugar_palm, ox_cart, lotus_pond, remork, market_stall, lantern_string).")
		}
		b.WriteString("\n")
	} else if styleLower == "game-tactics-explainer" || strings.Contains(styleLower, "efootball") || strings.Contains(styleLower, "r11") {
		b.WriteString("GAME & EFOOTBALL TACTICS EXPLAINER (BLENDER + UI HYBRID): Follow skills/khmer-video/references/game-tactics-explainer.md and skills/khmer-video/references/blender-3d-production.md. Build a 3D night-stadium tactical pitch/board via official blender_blender MCP in 4 GPU-checked phases (never call read_factory_settings(); inspect viewport via get_screenshot_of_area_as_image / render_thumbnail_to_path before batch render) with smooth zone camera zooms (Defense -> Midfield -> Attack -> Full Formation), or fall back to HyperFrames 2D tactical board / gameplay freeze-frame breakdown if Blender MCP is offline. Composite crisp position tokens (CB, DMF, CMF, AMF, CF), playstyle synergy links (e.g., Destroyer + Build Up, Anchor Man + Box-to-Box, Hole Player + Goal Poacher), animated run/cover arrows, and Kantumruy Pro Khmer captions cleanly outside Blender.\n")
	} else if !isNonBlenderUtility {
		b.WriteString("BLENDER MCP PRIMARY (ALL VISUAL STYLES): Prefer the connected official blender_blender MCP plugin (skills/khmer-video/references/blender-3d-production.md) as the primary visual renderer in 4 iterative phases (Layout -> Materials/Lighting -> Ref-to-3D/Rigify -> Camera/Anim + GPU check + viewport screenshot QA via get_screenshot_of_area_as_image / render_thumbnail_to_path BEFORE full render; never call read_factory_settings()). Supports EEVEE Next/Cycles 3D/2.5D sets, product commercials, documentary B-roll, Grease Pencil/toon shaders, isometric/data/whiteboard stages, and ambient 3D backdrops; composite all Khmer Kantumruy Pro text/captions (and pixel-sharp code/UI overlays if tech) in the final pass (never inside Blender 3D text). Fall back to headless Blender or the style's 2D/HyperFrames/Remotion engine only if Blender MCP is disconnected.\n")
	}
	b.WriteString("Keep folder structure spotless: final deliverables ONLY inside output/ (.mp4, thumbnail.png, captions.srt, post.txt), source code in src/ (components/ + scenes/), static media in public/, Go helpers in scripts/, delete temp previews after verifying.\n")
	return b.String()
}

func copyFileSimple(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
