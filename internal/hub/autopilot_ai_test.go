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
		NewsUseGeminiWeb: false,
	}

	eng, agent := resolveAutopilotAIEngine("", "", nil, saved)
	if eng != "local_agent" || agent != "claude" {
		t.Fatalf("expected saved config (local_agent, claude), got (%q, %q)", eng, agent)
	}

	eng, agent = resolveAutopilotAIEngine("gemini_web", "codex", nil, saved)
	if eng != "gemini_web" || agent != "codex" {
		t.Fatalf("expected explicit override (gemini_web, codex), got (%q, %q)", eng, agent)
	}

	useFalse := false
	eng, agent = resolveAutopilotAIEngine("", "", &useFalse, db.AutomationConfig{AIEngine: "gemini_web"})
	if eng != "local_agent" || agent != "auto" {
		t.Fatalf("expected legacy useGeminiWeb=false -> (local_agent, auto), got (%q, %q)", eng, agent)
	}

	useTrue := true
	eng, _ = resolveAutopilotAIEngine("", "", &useTrue, db.AutomationConfig{AIEngine: "local_agent"})
	if eng != "auto" {
		t.Fatalf("expected legacy useGeminiWeb=true on non-gemini_web saved config -> auto, got %q", eng)
	}
}

func TestAutopilotVideoEngineArgs(t *testing.T) {
	agent, useWeb, disableFallback := autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "local_agent",
		LocalAIAgent: "agy",
	})
	if agent != "agy" || useWeb || !disableFallback {
		t.Fatalf("local_agent args mismatch: agent=%q useWeb=%v disableFallback=%v", agent, useWeb, disableFallback)
	}

	agent, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "auto",
		LocalAIAgent: "claude",
	})
	if agent != "claude" || useWeb || disableFallback {
		t.Fatalf("auto args mismatch: agent=%q useWeb=%v disableFallback=%v", agent, useWeb, disableFallback)
	}

	agent, useWeb, disableFallback = autopilotVideoEngineArgs(db.AutomationConfig{
		AIEngine:     "gemini_web",
		LocalAIAgent: "claude",
	})
	if agent != "gemini-web" || !useWeb || disableFallback {
		t.Fatalf("gemini_web args mismatch: agent=%q useWeb=%v disableFallback=%v", agent, useWeb, disableFallback)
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
	if cfg.AIEngine != "auto" || cfg.LocalAIAgent != "auto" {
		t.Fatalf("expected default (auto, auto), got (%q, %q)", cfg.AIEngine, cfg.LocalAIAgent)
	}

	cfg.AIEngine = "local_agent"
	cfg.LocalAIAgent = "claude"
	if err := socialDB.SaveAutomationConfig(cfg); err != nil {
		t.Fatal(err)
	}

	reloaded, err := socialDB.GetAutomationConfig()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.AIEngine != "local_agent" || reloaded.LocalAIAgent != "claude" || reloaded.NewsUseGeminiWeb {
		t.Fatalf("unexpected reloaded config: engine=%q agent=%q newsUseGeminiWeb=%v", reloaded.AIEngine, reloaded.LocalAIAgent, reloaded.NewsUseGeminiWeb)
	}
}
