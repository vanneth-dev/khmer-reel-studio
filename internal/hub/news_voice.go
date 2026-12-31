package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/tts"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (h *Handler) handleGenerateNewsVoice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PostText    string `json:"postText"`
		Voice       string `json:"voice,omitempty"`
		VoiceStyle  string `json:"voiceStyle,omitempty"`
		VoiceFormat string `json:"voiceFormat,omitempty"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.PostText) == "" {
		httpjson.Error(w, http.StatusBadRequest, "postText is required")
		return
	}
	if h.tts == nil {
		httpjson.Error(w, http.StatusServiceUnavailable, "Voice TTS engine is not available")
		return
	}

	format := tts.NormalizeNewsAudioFormat(req.VoiceFormat)
	audioPath, audioURL, engine, err := h.tts.SynthesizeNewsAudio(r.Context(), req.PostText, req.Voice, req.VoiceStyle, format)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, "Could not generate Khmer voice news: "+err.Error())
		return
	}

	actualFormat := strings.TrimPrefix(strings.ToLower(filepath.Ext(audioPath)), ".")
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":        true,
		"audioPath": audioPath,
		"audioUrl":  audioURL,
		"engine":    engine,
		"format":    firstNonEmpty(actualFormat, format),
	})
}

func (h *Handler) publishTelegramAudioMessage(ctx context.Context, d db.SocialDestination, creds map[string]string, audioPath, title string) (string, error) {
	botToken := strings.TrimSpace(creds["botToken"])
	chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
	if botToken == "" || chatID == "" || strings.TrimSpace(audioPath) == "" {
		return "", fmt.Errorf("missing Telegram botToken, chatId, or audioPath")
	}
	audioBytes, err := os.ReadFile(audioPath)
	if err != nil {
		return "", err
	}

	ext := strings.ToLower(filepath.Ext(audioPath))
	isVoiceNote := ext == ".ogg" || ext == ".oga" || ext == ".opus"
	apiMethod := "sendAudio"
	fileField := "audio"
	if isVoiceNote {
		apiMethod = "sendVoice"
		fileField = "voice"
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("chat_id", chatID)
	if isVoiceNote {
		if t := strings.TrimSpace(title); t != "" {
			// Telegram sendVoice caption limit is 1024 chars
			runes := []rune(t)
			if len(runes) > 900 {
				t = string(runes[:900]) + "…"
			}
			_ = mw.WriteField("caption", t)
		}
	} else {
		_ = mw.WriteField("performer", "@devnewskh")
		if strings.TrimSpace(title) != "" {
			_ = mw.WriteField("title", strings.TrimSpace(title))
		}
	}
	part, err := mw.CreateFormFile(fileField, filepath.Base(audioPath))
	if err != nil {
		return "", err
	}
	if _, err := part.Write(audioBytes); err != nil {
		return "", err
	}
	_ = mw.Close()

	base, bErr := h.telegramBase()
	if bErr != nil {
		base = "https://api.telegram.org"
	}
	endpoint := fmt.Sprintf("%s/bot%s/%s", base, botToken, apiMethod)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := telegramIPv4Client()
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%s", redactBotToken(err.Error(), botToken))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("Telegram %s HTTP %d: %s", apiMethod, resp.StatusCode, redactBotToken(truncateErr(raw), botToken))
	}
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			MessageID int64 `json:"message_id"`
		} `json:"result"`
	}
	if json.Unmarshal(raw, &out) == nil && !out.OK {
		return "", fmt.Errorf("Telegram %s error: %s", apiMethod, out.Description)
	}
	if out.Result.MessageID > 0 {
		return fmt.Sprintf("%d", out.Result.MessageID), nil
	}
	return "", nil
}
