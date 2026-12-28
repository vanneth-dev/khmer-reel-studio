package tts

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/memory"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type VoiceCatalogItem struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	NameKm           string `json:"nameKm"`
	Gender           string `json:"gender"` // "male" | "female"
	LanguageTag      string `json:"languageTag"`
	AccentTag        string `json:"accentTag"`
	VibeEn           string `json:"vibeEn"`
	VibeKm           string `json:"vibeKm"`
	Engine           string `json:"engine"` // "gemini" | "edge" | "desktop"
	UsageLabelEn     string `json:"usageLabelEn"`
	UsageLabelKm     string `json:"usageLabelKm"`
	RecommendedModel string `json:"recommendedModel"`
	PreviewTextKm    string `json:"previewTextKm"`
	PreviewCached    bool   `json:"previewCached"`
	BadgeColor       string `json:"badgeColor"`
	IsDefault        bool   `json:"isDefault,omitempty"`
}

type TonePresetItem struct {
	ID           string  `json:"id"`
	LabelEn      string  `json:"labelEn"`
	LabelKm      string  `json:"labelKm"`
	VibeEn       string  `json:"vibeEn"`
	VibeKm       string  `json:"vibeKm"`
	Prompt       string  `json:"prompt"`
	DefaultSpeed float64 `json:"defaultSpeed"`
}

type DialogueTurn struct {
	Speaker string `json:"speaker"`
	Voice   string `json:"voice"`
	Style   string `json:"style,omitempty"`
	Text    string `json:"text"`
}

type ExampleScriptItem struct {
	ID      string         `json:"id"`
	LabelEn string         `json:"labelEn"`
	LabelKm string         `json:"labelKm"`
	Mode    string         `json:"mode"` // "single" | "dialogue"
	ToneID  string         `json:"toneId"`
	Text    string         `json:"text,omitempty"`
	Turns   []DialogueTurn `json:"turns,omitempty"`
}

type DialogueGenerateRequest struct {
	Filename  string         `json:"filename"`
	Model     string         `json:"model"`
	Style     string         `json:"style"`
	Speed     float64        `json:"speed"`
	PauseMs   int            `json:"pauseMs"`
	EnableSFX bool           `json:"enableSfx"`
	SFXLevel  string         `json:"sfxLevel"`
	APIKey    string         `json:"apiKey,omitempty"`
	Turns     []DialogueTurn `json:"turns"`
}

type VoiceSidecarCue struct {
	Index    int     `json:"index"`
	StartSec float64 `json:"startSec"`
	EndSec   float64 `json:"endSec"`
	Speaker  string  `json:"speaker,omitempty"`
	Voice    string  `json:"voice,omitempty"`
	Text     string  `json:"text"`
}

type VoiceSidecarJSON struct {
	BaseName    string            `json:"baseName"`
	Mode        string            `json:"mode"` // "single" | "dialogue"
	Voice       string            `json:"voice"`
	Model       string            `json:"model"`
	Speed       float64           `json:"speed"`
	DurationSec float64           `json:"durationSec"`
	Script      string            `json:"script"`
	Turns       []DialogueTurn    `json:"turns,omitempty"`
	Cues        []VoiceSidecarCue `json:"cues"`
	CreatedAt   string            `json:"createdAt"`
}

func buildVoiceCatalog() []VoiceCatalogItem {
	return []VoiceCatalogItem{
		{
			ID:               "Charon",
			Name:             "Charon (Phnom Penh Bro)",
			NameKm:           "Charon (បងប្រុសភ្នំពេញ)",
			Gender:           "male",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Phnom Penh Native",
			VibeEn:           "Deep, warm older brother voice — default for authentic Khmer Reels",
			VibeKm:           "សំឡេងបុរសកក់ក្តៅ បែបបងប្រុសភ្នំពេញធម្មជាតិ — លំនាំដើមសម្រាប់ Reels",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តីបងប្អូន! នេះគឺជាសំឡេង Charon សម្រាប់បង្កើតវីដេអូ Reels ភាសាខ្មែរធម្មជាតិ។",
			BadgeColor:       "#4F46E5",
			IsDefault:        true,
		},
		{
			ID:               "km-KH-PisethNeural",
			Name:             "Piseth (Native Khmer)",
			NameKm:           "ពិសិដ្ឋ (ខ្មែរដើម · ឥតគិតថ្លៃ)",
			Gender:           "male",
			LanguageTag:      "Khmer Native",
			AccentTag:        "Cambodia Free",
			VibeEn:           "100% native Cambodian male neural voice — free, no API key",
			VibeKm:           "សំឡេងប្រុសខ្មែរ ១០០% ច្បាស់ល្អ ឥតគិតថ្លៃ មិនត្រូវការ API Key",
			Engine:           "edge",
			RecommendedModel: "edge-neural-khmer",
			PreviewTextKm:    "សួស្តីអ្នកទាំងអស់គ្នា! ខ្ញុំឈ្មោះពិសិដ្ឋ ជាសំឡេងខ្មែរធម្មជាតិឥតគិតថ្លៃ។",
			BadgeColor:       "#0D9488",
		},
		{
			ID:               "km-KH-SreymomNeural",
			Name:             "Sreymom (Native Khmer)",
			NameKm:           "ស្រីមុំ (ខ្មែរដើម · ឥតគិតថ្លៃ)",
			Gender:           "female",
			LanguageTag:      "Khmer Native",
			AccentTag:        "Cambodia Free",
			VibeEn:           "100% native Cambodian female neural voice — clear & friendly",
			VibeKm:           "សំឡេងស្រីខ្មែរ ១០០% ទន់ភ្លន់ ច្បាស់ល្អ ស័ក្តិសមសម្រាប់ពន្យល់ និងផ្សាយពាណិជ្ជកម្ម",
			Engine:           "edge",
			RecommendedModel: "edge-neural-khmer",
			PreviewTextKm:    "សួស្តីចាស! ខ្ញុំឈ្មោះស្រីមុំ រីករាយដែលបានជួយអានអត្ថបទវីដេអូរបស់អ្នក។",
			BadgeColor:       "#E11D48",
		},
		{
			ID:               config.DesktopTTSVoice,
			Name:             "Gemini Desktop Listen",
			NameKm:           "សំឡេង Gemini ផ្ទាល់ (គ្មាន Key)",
			Gender:           "male",
			LanguageTag:      "Khmer + Multilingual",
			AccentTag:        "Web Session",
			VibeEn:           "Uses your connected Gemini Web/Desktop session — zero API key",
			VibeKm:           "ប្រើសំឡេងពីគណនី Gemini របស់អ្នកផ្ទាល់ មិនចាំបាច់មាន API Key",
			Engine:           "desktop",
			RecommendedModel: config.DesktopTTSModel,
			PreviewTextKm:    "សួស្តីបងប្អូន! នេះគឺជាសំឡេងពីគណនី Gemini ផ្ទាល់របស់អ្នក។",
			BadgeColor:       "#2563EB",
		},
		{
			ID:               "Kore",
			Name:             "Kore",
			NameKm:           "Kore (ស្រីភ្លឺស្វាង)",
			Gender:           "female",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Studio Clear",
			VibeEn:           "Clear, bright female narrator — great for tutorials & product ads",
			VibeKm:           "សំឡេងស្រីច្បាស់ ភ្លឺស្វាង ល្អសម្រាប់វីដេអូណែនាំ និងផលិតផល",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តីចាស! ខ្ញុំឈ្មោះ Kore ត្រៀមខ្លួនជួយធ្វើឲ្យវីដេអូរបស់អ្នកកាន់តែទាក់ទាញ។",
			BadgeColor:       "#DB2777",
		},
		{
			ID:               "Orus",
			Name:             "Orus",
			NameKm:           "Orus (ប្រុសម៉ឺងម៉ាត់)",
			Gender:           "male",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Confident Pro",
			VibeEn:           "Firm, confident male — ideal for business, fintech & news",
			VibeKm:           "សំឡេងប្រុសម៉ឺងម៉ាត់ មានទំនុកចិត្ត ល្អសម្រាប់ព័ត៌មាន និងអាជីវកម្ម",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តី! នេះគឺជាសំឡេង Orus សម្រាប់វីដេអូព័ត៌មាន និងចំណេះដឹងអាជីវកម្ម។",
			BadgeColor:       "#1D4ED8",
		},
		{
			ID:               "Puck",
			Name:             "Puck",
			NameKm:           "Puck (ប្រុសរស់រវើក)",
			Gender:           "male",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Upbeat Reels",
			VibeEn:           "Upbeat, lively male — punchy comedy & fast TikTok hooks",
			VibeKm:           "សំឡេងប្រុសរស់រវើក កំប្លែង ល្អសម្រាប់វីដេអូខ្លី TikTok និង Reels",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "ហេឡូបងប្អូន! សំឡេង Puck នេះដាក់ចូលវីដេអូកំប្លែងដឹងតែផ្ទុះ views ហ្មង!",
			BadgeColor:       "#D97706",
		},
		{
			ID:               "Aoede",
			Name:             "Aoede",
			NameKm:           "Aoede (ស្រីរួសរាយ)",
			Gender:           "female",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Warm Friendly",
			VibeEn:           "Breezy, friendly female — lifestyle, vlogs & storytelling",
			VibeKm:           "សំឡេងស្រីរួសរាយ កក់ក្តៅ ស័ក្តិសមសម្រាប់និទានរឿង និងជីវិតប្រចាំថ្ងៃ",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តីមិត្តភក្តិទាំងអស់គ្នា! ថ្ងៃនេះមកស្តាប់រឿងរ៉ាវល្អៗជាមួយ Aoede ណា៎។",
			BadgeColor:       "#7C3AED",
		},
		{
			ID:               "Fenrir",
			Name:             "Fenrir",
			NameKm:           "Fenrir (ប្រុសស្វាហាប់)",
			Gender:           "male",
			LanguageTag:      "Khmer + English",
			AccentTag:        "High Energy",
			VibeEn:           "Excitable, high-energy male — bold promo hooks & reactions",
			VibeKm:           "សំឡេងប្រុសមានថាមពលខ្លាំង ល្អសម្រាប់ប្រូម៉ូសិន និង Hook ទាក់ទាញ",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "ឈប់សិន! កុំទាន់អូសរំលង! នេះគឺជាសំឡេង Fenrir ដែលមានថាមពលខ្លាំង។",
			BadgeColor:       "#DC2626",
		},
		{
			ID:               "Zephyr",
			Name:             "Zephyr",
			NameKm:           "Zephyr (ស្រីច្បាស់)",
			Gender:           "female",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Crisp Modern",
			VibeEn:           "Crisp, clear female — clean tech explainers & AI tutorials",
			VibeKm:           "សំឡេងស្រីច្បាស់លាស់ ទាន់សម័យ ល្អសម្រាប់ពន្យល់បច្ចេកវិទ្យា និង AI",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តីចាស! ថ្ងៃនេះយើងមករៀនប្រើឧបករណ៍ AI ថ្មីៗជាមួយគ្នា។",
			BadgeColor:       "#0284C7",
		},
		{
			ID:               "Leda",
			Name:             "Leda",
			NameKm:           "Leda (ស្រីក្មេងកក់ក្តៅ)",
			Gender:           "female",
			LanguageTag:      "Khmer + English",
			AccentTag:        "Youthful Soft",
			VibeEn:           "Youthful, warm female — calm podcast & gentle narration",
			VibeKm:           "សំឡេងស្រីក្មេង ទន់ភ្លន់ កក់ក្តៅ សម្រាប់ផតខាស និងការនិទានរឿង",
			Engine:           "gemini",
			RecommendedModel: "gemini-3.8-flash-tts",
			PreviewTextKm:    "សួស្តីចាស! ខ្ញុំឈ្មោះ Leda រីករាយដែលបានជួបអ្នកនៅទីនេះ។",
			BadgeColor:       "#059669",
		},
	}
}

func buildTonePresets() []TonePresetItem {
	return []TonePresetItem{
		{
			ID:           "phnom-penh-bro",
			LabelEn:      "Phnom Penh Older Brother",
			LabelKm:      "បងប្រុសភ្នំពេញ (លំនាំដើម)",
			VibeEn:       "Authentic, warm, natural 1.0× Khmer Reels delivery",
			VibeKm:       "ធម្មជាតិ កក់ក្តៅ បែបនិយាយគ្នាលេងនៅភ្នំពេញ (1.0×)",
			Prompt:       config.ReelStyle,
			DefaultSpeed: 1.0,
		},
		{
			ID:           "warm-storyteller",
			LabelEn:      "Warm Storyteller",
			LabelKm:      "អ្នកនិទានរឿងកក់ក្តៅ",
			VibeEn:       "Intimate podcast cadence with soft pauses",
			VibeKm:       "សំឡេងស្ងប់ស្ងាត់ កក់ក្តៅ ដូចផតខាសនិទានរឿង",
			Prompt:       "Real native Cambodian speaker using natural modern Phnom Penh Khmer into a close studio mic, intimate podcast storytelling vibe—calm, reflective, genuinely human, zero announcer polish. Use soft natural inhales between thoughts, unhurried conversational rhythm, gentle pitch drops on Khmer sentence-final particles, and smooth blending into English terms.",
			DefaultSpeed: 0.96,
		},
		{
			ID:           "energetic-hook",
			LabelEn:      "Energetic Hook",
			LabelKm:      "ទាក់ទាញ & រស់រវើក (Reels Hook)",
			VibeEn:       "Punchy, upbeat energy for viral TikTok & Reels",
			VibeKm:       "សំឡេងរស់រវើក មានថាមពល ទាក់ទាញអ្នកមើលក្នុង ៣ វិនាទីដំបូង",
			Prompt:       "Speak in a 100% authentic modern Cambodian Phnom Penh voice with bright, punchy, high-energy Reels delivery. Grab attention immediately in the first 3 seconds, keep a crisp upbeat rhythm with a natural smile in the voice, clean non-tonal Khmer pronunciation, and smooth transitions into English words.",
			DefaultSpeed: 1.05,
		},
		{
			ID:           "calm-documentary",
			LabelEn:      "Calm Documentary",
			LabelKm:      "ឯកសារ & ពន្យល់ច្បាស់ៗ",
			VibeEn:       "Steady, trustworthy educational & documentary narration",
			VibeKm:       "សំឡេងស្ងប់ មានទំនុកចិត្ត ច្បាស់ល្អសម្រាប់ពន្យល់ចំណេះដឹង",
			Prompt:       "Speak in a calm, steady, crystal-clear native Cambodian Khmer voice suited for educational explainers and mini-documentaries. Maintain clean articulation, brief thoughtful pauses between points, warm authority, and smooth pronunciation of English terms.",
			DefaultSpeed: 0.98,
		},
		{
			ID:           "news-formal",
			LabelEn:      "News / Formal",
			LabelKm:      "ព័ត៌មាន / ផ្លូវការ",
			VibeEn:       "Polished, professional broadcast & business tone",
			VibeKm:       "សំឡេងផ្លូវការ ស្អាត មានវិជ្ជាជីវៈ សម្រាប់ព័ត៌មាន និងប្រកាស",
			Prompt:       "Speak in a polished, clear, professional Cambodian Khmer broadcast voice. Keep neutral non-tonal Phnom Penh pronunciation, crisp diction, balanced pacing, and clean formal delivery for business announcements or news updates.",
			DefaultSpeed: 1.0,
		},
	}
}

func buildExampleScripts() []ExampleScriptItem {
	return []ExampleScriptItem{
		{
			ID:      "reel-hook",
			LabelEn: "Reel Hook",
			LabelKm: "Hook វីដេអូខ្លី",
			Mode:    "single",
			ToneID:  "energetic-hook",
			Text:    "ឈប់សិនបងប្អូន! ដឹងអត់ថាឆ្នាំ ២០២៦ នេះ មានឧបករណ៍ AI ៣ យ៉ាងដែលជួយធ្វើវីដេអូ Reels លឿនជាងមុន ៥ ដង? ចាំមើលដល់ចប់ណា៎ ព្រោះចំណុចទី ៣ ងាយស្រួលបំផុត!",
		},
		{
			ID:      "storytelling",
			LabelEn: "Storytelling",
			LabelKm: "និទានរឿង",
			Mode:    "single",
			ToneID:  "warm-storyteller",
			Text:    "ពេលយើងចាប់ផ្តើមដំបូង អ្នកណាក៏ធ្លាប់មានអារម្មណ៍ខ្លាចបរាជ័យដែរ។ ប៉ុន្តែរាល់ជំហានតូចៗដែលយើងធ្វើថ្ងៃនេះ នឹងក្លាយជាលទ្ធផលធំនៅថ្ងៃស្អែក។ កុំបោះបង់ណា៎!",
		},
		{
			ID:      "product-ad",
			LabelEn: "Product Ad",
			LabelKm: "ផ្សាយពាណិជ្ជកម្ម",
			Mode:    "single",
			ToneID:  "energetic-hook",
			Text:    "ចង់បានកាហ្វេឈ្ងុយឆ្ងាញ់ រសជាតិដើម ដឹកជញ្ជូនដល់មុខផ្ទះក្នុង ១៥ នាទីមែនទេ? កុម្ម៉ង់ឥឡូវនេះទទួលបានការបញ្ចុះតម្លៃ ២០ ភាគរយភ្លាមៗ! ចុចលីងខាងក្រោមដើម្បីសាកល្បង។",
		},
		{
			ID:      "tech-tutorial",
			LabelEn: "Tech Tutorial",
			LabelKm: "បង្រៀនបច្ចេកវិទ្យា",
			Mode:    "single",
			ToneID:  "phnom-penh-bro",
			Text:    "សួស្តីបងប្អូន! ថ្ងៃនេះបងប្រាប់គន្លឹះប្រើ Git និង API ឲ្យមានសុវត្ថិភាព។ ចំណាំទុកមួយណា៎ កុំដែល Commit ឯកសារ .env ចូល GitHub ឲ្យសោះ ព្រោះវាអាចបែកធ្លាយ API Key របស់យើងបាន!",
		},
		{
			ID:      "comedy-podcast",
			LabelEn: "2-Person Podcast",
			LabelKm: "សន្ទនា ២ នាក់ (កំប្លែង)",
			Mode:    "dialogue",
			ToneID:  "phnom-penh-bro",
			Turns: []DialogueTurn{
				{
					Speaker: "Dara",
					Voice:   "Charon",
					Text:    "អេ៎ ស្រីមុំ! ម៉េចម្សិលមិញឃើញបង្ហោះ Reels តែមួយភ្លែតបាន ១០ ម៉ឺន views លឿនម្ល៉េះ?",
				},
				{
					Speaker: "Sreymom",
					Voice:   "Kore",
					Text:    "ហាសហា ងាយតើបង! គ្រាន់តែដាក់ Hook ៣ វិនាទីដំបូងឲ្យចំចំណុច ហើយប្រើសំឡេងខ្មែរធម្មជាតិច្បាស់ល្អ អ្នកមើលមិនអូសរំលងទេ!",
				},
				{
					Speaker: "Dara",
					Voice:   "Charon",
					Text:    "អូហូ ឡូយមែន! អ៊ីចឹងបងសាកធ្វើតាមភ្លាម ដើម្បីឲ្យផេកបងផ្ទុះ views ដែរ!",
				},
			},
		},
	}
}

func (h *Handler) handleCatalog(w http.ResponseWriter, r *http.Request) {
	voices := buildVoiceCatalog()
	previewDir := filepath.Join(h.cfg.OutputDir, ".previews")
	for i := range voices {
		switch voices[i].Engine {
		case "edge":
			voices[i].UsageLabelEn = "Free · No API Key"
			voices[i].UsageLabelKm = "ឥតគិតថ្លៃ · គ្មាន Key"
		case "desktop":
			voices[i].UsageLabelEn = "Gemini Web Session · No Key"
			voices[i].UsageLabelKm = "គណនី Gemini · គ្មាន Key"
		default:
			voices[i].UsageLabelEn = "Gemini API Key"
			voices[i].UsageLabelKm = "ប្រើ Gemini API Key"
		}
		cachePath := filepath.Join(previewDir, SanitizeBaseName(voices[i].ID)+".mp3")
		if info, err := os.Stat(cachePath); err == nil && info.Size() > 512 {
			voices[i].PreviewCached = true
		}
	}
	httpjson.Write(w, http.StatusOK, map[string]any{
		"ok":             true,
		"defaultModel":   "gemini-3.8-flash-tts",
		"defaultVoice":   "Charon",
		"defaultSpeed":   1.0,
		"voices":         voices,
		"tonePresets":    buildTonePresets(),
		"exampleScripts": buildExampleScripts(),
	})
}

func (h *Handler) synthesizePCMForVoice(ctx context.Context, model, voice, style, text, apiKeyOverride string) ([]byte, int, string, string, error) {
	appliedStyle, appliedText := h.memory.ApplyToPrompt(style, text)
	spokenText := expandTechAcronymsForSpeech(appliedText)

	// Infer engine from voice when needed so multi-speaker dialogue can freely mix Edge + Gemini + Desktop voices.
	effectiveModel := strings.TrimSpace(model)
	if strings.HasPrefix(voice, "km-KH-") {
		effectiveModel = "edge-neural-khmer"
	} else if voice == config.DesktopTTSVoice {
		effectiveModel = config.DesktopTTSModel
	} else if effectiveModel == "" || effectiveModel == config.DesktopTTSModel || effectiveModel == "edge-neural-khmer" {
		effectiveModel = "gemini-3.8-flash-tts"
	}

	if effectiveModel == config.DesktopTTSModel {
		if h.geminiAuth == nil {
			return nil, 0, "", effectiveModel, fmt.Errorf("Gemini Desktop App TTS is not initialized")
		}
		rawAudio, mimeType, _, webErr := h.geminiAuth.SynthesizeSpeechGeminiWeb(ctx, "", spokenText)
		if webErr != nil {
			return nil, 0, "", effectiveModel, webErr
		}
		pcm, rate, err := decodeAudioBytesToPCM(ctx, rawAudio, mimeType)
		return pcm, rate, "", effectiveModel, err
	}

	if effectiveModel == "edge-neural-khmer" {
		pcm, rate, edgeSRT, err := callEdgeTTS(ctx, voice, spokenText, appliedStyle)
		if err != nil {
			// Auto-fix: if python/edge_tts is missing on this machine, seamlessly fail over to Gemini API TTS when a key is available.
			keys := h.resolveKeys(apiKeyOverride)
			if len(keys) > 0 {
				fallbackVoice := "Charon"
				if strings.Contains(strings.ToLower(voice), "sreymom") {
					fallbackVoice = "Kore"
				}
				fallbackStyle := appliedStyle
				if strings.TrimSpace(fallbackStyle) == "" {
					fallbackStyle = config.ReelStyle
				}
				log.Printf("edge_tts unavailable (%v); auto-failing over to Gemini API (%s)", err, fallbackVoice)
				pcm2, rate2, err2 := h.callGeminiTTS(ctx, "gemini-3.8-flash-tts", fallbackVoice, fallbackStyle, spokenText, keys)
				if err2 == nil {
					return pcm2, rate2, "", "gemini-3.8-flash-tts", nil
				}
			}
		}
		return pcm, rate, edgeSRT, effectiveModel, err
	}

	keys := h.resolveKeys(apiKeyOverride)
	if len(keys) == 0 {
		// Seamless fallback to Native Khmer Neural TTS if no Gemini API key is configured.
		fallbackVoice := "km-KH-PisethNeural"
		if voice == "Kore" || voice == "Aoede" || voice == "Zephyr" || voice == "Leda" {
			fallbackVoice = "km-KH-SreymomNeural"
		}
		pcm, rate, edgeSRT, err := callEdgeTTS(ctx, fallbackVoice, spokenText, appliedStyle)
		if err == nil {
			return pcm, rate, edgeSRT, "edge-neural-khmer", nil
		}
		return nil, 0, "", effectiveModel, fmt.Errorf("Gemini API key required for %s (add GEMINI_API_KEY in Settings or pick Piseth/Sreymom Free Khmer voice)", voice)
	}
	pcm, rate, err := h.callGeminiTTS(ctx, effectiveModel, voice, appliedStyle, spokenText, keys)
	return pcm, rate, "", effectiveModel, err
}

func (h *Handler) handleVoicePreview(w http.ResponseWriter, r *http.Request) {
	voiceID := strings.TrimSpace(r.PathValue("voiceId"))
	if voiceID == "" || strings.Contains(voiceID, "..") || strings.ContainsAny(voiceID, `/\`) {
		httpjson.Error(w, http.StatusBadRequest, "Invalid voice ID.")
		return
	}

	var matched *VoiceCatalogItem
	for _, item := range buildVoiceCatalog() {
		if item.ID == voiceID {
			cp := item
			matched = &cp
			break
		}
	}
	if matched == nil {
		httpjson.Error(w, http.StatusNotFound, "Voice not found.")
		return
	}

	previewDir := filepath.Join(h.cfg.OutputDir, ".previews")
	_ = os.MkdirAll(previewDir, 0o755)
	cacheName := SanitizeBaseName(matched.ID) + ".mp3"
	cachePath := filepath.Join(previewDir, cacheName)

	forceRefresh := r.URL.Query().Get("refresh") == "1"
	if !forceRefresh {
		if info, err := os.Stat(cachePath); err == nil && info.Size() > 512 {
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Header().Set("X-Preview-Cache", "hit")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			http.ServeFile(w, r, cachePath)
			return
		}
	}

	style := config.ReelStyle
	if matched.Engine == "edge" {
		style = ""
	}
	pcm, rate, _, _, err := h.synthesizePCMForVoice(r.Context(), matched.RecommendedModel, matched.ID, style, matched.PreviewTextKm, "")
	if err != nil {
		hint := "Check GEMINI_API_KEY in Settings or try free native voices (Piseth / Sreymom)."
		switch matched.Engine {
		case "desktop":
			hint = "Gemini Web Listen did not return an audio stream in headless mode. For fast reliable audio, use Piseth/Sreymom (Free · No API Key) or Charon/Kore (Gemini API Key)."
		case "edge":
			hint = "Check internet connection for Free Native Khmer Neural TTS."
		}
		httpjson.Error(w, http.StatusServiceUnavailable, fmt.Sprintf("Preview failed for %s: %v. %s", matched.Name, err, hint))
		return
	}

	tmpWAV := filepath.Join(previewDir, SanitizeBaseName(matched.ID)+".tmp.wav")
	defer os.Remove(tmpWAV)
	if err := encodeWAVWithFFmpeg(r.Context(), h.cfg.StudioRoot, pcm, rate, 1.0, tmpWAV); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode preview WAV: "+err.Error())
		return
	}
	if err := encodeMP3WithFFmpeg(r.Context(), h.cfg.StudioRoot, tmpWAV, cachePath); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode preview MP3: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("X-Preview-Cache", "generated")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, cachePath)
}

func resamplePCMTo24k(ctx context.Context, studioRoot string, pcm []byte, rate int) ([]byte, error) {
	if rate == 24000 {
		return pcm, nil
	}
	ff := deps.FindFFmpeg(studioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	tmpIn, err := os.CreateTemp("", "tts-in-*.pcm")
	if err != nil {
		return nil, err
	}
	inPath := tmpIn.Name()
	defer os.Remove(inPath)
	_, _ = tmpIn.Write(pcm)
	_ = tmpIn.Close()

	tmpOut, err := os.CreateTemp("", "tts-out-*.pcm")
	if err != nil {
		return nil, err
	}
	outPath := tmpOut.Name()
	_ = tmpOut.Close()
	defer os.Remove(outPath)

	cmd := exec.CommandContext(ctx, ff, "-y", "-hide_banner", "-loglevel", "error",
		"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", inPath,
		"-f", "s16le", "-ar", "24000", "-ac", "1", outPath,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg resample failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return os.ReadFile(outPath)
}

func encodeWAVWithFFmpeg(ctx context.Context, studioRoot string, pcm []byte, rate int, speed float64, wavPath string) error {
	ff := deps.FindFFmpeg(studioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	tmpPCM, err := os.CreateTemp("", "krs-tts-*.pcm")
	if err != nil {
		return err
	}
	tmpPath := tmpPCM.Name()
	defer os.Remove(tmpPath)
	if _, err := tmpPCM.Write(pcm); err != nil {
		tmpPCM.Close()
		return err
	}
	tmpPCM.Close()

	wavArgs := []string{"-y", "-hide_banner", "-loglevel", "error", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", tmpPath}
	if speed != 1.0 {
		wavArgs = append(wavArgs, "-filter:a", fmt.Sprintf("atempo=%.2f", speed))
	}
	wavArgs = append(wavArgs, wavPath)
	if out, err := exec.CommandContext(ctx, ff, wavArgs...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg wav error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func encodeMP3WithFFmpeg(ctx context.Context, studioRoot, wavPath, mp3Path string) error {
	ff := deps.FindFFmpeg(studioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	mp3Args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", wavPath, "-codec:a", "libmp3lame", "-b:a", "192k", mp3Path}
	if out, err := exec.CommandContext(ctx, ff, mp3Args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg mp3 error: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func writeTranscriptSidecars(itemDir, baseName string, meta VoiceSidecarJSON) (txtName, jsonName string) {
	txtName = baseName + ".txt"
	jsonName = baseName + ".json"

	var txtBuf strings.Builder
	if meta.Mode == "dialogue" && len(meta.Turns) > 0 {
		for _, turn := range meta.Turns {
			txtBuf.WriteString(fmt.Sprintf("%s: %s\n", strings.TrimSpace(turn.Speaker), strings.TrimSpace(turn.Text)))
		}
	} else {
		txtBuf.WriteString(strings.TrimSpace(meta.Script))
		txtBuf.WriteString("\n")
	}
	if err := os.WriteFile(filepath.Join(itemDir, txtName), []byte(txtBuf.String()), 0o644); err != nil {
		txtName = ""
	}

	if raw, err := json.MarshalIndent(meta, "", "  "); err == nil {
		if err := os.WriteFile(filepath.Join(itemDir, jsonName), raw, 0o644); err != nil {
			jsonName = ""
		}
	} else {
		jsonName = ""
	}
	return txtName, jsonName
}

func (h *Handler) handleGenerateDialogue(w http.ResponseWriter, r *http.Request) {
	var req DialogueGenerateRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON request body.")
		return
	}

	cleanTurns := make([]DialogueTurn, 0, len(req.Turns))
	for i, t := range req.Turns {
		txt := strings.TrimSpace(t.Text)
		if txt == "" {
			continue
		}
		speaker := strings.TrimSpace(t.Speaker)
		if speaker == "" {
			speaker = fmt.Sprintf("Speaker %d", i+1)
		}
		voice := strings.TrimSpace(t.Voice)
		if voice == "" {
			voice = "Charon"
		}
		cleanTurns = append(cleanTurns, DialogueTurn{
			Speaker: speaker,
			Voice:   voice,
			Style:   strings.TrimSpace(t.Style),
			Text:    txt,
		})
	}
	if len(cleanTurns) == 0 {
		httpjson.Error(w, http.StatusBadRequest, "At least one dialogue turn with text is required.")
		return
	}
	if req.Speed <= 0 {
		req.Speed = 1.0
	}
	if req.Speed < 0.5 || req.Speed > 2.0 {
		httpjson.Error(w, http.StatusBadRequest, "Speed must be between 0.5x and 2.0x.")
		return
	}
	if req.PauseMs <= 0 {
		req.PauseMs = 320
	}
	if req.PauseMs > 3000 {
		req.PauseMs = 3000
	}

	baseName := SanitizeBaseName(req.Filename)
	if baseName == "" {
		baseName = "dialogue_" + time.Now().Format("20060102_150405")
	}

	const targetRate = 24000
	const bytesPerSec = targetRate * 2 // 16-bit mono
	silenceBytes := make([]byte, (bytesPerSec*req.PauseMs)/1000)
	if len(silenceBytes)%2 != 0 {
		silenceBytes = append(silenceBytes, 0)
	}

	var stitchedPCM []byte
	var cues []SubtitleCue
	var sidecarCues []VoiceSidecarCue
	var fullScriptBuf strings.Builder
	var cursorSec float64
	modelsUsed := map[string]bool{}
	voicesUsed := []string{}
	voiceSeen := map[string]bool{}

	for i, turn := range cleanTurns {
		turnStyle := turn.Style
		if turnStyle == "" {
			turnStyle = req.Style
		}
		if turnStyle == "" {
			turnStyle = config.ReelStyle
		}

		pcm, rate, _, usedModel, err := h.synthesizePCMForVoice(r.Context(), req.Model, turn.Voice, turnStyle, turn.Text, req.APIKey)
		if err != nil {
			httpjson.Error(w, http.StatusBadGateway, fmt.Sprintf("Turn %d (%s) failed: %v", i+1, turn.Speaker, err))
			return
		}
		normPCM, err := resamplePCMTo24k(r.Context(), h.cfg.StudioRoot, pcm, rate)
		if err != nil {
			httpjson.Error(w, http.StatusInternalServerError, fmt.Sprintf("Turn %d resample failed: %v", i+1, err))
			return
		}
		modelsUsed[usedModel] = true
		if !voiceSeen[turn.Voice] {
			voiceSeen[turn.Voice] = true
			voicesUsed = append(voicesUsed, turn.Voice)
		}

		turnDur := float64(len(normPCM)) / float64(bytesPerSec) / req.Speed
		startSec := cursorSec
		endSec := startSec + turnDur
		labeledText := fmt.Sprintf("%s: %s", turn.Speaker, turn.Text)

		cues = append(cues, SubtitleCue{
			Index:    len(cues) + 1,
			StartSec: startSec,
			EndSec:   endSec,
			Text:     labeledText,
		})
		sidecarCues = append(sidecarCues, VoiceSidecarCue{
			Index:    len(sidecarCues) + 1,
			StartSec: startSec,
			EndSec:   endSec,
			Speaker:  turn.Speaker,
			Voice:    turn.Voice,
			Text:     turn.Text,
		})
		fullScriptBuf.WriteString(labeledText)
		fullScriptBuf.WriteByte('\n')

		stitchedPCM = append(stitchedPCM, normPCM...)
		cursorSec = endSec
		if i < len(cleanTurns)-1 {
			stitchedPCM = append(stitchedPCM, silenceBytes...)
			cursorSec += (float64(req.PauseMs) / 1000.0) / req.Speed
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

	if err := encodeWAVWithFFmpeg(r.Context(), h.cfg.StudioRoot, stitchedPCM, targetRate, req.Speed, wavPath); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode dialogue WAV: "+err.Error())
		return
	}

	if err := os.WriteFile(srtPath, []byte(formatSRT(cues)), 0o644); err != nil {
		srtName = ""
	}
	if err := os.WriteFile(vttPath, []byte(formatVTT(cues)), 0o644); err != nil {
		vttName = ""
	}

	var sfxEvents []SFXEvent
	if req.EnableSFX && len(cues) > 0 {
		evs, err := mixAutoSFX(wavPath, cues, req.SFXLevel)
		if err != nil {
			log.Printf("auto SFX mix failed for dialogue %s: %v", baseName, err)
		} else {
			sfxEvents = evs
		}
	}

	if err := encodeMP3WithFFmpeg(r.Context(), h.cfg.StudioRoot, wavPath, mp3Path); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode dialogue MP3: "+err.Error())
		return
	}

	dur, _ := readWAVDuration(wavPath)
	if dur <= 0 {
		dur = cursorSec
	}
	modelLabel := req.Model
	if modelLabel == "" {
		for m := range modelsUsed {
			modelLabel = m
			break
		}
	}
	voiceSummary := strings.Join(voicesUsed, " + ")

	meta := VoiceSidecarJSON{
		BaseName:    baseName,
		Mode:        "dialogue",
		Voice:       voiceSummary,
		Model:       modelLabel,
		Speed:       req.Speed,
		DurationSec: dur,
		Script:      strings.TrimSpace(fullScriptBuf.String()),
		Turns:       cleanTurns,
		Cues:        sidecarCues,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	txtName, jsonName := writeTranscriptSidecars(itemDir, baseName, meta)

	_, _ = h.memory.RecordRun(memory.GenerationRun{
		BaseName:    baseName,
		Voice:       voiceSummary,
		Model:       modelLabel,
		Speed:       req.Speed,
		Style:       req.Style,
		Script:      meta.Script,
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
		ModelUsed:     modelLabel,
		Voice:         voiceSummary,
		OutputDir:     itemDir,
		AppliedMemory: true,
	})
}

func (h *Handler) handleRenameFile(w http.ResponseWriter, r *http.Request) {
	oldBase := filepath.Base(r.PathValue("baseName"))
	if oldBase == "" || oldBase == "." || oldBase == "/" || strings.Contains(oldBase, "..") {
		httpjson.Error(w, http.StatusBadRequest, "Invalid current file name.")
		return
	}
	var req struct {
		NewName string `json:"newName"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&req); err != nil {
		httpjson.Error(w, http.StatusBadRequest, "Invalid JSON payload.")
		return
	}
	newBase := SanitizeBaseName(req.NewName)
	if newBase == "" {
		httpjson.Error(w, http.StatusBadRequest, "New name cannot be empty.")
		return
	}
	if newBase == oldBase {
		httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "baseName": newBase})
		return
	}

	oldDir := filepath.Join(h.cfg.OutputDir, oldBase)
	newDir := filepath.Join(h.cfg.OutputDir, newBase)
	if _, err := os.Stat(newDir); err == nil {
		httpjson.Error(w, http.StatusConflict, "A saved voiceover with that name already exists.")
		return
	}

	exts := []string{".mp3", ".wav", ".srt", ".vtt", ".txt", ".json"}
	moved := 0
	if info, err := os.Stat(oldDir); err == nil && info.IsDir() {
		if err := os.MkdirAll(newDir, 0o755); err != nil {
			httpjson.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		for _, ext := range exts {
			src := filepath.Join(oldDir, oldBase+ext)
			dst := filepath.Join(newDir, newBase+ext)
			if err := os.Rename(src, dst); err == nil {
				moved++
			}
		}
		_ = os.Remove(oldDir)
	} else {
		for _, ext := range exts {
			src := filepath.Join(h.cfg.OutputDir, oldBase+ext)
			dst := filepath.Join(h.cfg.OutputDir, newBase+ext)
			if err := os.Rename(src, dst); err == nil {
				moved++
			}
		}
	}

	if moved == 0 {
		httpjson.Error(w, http.StatusNotFound, "No matching audio files found to rename.")
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]any{"ok": true, "baseName": newBase, "moved": moved})
}
