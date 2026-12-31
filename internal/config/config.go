package config

import (
	"bufio"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// DefaultOAuthBrokerURL can be overridden at build time via:
// -ldflags "-X khmer-reel-studio/go/internal/config.DefaultOAuthBrokerURL=https://auth.example.com"
var DefaultOAuthBrokerURL = "https://khmer-reel-studio-oauth-broker.vanneth-dev.workers.dev"

// AppConfig centralizes all endpoints, models, voices, presets, and runtime settings.
type AppConfig struct {
	StudioRoot        string
	Host              string
	Port              string
	OutputDir         string
	VideoOutputDir    string
	MemoryPath        string
	DBPath            string
	GeminiBaseURL     string
	APIKeys           []string
	LocalAgents       []LocalAgent
	DefaultLocalAgent string
	Models            []OptionItem
	Voices            []OptionItem
	StylePresets      []StylePreset
	Facebook          FacebookConfig
	YouTube           YouTubeConfig
	OAuthBrokerURL    string
	TelegramAPIBase   string
	TikTokAPIBase     string
}

// FacebookConfig centralizes Meta Graph API base URL, version, App OAuth, and Page credentials from .env.
type FacebookConfig struct {
	GraphBaseURL    string
	GraphAPIVersion string
	AppID           string
	AppSecret       string
	UserAccessToken string
	PageID          string
	PageAccessToken string
}

// YouTubeConfig centralizes YouTube Data API v3 base URL and OAuth credentials from .env.
type YouTubeConfig struct {
	APIBaseURL    string
	OAuthTokenURL string
	ClientID      string
	ClientSecret  string
	RefreshToken  string
}

type LocalAgent struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Path          string `json:"path,omitempty"`
	Description   string `json:"description,omitempty"`
	Category      string `json:"category,omitempty"`
	SupportsVideo bool   `json:"supportsVideo,omitempty"`
	SupportsChat  bool   `json:"supportsChat,omitempty"`
	Installed     bool   `json:"installed"`
	InstallHint   string `json:"installHint,omitempty"`
}

type OptionItem struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type StylePreset struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
	Engine string `json:"engine,omitempty"`
}

func firstNonEmptyEnv(envName, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
		return v
	}
	return strings.TrimSpace(fallback)
}

func Load() AppConfig {
	loadDotEnv(".env")

	host := strings.TrimSpace(os.Getenv("TTS_HOST"))
	if host == "" {
		host = "127.0.0.1"
	}

	port := strings.TrimSpace(os.Getenv("TTS_PORT"))
	if port == "" {
		port = "8787"
	}

	root := studioPath(".", os.Getenv("TTS_STUDIO_ROOT"), ".")
	outDir := studioPath(root, os.Getenv("TTS_OUTPUT_DIR"), "studio/audio")
	videoDir := studioPath(root, os.Getenv("TTS_VIDEO_DIR"), "studio/projects")
	memPath := studioPath(root, os.Getenv("TTS_MEMORY_PATH"), "memory.json")
	dbPath := studioPath(root, os.Getenv("STUDIO_DB_PATH"), "studio/studio.db")

	var keys []string
	for _, envName := range []string{"GEMINI_API_KEY", "GEMINI_API_KEY_2", "GEMINI_API_KEY_3"} {
		if k := strings.TrimSpace(os.Getenv(envName)); k != "" {
			keys = append(keys, k)
		}
	}

	localAgents := DetectLocalAgents()
	defaultAgent := strings.TrimSpace(os.Getenv("TTS_LOCAL_AGENT"))
	if defaultAgent == "" && len(localAgents) > 0 {
		defaultAgent = localAgents[0].ID
	}

	fbBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FACEBOOK_GRAPH_BASE_URL")), "/")
	if fbBaseURL == "" {
		fbBaseURL = "https://graph.facebook.com"
	}
	fbAPIVersion := strings.TrimSpace(os.Getenv("FACEBOOK_GRAPH_API_VERSION"))
	if fbAPIVersion == "" {
		fbAPIVersion = "v26.0"
	}

	ytBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("YOUTUBE_API_BASE_URL")), "/")
	if ytBaseURL == "" {
		ytBaseURL = "https://www.googleapis.com"
	}
	ytOAuthURL := strings.TrimSpace(os.Getenv("YOUTUBE_OAUTH_TOKEN_URL"))
	if ytOAuthURL == "" {
		ytOAuthURL = "https://oauth2.googleapis.com/token"
	}

	return AppConfig{
		StudioRoot:        root,
		Host:              host,
		Port:              port,
		OutputDir:         outDir,
		VideoOutputDir:    videoDir,
		MemoryPath:        memPath,
		DBPath:            dbPath,
		GeminiBaseURL:     "https://generativelanguage.googleapis.com/v1beta/models",
		APIKeys:           keys,
		LocalAgents:       localAgents,
		DefaultLocalAgent: defaultAgent,
		Facebook: FacebookConfig{
			GraphBaseURL:    fbBaseURL,
			GraphAPIVersion: fbAPIVersion,
			AppID:           strings.TrimSpace(os.Getenv("FACEBOOK_APP_ID")),
			AppSecret:       strings.TrimSpace(os.Getenv("FACEBOOK_APP_SECRET")),
			UserAccessToken: strings.TrimSpace(os.Getenv("FACEBOOK_USER_ACCESS_TOKEN")),
			PageID:          strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID")),
			PageAccessToken: strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ACCESS_TOKEN")),
		},
		YouTube: YouTubeConfig{
			APIBaseURL:    ytBaseURL,
			OAuthTokenURL: ytOAuthURL,
			ClientID:      strings.TrimSpace(os.Getenv("YOUTUBE_CLIENT_ID")),
			ClientSecret:  strings.TrimSpace(os.Getenv("YOUTUBE_CLIENT_SECRET")),
			RefreshToken:  strings.TrimSpace(os.Getenv("YOUTUBE_REFRESH_TOKEN")),
		},
		OAuthBrokerURL:  strings.TrimRight(firstNonEmptyEnv("OAUTH_BROKER_URL", DefaultOAuthBrokerURL), "/"),
		TelegramAPIBase: strings.TrimRight(strings.TrimSpace(os.Getenv("TELEGRAM_API_BASE_URL")), "/"),
		TikTokAPIBase:   strings.TrimRight(strings.TrimSpace(os.Getenv("TIKTOK_API_BASE_URL")), "/"),
		Models: []OptionItem{
			{ID: DesktopTTSModel, Label: "Gemini Text-to-Speech (Default)", Description: "Uses your connected Gemini Desktop/Web session text-to-speech — default, no API key"},
			{ID: "gemini-3.8-flash-tts", Label: "Gemini 3.8 Flash TTS (API Key)", Description: "Native Phnom Penh Khmer via GEMINI_API_KEY (auto-falls back to free Edge TTS when no key)"},
			{ID: "edge-neural-khmer", Label: "Native Khmer Neural TTS (Free Backup)", Description: "100% native Cambodian Khmer, free, no API key"},
			{ID: "gemini-2.5-flash-preview-tts", Label: "Gemini 2.5 Flash TTS (API Key Backup)", Description: "Fast backup via GEMINI_API_KEY"},
			{ID: "gemini-2.5-pro-preview-tts", Label: "Gemini 2.5 Pro TTS (API Key Backup)", Description: "Highest quality backup via GEMINI_API_KEY"},
		},
		Voices: []OptionItem{
			{ID: DesktopTTSVoice, Label: "Gemini Text-to-Speech (Default)", Description: "Uses Gemini Desktop/Web text-to-speech — default, no API key needed"},
			{ID: "Charon", Label: "Charon (Native Phnom Penh Male · Gemini API)", Description: "Deep, warm older brother — Gemini 3.8 Flash Khmer voice"},
			{ID: "Kore", Label: "Kore (Native Khmer Female · Gemini)", Description: "Clear, bright female — Gemini 3.8 Flash Khmer voice"},
			{ID: "km-KH-PisethNeural", Label: "Piseth (Native Khmer Male · Free Backup)", Description: "100% native Cambodian male — free Edge TTS backup, no API key"},
			{ID: "km-KH-SreymomNeural", Label: "Sreymom (Native Khmer Female · Free Backup)", Description: "100% native Cambodian female — free Edge TTS backup, no API key"},
			{ID: "Orus", Label: "Orus (Gemini API)", Description: "Firm, confident male"},
			{ID: "Puck", Label: "Puck (Gemini API)", Description: "Upbeat, lively male"},
			{ID: "Fenrir", Label: "Fenrir (Gemini API)", Description: "Excitable, energetic male"},
			{ID: "Aoede", Label: "Aoede (Gemini API)", Description: "Breezy, friendly female"},
			{ID: "Zephyr", Label: "Zephyr (Gemini API)", Description: "Crisp, clear female"},
			{ID: "Leda", Label: "Leda (Gemini API)", Description: "Youthful, warm female"},
		},
		StylePresets: []StylePreset{
			{ID: "charon-first-take", Name: "Skill Default · Native Phnom Penh Brother (Charon)", Prompt: ReelStyle, Engine: "gemini"},
			{
				ID:     "edge-clean-khmer",
				Name:   "Edge Native Khmer · Clean Natural Voice (Default)",
				Prompt: "Pure 100% native Cambodian Khmer neural voice — clean, natural, zero pitch or EQ distortion.",
				Engine: "edge",
			},
			{
				ID:     "khmer-brother-clean-human",
				Name:   "Gemini · Clean Real Human Brother (No Laugh)",
				Prompt: "100% real native Cambodian male in his late 20s speaking clean, natural modern Phnom Penh Khmer directly into a close studio mic—warm, calm older brother (\"Bro\") voice with authentic Khmer accent like Google/Gemini TTS, never robotic, never newsreader, no forced laughter. Relaxed natural breathing, subtle micro-pauses between thoughts, warm chest resonance, smooth natural cadence, and crystal-clear same-voice transitions into English terms.",
				Engine: "gemini",
			},
			{ID: "charon-no-laugh", Name: "Charon · Real Human Phnom Penh (no laughter)", Prompt: "Real native Cambodian male in his late 20s speaking modern everyday Phnom Penh Khmer directly into a close podcast mic, like a warm, grounded older brother chatting with a friend across a coffee table—never like a TV newsreader, radio announcer, or AI narrator. Non-tonal authentic Phnom Penh cadence with relaxed natural breathing, subtle micro-pauses between thoughts, natural speed shifts (lighter on setup phrases, slightly slower on key takeaways), and smooth same-voice transitions into English tech terms without breaking accent or chest resonance. Keep a genuine friendly warmth without laughing, never over-act, and never read stage directions aloud."},
			{ID: "khmer-real-human-story", Name: "Charon · Real Human Storytelling (Intimate Podcast)", Prompt: "Real native Cambodian male speaking natural modern Phnom Penh Khmer into a close studio mic, intimate podcast storytelling vibe—calm, reflective, genuinely human, zero announcer polish. Use soft natural inhales between thoughts, unhurried conversational rhythm, gentle pitch drops on Khmer sentence-final particles, and seamless same-voice blending into English terms. Warm, trustworthy finish with zero theatrical exaggeration."},
			{
				ID:     "khmer-phnom-penh-charon-funny",
				Name:   "Khmer Phnom Penh Comedy Bro (Expressive + Natural Chuckles)",
				Prompt: "100% native Cambodian male with an authentic modern Phnom Penh Khmer accent—sounding 90-100% like a real human older-brother senior developer (\"Bro\") joking and talking naturally with friends on Facebook Reels and TikTok, NEVER like an AI or translated script. Deliver with warm, lively human comedic energy, natural breathing, a cheeky playful smile in your voice, expressive teasing reactions on funny lines, and a crisp tiny beat right before punchlines. Add a short, soft, natural amused chuckle 2-3 times right after the funniest jokes or ridiculous analogies in the same voice (never laughing over words, never forced), then resume clearly. Keep every Khmer word 100% native non-tonal Cambodian pronunciation (never robotic) with smooth, crystal-clear transitions into English tech terms, playful mock-serious drama on warnings, and an energetic friendly Bro invite to Save and Follow.",
			},
			{
				ID:     "khmer-comedy-reels-max",
				Name:   "Khmer Comedy Reels MAX (Extra Funny & Expressive)",
				Prompt: "Cambodian male, authentic Phnom Penh Khmer accent—super funny, witty, high-energy Cambodian tech comedian and older brother (\"Bro\") teasing friends about coding disasters on TikTok and Facebook Reels. Use lively comedic storytelling, playful sarcasm, amused chuckling warmth on ridiculous examples, dramatic mock-panic on warnings, and crisp pauses right before punchlines so viewers laugh out loud while still hearing every Khmer and English tech word cleanly and naturally.",
			},
			{
				ID:     "khmer-phnom-penh-charon",
				Name:   "Khmer Phnom Penh Male (Charon — Clear & Natural)",
				Prompt: "Cambodian male, standard Khmer Phnom Penh accent, warm, confident, clear articulation, moderate speaking pace, natural Khmer-English transitions, brief pauses between items.",
			},
			{
				ID:     "khmer-dev-bro-reels",
				Name:   "Khmer Dev Bro (Punchy Reels + Funny)",
				Prompt: "Speak in a 100% natural, authentic modern Cambodian Khmer voice—like a charismatic, street-smart Phnom Penh senior developer (\"Bro\") explaining coding to friends on Facebook Reels and TikTok. Keep the voice crystal-clear, warm, and super relatable, never robotic or formal. Deliver the opening hook with bright, teasing energy and fast comedic rhythm. Throughout the tutorial, keep a crisp, upbeat medium-fast pace with a natural smile in your voice, playful vocal inflection, and a tiny comedic beat right before punchlines so jokes land cleanly without rushing. Pronounce English Git commands cleanly and smoothly with a brief micro-pause before each command so every step is effortless to follow, add confident mock-serious emphasis on warnings, and close with a warm, friendly Bro-style invite to Save and Follow.",
			},
			{
				ID:     "khmer-viral-creator",
				Name:   "Khmer Viral Tech Creator (Clear + Balanced)",
				Prompt: "Speak in a crystal-clear, warm, and authentic Cambodian Khmer voice—like a charismatic older-brother senior developer who makes coding easy and fun to watch on Facebook Reels and TikTok. Open with a punchy, high-energy hook that immediately grabs attention. Keep pronunciation super crisp and clean throughout, with an upbeat, steady medium-fast pace and a natural smile in your voice. Add light, playful comedic delivery and a brief half-second beat right before punchlines so the jokes land cleanly without rushing. Pronounce English Git and tech commands clearly and smoothly with tiny pauses before key steps so viewers follow effortlessly from start to finish, and end with a warm, friendly invitation to Save and Follow.",
			},
			{
				ID:     "khmer-funny-bro",
				Name:   "Khmer Funny Senior Dev (Extra Playful)",
				Prompt: "Speak in a 100% natural, authentic Cambodian Khmer accent—like a hilarious, friendly senior developer or older brother teasing junior devs while teaching. Use lively, expressive conversational Khmer intonation with natural comedic pauses right before punchlines, playful exaggeration on the funny parts, and clear, smooth pronunciation of English tech terms so it sounds like a real Cambodian tech creator on Facebook Reels.",
			},
			{
				ID:     "khmer-mentor",
				Name:   "Khmer Tech Mentor (Clear & Fast)",
				Prompt: "Speak in a clear, energetic, and friendly Khmer tech-mentor voice tailored to fit a fast-paced tutorial video. Start the opening hook with high energy and slight emphasis, then keep a steady, upbeat, medium-fast pace with brief half-second pauses between paragraphs so the voice syncs cleanly with on-screen diagrams. Pronounce English tech terms clearly and naturally without rushing.",
			},
			{
				ID:     "khmer-casual-bro",
				Name:   "Khmer Casual Older Brother",
				Prompt: "Speak in a 100% natural, authentic Cambodian Khmer accent—like a friendly, warm older brother chatting casually with junior devs. Keep the tone warm, upbeat, and expressive with steady tutorial pacing and brief natural pauses before key commands.",
			},
			{
				ID:     "english-tutorial",
				Name:   "English Tech Tutorial (Crisp)",
				Prompt: "Speak in a clear, engaging, and well-paced tech educator voice suitable for YouTube and Reels tutorials. Keep energy upbeat with crisp pronunciation and clean pauses between sections.",
			},
			{
				ID:     "custom",
				Name:   "Custom Style",
				Prompt: "",
			},
		},
	}
}

func studioPath(root, raw, fallback string) string {
	home, _ := os.UserHomeDir()
	outDir := strings.TrimSpace(raw)
	if outDir == "" {
		outDir = fallback
	}

	// Expand ~/... for both macOS (/Users/...) and Linux (/home/...)
	if outDir == "~" {
		return home
	}
	if strings.HasPrefix(outDir, "~/") {
		return filepath.Join(home, outDir[2:])
	}

	// Auto-adapt /home/<user>/... <-> /Users/<user>/... when moving .env between Linux and macOS
	if runtime.GOOS == "darwin" && strings.HasPrefix(outDir, "/home/") {
		parts := strings.SplitN(strings.TrimPrefix(outDir, "/home/"), "/", 2)
		if len(parts) == 2 {
			return filepath.Join(home, parts[1])
		}
		return home
	}
	if runtime.GOOS == "linux" && strings.HasPrefix(outDir, "/Users/") {
		parts := strings.SplitN(strings.TrimPrefix(outDir, "/Users/"), "/", 2)
		if len(parts) == 2 {
			return filepath.Join(home, parts[1])
		}
		return home
	}

	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(root, outDir)
	}
	if absolute, err := filepath.Abs(outDir); err == nil {
		return absolute
	}
	return outDir
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

type localAgentSpec struct {
	id            string
	bins          []string
	label         string
	description   string
	category      string
	supportsVideo bool
	supportsChat  bool
	installHint   string
}

var localAgentSpecs = []localAgentSpec{
	{
		id:            "agy",
		bins:          []string{"agy"},
		label:         "Antigravity CLI (agy)",
		description:   "Google Antigravity local coding & video agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "Install Google Antigravity desktop or CLI",
	},
	{
		id:            "claude",
		bins:          []string{"claude"},
		label:         "Claude Code (claude)",
		description:   "Anthropic Claude Code agentic CLI",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "npm i -g @anthropic-ai/claude-code",
	},
	{
		id:            "codex",
		bins:          []string{"codex"},
		label:         "OpenAI Codex CLI (codex)",
		description:   "OpenAI Codex local coding agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "npm i -g @openai/codex",
	},
	{
		id:            "gemini",
		bins:          []string{"gemini"},
		label:         "Gemini CLI (gemini)",
		description:   "Google Gemini CLI local agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "npm i -g @google/gemini-cli",
	},
	{
		id:            "opencode",
		bins:          []string{"opencode"},
		label:         "OpenCode (opencode)",
		description:   "Open-source multi-model terminal coding agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "brew install opencode (or npm i -g opencode-ai)",
	},
	{
		id:            "cursor-agent",
		bins:          []string{"cursor-agent", "agent"},
		label:         "Cursor Agent CLI",
		description:   "Cursor headless local agent CLI",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "Install Cursor CLI (cursor-agent)",
	},
	{
		id:            "aider",
		bins:          []string{"aider"},
		label:         "Aider (aider)",
		description:   "AI pair programming CLI (supports local & cloud LLMs)",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "pip install aider-chat",
	},
	{
		id:            "goose",
		bins:          []string{"goose"},
		label:         "Goose (goose)",
		description:   "Open-source extensible local AI agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "brew install block-goose-cli",
	},
	{
		id:            "copilot",
		bins:          []string{"copilot"},
		label:         "GitHub Copilot CLI (copilot)",
		description:   "GitHub Copilot agentic terminal CLI",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "npm i -g @github/copilot",
	},
	{
		id:            "qwen",
		bins:          []string{"qwen"},
		label:         "Qwen Code CLI (qwen)",
		description:   "Alibaba Qwen Code terminal agent",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "npm i -g @qwen-code/qwen-code",
	},
	{
		id:            "kiro-cli",
		bins:          []string{"kiro-cli", "kiro"},
		label:         "Kiro CLI (kiro-cli)",
		description:   "AWS Kiro agentic coding CLI",
		category:      "agentic_cli",
		supportsVideo: true,
		supportsChat:  true,
		installHint:   "Install Kiro CLI (kiro-cli)",
	},
	{
		id:            "ollama",
		bins:          []string{"ollama"},
		label:         "Ollama (Local LLM)",
		description:   "Run local open-weight models for scripts & memory",
		category:      "local_llm",
		supportsVideo: false,
		supportsChat:  true,
		installHint:   "Install Ollama desktop app or brew install ollama",
	},
	{
		id:            "omlx",
		bins:          []string{"omlx"},
		label:         "oMLX / Local OpenAI Server",
		description:   "Apple Silicon oMLX, LM Studio, or custom OpenAI-compatible server",
		category:      "local_llm",
		supportsVideo: false,
		supportsChat:  true,
		installHint:   "Set Local LLM URL in Settings (port 8000 for oMLX, 1234 for LM Studio)",
	},
}

func localOpenAIEndpoint(host string) string {
	return (&url.URL{Scheme: "http", Host: host, Path: "/v1"}).String()
}

// CatalogLocalAgents scans this PC for all optional local agentic CLIs and local LLM servers,
// returning the complete catalog with Installed set per machine.
func CatalogLocalAgents() []LocalAgent {
	out := make([]LocalAgent, 0, len(localAgentSpecs))
	for _, spec := range localAgentSpecs {
		binPath := findLocalBinary(spec.bins...)
		installed := binPath != ""

		// For omlx / OpenAI-compatible local LLM, also detect custom URL or running local server ports.
		if !installed && spec.id == "omlx" {
			if customURL := strings.TrimSpace(os.Getenv("TTS_LOCAL_LLM_URL")); customURL != "" {
				installed = true
				binPath = customURL
			} else if isLocalPortOpen("127.0.0.1:8000") {
				installed = true
				binPath = localOpenAIEndpoint("127.0.0.1:8000")
			} else if isLocalPortOpen("127.0.0.1:1234") {
				installed = true
				binPath = localOpenAIEndpoint("127.0.0.1:1234")
			}
		}

		out = append(out, LocalAgent{
			ID:            spec.id,
			Label:         spec.label,
			Path:          binPath,
			Description:   spec.description,
			Category:      spec.category,
			SupportsVideo: spec.supportsVideo,
			SupportsChat:  spec.supportsChat,
			Installed:     installed,
			InstallHint:   spec.installHint,
		})
	}
	return out
}

// DetectLocalAgents returns only the local AI agents installed or running on this PC.
func DetectLocalAgents() []LocalAgent {
	catalog := CatalogLocalAgents()
	var found []LocalAgent
	for _, a := range catalog {
		if a.Installed {
			found = append(found, a)
		}
	}
	return found
}

// ResolveDefaultLocalAgent returns the effective default local agent ID for this PC.
func ResolveDefaultLocalAgent(cfgDefault string, detected []LocalAgent) string {
	pref := strings.ToLower(strings.TrimSpace(os.Getenv("TTS_LOCAL_AGENT")))
	if pref == "" {
		pref = strings.ToLower(strings.TrimSpace(cfgDefault))
	}
	if pref == "gemini-web" || pref == "none" {
		return pref
	}
	if pref != "" && pref != "auto" {
		for _, a := range detected {
			if a.ID == pref {
				return a.ID
			}
		}
	}
	if len(detected) > 0 {
		return detected[0].ID
	}
	return ""
}

func isLocalPortOpen(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 150*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func findLocalBinary(names ...string) string {
	home, _ := os.UserHomeDir()
	var extraDirs []string
	var exts []string

	if runtime.GOOS == "windows" {
		exts = []string{"", ".exe", ".cmd", ".bat"}
		if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" {
			extraDirs = append(extraDirs, filepath.Join(appData, "npm"))
		}
		if localAppData := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localAppData != "" {
			extraDirs = append(extraDirs,
				filepath.Join(localAppData, "Programs"),
				filepath.Join(localAppData, "Microsoft", "WindowsApps"),
			)
		}
		if home != "" {
			extraDirs = append(extraDirs,
				filepath.Join(home, ".antigravity", "antigravity", "bin"),
				filepath.Join(home, ".claude", "local"),
				filepath.Join(home, ".claude", "bin"),
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, ".cargo", "bin"),
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".bun", "bin"),
			)
		}
	} else {
		exts = []string{""}
		if home != "" {
			extraDirs = append(extraDirs,
				filepath.Join(home, ".antigravity", "antigravity", "bin"),
				filepath.Join(home, ".claude", "local"),
				filepath.Join(home, ".claude", "bin"),
				filepath.Join(home, ".opencode", "bin"),
				filepath.Join(home, ".kiro", "bin"),
				filepath.Join(home, ".local", "bin"),
				filepath.Join(home, ".npm-global", "bin"),
				filepath.Join(home, ".bun", "bin"),
				filepath.Join(home, ".volta", "bin"),
				filepath.Join(home, ".asdf", "shims"),
				filepath.Join(home, ".mise", "shims"),
				filepath.Join(home, ".nodenv", "shims"),
				filepath.Join(home, ".pyenv", "shims"),
				filepath.Join(home, ".cargo", "bin"),
				filepath.Join(home, "go", "bin"),
				filepath.Join(home, ".nvm", "current", "bin"),
			)
			if nvmMatches, err := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin")); err == nil {
				for i := len(nvmMatches) - 1; i >= 0; i-- {
					extraDirs = append(extraDirs, nvmMatches[i])
				}
			}
			if fnmMatches, err := filepath.Glob(filepath.Join(home, ".fnm", "node-versions", "*", "installation", "bin")); err == nil {
				for i := len(fnmMatches) - 1; i >= 0; i-- {
					extraDirs = append(extraDirs, fnmMatches[i])
				}
			}
		}
		extraDirs = append(extraDirs,
			"/opt/homebrew/bin",
			"/usr/local/bin",
		)
		if runtime.GOOS == "darwin" {
			extraDirs = append(extraDirs,
				"/Applications/Antigravity.app/Contents/Resources/app/bin",
				"/Applications/Cursor.app/Contents/Resources/app/bin",
			)
		}
	}

	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
		for _, dir := range extraDirs {
			for _, ext := range exts {
				p := filepath.Join(dir, name+ext)
				info, err := os.Stat(p)
				if err != nil || info.IsDir() {
					continue
				}
				if runtime.GOOS == "windows" || info.Mode()&0o111 != 0 {
					return p
				}
			}
		}
	}
	return ""
}
