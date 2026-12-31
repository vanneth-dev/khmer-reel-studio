package hub

import (
	"path/filepath"
	"testing"

	"khmer-reel-studio/go/internal/db"
)

func TestResolveAutopilotAIEngine(t *testing.T) {
	saved := db.AutomationConfig{
		AIEngine:         "local_agent",
		LocalAIAgent:     "claude",
		LocalAIModel:     "sonnet",
		NewsUseGeminiWeb: false,
	}

	eng, agent, model := resolveAutopilotAIEngine("", "", "", nil, saved)
	if eng != "local_agent" || agent != "claude" || model != "sonnet" {
		t.Fatalf("expected saved config (local_agent, claude, sonnet), got (%q, %q, %q)", eng, agent, model)
	}

	eng, agent, model = resolveAutopilotAIEngine("gemini_web", "codex", "gpt-5.4", nil, saved)
	if eng != "gemini_web" || agent != "codex" || model != "gpt-5.4" {
		t.Fatalf("expected explicit override (gemini_web, codex, gpt-5.4), got (%q, %q, %q)", eng, agent, model)
	}

	useFalse := false
	eng, agent, model = resolveAutopilotAIEngine("", "", "", &useFalse, db.AutomationConfig{AIEngine: "gemini_web"})
	if eng != "local_agent" || agent != "auto" || model != "" {
		t.Fatalf("expected legacy useGeminiWeb=false -> (local_agent, auto, ''), got (%q, %q, %q)", eng, agent, model)
	}

	useTrue := true
	eng, _, _ = resolveAutopilotAIEngine("", "", "", &useTrue, db.AutomationConfig{AIEngine: "local_agent"})
	if eng != "auto" {
		t.Fatalf("expected legacy useGeminiWeb=true on non-gemini_web saved config -> auto, got %q", eng)
	}
}

func TestAutopilotVideoEngineArgs(t *testing.T) {
	agent, model, useWeb, disableFallback := autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "local_agent",
		LocalAIAgent: "agy",
		LocalAIModel: "gemini-4-neon-high",
	})
	if agent != "agy" || model != "gemini-4-neon-high" || useWeb || !disableFallback {
		t.Fatalf("local_agent args mismatch: agent=%q model=%q useWeb=%v disableFallback=%v", agent, model, useWeb, disableFallback)
	}

	agent, model, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "auto",
		LocalAIAgent: "claude",
		LocalAIModel: "opus",
	})
	if agent != "claude" || model != "opus" || useWeb || disableFallback {
		t.Fatalf("auto args mismatch: agent=%q model=%q useWeb=%v disableFallback=%v", agent, model, useWeb, disableFallback)
	}

	agent, model, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "gemini_web",
		LocalAIAgent: "claude",
		LocalAIModel: "opus",
	})
	if agent != "gemini-web" || model != "" || !useWeb || disableFallback {
		t.Fatalf("gemini_web args mismatch: agent=%q model=%q useWeb=%v disableFallback=%v", agent, model, useWeb, disableFallback)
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
	if cfg.AIEngine != "auto" || cfg.LocalAIAgent != "auto" || cfg.LocalAIModel != "" {
		t.Fatalf("expected default (auto, auto, ''), got (%q, %q, %q)", cfg.AIEngine, cfg.LocalAIAgent, cfg.LocalAIModel)
	}

	cfg.AIEngine = "local_agent"
	cfg.LocalAIAgent = "claude"
	cfg.LocalAIModel = "sonnet"
	if err := socialDB.SaveAutomationConfig(cfg); err != nil {
		t.Fatal(err)
	}

	reloaded, err := socialDB.GetAutomationConfig()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.AIEngine != "local_agent" || reloaded.LocalAIAgent != "claude" || reloaded.LocalAIModel != "sonnet" || reloaded.NewsUseGeminiWeb {
		t.Fatalf("unexpected reloaded config: engine=%q agent=%q model=%q newsUseGeminiWeb=%v", reloaded.AIEngine, reloaded.LocalAIAgent, reloaded.LocalAIModel, reloaded.NewsUseGeminiWeb)
	}
}
