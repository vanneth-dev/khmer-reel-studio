package tts

import (
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/memory"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type GenerateRequest struct {
	Filename  string  `json:"filename"`
	Model     string  `json:"model"`
	Voice     string  `json:"voice"`
	Style     string  `json:"style"`
	Text      string  `json:"text"`
	Speed     float64 `json:"speed"`
	EnableSFX bool    `json:"enableSfx"`
	SFXLevel  string  `json:"sfxLevel"`
	APIKey    string  `json:"apiKey,omitempty"`
}

type GenerateResponse struct {
	OK            bool              `json:"ok"`
	BaseName      string            `json:"baseName"`
	MP3File       string            `json:"mp3File"`
	WAVFile       string            `json:"wavFile"`
	SRTFile       string            `json:"srtFile,omitempty"`
	VTTFile       string            `json:"vttFile,omitempty"`
	TXTFile       string            `json:"txtFile,omitempty"`
	JSONFile      string            `json:"jsonFile,omitempty"`
	CueCount      int               `json:"cueCount,omitempty"`
	Cues          []VoiceSidecarCue `json:"cues,omitempty"`
	SFXCount      int               `json:"sfxCount,omitempty"`
	SFXEvents     []SFXEvent        `json:"sfxEvents,omitempty"`
	DurationSec   float64           `json:"durationSec"`
	ModelUsed     string            `json:"modelUsed"`
	Voice         string            `json:"voice"`
	OutputDir     string            `json:"outputDir"`
	AppliedMemory bool              `json:"appliedMemory"`
}

type AudioGroup struct {
	BaseName    string  `json:"baseName"`
	MP3File     string  `json:"mp3File,omitempty"`
	WAVFile     string  `json:"wavFile,omitempty"`
	SRTFile     string  `json:"srtFile,omitempty"`
	VTTFile     string  `json:"vttFile,omitempty"`
	TXTFile     string  `json:"txtFile,omitempty"`
	JSONFile    string  `json:"jsonFile,omitempty"`
	Voice       string  `json:"voice,omitempty"`
	Model       string  `json:"model,omitempty"`
	Mode        string  `json:"mode,omitempty"`
	Script      string  `json:"script,omitempty"`
	MP3Size     int64   `json:"mp3Size,omitempty"`
	WAVSize     int64   `json:"wavSize,omitempty"`
	DurationSec float64 `json:"durationSec"`
	ModTime     string  `json:"modTime"`
	modUnix     int64
}

func (h *Handler) handleGetSkill(w http.ResponseWriter, r *http.Request) {
	skillPath := filepath.Join(h.cfg.StudioRoot, "skills", "khmer-video", "SKILL.md")
	data, err := os.ReadFile(skillPath)
	if err != nil {
		httpjson.Error(w, http.StatusNotFound, "Skill file not found: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

type Handler struct {
	cfg        config.AppConfig
	db         *db.SocialDB
	memory     *memory.MemoryStore
	geminiAuth *geminiauth.Manager
	httpClient *http.Client
}

func NewHandler(cfg config.AppConfig, mem *memory.MemoryStore, geminiAuth *geminiauth.Manager, httpClient *http.Client) *Handler {
	return &Handler{cfg: cfg, memory: mem, geminiAuth: geminiAuth, httpClient: httpClient}
}

func (h *Handler) SetDB(socialDB *db.SocialDB) {
	h.db = socialDB
}

func (h *Handler) resolveDefaultVoiceModel() (string, string) {
	savedVoice := ""
	if h.db != nil {
		savedVoice = h.db.GetAppSetting("default_voice")
	}
	return config.DefaultVoiceModel(savedVoice, "")
}

func (h *Handler) resolveDefaultStyleID() string {
	if h.db != nil {
		if v := h.db.GetAppSetting("default_style"); v != "" {
			return v
		}
	}
	return "charon-first-take"
}

func (h *Handler) resolveDefaultVideoFormat() string {
	if h.db != nil {
		if v := h.db.GetAppSetting("default_video_format"); v == "16:9" || v == "9:16" {
			return v
		}
	}
	return "9:16"
}

func (h *Handler) resolveManualReviewFirst() bool {
	if h.db != nil {
		if v := h.db.GetAppSetting("manual_review_first"); v != "" {
			return !strings.EqualFold(v, "false")
		}
	}
	return true
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/config", h.handleConfig)
	mux.HandleFunc("GET /api/skill", h.handleGetSkill)
	mux.HandleFunc("GET /api/files", h.handleListFiles)
	mux.HandleFunc("POST /api/generate", h.handleGenerate)
	mux.HandleFunc("GET /api/audio/{filename}", h.handleServeAudio)
	mux.HandleFunc("DELETE /api/files/{baseName}", h.handleDeleteFile)
	mux.HandleFunc("PATCH /api/files/{baseName}", h.handleRenameFile)
	mux.HandleFunc("GET /api/tts/catalog", h.handleCatalog)
	mux.HandleFunc("GET /api/tts/preview/{voiceId}", h.handleVoicePreview)
	mux.HandleFunc("POST /api/tts/dialogue", h.handleGenerateDialogue)
}

func (h *Handler) handleConfig(w http.ResponseWriter, r *http.Request) {
	catalog := config.CatalogLocalAgents()
	var localAgents []config.LocalAgent
	for _, a := range catalog {
		if a.Installed {
			localAgents = append(localAgents, a)
		}
	}
	defaultAgent := config.ResolveDefaultLocalAgent(h.cfg.DefaultLocalAgent, localAgents)
	defaultVoice, defaultModel := h.resolveDefaultVoiceModel()
	httpjson.Write(w, http.StatusOK, map[string]any{
		"outputDir":          h.cfg.OutputDir,
		"keyCount":           len(h.cfg.APIKeys),
		"localAgents":        localAgents,
		"localAgentCatalog":  catalog,
		"defaultLocalAgent":  defaultAgent,
		"defaultVoice":       defaultVoice,
		"defaultModel":       defaultModel,
		"defaultStyle":       h.resolveDefaultStyleID(),
		"defaultVideoFormat": h.resolveDefaultVideoFormat(),
		"manualReviewFirst":  h.resolveManualReviewFirst(),
		"models":             h.cfg.Models,
		"voices":             h.cfg.Voices,
		"stylePresets":       h.cfg.StylePresets,
	})
}

func (h *Handler) handleListFiles(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(h.cfg.OutputDir)
	if err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to read output directory: "+err.Error())
		return
	}

	groups := make(map[string]*AudioGroup)
	addEntry := func(dir string, entry os.DirEntry) {
		if entry.IsDir() {
			return
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".mp3" && ext != ".wav" && ext != ".srt" && ext != ".vtt" && ext != ".txt" && ext != ".json" {
			return
		}
		info, err := entry.Info()
		if err != nil {
			return
		}
		base := strings.TrimSuffix(name, filepath.Ext(name))
		g, ok := groups[base]
		if !ok {
			g = &AudioGroup{BaseName: base}
			groups[base] = g
		}
		switch ext {
		case ".mp3":
			g.MP3File = name
			g.MP3Size = info.Size()
		case ".wav":
			g.WAVFile = name
			g.WAVSize = info.Size()
			if dur, err := readWAVDuration(filepath.Join(dir, name)); err == nil {
				g.DurationSec = dur
			}
		case ".srt":
			g.SRTFile = name
		case ".vtt":
			g.VTTFile = name
		case ".txt":
			g.TXTFile = name
		case ".json":
			g.JSONFile = name
			if raw, rErr := os.ReadFile(filepath.Join(dir, name)); rErr == nil {
				var meta VoiceSidecarJSON
				if json.Unmarshal(raw, &meta) == nil {
					g.Voice = meta.Voice
					g.Model = meta.Model
					g.Mode = meta.Mode
					g.Script = meta.Script
				}
			}
		}
		if info.ModTime().Unix() > g.modUnix {
			g.modUnix = info.ModTime().Unix()
			g.ModTime = info.ModTime().Format("2006-01-02 15:04")
		}
	}

	for _, entry := range entries {
		if entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			subDir := filepath.Join(h.cfg.OutputDir, entry.Name())
			subEntries, err := os.ReadDir(subDir)
			if err != nil {
				continue
			}
			for _, sub := range subEntries {
				addEntry(subDir, sub)
			}
			continue
		}
		addEntry(h.cfg.OutputDir, entry)
	}

	list := make([]AudioGroup, 0, len(groups))
	for _, g := range groups {
		if g.MP3File == "" && g.WAVFile == "" {
			continue
		}
		list = append(list, *g)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].modUnix > list[j].modUnix
	})

	httpjson.Write(w, http.StatusOK, map[string]any{
		"outputDir": h.cfg.OutputDir,
		"files":     list,
	})
}

func (h *Handler) handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req GenerateRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON request body.")
		return
	}

	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		httpjson.Error(w, http.StatusBadRequest, "Script text is required.")
		return
	}
	if strings.TrimSpace(req.Voice) == "" && strings.TrimSpace(req.Model) == "" {
		req.Voice, req.Model = h.resolveDefaultVoiceModel()
	} else {
		req.Voice, req.Model = config.DefaultVoiceModel(req.Voice, req.Model)
	}
	useDesktopTTS := req.Model == config.DesktopTTSModel
	useEdgeTTS := req.Model == "edge-neural-khmer"
	if !useEdgeTTS && strings.TrimSpace(req.Style) == "" {
		req.Style = config.ReelStyle
	}
	if req.Speed <= 0 {
		req.Speed = 1.0
	}
	if req.Speed < 0.5 || req.Speed > 2.0 {
		httpjson.Error(w, http.StatusBadRequest, "Speed must be between 0.5x and 2.0x.")
		return
	}

	baseName := SanitizeBaseName(req.Filename)
	if baseName == "" {
		baseName = "voiceover_" + time.Now().Format("20060102_150405")
	}

	appliedStyle, appliedText := h.memory.ApplyToPrompt(req.Style, req.Text)
	appliedMemory := appliedStyle != req.Style || appliedText != req.Text
	spokenText := expandTechAcronymsForSpeech(appliedText)

	var pcmBytes []byte
	var sampleRate int
	var edgeSRT string
	var err error

	if useDesktopTTS {
		var webErr error
		if h.geminiAuth == nil {
			webErr = fmt.Errorf("Gemini Text-to-Speech is not initialized")
		} else {
			chunks, acc, err := h.geminiAuth.SynthesizeSpeechChunksGeminiWeb(r.Context(), "", spokenText)
			if err != nil {
				webErr = err
			} else {
				pcmBytes, sampleRate, webErr = decodeAndStitchGeminiWebChunks(r.Context(), chunks, spokenText)
				if webErr == nil {
					if acc != nil && strings.TrimSpace(acc.Label) != "" {
						req.Voice = fmt.Sprintf("Gemini Text-to-Speech · %s", strings.TrimSpace(acc.Label))
					} else {
						req.Voice = "Gemini Text-to-Speech"
					}
				}
			}
		}
		if webErr != nil {
			// Auto-fix: seamlessly fail over to Gemini API TTS or Free Native Khmer Neural TTS instead of failing.
			keys := h.resolveKeys(req.APIKey)
			if len(keys) > 0 {
				log.Printf("Gemini Text-to-Speech failed (%v); auto-failing over to Gemini API (Charon)", webErr)
				req.Model = "gemini-3.8-flash-tts"
				req.Voice = "Charon"
				if strings.TrimSpace(appliedStyle) == "" {
					appliedStyle = config.ReelStyle
				}
				pcmBytes, sampleRate, err = h.callGeminiTTS(r.Context(), req.Model, req.Voice, appliedStyle, spokenText, keys)
			} else {
				pcmBytes, sampleRate, edgeSRT, err = callEdgeTTS(r.Context(), "km-KH-PisethNeural", spokenText, appliedStyle)
				if err == nil {
					req.Model = "edge-neural-khmer"
					req.Voice = "km-KH-PisethNeural"
				}
			}
			if err != nil {
				httpjson.Error(w, http.StatusServiceUnavailable, fmt.Sprintf("Gemini Text-to-Speech failed: %v — connect Gemini Auth (/gemini-auth) or switch TTS Model to Native Khmer Neural / Gemini API backup.", webErr))
				return
			}
		}
	} else if useEdgeTTS {
		pcmBytes, sampleRate, edgeSRT, err = callEdgeTTS(r.Context(), req.Voice, spokenText, appliedStyle)
		if err != nil {
			time.Sleep(800 * time.Millisecond)
			pcmBytes, sampleRate, edgeSRT, err = callEdgeTTS(r.Context(), req.Voice, spokenText, appliedStyle)
		}
		if err != nil && r.Context().Err() == nil {
			keys := h.resolveKeys(req.APIKey)
			if len(keys) > 0 {
				log.Printf("edge_tts failed (%v); failing over to Gemini API backup", err)
				req.Model = "gemini-3.8-flash-tts"
				if strings.Contains(strings.ToLower(req.Voice), "sreymom") {
					req.Voice = "Kore"
				} else {
					req.Voice = "Charon"
				}
				if strings.TrimSpace(appliedStyle) == "" {
					appliedStyle = config.ReelStyle
				}
				pcmBytes, sampleRate, err = h.callGeminiTTS(r.Context(), req.Model, req.Voice, appliedStyle, spokenText, keys)
			}
			if err != nil {
				httpjson.Error(w, http.StatusBadGateway, "Native Khmer TTS failed: "+err.Error())
				return
			}
		}
	} else {
		keys := h.resolveKeys(req.APIKey)
		if len(keys) == 0 {
			fallbackVoice := "km-KH-PisethNeural"
			if req.Voice == "Kore" || req.Voice == "Aoede" || req.Voice == "Zephyr" || req.Voice == "Leda" {
				fallbackVoice = "km-KH-SreymomNeural"
			}
			pcmBytes, sampleRate, edgeSRT, err = callEdgeTTS(r.Context(), fallbackVoice, spokenText, appliedStyle)
			if err != nil {
				httpjson.Error(w, http.StatusBadRequest, "GEMINI_API_KEY is not set and free Edge TTS backup failed: "+err.Error())
				return
			}
			req.Model = "edge-neural-khmer"
			req.Voice = fallbackVoice
		} else {
			pcmBytes, sampleRate, err = h.callGeminiTTS(r.Context(), req.Model, req.Voice, appliedStyle, spokenText, keys)
		}
		if err != nil {
			httpjson.Error(w, http.StatusBadGateway, err.Error())
			return
		}
	}

	itemDir := filepath.Join(h.cfg.OutputDir, baseName)
	if err := os.MkdirAll(itemDir, 0o755); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to create output folder: "+err.Error())
		return
	}

	wavName := baseName + ".wav"
	mp3Name := baseName + ".mp3"
	srtName := baseName + ".srt"
	vttName := baseName + ".vtt"
	wavPath := filepath.Join(itemDir, wavName)
	mp3Path := filepath.Join(itemDir, mp3Name)
	srtPath := filepath.Join(itemDir, srtName)
	vttPath := filepath.Join(itemDir, vttName)

	if err := encodeWAVWithFFmpeg(r.Context(), h.cfg.StudioRoot, pcmBytes, sampleRate, req.Speed, wavPath); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode WAV: "+err.Error())
		return
	}

	var cues []SubtitleCue
	var subErr error
	if edgeSRT != "" {
		cues = parseSRTCues(edgeSRT, req.Speed)
		if len(cues) > 0 {
			if err := os.WriteFile(srtPath, []byte(formatSRT(cues)), 0o644); err != nil {
				subErr = err
			} else if err := os.WriteFile(vttPath, []byte(formatVTT(cues)), 0o644); err != nil {
				subErr = err
			}
		}
	}
	if len(cues) == 0 {
		cues, subErr = generateSubtitles(appliedText, wavPath, srtPath, vttPath)
	}
	if subErr != nil {
		srtName = ""
		vttName = ""
	}

	var sfxEvents []SFXEvent
	if req.EnableSFX && len(cues) > 0 {
		evs, err := mixAutoSFX(wavPath, cues, req.SFXLevel)
		if err != nil {
			log.Printf("auto SFX mix failed for %s: %v", baseName, err)
		} else {
			sfxEvents = evs
		}
	}

	if err := encodeMP3WithFFmpeg(r.Context(), h.cfg.StudioRoot, wavPath, mp3Path); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode MP3: "+err.Error())
		return
	}

	dur, _ := readWAVDuration(wavPath)
	sidecarCues := make([]VoiceSidecarCue, 0, len(cues))
	for _, c := range cues {
		sidecarCues = append(sidecarCues, VoiceSidecarCue{
			Index:    c.Index,
			StartSec: c.StartSec,
			EndSec:   c.EndSec,
			Voice:    req.Voice,
			Text:     c.Text,
		})
	}
	txtName, jsonName := writeTranscriptSidecars(itemDir, baseName, VoiceSidecarJSON{
		BaseName:    baseName,
		Mode:        "single",
		Voice:       req.Voice,
		Model:       req.Model,
		Speed:       req.Speed,
		DurationSec: dur,
		Script:      req.Text,
		Cues:        sidecarCues,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	})

	_, _ = h.memory.RecordRun(memory.GenerationRun{
		BaseName:    baseName,
		Voice:       req.Voice,
		Model:       req.Model,
		Speed:       req.Speed,
		Style:       req.Style,
		Script:      req.Text,
		DurationSec: dur,
	})

	httpjson.Write(w, http.StatusOK, GenerateResponse{
		OK:            true,
		BaseName:      baseName,
		MP3File:       mp3Name,
		WAVFile:       wavName,
		SRTFile:       srtName,
		VTTFile:       vttName,
		TXTFile:       txtName,
		JSONFile:      jsonName,
		CueCount:      len(cues),
		Cues:          sidecarCues,
		SFXCount:      len(sfxEvents),
		SFXEvents:     sfxEvents,
		DurationSec:   dur,
		ModelUsed:     req.Model,
		Voice:         req.Voice,
		OutputDir:     itemDir,
		AppliedMemory: appliedMemory,
	})
}

func (h *Handler) handleServeAudio(w http.ResponseWriter, r *http.Request) {
	filename := filepath.Base(r.PathValue("filename"))
	ext := strings.ToLower(filepath.Ext(filename))
	if filename == "." || filename == "/" || (ext != ".mp3" && ext != ".wav" && ext != ".srt" && ext != ".vtt" && ext != ".txt" && ext != ".json") {
		httpjson.Error(w, http.StatusBadRequest, "Invalid media filename.")
		return
	}

	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	fullPath := filepath.Join(h.cfg.OutputDir, base, filename)
	if _, err := os.Stat(fullPath); err != nil {
		// Backward compatibility for legacy flat files directly in OutputDir
		fullPath = filepath.Join(h.cfg.OutputDir, filename)
		if _, err := os.Stat(fullPath); err != nil {
			httpjson.Error(w, http.StatusNotFound, "File not found.")
			return
		}
	}

	switch ext {
	case ".vtt":
		w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	case ".srt", ".txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	case ".json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	}
	http.ServeFile(w, r, fullPath)
}

func (h *Handler) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	baseName := filepath.Base(r.PathValue("baseName"))
	if baseName == "" || baseName == "." || baseName == "/" || strings.Contains(baseName, "..") {
		httpjson.Error(w, http.StatusBadRequest, "Invalid file name.")
		return
	}

	deleted := 0
	itemDir := filepath.Join(h.cfg.OutputDir, baseName)
	for _, ext := range []string{".mp3", ".wav", ".srt", ".vtt", ".txt", ".json"} {
		if err := os.Remove(filepath.Join(itemDir, baseName+ext)); err == nil {
			deleted++
		}
		if err := os.Remove(filepath.Join(h.cfg.OutputDir, baseName+ext)); err == nil {
			deleted++
		}
	}
	_ = os.Remove(itemDir) // removes per-generation folder if empty
	if deleted == 0 {
		httpjson.Error(w, http.StatusNotFound, "No matching audio files found to delete.")
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "deleted": deleted})
}
