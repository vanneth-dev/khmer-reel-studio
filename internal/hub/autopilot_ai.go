package hub

import (
	"context"
	"fmt"
	"strings"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/memory"
)

func resolveAutopilotAIEngine(reqEngine, reqLocalAgent, reqLocalModel string, reqUseGeminiWeb *bool, cfg db.AutomationConfig) (engine string, localAgent string, localModel string) {
	localAgent = strings.TrimSpace(reqLocalAgent)
	if localAgent == "" {
		localAgent = strings.TrimSpace(cfg.LocalAIAgent)
	}
	if localAgent == "" {
		localAgent = "auto"
	}

	localModel = strings.TrimSpace(reqLocalModel)
	if localModel == "" {
		localModel = strings.TrimSpace(cfg.LocalAIModel)
	}
	if strings.EqualFold(localModel, "auto") {
		localModel = ""
	}

	if strings.TrimSpace(reqEngine) != "" {
		engine = db.NormalizeAutomationAIEngine(reqEngine, true)
		return engine, localAgent, localModel
	}
	if reqUseGeminiWeb != nil {
		if !*reqUseGeminiWeb {
			return "local_agent", localAgent, localModel
		}
		saved := db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb)
		if saved == "gemini_web" {
			return "gemini_web", localAgent, localModel
		}
		return "auto", localAgent, localModel
	}
	return db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb), localAgent, localModel
}

func autopilotVideoEngineArgs(cfg db.AutomationConfig) (agent string, agentModel string, useWebAuth bool, disableWebFallback bool) {
	engine := db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb)
	localAgent := strings.TrimSpace(cfg.LocalAIAgent)
	if localAgent == "" {
		localAgent = "auto"
	}
	localModel := strings.TrimSpace(cfg.LocalAIModel)
	if strings.EqualFold(localModel, "auto") {
		localModel = ""
	}
	switch engine {
	case "gemini_web":
		return "gemini-web", "", true, false
	case "local_agent":
		return localAgent, localModel, false, true
	default:
		return localAgent, localModel, false, false
	}
}

func formatLocalAgentSourceLabel(agent config.LocalAgent, model string) string {
	base := strings.TrimSpace(agent.Label)
	if base == "" {
		base = strings.TrimSpace(agent.ID)
	}
	if base == "" {
		base = "Local AI Agent"
	}
	m := strings.TrimSpace(model)
	if m != "" && !strings.EqualFold(m, "auto") {
		return fmt.Sprintf("Local AI (%s · %s)", base, m)
	}
	return "Local AI (" + base + ")"
}

func (h *Handler) recordLocalAgentHistory(category, prompt, reply, sourceLabel, agentID string, callErr error) {
	if h == nil || h.socialDB == nil {
		return
	}
	title := strings.TrimSpace(prompt)
	if idx := strings.IndexAny(title, "\r\n"); idx > 0 {
		title = strings.TrimSpace(title[:idx])
	}
	if len([]rune(title)) > 96 {
		title = string([]rune(title)[:96]) + "..."
	}
	status := "ok"
	errMsg := ""
	if callErr != nil {
		status = "error"
		errMsg = callErr.Error()
	}
	accountLabel := strings.TrimSpace(agentID)
	if accountLabel == "" {
		accountLabel = "Local AI"
	}
	_ = h.socialDB.InsertAIChatHistory(db.AIChatHistoryEntry{
		ProjectRemark: "Khmer Reel Studio Project",
		Category:      category,
		Title:         title,
		Prompt:        prompt,
		Response:      reply,
		SourceModel:   sourceLabel,
		AccountLabel:  accountLabel,
		Status:        status,
		ErrorMessage:  errMsg,
	})
}

func (h *Handler) askAutopilotAI(ctx context.Context, engine, localAgent, localModel, category, prompt string) (string, string, error) {
	normEngine := db.NormalizeAutomationAIEngine(engine, true)
	if strings.TrimSpace(category) == "" {
		category = "autopilot_ai"
	}

	tryLocal := func() (string, string, error) {
		reply, usedAgent, err := memory.AskLocalAgentTextWithModel(ctx, h.cfg, localAgent, localModel, prompt)
		if err != nil {
			h.recordLocalAgentHistory(category, prompt, "", "Local AI Agent", localAgent, err)
			return "", "", err
		}
		label := formatLocalAgentSourceLabel(usedAgent, localModel)
		h.recordLocalAgentHistory(category, prompt, reply, label, usedAgent.ID, nil)
		return reply, label, nil
	}

	tryGeminiWeb := func() (string, string, error) {
		if h.geminiAuth == nil {
			return "", "", fmt.Errorf("Gemini Web Auth is not signed in")
		}
		reply, acct, err := h.geminiAuth.AskGeminiWeb(ctx, "", prompt)
		if err != nil {
			return "", "", err
		}
		if strings.TrimSpace(reply) == "" {
			return "", "", fmt.Errorf("Gemini Web returned empty response")
		}
		sourceLabel := "Gemini Web Auth"
		if acct != nil {
			model := strings.TrimSpace(acct.ActiveModel)
			label := strings.TrimSpace(acct.Label)
			switch {
			case model != "" && label != "":
				sourceLabel = fmt.Sprintf("%s · %s", model, label)
			case model != "":
				sourceLabel = model
			case label != "":
				sourceLabel = fmt.Sprintf("Gemini Web (%s)", label)
			}
		}
		return strings.TrimSpace(reply), sourceLabel, nil
	}

	switch normEngine {
	case "local_agent":
		return tryLocal()
	case "gemini_web":
		return tryGeminiWeb()
	default:
		reply, label, localErr := tryLocal()
		if localErr == nil {
			return reply, label, nil
		}
		webReply, webLabel, webErr := tryGeminiWeb()
		if webErr == nil {
			return webReply, webLabel, nil
		}
		return "", "", fmt.Errorf("Local AI failed (%v) and Gemini Web failed (%v)", localErr, webErr)
	}
}
