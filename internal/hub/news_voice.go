package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/httpjson"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (h *Handler) handleGenerateNewsVoice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PostText   string `json:"postText"`
		Voice      string `json:"voice,omitempty"`
		VoiceStyle string `json:"voiceStyle,omitempty"`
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

	audioPath, audioURL, engine, err := h.tts.SynthesizeNewsAudio(r.Context(), req.PostText, req.Voice, req.VoiceStyle)
	if err != nil {
		httpjson.Error(w, http.StatusBadGateway, "Could not generate Khmer voice news: "+err.Error())
		return
	}

	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":        true,
		"audioPath": audioPath,
		"audioUrl":  audioURL,
		"engine":    engine,
	})
}

func (h *Handler) publishTelegramAudioMessage(ctx context.Context, d db.SocialDestination, creds map[string]string, audioPath, title string) error {
	botToken := strings.TrimSpace(creds["botToken"])
	chatID := firstNonEmpty(creds["chatId"], d.AccountIdentifier)
	if botToken == "" || chatID == "" || strings.TrimSpace(audioPath) == "" {
		return fmt.Errorf("missing Telegram botToken, chatId, or audioPath")
	}
	audioBytes, err := os.ReadFile(audioPath)
	if err != nil {
		return err
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("chat_id", chatID)
	_ = mw.WriteField("performer", "@devnewskh")
	if strings.TrimSpace(title) != "" {
		_ = mw.WriteField("title", strings.TrimSpace(title))
	}
	part, err := mw.CreateFormFile("audio", filepath.Base(audioPath))
	if err != nil {
		return err
	}
	if _, err := part.Write(audioBytes); err != nil {
		return err
	}
	_ = mw.Close()

	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendAudio", botToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	client := telegramIPv4Client()
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s", redactBotToken(err.Error(), botToken))
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram sendAudio HTTP %d: %s", resp.StatusCode, redactBotToken(truncateErr(raw), botToken))
	}
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if json.Unmarshal(raw, &out) == nil && !out.OK {
		return fmt.Errorf("Telegram sendAudio error: %s", out.Description)
	}
	return nil
}
