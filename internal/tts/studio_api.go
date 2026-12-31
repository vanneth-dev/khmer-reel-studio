package tts

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/httpjson"
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/procutil"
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
	KhmerScore       int    `json:"khmerScore"` // 0-100 Khmer clarity rating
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
	type vDef struct {
		id, name, nameKm, gender, accent, vibeEn, vibeKm, color, engine, model, langTag string
		khmerScore                                                                      int
		isDefault                                                                       bool
	}
	defs := []vDef{
		// Default Gemini Text-to-Speech + Gemini API + Free Native Khmer (always preserved!)
		{config.DesktopTTSVoice, "Gemini Text-to-Speech", "Gemini Text-to-Speech", "male", "Web Session", "Default — uses your connected Gemini Web/Desktop session for text-to-speech, no API key", "លំនាំដើម — ប្រើគណនី Gemini របស់អ្នកផ្ទាល់សម្រាប់បំប្លែងអត្ថបទជាសំឡេង មិនចាំបាច់មាន API Key", "#2563EB", "desktop", config.DesktopTTSModel, "Khmer + Multilingual", 95, true},
		{"Charon", "Charon · Informative", "Charon (បងប្រុសភ្នំពេញ)", "male", "Phnom Penh Native", "Deep, warm older brother — native Phnom Penh Khmer Reels (Gemini API)", "សំឡេងបុរសកក់ក្តៅ បែបបងប្រុសភ្នំពេញធម្មជាតិ (Gemini API)", "#4F46E5", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 98, false},
		{"km-KH-PisethNeural", "Piseth · Native Khmer", "ពិសិដ្ឋ (ខ្មែរដើម · ឥតគិតថ្លៃ)", "male", "Cambodia Free", "100% native Cambodian male neural voice — free, no API key", "សំឡេងប្រុសខ្មែរ ១០០% ច្បាស់ល្អ ឥតគិតថ្លៃ មិនត្រូវការ API Key", "#0D9488", "edge", "edge-neural-khmer", "Khmer Native", 100, false},
		{"km-KH-SreymomNeural", "Sreymom · Native Khmer", "ស្រីមុំ (ខ្មែរដើម · ឥតគិតថ្លៃ)", "female", "Cambodia Free", "100% native Cambodian female neural voice — clear & friendly", "សំឡេងស្រីខ្មែរ ១០០% ទន់ភ្លន់ ច្បាស់ល្អ ឥតគិតថ្លៃ", "#E11D48", "edge", "edge-neural-khmer", "Khmer Native", 100, false},
		// All remaining 29 Official Gemini API Khmer-speaking voices (sorted by Khmer clarity)
		{"Kore", "Kore · Firm", "Kore (ស្រីច្បាស់)", "female", "Firm", "Clear, confident female — great for explainers & product ads", "សំឡេងស្រីច្បាស់ មានទំនុកចិត្ត ល្អសម្រាប់ពន្យល់ និងផលិតផល", "#DB2777", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 96, false},
		{"Orus", "Orus · Firm", "Orus (ប្រុសម៉ឺងម៉ាត់)", "male", "Firm", "Firm, authoritative male — business, fintech & news", "សំឡេងប្រុសម៉ឺងម៉ាត់ ល្អសម្រាប់ព័ត៌មាន និងអាជីវកម្ម", "#1D4ED8", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 95, false},
		{"Zephyr", "Zephyr · Bright", "Zephyr (ស្រីភ្លឺស្វាង)", "female", "Bright", "Bright, crisp female — modern tech & AI tutorials", "សំឡេងស្រីភ្លឺស្វាង ទាន់សម័យ ល្អសម្រាប់ពន្យល់ AI និងបច្ចេកវិទ្យា", "#0284C7", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 95, false},
		{"Puck", "Puck · Upbeat", "Puck (ប្រុសរស់រវើក)", "male", "Upbeat", "Lively, upbeat male — punchy comedy & viral TikTok hooks", "សំឡេងប្រុសរស់រវើក កំប្លែង ល្អសម្រាប់ TikTok និង Reels", "#D97706", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 94, false},
		{"Aoede", "Aoede · Breezy", "Aoede (ស្រីរួសរាយ)", "female", "Breezy", "Breezy, friendly female — lifestyle, vlogs & storytelling", "សំឡេងស្រីរួសរាយ ស័ក្តិសមសម្រាប់ Vlog និងនិទានរឿង", "#7C3AED", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 94, false},
		{"Leda", "Leda · Youthful", "Leda (ស្រីក្មេង)", "female", "Youthful", "Youthful, warm female — casual student & creator tips", "សំឡេងស្រីក្មេង កក់ក្តៅ សម្រាប់ចែករំលែកគន្លឹះប្រចាំថ្ងៃ", "#059669", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 93, false},
		{"Iapetus", "Iapetus · Clear", "Iapetus (ប្រុសច្បាស់)", "male", "Clear", "Crystal-clear male — step-by-step tutorials", "សំឡេងប្រុសច្បាស់ល្អ សម្រាប់បង្រៀនជាជំហានៗ", "#0284C7", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 93, false},
		{"Erinome", "Erinome · Clear", "Erinome (ស្រីច្បាស់ល្អ)", "female", "Clear", "Clear, articulate female — Khmer & English lessons", "សំឡេងស្រីច្បាស់ល្អ សម្រាប់បង្រៀនភាសា និងមេរៀន", "#0EA5E9", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 93, false},
		{"Fenrir", "Fenrir · Excitable", "Fenrir (ប្រុសស្វាហាប់)", "male", "Excitable", "High-energy male — bold promo hooks & reactions", "សំឡេងប្រុសមានថាមពលខ្លាំង ល្អសម្រាប់ Hook និងប្រូម៉ូសិន", "#DC2626", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 92, false},
		{"Sulafat", "Sulafat · Warm", "Sulafat (ស្រីកក់ក្តៅ)", "female", "Warm", "Warm, welcoming female — storytelling & community", "សំឡេងស្រីកក់ក្តៅ ទន់ភ្លន់ សម្រាប់និទានរឿង", "#10B981", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 92, false},
		{"Algieba", "Algieba · Smooth", "Algieba (ប្រុសរលូន)", "male", "Smooth", "Smooth, polished male — calm narration & reviews", "សំឡេងប្រុសរលូន ស្ងប់ស្ងាត់ ល្អសម្រាប់ពិពណ៌នា និង Review", "#2563EB", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 92, false},
		{"Despina", "Despina · Smooth", "Despina (ស្រីរលូន)", "female", "Smooth", "Smooth, elegant female — beauty, fashion & brand ads", "សំឡេងស្រីរលូន ថ្លៃថ្នូរ សម្រាប់សម្រស់ និងម៉ាកយីហោ", "#8B5CF6", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 91, false},
		{"Achird", "Achird · Friendly", "Achird (ប្រុសរួសរាយ)", "male", "Friendly", "Friendly, approachable male — casual conversations", "សំឡេងប្រុសរួសរាយ ស្និទ្ធស្នាល ដូចនិយាយជាមួយមិត្តភក្តិ", "#0D9488", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 91, false},
		{"Sadaltager", "Sadaltager · Knowledgeable", "Sadaltager (ប្រុសអ្នកជំនាញ)", "male", "Knowledgeable", "Knowledgeable mentor male — deep-dive explainers", "សំឡេងប្រុសបែបអ្នកជំនាញ សម្រាប់ពន្យល់ចំណេះដឹងស៊ីជម្រៅ", "#1E40AF", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 91, false},
		{"Schedar", "Schedar · Even", "Schedar (ប្រុសស្មើល្អ)", "male", "Even", "Balanced, even male — documentary & calm guides", "សំឡេងប្រុសស្មើល្អ ស្ងប់ស្ងាត់ សម្រាប់ឯកសារ", "#4338CA", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 90, false},
		{"Gacrux", "Gacrux · Mature", "Gacrux (ស្រីចាស់ទុំ)", "female", "Mature", "Mature, trustworthy female — finance & documentary", "សំឡេងស្រីចាស់ទុំ មានទំនុកចិត្ត សម្រាប់ហិរញ្ញវត្ថុ និងឯកសារ", "#6D28D9", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 90, false},
		{"Rasalgethi", "Rasalgethi · Informative", "Rasalgethi (ប្រុសពន្យល់)", "male", "Informative", "Informative male — news summaries & tech breakdowns", "សំឡេងប្រុសពន្យល់ច្បាស់ សម្រាប់សង្ខេបព័ត៌មាន", "#0F766E", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 90, false},
		{"Callirrhoe", "Callirrhoe · Easy-going", "Callirrhoe (ស្រីធម្មជាតិ)", "female", "Easy-going", "Easy-going, natural female — conversational vlogs", "សំឡេងស្រីធម្មជាតិ រួសរាយ សម្រាប់ Vlog", "#14B8A6", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 90, false},
		{"Umbriel", "Umbriel · Easy-going", "Umbriel (ប្រុសធម្មជាតិ)", "male", "Easy-going", "Relaxed, easy-going male — casual podcast chat", "សំឡេងប្រុសធម្មជាតិ មិនតឹងតែង ដូចផតខាស", "#047857", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 89, false},
		{"Autonoe", "Autonoe · Bright", "Autonoe (ស្រីស្រស់ថ្លា)", "female", "Bright", "Bright, cheerful female — upbeat lifestyle & promos", "សំឡេងស្រីស្រស់ថ្លា រីករាយ សម្រាប់ប្រូម៉ូសិន", "#F59E0B", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 89, false},
		{"Vindemiatrix", "Vindemiatrix · Gentle", "Vindemiatrix (ស្រីស្រទន់)", "female", "Gentle", "Gentle, empathetic female — calm advice & narration", "សំឡេងស្រីស្រទន់ កក់ក្តៅ សម្រាប់ផ្តល់ដំបូន្មាន", "#A855F7", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 89, false},
		{"Alnilam", "Alnilam · Firm", "Alnilam (ប្រុសរឹងមាំ)", "male", "Firm", "Strong, steady male — educational & leadership content", "សំឡេងប្រុសរឹងមាំ ច្បាស់លាស់ សម្រាប់អប់រំ និងភាពជាអ្នកដឹកនាំ", "#334155", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 89, false},
		{"Laomedeia", "Laomedeia · Upbeat", "Laomedeia (ស្រីរស់រវើក)", "female", "Upbeat", "Upbeat, energetic female — fast-paced TikTok hooks", "សំឡេងស្រីរស់រវើក ល្អសម្រាប់ TikTok និងផ្សាយលក់", "#F43F5E", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 88, false},
		{"Sadachbia", "Sadachbia · Lively", "Sadachbia (ប្រុសសប្បាយ)", "male", "Lively", "Lively, expressive male — fun entertainment Reels", "សំឡេងប្រុសសប្បាយរីករាយ សម្រាប់វីដេអូកម្សាន្ត", "#E11D48", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 88, false},
		{"Achernar", "Achernar · Soft", "Achernar (ស្រីទន់ភ្លន់)", "female", "Soft", "Soft, soothing female — wellness, quotes & calm stories", "សំឡេងស្រីទន់ភ្លន់ ស្រទន់ សម្រាប់រឿងរ៉ាវ និងសុខភាពផ្លូវចិត្ត", "#EC4899", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 88, false},
		{"Zubenelgenubi", "Zubenelgenubi · Casual", "Zubenelgenubi (ប្រុសសាមញ្ញ)", "male", "Casual", "Casual everyday male — relatable street-style Reels", "សំឡេងប្រុសសាមញ្ញ ធម្មជាតិ ដូចនិយាយប្រចាំថ្ងៃ", "#B45309", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 87, false},
		{"Pulcherrima", "Pulcherrima · Forward", "Pulcherrima (ប្រុសច្បាស់លាស់)", "male", "Forward", "Direct, forward male — punchy product highlights", "សំឡេងប្រុសមុតស្រួច ទាក់ទាញ សម្រាប់ណែនាំផលិតផល", "#EA580C", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 87, false},
		{"Enceladus", "Enceladus · Breathy", "Enceladus (ប្រុសទន់)", "male", "Breathy", "Soft, breathy male — late-night storytelling & quotes", "សំឡេងប្រុសទន់ភ្លន់ សម្រាប់អានសម្រង់សម្តី និងរឿងរ៉ាវ", "#6366F1", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 86, false},
		{"Algenib", "Algenib · Gravelly", "Algenib (ប្រុសជ្រៅ)", "male", "Gravelly", "Deep gravelly male — dramatic stories & movie recaps", "សំឡេងប្រុសជ្រៅ ធ្ងន់ ល្អសម្រាប់សង្ខេបរឿង និងឯកសារ", "#475569", "gemini", "gemini-3.8-flash-tts", "Khmer + English", 85, false},
	}

	out := make([]VoiceCatalogItem, 0, len(defs))
	for _, d := range defs {
		previewKm := fmt.Sprintf("សួស្តីបងប្អូន! នេះគឺជាសំឡេង %s និយាយភាសាខ្មែរធម្មជាតិសម្រាប់ Khmer Reel Studio។", d.id)
		if d.gender == "female" {
			previewKm = fmt.Sprintf("សួស្តីចាស! នេះគឺជាសំឡេង %s និយាយភាសាខ្មែរធម្មជាតិសម្រាប់ Khmer Reel Studio។", d.id)
		}
		switch d.id {
		case "km-KH-PisethNeural":
			previewKm = "សួស្តីអ្នកទាំងអស់គ្នា! ខ្ញុំឈ្មោះពិសិដ្ឋ ជាសំឡេងខ្មែរធម្មជាតិឥតគិតថ្លៃ។"
		case "km-KH-SreymomNeural":
			previewKm = "សួស្តីចាស! ខ្ញុំឈ្មោះស្រីមុំ រីករាយដែលបានជួយអានអត្ថបទវីដេអូរបស់អ្នក។"
		case config.DesktopTTSVoice:
			previewKm = "សួស្តីបងប្អូន! នេះគឺជាសំឡេងពីគណនី Gemini ផ្ទាល់របស់អ្នក។"
		}
		out = append(out, VoiceCatalogItem{
			ID:               d.id,
			Name:             d.name,
			NameKm:           d.nameKm,
			Gender:           d.gender,
			LanguageTag:      d.langTag,
			AccentTag:        d.accent,
			VibeEn:           d.vibeEn,
			VibeKm:           d.vibeKm,
			Engine:           d.engine,
			KhmerScore:       d.khmerScore,
			RecommendedModel: d.model,
			PreviewTextKm:    previewKm,
			BadgeColor:       d.color,
			IsDefault:        d.isDefault,
		})
	}
	return out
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
			ID:           "comedy-bro",
			LabelEn:      "Comedy & Playful",
			LabelKm:      "កំប្លែង & លេងសើច",
			VibeEn:       "Witty Phnom Penh comedic timing with light natural warmth",
			VibeKm:       "កំប្លែង រស់រវើក មានចង្វាក់ផ្អាកមុនចំណុចសើច",
			Prompt:       "100% native Cambodian speaker with an authentic modern Phnom Penh Khmer accent—witty, playful, lively comedic energy for Facebook Reels and TikTok. Keep natural breathing, a cheeky smile in the voice, crisp tiny pauses right before punchlines, 100% non-tonal Khmer pronunciation, and clean transitions into English terms.",
			DefaultSpeed: 1.04,
		},
		{
			ID:           "energetic-hook",
			LabelEn:      "Energetic Reels Hook",
			LabelKm:      "Hook ទាក់ទាញ & រស់រវើក",
			VibeEn:       "Punchy, upbeat energy for viral TikTok & Reels",
			VibeKm:       "សំឡេងរស់រវើក មានថាមពល ទាក់ទាញអ្នកមើលក្នុង ៣ វិនាទីដំបូង",
			Prompt:       "Speak in a 100% authentic modern Cambodian Phnom Penh voice with bright, punchy, high-energy Reels delivery. Grab attention immediately in the first 3 seconds, keep a crisp upbeat rhythm with a natural smile in the voice, clean non-tonal Khmer pronunciation, and smooth transitions into English words.",
			DefaultSpeed: 1.05,
		},
		{
			ID:           "warm-storyteller",
			LabelEn:      "Warm Storyteller",
			LabelKm:      "និទានរឿងកក់ក្តៅ",
			VibeEn:       "Intimate podcast cadence with soft pauses",
			VibeKm:       "សំឡេងស្ងប់ស្ងាត់ កក់ក្តៅ ដូចផតខាសនិទានរឿង",
			Prompt:       "Real native Cambodian speaker using natural modern Phnom Penh Khmer into a close studio mic, intimate podcast storytelling vibe—calm, reflective, genuinely human, zero announcer polish. Use soft natural inhales between thoughts, unhurried conversational rhythm, gentle pitch drops on Khmer sentence-final particles, and smooth blending into English terms.",
			DefaultSpeed: 0.96,
		},
		{
			ID:           "product-ad",
			LabelEn:      "Friendly Product Ad",
			LabelKm:      "ផ្សាយលក់ & ប្រូម៉ូសិន",
			VibeEn:       "Warm, persuasive, clear Khmer commercial voice",
			VibeKm:       "សំឡេងរួសរាយ ច្បាស់លាស់ ទាក់ទាញអតិថិជន",
			Prompt:       "Speak in a warm, bright, persuasive modern Phnom Penh Khmer commercial voice—friendly and trustworthy, never overly shouty. Emphasize product benefits and call-to-action clearly with authentic non-tonal Khmer pronunciation.",
			DefaultSpeed: 1.02,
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
	defaultVoice, defaultModel := h.resolveDefaultVoiceModel()
	previewDir := filepath.Join(h.cfg.OutputDir, ".previews")
	for i := range voices {
		voices[i].IsDefault = voices[i].ID == defaultVoice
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
		"defaultModel":   defaultModel,
		"defaultVoice":   defaultVoice,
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
	} else if voice == config.DesktopTTSVoice || voice == config.LegacyDesktopTTSVoice {
		effectiveModel = config.DesktopTTSModel
	} else if effectiveModel == "" || effectiveModel == config.DesktopTTSModel || effectiveModel == "edge-neural-khmer" {
		effectiveModel = "gemini-3.8-flash-tts"
	}

	if effectiveModel == config.DesktopTTSModel {
		var webErr error
		if h.geminiAuth != nil {
			chunks, _, err := h.geminiAuth.SynthesizeSpeechChunksGeminiWeb(ctx, "", spokenText)
			if err == nil {
				pcm, rate, decErr := decodeAndStitchGeminiWebChunks(ctx, chunks, spokenText)
				if decErr == nil {
					return pcm, rate, "", effectiveModel, nil
				}
				webErr = decErr
			} else {
				webErr = err
			}
		} else {
			webErr = fmt.Errorf("Gemini Text-to-Speech is not initialized")
		}
		// Auto-fix: seamlessly fail over to Gemini API TTS (or Edge Neural Khmer) when silent capture times out.
		if keys := h.resolveKeys(apiKeyOverride); len(keys) > 0 {
			fallbackStyle := appliedStyle
			if strings.TrimSpace(fallbackStyle) == "" {
				fallbackStyle = config.ReelStyle
			}
			log.Printf("Gemini Text-to-Speech unavailable (%v); auto-failing over to Gemini API (Charon)", webErr)
			if pcm, rate, err := h.callGeminiTTS(ctx, "gemini-3.8-flash-tts", "Charon", fallbackStyle, spokenText, keys); err == nil {
				return pcm, rate, "", "gemini-3.8-flash-tts", nil
			}
		}
		if pcm, rate, edgeSRT, err := callEdgeTTS(ctx, "km-KH-PisethNeural", spokenText, appliedStyle); err == nil {
			return pcm, rate, edgeSRT, "edge-neural-khmer", nil
		}
		return nil, 0, "", effectiveModel, webErr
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
	if voiceID == config.LegacyDesktopTTSVoice {
		voiceID = config.DesktopTTSVoice
	}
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

	customStyle := strings.TrimSpace(r.URL.Query().Get("style"))
	style := config.ReelStyle
	if customStyle != "" {
		style = customStyle
	}
	if matched.Engine == "edge" && customStyle == "" {
		style = ""
	}

	previewDir := filepath.Join(h.cfg.OutputDir, ".previews")
	_ = os.MkdirAll(previewDir, 0o755)
	cacheName := SanitizeBaseName(matched.ID) + ".mp3"
	if customStyle != "" {
		sum := sha256.Sum256([]byte(customStyle))
		cacheName = fmt.Sprintf("%s-%x.mp3", SanitizeBaseName(matched.ID), sum[:4])
	}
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

	pcm, rate, _, _, err := h.synthesizePCMForVoice(r.Context(), matched.RecommendedModel, matched.ID, style, matched.PreviewTextKm, "")
	if err != nil {
		hint := "Check GEMINI_API_KEY in Settings or try free native voices (Piseth / Sreymom)."
		switch matched.Engine {
		case "desktop":
			hint = "Gemini Text-to-Speech did not return an audio stream in headless mode. For fast reliable audio, use Piseth/Sreymom (Free · No API Key) or Charon/Kore (Gemini API Key)."
		case "edge":
			hint = "Microsoft's free Edge TTS server temporarily dropped the connection (or rate-limited your IP). Try again in a moment, toggle VPN/network, or use Gemini Text-to-Speech / Charon (API key)."
		}
		httpjson.Error(w, http.StatusServiceUnavailable, fmt.Sprintf("Preview failed for %s: %v. %s", matched.Name, err, hint))
		return
	}

	tmpWAV := filepath.Join(previewDir, SanitizeBaseName(matched.ID)+".tmp.wav")
	tmpMP3 := filepath.Join(previewDir, SanitizeBaseName(matched.ID)+".tmp.mp3")
	defer os.Remove(tmpWAV)
	defer os.Remove(tmpMP3)

	encCtx, encCancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer encCancel()
	if err := encodeWAVWithFFmpeg(encCtx, h.cfg.StudioRoot, pcm, rate, 1.0, tmpWAV); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode preview WAV: "+err.Error())
		return
	}
	if err := encodeMP3WithFFmpeg(encCtx, h.cfg.StudioRoot, tmpWAV, tmpMP3); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to encode preview MP3: "+err.Error())
		return
	}
	if err := os.Rename(tmpMP3, cachePath); err != nil {
		httpjson.Error(w, http.StatusInternalServerError, "Failed to save preview MP3: "+err.Error())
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

	cmd := procutil.HideWindow(exec.CommandContext(ctx, ff, "-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", inPath,
		"-f", "s16le", "-ar", "24000", "-ac", "1", outPath,
	))
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg resample failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return os.ReadFile(outPath)
}

// studioVoiceMasterFilter applies the Khmer Reel Studio skill mastering chain:
// 80Hz high-pass, subtle warm close-mic EQ for phone speakers, light vocal compression,
// -16 LUFS / -1.5 dBTP loudness normalization, 48 kHz resampling, and clean anti-click edge fades.
func studioVoiceMasterFilter(speed float64) string {
	filters := make([]string, 0, 11)
	if speed > 0 && speed != 1.0 {
		filters = append(filters, fmt.Sprintf("atempo=%.2f", speed))
	}
	filters = append(filters,
		"highpass=f=80",
		"equalizer=f=180:t=q:w=1.1:g=1.4",
		"equalizer=f=3000:t=q:w=1.3:g=1.2",
		"equalizer=f=7000:t=q:w=1.8:g=-1.2",
		"acompressor=threshold=-20dB:ratio=2.2:attack=12:release=140:makeup=1.5",
		"loudnorm=I=-16:TP=-1.5:LRA=9",
		"aresample=48000",
		"afade=t=in:st=0:d=0.015",
		"areverse,afade=t=in:st=0:d=0.035,areverse",
	)
	return strings.Join(filters, ",")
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

	masterFilter := studioVoiceMasterFilter(speed)
	wavArgs := []string{
		"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
		"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", tmpPath,
		"-filter:a", masterFilter,
		"-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le",
		wavPath,
	}
	if out, err := procutil.HideWindow(exec.CommandContext(ctx, ff, wavArgs...)).CombinedOutput(); err != nil {
		// Graceful fallback if a stripped FFmpeg build lacks loudnorm/equalizer filters
		fallbackArgs := []string{
			"-nostdin", "-y", "-hide_banner", "-loglevel", "error",
			"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", tmpPath,
		}
		if speed > 0 && speed != 1.0 {
			fallbackArgs = append(fallbackArgs, "-filter:a", fmt.Sprintf("atempo=%.2f", speed))
		}
		fallbackArgs = append(fallbackArgs, "-ar", "48000", "-ac", "1", "-c:a", "pcm_s16le", wavPath)
		if out2, err2 := procutil.HideWindow(exec.CommandContext(ctx, ff, fallbackArgs...)).CombinedOutput(); err2 != nil {
			return fmt.Errorf("ffmpeg wav error: %v (%s) | fallback: %v (%s)", err, strings.TrimSpace(string(out)), err2, strings.TrimSpace(string(out2)))
		}
	}
	return nil
}

func encodeMP3WithFFmpeg(ctx context.Context, studioRoot, wavPath, mp3Path string) error {
	ff := deps.FindFFmpeg(studioRoot)
	if ff == "" {
		ff = "ffmpeg"
	}
	mp3Args := []string{"-nostdin", "-y", "-hide_banner", "-loglevel", "error", "-i", wavPath, "-ar", "48000", "-codec:a", "libmp3lame", "-b:a", "192k", mp3Path}
	if out, err := procutil.HideWindow(exec.CommandContext(ctx, ff, mp3Args...)).CombinedOutput(); err != nil {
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
			voice, _ = h.resolveDefaultVoiceModel()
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
