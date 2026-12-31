package memory

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/procutil"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type LearnResult struct {
	Summary            string             `json:"summary"`
	NewRules           []LearnedRule      `json:"newRules"`
	PronunciationFixes []PronunciationFix `json:"pronunciationFixes"`
	ImprovedStyle      string             `json:"improvedStyle"`
	SuggestedSpeed     float64            `json:"suggestedSpeed,omitempty"`
	AgentUsed          string             `json:"agentUsed,omitempty"`
}

type ImproveResult struct {
	ImprovedStyle  string   `json:"improvedStyle"`
	ImprovedScript string   `json:"improvedScript"`
	ChangesSummary []string `json:"changesSummary"`
	AgentUsed      string   `json:"agentUsed,omitempty"`
}

func (h *Handler) ResolveLocalAgentQueue(requested string) ([]config.LocalAgent, error) {
	agents := config.DetectLocalAgents()
	if len(agents) == 0 {
		return nil, errors.New("no optional local AI agents detected on this PC (install Claude Code, Codex, Antigravity, Gemini CLI, OpenCode, Cursor, Aider, Goose, Copilot, Qwen, Kiro, Ollama, or oMLX)")
	}

	req := strings.ToLower(strings.TrimSpace(requested))
	if req == "" || req == "auto" {
		def := strings.ToLower(strings.TrimSpace(os.Getenv("TTS_LOCAL_AGENT")))
		if def == "" {
			def = strings.ToLower(strings.TrimSpace(h.cfg.DefaultLocalAgent))
		}
		if def != "" && def != "auto" && def != "gemini-web" && def != "none" {
			var ordered []config.LocalAgent
			for _, a := range agents {
				if a.ID == def {
					ordered = append(ordered, a)
				}
			}
			for _, a := range agents {
				if a.ID != def {
					ordered = append(ordered, a)
				}
			}
			if len(ordered) > 0 {
				return ordered, nil
			}
		}
		return agents, nil
	}

	for _, a := range agents {
		if a.ID == req {
			return []config.LocalAgent{a}, nil
		}
	}
	return nil, fmt.Errorf("local AI agent %q is not installed on this machine", requested)
}

func (h *Handler) callLocalAgentJSON(ctx context.Context, requestedAgent, prompt string) (string, string, error) {
	queue, err := h.ResolveLocalAgentQueue(requestedAgent)
	if err != nil {
		return "", "", err
	}

	var errs []string
	for _, agent := range queue {
		raw, runErr := runLocalAgentCLI(ctx, agent, prompt)
		if runErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", agent.ID, runErr))
			continue
		}
		jsonStr, parseErr := extractJSONObject(raw)
		if parseErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", agent.ID, parseErr))
			continue
		}
		return jsonStr, agent.ID, nil
	}

	return "", "", errors.New("local AI agent failed: " + strings.Join(errs, " | "))
}

func runLocalAgentCLI(ctx context.Context, agent config.LocalAgent, prompt string) (string, error) {
	return runLocalAgentCLIWithOptions(ctx, agent, "", "", prompt)
}

func normalizeLocalAgentModel(raw string) string {
	m := strings.TrimSpace(raw)
	if strings.EqualFold(m, "auto") {
		return ""
	}
	return m
}

func normalizeCLIEffortFlag(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "low":
		return "low"
	case "medium":
		return "medium"
	case "high", "xhigh", "extra", "max":
		return "high"
	default:
		return ""
	}
}

func findAgyByomBinary() string {
	if p, err := exec.LookPath("agy-byom"); err == nil && p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	candidates := []string{
		"/opt/homebrew/bin/agy-byom",
		"/usr/local/bin/agy-byom",
	}
	if err == nil && home != "" {
		candidates = append([]string{
			filepath.Join(home, ".local", "bin", "agy-byom"),
			filepath.Join(home, "bin", "agy-byom"),
			filepath.Join(home, ".cargo", "bin", "agy-byom"),
		}, candidates...)
	}
	for _, p := range candidates {
		if info, statErr := os.Stat(p); statErr == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

// AgyCommandEnv returns os.Environ() enriched with non-secret agy-byom gateway routing
// variables when agy-byom is installed, so macOS GUI apps see BYOM Studio models too.
func AgyCommandEnv(ctx context.Context) []string {
	base := os.Environ()
	bin := findAgyByomBinary()
	if bin == "" {
		return base
	}
	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := procutil.HideWindow(exec.CommandContext(tctx, bin, "env", "--json")).Output()
	if err != nil || len(out) == 0 {
		return base
	}
	var parsed struct {
		OK  bool              `json:"ok"`
		Env map[string]string `json:"env"`
	}
	if json.Unmarshal(out, &parsed) != nil || !parsed.OK || len(parsed.Env) == 0 {
		return base
	}
	overrides := make(map[string]string, len(parsed.Env))
	for k, v := range parsed.Env {
		key := strings.TrimSpace(k)
		if key != "" && strings.TrimSpace(v) != "" {
			overrides[key] = v
		}
	}
	if len(overrides) == 0 {
		return base
	}
	merged := make([]string, 0, len(base)+len(overrides))
	seen := make(map[string]bool, len(overrides))
	for _, entry := range base {
		if eq := strings.IndexByte(entry, '='); eq > 0 {
			k := entry[:eq]
			if v, ok := overrides[k]; ok {
				merged = append(merged, k+"="+v)
				seen[k] = true
				continue
			}
		}
		merged = append(merged, entry)
	}
	for k, v := range overrides {
		if !seen[k] {
			merged = append(merged, k+"="+v)
		}
	}
	return merged
}

func runLocalAgentCLIWithOptions(ctx context.Context, agent config.LocalAgent, model, effort, prompt string) (string, error) {
	model = normalizeLocalAgentModel(model)
	effortFlag := normalizeCLIEffortFlag(effort)
	switch agent.ID {
	case "agy":
		agyEffort := effortFlag
		if agyEffort == "" {
			agyEffort = "low"
		}
		args := []string{
			"--disable-slash-commands",
			"--effort", agyEffort,
			"--output-format", "text",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		cmd := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Env = AgyCommandEnv(ctx)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = strings.TrimSpace(stdout.String())
			}
			return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
		}
		out := strings.TrimSpace(stdout.String())
		if out == "" {
			return "", errors.New("empty response")
		}
		return out, nil

	case "codex":
		tmpFile, err := os.CreateTemp("", "tts-codex-*.txt")
		if err != nil {
			return "", err
		}
		tmpPath := tmpFile.Name()
		tmpFile.Close()
		defer os.Remove(tmpPath)

		args := []string{
			"exec",
			"--ephemeral",
			"--skip-git-repo-check",
			"--sandbox", "read-only",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-o", tmpPath, "-")
		cmd := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Stdin = strings.NewReader(prompt)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = strings.TrimSpace(stdout.String())
			}
			return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
		}
		data, err := os.ReadFile(tmpPath)
		if err != nil {
			return "", err
		}
		out := strings.TrimSpace(string(data))
		if out == "" {
			out = strings.TrimSpace(stdout.String())
		}
		if out == "" {
			return "", errors.New("empty response")
		}
		return out, nil

	case "claude":
		args := []string{
			"-p",
			"--output-format", "text",
		}
		if model != "" {
			args = append(args, "--model", model)
		}
		if effortFlag != "" {
			args = append(args, "--effort", effortFlag)
		}
		cmd := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		cmd.Stdin = strings.NewReader(prompt)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = strings.TrimSpace(stdout.String())
			}
			return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
		}
		out := strings.TrimSpace(stdout.String())
		if out == "" {
			return "", errors.New("empty response")
		}
		return out, nil

	case "gemini":
		args := []string{}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		cmd := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, args...))
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = strings.TrimSpace(stdout.String())
			}
			return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
		}
		out := strings.TrimSpace(stdout.String())
		if out == "" {
			return "", errors.New("empty response")
		}
		return out, nil

	case "ollama":
		if model == "" {
			model = strings.TrimSpace(os.Getenv("TTS_OLLAMA_MODEL"))
		}
		if model == "" {
			if listOut, err := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, "list")).Output(); err == nil {
				lines := strings.Split(strings.TrimSpace(string(listOut)), "\n")
				if len(lines) >= 2 {
					fields := strings.Fields(lines[1])
					if len(fields) > 0 {
						model = fields[0]
					}
				}
			}
		}
		if model == "" {
			return "", errors.New("no Ollama model installed (set TTS_OLLAMA_MODEL or run ollama pull)")
		}
		cmd := procutil.HideWindow(exec.CommandContext(ctx, agent.Path, "run", model))
		cmd.Stdin = strings.NewReader(prompt)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := strings.TrimSpace(stderr.String())
			return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
		}
		out := strings.TrimSpace(stdout.String())
		if out == "" {
			return "", errors.New("empty response")
		}
		return out, nil

	case "opencode":
		args := []string{"run"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
		return runSimpleCLI(ctx, agent.Path, args, "")

	case "cursor-agent":
		args := []string{"-p", "--output-format", "text"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, prompt)
		return runSimpleCLI(ctx, agent.Path, args, "")

	case "aider":
		args := []string{"--no-auto-commits", "--no-git", "--yes-always"}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "--message", prompt)
		return runSimpleCLI(ctx, agent.Path, args, "")

	case "goose":
		return runSimpleCLI(ctx, agent.Path, []string{"run", "--text", prompt}, "")

	case "copilot":
		args := []string{}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		return runSimpleCLI(ctx, agent.Path, args, "")

	case "qwen":
		args := []string{}
		if model != "" {
			args = append(args, "--model", model)
		}
		args = append(args, "-p", prompt)
		return runSimpleCLI(ctx, agent.Path, args, "")

	case "kiro-cli":
		return runSimpleCLI(ctx, agent.Path, []string{"chat", "--no-interactive", prompt}, "")

	case "omlx":
		return callLocalOpenAICompatibleWithModel(ctx, agent.Path, model, prompt)

	default:
		return "", fmt.Errorf("unsupported local agent %q", agent.ID)
	}
}

func runSimpleCLI(ctx context.Context, binPath string, args []string, stdinText string) (string, error) {
	cmd := procutil.HideWindow(exec.CommandContext(ctx, binPath, args...))
	if stdinText != "" {
		cmd.Stdin = strings.NewReader(stdinText)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		return "", fmt.Errorf("%v (%s)", err, truncateSnippet(msg, 240))
	}
	out := strings.TrimSpace(stdout.String())
	if out == "" {
		return "", errors.New("empty response")
	}
	return out, nil
}

func callLocalOpenAICompatible(ctx context.Context, detectedPath, prompt string) (string, error) {
	return callLocalOpenAICompatibleWithModel(ctx, detectedPath, "", prompt)
}

func callLocalOpenAICompatibleWithModel(ctx context.Context, detectedPath, modelOverride, prompt string) (string, error) {
	base := strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_URL"))
	if base == "" && strings.HasPrefix(strings.ToLower(detectedPath), "http") {
		base = detectedPath
	}
	if base == "" {
		base = (&url.URL{Scheme: "http", Host: "127.0.0.1:8000", Path: "/v1"}).String()
	}
	base = strings.TrimRight(base, "/")
	if !strings.HasSuffix(base, "/chat/completions") {
		base += "/chat/completions"
	}
	model := normalizeLocalAgentModel(modelOverride)
	if model == "" {
		model = strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_MODEL"))
	}
	if model == "" {
		model = "default"
	}
	payload, _ := json.Marshal(map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.4,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey := strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_API_KEY")); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := (&http.Client{Timeout: 90 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncateSnippet(string(raw), 240))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("empty local LLM response")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

func extractJSONObject(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty agent output")
	}

	// Fast path: already valid JSON object
	if strings.HasPrefix(s, "{") && json.Valid([]byte(s)) {
		return s, nil
	}

	// Strip ```json ... ``` or ``` ... ``` fences if present
	if idx := strings.Index(s, "```"); idx != -1 {
		rest := s[idx+3:]
		if nl := strings.IndexByte(rest, '\n'); nl != -1 {
			rest = rest[nl+1:]
		}
		if end := strings.Index(rest, "```"); end != -1 {
			candidate := strings.TrimSpace(rest[:end])
			if strings.HasPrefix(candidate, "{") && json.Valid([]byte(candidate)) {
				return candidate, nil
			}
		}
	}

	// Scan for balanced outermost JSON object
	start := strings.IndexByte(s, '{')
	if start == -1 {
		return "", fmt.Errorf("response is not JSON: %s", truncateSnippet(s, 180))
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				candidate := strings.TrimSpace(s[start : i+1])
				if json.Valid([]byte(candidate)) {
					return candidate, nil
				}
			}
		}
	}
	return "", fmt.Errorf("could not extract valid JSON: %s", truncateSnippet(s, 180))
}

func truncateSnippet(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func (h *Handler) runSelfLearningAgent(ctx context.Context, agentID string, run GenerationRun, rating, feedback string, mem AgentMemoryData) (LearnResult, error) {
	var existingRules []string
	for _, r := range mem.LearnedRules {
		existingRules = append(existingRules, "- ["+r.Category+"] "+r.Rule)
	}

	prompt := fmt.Sprintf(`You are a self-improving AI Voiceover Optimization Agent for Gemini TTS (Khmer + English tech tutorials).
Do NOT run any shell commands or edit any files. Answer directly from the text below.
The user just rated a generated voiceover and gave feedback. Analyze what worked or failed and distill concrete, reusable rules so future voiceovers automatically sound better.

Current Voiceover Metadata:
- Voice: %s
- Speed: %.2fx
- Rating: %s
- User Feedback: %q
- Style Prompt Used: %q

Already Learned Rules (do not duplicate these):
%s

Return ONLY valid JSON (no markdown fences, no commentary) with this exact schema:
{
  "summary": "1-sentence summary of what the agent learned",
  "newRules": [
    {"category": "style|pacing|pronunciation", "rule": "concise actionable instruction for Gemini TTS"}
  ],
  "pronunciationFixes": [
    {"find": "awkward token if any", "replace": "spoken-friendly replacement"}
  ],
  "improvedStyle": "an upgraded version of the Style Prompt incorporating the user's feedback",
  "suggestedSpeed": 1.0
}

Keep newRules to 1-3 crisp, high-signal rules. Leave pronunciationFixes empty [] if none apply.`,
		run.Voice, run.Speed, rating, feedback, run.Style, strings.Join(existingRules, "\n"))

	raw, used, err := h.callLocalAgentJSON(ctx, agentID, prompt)
	if err != nil {
		return LearnResult{}, err
	}
	var res LearnResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return LearnResult{}, fmt.Errorf("invalid agent JSON from %s: %w", used, err)
	}
	res.AgentUsed = used
	return res, nil
}

func (h *Handler) runAutoImproveAgent(ctx context.Context, agentID, style, script string, mem AgentMemoryData) (ImproveResult, error) {
	var activeRules []string
	for _, r := range mem.LearnedRules {
		if r.Enabled {
			activeRules = append(activeRules, "- ["+r.Category+"] "+r.Rule)
		}
	}
	var fixes []string
	for _, f := range mem.PronunciationFix {
		if f.Enabled {
			fixes = append(fixes, fmt.Sprintf("- %q -> %q", f.Find, f.Replace))
		}
	}

	prompt := fmt.Sprintf(`You are an AI Voiceover Coach Agent specializing in 90-100%% native, authentic Cambodian Phnom Penh spoken Khmer + English tech scripts.
Do NOT run any shell commands or read/edit any files. Answer directly from the text below.
Rewrite any stiff, robotic, or direct English-to-Khmer translated phrasing into natural everyday spoken Phnom Penh Khmer (using authentic spoken flow, natural particles like ហ្មង/អ៊ីចឹង/ណា/ហ្នឹង/សិន, and clear short breathable phrases) so it sounds 100%% like a real Cambodian human talking—never an AI reading a translation.
Also apply the user's learned rules and pronunciation fixes, remove awkward symbols/timestamps, and expand short tech acronyms only when helpful while keeping the user's exact meaning and humor.

Active Learned Rules:
%s

Pronunciation Replacements:
%s

Current Style Prompt:
%q

Current Script:
%q

Return ONLY valid JSON (no markdown fences, no commentary) with this exact schema:
{
  "improvedStyle": "polished style prompt",
  "improvedScript": "polished Khmer/English script ready for Gemini TTS",
  "changesSummary": ["short bullet 1", "short bullet 2"]
}`,
		strings.Join(activeRules, "\n"), strings.Join(fixes, "\n"), style, script)

	raw, used, err := h.callLocalAgentJSON(ctx, agentID, prompt)
	if err != nil {
		return ImproveResult{}, err
	}
	var res ImproveResult
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return ImproveResult{}, fmt.Errorf("invalid agent JSON from %s: %w", used, err)
	}
	res.AgentUsed = used
	return res, nil
}

func ResolveLocalAgentQueue(cfg config.AppConfig, requested string) ([]config.LocalAgent, error) {
	h := &Handler{cfg: cfg}
	return h.ResolveLocalAgentQueue(requested)
}

type LocalAgentModel struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Badge       string `json:"badge,omitempty"`
	Description string `json:"description,omitempty"`
}

func AskLocalAgentText(ctx context.Context, cfg config.AppConfig, requestedAgent, prompt string) (string, config.LocalAgent, error) {
	return AskLocalAgentTextWithOptions(ctx, cfg, requestedAgent, "", "", prompt)
}

func AskLocalAgentTextWithModel(ctx context.Context, cfg config.AppConfig, requestedAgent, model, prompt string) (string, config.LocalAgent, error) {
	return AskLocalAgentTextWithOptions(ctx, cfg, requestedAgent, model, "", prompt)
}

func AskLocalAgentTextWithOptions(ctx context.Context, cfg config.AppConfig, requestedAgent, model, effort, prompt string) (string, config.LocalAgent, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "", config.LocalAgent{}, errors.New("prompt cannot be empty")
	}
	queue, err := ResolveLocalAgentQueue(cfg, requestedAgent)
	if err != nil {
		return "", config.LocalAgent{}, err
	}
	var errs []string
	for _, agent := range queue {
		raw, runErr := runLocalAgentCLIWithOptions(ctx, agent, model, effort, prompt)
		if runErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", agent.ID, runErr))
			continue
		}
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			errs = append(errs, fmt.Sprintf("%s: empty response", agent.ID))
			continue
		}
		return trimmed, agent, nil
	}
	return "", config.LocalAgent{}, errors.New("local AI agent failed: " + strings.Join(errs, " | "))
}

func ListLocalAgentModels(ctx context.Context, cfg config.AppConfig, requestedAgent string) (string, string, []LocalAgentModel) {
	queue, err := ResolveLocalAgentQueue(cfg, requestedAgent)
	if err != nil || len(queue) == 0 {
		id := strings.ToLower(strings.TrimSpace(requestedAgent))
		return id, id, curatedModelsForAgent(id)
	}
	agent := queue[0]
	var live []LocalAgentModel
	switch agent.ID {
	case "agy":
		live = fetchAgyCLIModels(ctx, agent.Path)
	case "ollama":
		live = fetchOllamaModels(ctx, agent.Path)
	case "omlx":
		live = fetchOpenAICompatModels(ctx, agent.Path)
	}
	if len(live) > 0 {
		return agent.ID, agent.Label, live
	}
	return agent.ID, agent.Label, curatedModelsForAgent(agent.ID)
}

func parseAgyModelsOutput(raw string) []LocalAgentModel {
	var out []LocalAgentModel
	seen := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(strings.ToLower(line), "fetching") {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			continue
		}
		id := strings.TrimSpace(parts[0])
		label := strings.TrimSpace(parts[1])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		badge := "Antigravity"
		if strings.HasPrefix(id, "byom/") || strings.Contains(strings.ToUpper(label), "[FREE") {
			badge = "BYOM / Free"
		}
		out = append(out, LocalAgentModel{
			ID:          id,
			Label:       label,
			Badge:       badge,
			Description: id,
		})
	}
	return out
}

func fetchAgyCLIModels(ctx context.Context, binPath string) []LocalAgentModel {
	tctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := procutil.HideWindow(exec.CommandContext(tctx, binPath, "models"))
	cmd.Env = AgyCommandEnv(tctx)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return nil
	}
	return parseAgyModelsOutput(string(out))
}

func fetchOllamaModels(ctx context.Context, binPath string) []LocalAgentModel {
	tctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	raw, err := procutil.HideWindow(exec.CommandContext(tctx, binPath, "list")).Output()
	if err != nil {
		return nil
	}
	var out []LocalAgentModel
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for i := 1; i < len(lines); i++ {
		fields := strings.Fields(lines[i])
		if len(fields) == 0 {
			continue
		}
		name := strings.TrimSpace(fields[0])
		if name == "" {
			continue
		}
		out = append(out, LocalAgentModel{
			ID:          name,
			Label:       name,
			Badge:       "Ollama",
			Description: "Installed local Ollama model",
		})
	}
	return out
}

func fetchOpenAICompatModels(ctx context.Context, detectedPath string) []LocalAgentModel {
	base := strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_URL"))
	if base == "" && strings.HasPrefix(strings.ToLower(detectedPath), "http") {
		base = detectedPath
	}
	if base == "" {
		base = (&url.URL{Scheme: "http", Host: "127.0.0.1:8000", Path: "/v1"}).String()
	}
	base = strings.TrimRight(base, "/")
	base = strings.TrimSuffix(base, "/chat/completions")
	modelsURL := base + "/models"

	tctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(tctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil
	}
	if apiKey := strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_API_KEY")); apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &parsed) != nil {
		return nil
	}
	var out []LocalAgentModel
	for _, item := range parsed.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		out = append(out, LocalAgentModel{
			ID:          id,
			Label:       id,
			Badge:       "Local LLM",
			Description: modelsURL,
		})
	}
	return out
}

func curatedModelsForAgent(agentID string) []LocalAgentModel {
	switch strings.ToLower(strings.TrimSpace(agentID)) {
	case "claude":
		return []LocalAgentModel{
			{ID: "sonnet", Label: "Claude Sonnet", Badge: "Balanced", Description: "Fast and high-quality default Claude Code model"},
			{ID: "opus", Label: "Claude Opus", Badge: "Deep", Description: "Best reasoning and writing quality"},
			{ID: "haiku", Label: "Claude Haiku", Badge: "Fast", Description: "Fastest lightweight Claude model"},
		}
	case "codex":
		return []LocalAgentModel{
			{ID: "gpt-5.4", Label: "GPT-5.4", Badge: "Balanced", Description: "General-purpose OpenAI model"},
			{ID: "gpt-5.3-codex", Label: "GPT-5.3 Codex", Badge: "Coding", Description: "Agentic coding specialist"},
			{ID: "o4-mini", Label: "o4-mini", Badge: "Fast", Description: "Fast reasoning model"},
		}
	case "gemini":
		return []LocalAgentModel{
			{ID: "gemini-2.5-pro", Label: "Gemini 2.5 Pro", Badge: "Pro", Description: "High-accuracy Gemini CLI model"},
			{ID: "gemini-2.5-flash", Label: "Gemini 2.5 Flash", Badge: "Fast", Description: "Fast low-latency Gemini CLI model"},
		}
	case "copilot":
		return []LocalAgentModel{
			{ID: "claude-sonnet-4.6", Label: "Claude Sonnet 4.6", Badge: "Balanced", Description: "GitHub Copilot Claude Sonnet"},
			{ID: "gpt-5.4", Label: "GPT-5.4", Badge: "General", Description: "GitHub Copilot GPT-5.4"},
			{ID: "gemini-2.5-pro", Label: "Gemini 2.5 Pro", Badge: "Pro", Description: "GitHub Copilot Gemini Pro"},
		}
	default:
		return nil
	}
}
