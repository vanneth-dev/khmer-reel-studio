package hub

import (
	"path/filepath"
	"testing"

	"khmer-reel-studio/go/internal/db"
)

func TestResolveAutopilotAIOptions(t *testing.T) {
	saved := db.AutomationConfig{
		AIEngine:         "local_agent",
		LocalAIAgent:     "claude",
		LocalAIModel:     "sonnet",
		LocalAIEffort:    "high",
		NewsUseGeminiWeb: false,
	}

	opts := resolveAutopilotAIOptions("", "", "", "", nil, saved)
	if opts.Engine != "local_agent" || opts.LocalAgent != "claude" || opts.LocalModel != "sonnet" || opts.Effort != "high" {
		t.Fatalf("unexpected saved opts: %+v", opts)
	}

	opts = resolveAutopilotAIOptions("gemini_web", "codex", "gpt-5.4", "medium", nil, saved)
	if opts.Engine != "gemini_web" || opts.LocalAgent != "codex" || opts.LocalModel != "gpt-5.4" || opts.Effort != "medium" {
		t.Fatalf("unexpected override opts: %+v", opts)
	}

	useFalse := false
	opts = resolveAutopilotAIOptions("", "", "", "", &useFalse, db.AutomationConfig{AIEngine: "gemini_web"})
	if opts.Engine != "local_agent" || opts.LocalAgent != "auto" || opts.LocalModel != "" || opts.Effort != "" {
		t.Fatalf("unexpected legacy false opts: %+v", opts)
	}

	useTrue := true
	opts = resolveAutopilotAIOptions("", "", "", "", &useTrue, db.AutomationConfig{AIEngine: "local_agent"})
	if opts.Engine != "auto" {
		t.Fatalf("expected legacy useGeminiWeb=true -> auto, got %q", opts.Engine)
	}
}

func TestAutopilotVideoEngineArgs(t *testing.T) {
	agent, model, effort, useWeb, disableFallback := autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:      "local_agent",
		LocalAIAgent:  "agy",
		LocalAIModel:  "byom/gpt-6-luna-high",
		LocalAIEffort: "high",
	})
	if agent != "agy" || model != "byom/gpt-6-luna-high" || effort != "high" || useWeb || !disableFallback {
		t.Fatalf("local_agent args mismatch: agent=%q model=%q effort=%q useWeb=%v disableFallback=%v", agent, model, effort, useWeb, disableFallback)
	}

	agent, model, effort, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:      "auto",
		LocalAIAgent:  "claude",
		LocalAIModel:  "opus",
		LocalAIEffort: "medium",
	})
	if agent != "claude" || model != "opus" || effort != "medium" || useWeb || disableFallback {
		t.Fatalf("auto args mismatch: agent=%q model=%q effort=%q useWeb=%v disableFallback=%v", agent, model, effort, useWeb, disableFallback)
	}

	agent, model, effort, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:      "gemini_web",
		LocalAIAgent:  "claude",
		LocalAIModel:  "opus",
		LocalAIEffort: "high",
	})
	if agent != "gemini-web" || model != "" || effort != "" || !useWeb || disableFallback {
		t.Fatalf("gemini_web args mismatch: agent=%q model=%q effort=%q useWeb=%v disableFallback=%v", agent, model, effort, useWeb, disableFallback)
	}
}

func TestAutomationConfigAIEnginePersistence(t *testing.T) {
	socialDB := db.NewSocialDB(filepath.Join(t.TempDir(), "studio.db"))
	socialDB.InitHubSchema()
	defer socialDB.Close()

	cfg, err := socialDB.GetAutomationConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AIEngine != "auto" || cfg.LocalAIAgent != "auto" || cfg.LocalAIModel != "" || cfg.LocalAIEffort != "" {
		t.Fatalf("expected default (auto, auto, '', ''), got (%q, %q, %q, %q)", cfg.AIEngine, cfg.LocalAIAgent, cfg.LocalAIModel, cfg.LocalAIEffort)
	}

	cfg.AIEngine = "local_agent"
	cfg.LocalAIAgent = "agy"
	cfg.LocalAIModel = "byom/gpt-6-luna-high"
	cfg.LocalAIEffort = "high"
	if err := socialDB.SaveAutomationConfig(cfg); err != nil {
		t.Fatal(err)
	}

	reloaded, err := socialDB.GetAutomationConfig()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.AIEngine != "local_agent" || reloaded.LocalAIAgent != "agy" || reloaded.LocalAIModel != "byom/gpt-6-luna-high" || reloaded.LocalAIEffort != "high" || reloaded.NewsUseGeminiWeb {
		t.Fatalf("unexpected reloaded config: %+v", reloaded)
	}
}
