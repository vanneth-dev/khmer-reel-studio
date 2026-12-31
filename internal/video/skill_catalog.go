package video

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/httpjson"
)

type SkillVideoStyle struct {
	ID              string `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	Category        string `json:"category"`
	DefaultFormat   string `json:"defaultFormat"`
	DefaultDuration string `json:"defaultDuration"`
	Engine          string `json:"engine"`
	Summary         string `json:"summary"`
	Reference       string `json:"reference,omitempty"`
	Source          string `json:"source"`
}

type SkillVoiceStyle struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Prompt    string   `json:"prompt"`
	AppliesTo []string `json:"appliesTo,omitempty"`
	Source    string   `json:"source"`
}

type SkillCatalog struct {
	OK             bool              `json:"ok"`
	VideoStyles    []SkillVideoStyle `json:"videoStyles"`
	VoiceStyles    []SkillVoiceStyle `json:"voiceStyles"`
	SkillFile      string            `json:"skillFile"`
	VoiceStyleFile string            `json:"voiceStyleFile"`
	UpdatedAt      string            `json:"updatedAt"`
}

var (
	reCodeGroupCol   = regexp.MustCompile(`^[A-Z]{1,3}\d+(?:[–-][A-Z]{0,3}\d+)?$`)
	reSingleCodeCol  = regexp.MustCompile(`^[A-Z]{1,3}\d+$`)
	reInlineCodeItem = regexp.MustCompile(`\*{0,2}` + "`" + `([A-Z]{1,3}\d+)` + "`" + `\*{0,2}\s+`)
	reBacktickToken  = regexp.MustCompile("`([^`]+)`")
	reNonSlug        = regexp.MustCompile(`[^a-z0-9]+`)
	reVoiceBullet    = regexp.MustCompile(`^\s*[-*]\s+\*\*(.+?)\*\*\s*:?\s*$`)
)

// knownStyleIDByCode maps canonical skill codes to existing UI/project style IDs
// so existing saved projects and rich UI metadata match seamlessly.
var knownStyleIDByCode = map[string]string{
	"R1":  "reel-9a-sitcom",
	"R2":  "reel-9b-ghibli",
	"R3":  "reel-9c-claymation",
	"R4":  "reel-9d-pixar-twist",
	"R5":  "reel-9e-facts-whatif",
	"R6":  "reel-9f-stoic-psych",
	"R7":  "reel-9g-ai-bite",
	"R8":  "reel-9h-meme-loop",
	"R9":  "cambodia-folktale-25d",
	"R10": "cartoon-3d-world",
	"R11": "game-tactics-explainer",
	"R12": "khmer-3d-explainer-shorts",
	"Y1":  "yt-11a-anime-doc",
	"Y2":  "yt-11b-vector-explainer",
	"Y3":  "yt-11c-whiteboard",
	"Y4":  "yt-11d-dark-editorial",
	"Y5":  "yt-11e-lofi-night",
	"Y6":  "yt-11f-neotech-ai",
	"Y7":  "yt-11g-3d-diorama",
	"Y8":  "yt-11h-noir-mystery",
	"Y9":  "yt-11i-2d-sitcom",
	"Y10": "yt-11j-history-doc",
	"Y11": "yt-11k-dark-fantasy",
	"Y12": "yt-11l-whatif-sim",
	"Y13": "yt-11m-full-book",
	"Y14": "yt-11n-book-summary",
	"T1":  "stickman",
	"T2":  "pixar-3d",
	"T3":  "coding-tutorial",
	"T4":  "camera",
	"T5":  "gemini-omni",
	"T6":  "voice-only",
	"T7":  "raw-footage-edit",
}

func slugifySkillToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = reNonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func cleanMarkdownText(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "_", "")
	return strings.TrimSpace(s)
}

func inferCategoryAndDefaults(code string) (category, format, duration string) {
	upper := strings.ToUpper(strings.TrimSpace(code))
	switch {
	case strings.HasPrefix(upper, "R"):
		return "reels", "9:16", "45-60s"
	case strings.HasPrefix(upper, "Y"):
		if upper == "Y13" {
			return "youtube", "16:9", "20-60min"
		}
		return "youtube", "16:9", "5-10min"
	case strings.HasPrefix(upper, "N"):
		return "news", "9:16", "45-60s"
	default:
		return "classic", "9:16", "45-60s"
	}
}

func styleIDForCode(code, name string) string {
	upper := strings.ToUpper(strings.TrimSpace(code))
	if known, ok := knownStyleIDByCode[upper]; ok {
		return known
	}
	slug := slugifySkillToken(name)
	if slug == "" {
		return "skill-" + strings.ToLower(upper)
	}
	return "skill-" + strings.ToLower(upper) + "-" + slug
}

func splitMarkdownRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "|") {
		return nil
	}
	trimmed = strings.TrimPrefix(trimmed, "|")
	trimmed = strings.TrimSuffix(trimmed, "|")
	parts := strings.Split(trimmed, "|")
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = strings.TrimSpace(p)
	}
	return out
}

func isMarkdownSeparatorRow(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		cleaned := strings.Trim(strings.TrimSpace(c), ":-")
		if cleaned != "" {
			return false
		}
	}
	return true
}

// ParseSkillVideoStyles parses all video styles live from skills/khmer-video/SKILL.md.
func ParseSkillVideoStyles(markdown string) []SkillVideoStyle {
	lines := strings.Split(markdown, "\n")
	var styles []SkillVideoStyle
	seen := make(map[string]bool)

	addStyle := func(code, name, engine, ref string) {
		code = strings.ToUpper(strings.TrimSpace(code))
		name = strings.TrimSpace(cleanMarkdownText(name))
		if code == "" || name == "" || seen[code] {
			return
		}
		seen[code] = true
		cat, format, dur := inferCategoryAndDefaults(code)
		eng := cleanMarkdownText(engine)
		if eng == "" {
			eng = "Skill Local Pipeline ($0)"
		}
		styles = append(styles, SkillVideoStyle{
			ID:              styleIDForCode(code, name),
			Code:            code,
			Name:            name,
			Category:        cat,
			DefaultFormat:   format,
			DefaultDuration: dur,
			Engine:          eng,
			Summary:         name,
			Reference:       strings.TrimSpace(ref),
			Source:          "skill",
		})
	}

	for _, line := range lines {
		cells := splitMarkdownRow(line)
		if len(cells) < 2 || isMarkdownSeparatorRow(cells) {
			continue
		}
		colCode := cleanMarkdownText(cells[0])
		if !reCodeGroupCol.MatchString(colCode) {
			continue
		}

		colDesc := cells[1]
		colEngine := ""
		colRef := ""
		if len(cells) >= 3 {
			colEngine = cells[2]
		}
		if len(cells) >= 4 {
			colRef = cells[3]
		}

		matches := reInlineCodeItem.FindAllStringSubmatchIndex(colDesc, -1)
		if len(matches) > 0 {
			for i, m := range matches {
				code := colDesc[m[2]:m[3]]
				nameStart := m[1]
				nameEnd := len(colDesc)
				if i+1 < len(matches) {
					nameEnd = matches[i+1][0]
				}
				rawName := colDesc[nameStart:nameEnd]
				// For the last item in a parenthetical list, stop at the closing ')'
				if i+1 == len(matches) {
					if closeIdx := strings.Index(rawName, ")"); closeIdx >= 0 {
						rawName = rawName[:closeIdx]
					}
				}
				rawName = strings.TrimSpace(rawName)
				rawName = strings.TrimRight(rawName, ",;) ")
				rawName = strings.Trim(rawName, "* ")
				addStyle(code, rawName, colEngine, colRef)
			}
			continue
		}

		// Single-code custom row, e.g. | **R12** | **Podcast Clips** — Fast clips | Remotion | ref |
		if reSingleCodeCol.MatchString(colCode) {
			name := colDesc
			if sep := strings.Index(name, "—"); sep > 0 {
				name = name[:sep]
			} else if sep := strings.Index(name, " - "); sep > 0 {
				name = name[:sep]
			}
			addStyle(colCode, name, colEngine, colRef)
		}
	}

	return styles
}

// ParseSkillVoiceStyles parses all voice style directions live from
// skills/khmer-video/references/khmer-voice-and-script.md.
func ParseSkillVoiceStyles(markdown string) []SkillVoiceStyle {
	lines := strings.Split(markdown, "\n")
	var styles []SkillVoiceStyle
	seen := make(map[string]bool)

	inVoiceSection := false
	var currentName string
	var currentApplies []string
	var currentPromptLines []string

	flushCurrent := func() {
		name := strings.TrimSpace(strings.TrimSuffix(cleanMarkdownText(currentName), ":"))
		prompt := strings.TrimSpace(strings.Join(currentPromptLines, " "))
		if name != "" && prompt != "" {
			id := "skill-voice-" + slugifySkillToken(name)
			if id == "skill-voice-" {
				id = "skill-voice-custom"
			}
			if !seen[id] {
				seen[id] = true
				styles = append(styles, SkillVoiceStyle{
					ID:        id,
					Name:      name,
					Prompt:    prompt,
					AppliesTo: currentApplies,
					Source:    "skill",
				})
			}
		}
		currentName = ""
		currentApplies = nil
		currentPromptLines = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "### ") {
			if inVoiceSection {
				flushCurrent()
			}
			lower := strings.ToLower(trimmed)
			inVoiceSection = strings.Contains(lower, "voice style")
			continue
		}
		if !inVoiceSection {
			continue
		}

		if m := reVoiceBullet.FindStringSubmatch(line); m != nil {
			flushCurrent()
			rawTitle := strings.TrimSuffix(strings.TrimSpace(m[1]), ":")
			currentName = rawTitle
			if tokens := reBacktickToken.FindAllStringSubmatch(rawTitle, -1); len(tokens) > 0 {
				for _, tok := range tokens {
					val := strings.TrimSpace(strings.ReplaceAll(tok[1], "–", "-"))
					if val != "" {
						currentApplies = append(currentApplies, val)
					}
				}
			}
			continue
		}

		if currentName != "" && strings.HasPrefix(trimmed, ">") {
			quoteLine := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			if quoteLine != "" {
				currentPromptLines = append(currentPromptLines, quoteLine)
			}
			continue
		}

		// Also support optional Markdown table rows under Voice Style section:
		// | Name | Applies To | Prompt |
		if cells := splitMarkdownRow(line); len(cells) >= 3 && !isMarkdownSeparatorRow(cells) {
			h0 := strings.ToLower(cleanMarkdownText(cells[0]))
			if h0 == "name" || h0 == "voice style" || h0 == "style" {
				continue
			}
			flushCurrent()
			name := cleanMarkdownText(cells[0])
			var applies []string
			for _, tok := range reBacktickToken.FindAllStringSubmatch(cells[1], -1) {
				val := strings.TrimSpace(strings.ReplaceAll(tok[1], "–", "-"))
				if val != "" {
					applies = append(applies, val)
				}
			}
			prompt := cleanMarkdownText(cells[2])
			if name != "" && prompt != "" {
				id := "skill-voice-" + slugifySkillToken(name)
				if !seen[id] {
					seen[id] = true
					styles = append(styles, SkillVoiceStyle{
						ID:        id,
						Name:      name,
						Prompt:    prompt,
						AppliesTo: applies,
						Source:    "skill",
					})
				}
			}
		}
	}

	if inVoiceSection {
		flushCurrent()
	}

	return styles
}

// LoadSkillCatalog reads skills/khmer-video/SKILL.md and references/khmer-voice-and-script.md
// fresh from disk on every call so additions/deletions appear immediately without restart.
func LoadSkillCatalog(studioRoot string) SkillCatalog {
	skillPath := filepath.Join(studioRoot, "skills", "khmer-video", "SKILL.md")
	voicePath := filepath.Join(studioRoot, "skills", "khmer-video", "references", "khmer-voice-and-script.md")

	catalog := SkillCatalog{
		OK:             true,
		VideoStyles:    []SkillVideoStyle{},
		VoiceStyles:    []SkillVoiceStyle{},
		SkillFile:      skillPath,
		VoiceStyleFile: voicePath,
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	if rawSkill, err := os.ReadFile(skillPath); err == nil {
		catalog.VideoStyles = ParseSkillVideoStyles(string(rawSkill))
	}
	if rawVoice, err := os.ReadFile(voicePath); err == nil {
		catalog.VoiceStyles = ParseSkillVoiceStyles(string(rawVoice))
	}

	return catalog
}

func (h *Handler) handleGetSkillCatalog(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	catalog := LoadSkillCatalog(h.cfg.StudioRoot)
	httpjson.Write(w, http.StatusOK, catalog)
}
