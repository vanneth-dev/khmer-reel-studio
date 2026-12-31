package hub

import (
	"context"
	"fmt"
	"strings"

	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/memory"
)

type autopilotAIOptions struct {
	Engine     string
	LocalAgent string
	LocalModel string
	Effort     string
}

func resolveAutopilotAIOptions(reqEngine, reqLocalAgent, reqLocalModel, reqEffort string, reqUseGeminiWeb *bool, cfg db.AutomationConfig) autopilotAIOptions {
	localAgent := strings.TrimSpace(reqLocalAgent)
	if localAgent == "" {
		localAgent = strings.TrimSpace(cfg.LocalAIAgent)
	}
	if localAgent == "" {
		localAgent = "auto"
	}

	localModel := strings.TrimSpace(reqLocalModel)
	if localModel == "" {
		localModel = strings.TrimSpace(cfg.LocalAIModel)
	}
	if strings.EqualFold(localModel, "auto") {
		localModel = ""
	}

	effort := db.NormalizeAutomationAIEffort(reqEffort)
	if effort == "" {
		effort = db.NormalizeAutomationAIEffort(cfg.LocalAIEffort)
	}

	var engine string
	if strings.TrimSpace(reqEngine) != "" {
		engine = db.NormalizeAutomationAIEngine(reqEngine, true)
	} else if reqUseGeminiWeb != nil {
		if !*reqUseGeminiWeb {
			engine = "local_agent"
		} else {
			saved := db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb)
			if saved == "gemini_web" {
				engine = "gemini_web"
			} else {
				engine = "auto"
			}
		}
	} else {
		engine = db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb)
	}

	return autopilotAIOptions{
		Engine:     engine,
		LocalAgent: localAgent,
		LocalModel: localModel,
		Effort:     effort,
	}
}

func autopilotVideoEngineArgs(cfg db.AutomationConfig) (agent string, agentModel string, agentEffort string, useWebAuth bool, disableWebFallback bool) {
	engine := db.NormalizeAutomationAIEngine(cfg.AIEngine, cfg.NewsUseGeminiWeb)
	localAgent := strings.TrimSpace(cfg.LocalAIAgent)
	if localAgent == "" {
		localAgent = "auto"
	}
	localModel := strings.TrimSpace(cfg.LocalAIModel)
	if strings.EqualFold(localModel, "auto") {
		localModel = ""
	}
	localEffort := db.NormalizeAutomationAIEffort(cfg.LocalAIEffort)
	switch engine {
	case "gemini_web":
		return "gemini-web", "", "", true, false
	case "local_agent":
		return localAgent, localModel, localEffort, false, true
	default:
		return localAgent, localModel, localEffort, false, false
	}
}

func formatLocalAgentSourceLabel(agent config.LocalAgent, model, effort string) string {
	base := strings.TrimSpace(agent.Label)
	if base == "" {
		base = strings.TrimSpace(agent.ID)
	}
	if base == "" {
		base = "Local AI Agent"
	}
	parts := []string{base}
	if m := strings.TrimSpace(model); m != "" && !strings.EqualFold(m, "auto") {
		parts = append(parts, m)
	}
	if e := strings.TrimSpace(effort); e != "" && !strings.EqualFold(e, "auto") {
		parts = append(parts, e)
	}
	return "Local AI (" + strings.Join(parts, " · ") + ")"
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

func (h *Handler) askAutopilotAI(ctx context.Context, opts autopilotAIOptions, category, prompt string) (string, string, error) {
	normEngine := db.NormalizeAutomationAIEngine(opts.Engine, true)
	if strings.TrimSpace(category) == "" {
		category = "autopilot_ai"
	}

	tryLocal := func() (string, string, error) {
		reply, usedAgent, err := memory.AskLocalAgentTextWithOptions(ctx, h.cfg, opts.LocalAgent, opts.LocalModel, opts.Effort, prompt)
		if err != nil {
			h.recordLocalAgentHistory(category, prompt, "", "Local AI Agent", opts.LocalAgent, err)
			return "", "", err
		}
		label := formatLocalAgentSourceLabel(usedAgent, opts.LocalModel, opts.Effort)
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
