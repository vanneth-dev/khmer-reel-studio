package hub

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Default embedded Khmer writing rules so every user's PC (macOS/Windows/Linux)
// automatically gets native Khmer spelling, grammar, and rewrite rules even in standalone builds.
const defaultKhmerStyleRules = `NATIVE KHMER WRITING & GRAMMAR STANDARD (Chuon Nath / NCKL 2022):
- Spelling traps (ALWAYS use standard): តម្លៃ (not តំលៃ), ចម្រៀង (not ចំរៀង), ចម្លើយ (not ចំលើយ), សម្រាប់ (not សំរាប់), សម្រេច (not សំរេច), ដំឡើង (not តំឡើង), កម្មវិធី (not កម្មវីធី), បច្ចេកវិទ្យា, អភិវឌ្ឍន៍ (not អភិវឌ្ឍន៏), ព័ត៌មាន (not ពត៌មាន), សុវត្ថិភាព (not សុវត្ថភាព), ប្រសិទ្ធភាព (not ប្រសិទ្ធិភាព), អ្នកប្រើប្រាស់ (not អ្នកប្រើប្រាស), បន្ថែម (not បន្ដែម).
- Punctuation: End every sentence with ។ (never . . ., ..., or …). Use ៖ before lists/explanations. Zero markdown (**, ###, backticks).
- Natural Active Voice: Avoid stiff English passive "ត្រូវបាន...ដោយ", dummy subject "វា...", and wordy "ធ្វើការដំឡើង/ធ្វើការពិនិត្យ" (use "ដំឡើង/ពិនិត្យ").
- Zero AI clichés: Never start with "នៅក្នុងពិភពបច្ចេកវិទ្យា...", "នេះគឺជា...", "ខាងក្រោមនេះគឺជា...", or literal calques like "ផ្លាស់ប្តូរហ្គេម".
- Tech Terms: Keep standard English tech nouns intact (AI, API, SDK, GPU, CVE, GitHub, Go, Python) with natural Khmer explanations (e.g. ចន្លោះប្រហោងសុវត្ថិភាព (CVE), កំណែជួសជុលសុវត្ថិភាព).`

func loadKhmerStyleGuide(studioRoot string) string {
	if strings.TrimSpace(studioRoot) != "" {
		p := filepath.Join(studioRoot, "studio", "khmer-kb", "00-khmer-writing-style-guide.md")
		if raw, err := os.ReadFile(p); err == nil {
			text := strings.TrimSpace(string(raw))
			if text != "" {
				runes := []rune(text)
				if len(runes) > 6000 {
					return string(runes[:6000])
				}
				return text
			}
		}
	}
	return defaultKhmerStyleRules
}

type NewsQAResult struct {
	PostText    string   `json:"postText"`
	Passes      int      `json:"passes"`
	Passed      bool     `json:"passed"`
	Summary     string   `json:"summary"`
	IssuesFixed []string `json:"issuesFixed,omitempty"`
}

type newsAskFunc func(ctx context.Context, prompt string) (string, error)

var (
	spacedEllipsisRE = regexp.MustCompile(`\.\s*\.\s*\.+`)
	unicodeEllipsisRE = regexp.MustCompile(`…+`)
	markdownBoldRE   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	markdownHeaderRE = regexp.MustCompile(`(?m)^\s*#{1,6}\s+`)
	multiBlankRE     = regexp.MustCompile(`\n{3,}`)
	verdictLineRE    = regexp.MustCompile(`(?im)^\s*VERDICT\s*:\s*(PASS|REVISE)\s*$`)
)

// blockedEnglishWordRE matches whole-word English profanity/gambling spam only (never substrings).
var blockedEnglishWordRE = regexp.MustCompile(`(?i)\b(fuck|fucking|shit|bitch|asshole|bastard|motherfucker|porn|casino|gambling|betting)\b`)

// blockedKhmerPhrases catches unambiguous Khmer profanity or gambling spam phrases
// (never short roots like "ក្ត" that appear inside normal words such as សេចក្តី, ក្តៅ, ក្តី, ក្តារ).
var blockedKhmerPhrases = []string{
	"ចុយម្រាយ", "កន្តួយ", "មីងាប់", "អាឆ្កែ", "ល្បែងស៊ីសង", "កាស៊ីណូ",
}

var aiBoilerplatePrefixes = []string{
	"here is", "here's", "sure,", "certainly!", "below is", "revised post:",
	"final post:", "polished post:", "ខាងក្រោមនេះគឺជា", "នេះគឺជាអត្ថបទ",
}

func sanitizeNewsPostText(raw string) string {
	s := strings.TrimSpace(raw)
	// Strip wrapping markdown code fences
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx > 0 {
			s = s[idx+1:]
		} else {
			s = strings.TrimPrefix(s, "```")
		}
	}
	s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	s = strings.TrimSpace(s)

	// Remove VERDICT line if present
	s = verdictLineRE.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)

	// Strip accidental leading AI chatter line
	lines := strings.Split(s, "\n")
	for len(lines) > 1 {
		firstLower := strings.ToLower(strings.TrimSpace(lines[0]))
		matched := false
		for _, pfx := range aiBoilerplatePrefixes {
			if strings.HasPrefix(firstLower, pfx) {
				matched = true
				break
			}
		}
		if !matched {
			break
		}
		lines = lines[1:]
	}
	s = strings.TrimSpace(strings.Join(lines, "\n"))

	// Clean markdown bold, headings, and awkward ". . ." / "..." / "…"
	s = markdownBoldRE.ReplaceAllString(s, "$1")
	s = markdownHeaderRE.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "`", "")
	s = spacedEllipsisRE.ReplaceAllString(s, "។")
	s = unicodeEllipsisRE.ReplaceAllString(s, "។")
	s = strings.ReplaceAll(s, "។។", "។")
	s = multiBlankRE.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func hasKhmerScript(s string) bool {
	for _, r := range s {
		if r >= 0x1780 && r <= 0x17FF {
			return true
		}
	}
	return false
}

func detectNewsPostIssues(text string) []string {
	var issues []string
	if m := blockedEnglishWordRE.FindString(text); m != "" {
		issues = append(issues, "inappropriate_word:"+strings.ToLower(m))
	}
	for _, bad := range blockedKhmerPhrases {
		if strings.Contains(text, bad) {
			issues = append(issues, "inappropriate_word:"+bad)
		}
	}
	if spacedEllipsisRE.MatchString(text) || unicodeEllipsisRE.MatchString(text) {
		issues = append(issues, "ellipsis_punctuation")
	}
	if strings.Contains(text, "**") || strings.Contains(text, "```") || markdownHeaderRE.MatchString(text) {
		issues = append(issues, "markdown_symbols")
	}
	if !hasKhmerScript(text) {
		issues = append(issues, "missing_khmer_script")
	}
	if len([]rune(strings.TrimSpace(text))) < 120 {
		issues = append(issues, "too_short")
	}
	return issues
}

func parseVerdictAndText(raw string) (verdict string, cleaned string) {
	verdict = "REVISE"
	if m := verdictLineRE.FindStringSubmatch(raw); len(m) == 2 {
		verdict = strings.ToUpper(strings.TrimSpace(m[1]))
	}
	return verdict, sanitizeNewsPostText(raw)
}

// deepQANewsPost runs 3 to 4 sequential deep QA passes before publishing:
//
//	Pass 1: Safety, Cleanliness & Facts (remove inappropriate words, ". . .", markdown, AI filler)
//	Pass 2: 100% Native Cambodian Khmer & Natural Human Writing Rewrite
//	Pass 3: Final 100% Khmer Grammar, Spelling & Punctuation Proofread (PASS / REVISE)
//	Pass 4: Strict Final Polish (auto-triggered if Pass 3 returned REVISE or local checks found issues)
func deepQANewsPost(ctx context.Context, rawDraft string, ask newsAskFunc, styleGuide ...string) NewsQAResult {
	guide := defaultKhmerStyleRules
	if len(styleGuide) > 0 && strings.TrimSpace(styleGuide[0]) != "" {
		guide = strings.TrimSpace(styleGuide[0])
	}
	current := sanitizeNewsPostText(rawDraft)
	if ask == nil || current == "" {
		issues := detectNewsPostIssues(current)
		return NewsQAResult{
			PostText:    current,
			Passes:      0,
			Passed:      len(issues) == 0,
			Summary:     "Local hygiene check only",
			IssuesFixed: issues,
		}
	}

	var fixedLog []string
	passes := 0

	// Pass 1: Safety, Inappropriate Word Check, Cleanliness & Structure
	p1Prompt := fmt.Sprintf(`You are QA Editor #1 (Content Safety, Facts & Cleanliness) for @devnewskh.
Deeply inspect the draft below and fix EVERY issue:
1. Remove ANY inappropriate, offensive, rude, spammy, gambling, or unprofessional words.
2. Remove ALL broken punctuation like ". . .", "...", "…", markdown symbols (**, *, #, backticks), or AI intro/outro chatter.
3. Verify the exact @devnewskh structure is preserved (headline emoji, 2-3 sentence lead, context, 3-4 '🔹 ' bullets, '💡 សម្រាប់អ្នកអភិវឌ្ឍន៍', '🔗 <Source> — <URL>', '🗓 <Khmer date>', 4 hashtags starting with #devnewskh and ending with #Cambodia).
4. Keep every fact, number, URL, and date accurate — do not invent fake facts.
Output ONLY the cleaned plain-text post (no explanation, no intro).

DRAFT:
%s`, current)

	if reply, err := ask(ctx, p1Prompt); err == nil {
		cleaned := sanitizeNewsPostText(reply)
		if len([]rune(cleaned)) >= 120 && hasKhmerScript(cleaned) {
			current = cleaned
			passes++
			fixedLog = append(fixedLog, "pass1_safety_cleanliness")
		}
	} else {
		log.Printf("[News QA] Pass 1 skipped: %v", err)
	}

	// Pass 2: 100% Native Cambodian Khmer & Human Journalism Rewrite
	p2Prompt := fmt.Sprintf(`You are QA Editor #2 (Senior Native Cambodian Tech Journalist) for @devnewskh.
Follow this official Khmer Writing Style Guide strictly:
%s

Rewrite any awkward, robotic, or machine-translated Khmer sentences so the entire post reads 100%% like a real Cambodian human journalist wrote it naturally today:
1. Natural, idiomatic modern Cambodian Khmer tone (clear, authoritative, warm, zero AI/translated stiffness).
2. Keep real English tech terms intact where Cambodian developers naturally use them (e.g. AI, API, SDK, GPU, CVE, GitHub, Go, Python).
3. Zero inappropriate words, zero ". . ." or "...", zero markdown symbols, zero AI filler.
4. Keep all facts, numbers, URLs, date, and @devnewskh layout intact (under 3,500 characters).
Output ONLY the natural human-written plain-text post (no explanation, no intro).

DRAFT:
%s`, guide, current)

	if reply, err := ask(ctx, p2Prompt); err == nil {
		cleaned := sanitizeNewsPostText(reply)
		if len([]rune(cleaned)) >= 120 && hasKhmerScript(cleaned) {
			current = cleaned
			passes++
			fixedLog = append(fixedLog, "pass2_native_khmer_human")
		}
	} else {
		log.Printf("[News QA] Pass 2 skipped: %v", err)
	}

	// Pass 3: Final 100% Khmer Grammar, Spelling & Punctuation Proofread
	p3Prompt := fmt.Sprintf(`You are QA Editor #3 (Master Khmer Grammar & Spelling Proofreader) for @devnewskh.
Verify the post against this official Khmer Writing Style Guide:
%s

Perform a strict 100%% proofread of the post below:
1. Check every single Khmer word for accurate current Khmer spelling (Chuon Nath / NCKL 2022), subscripts (ជើង), vowels (ស្រៈ), spacing, and punctuation (។, ៖).
2. Confirm 100%% natural Cambodian human phrasing, zero inappropriate words, zero ". . ." or "...", zero markdown, zero AI chatter.
3. On the VERY FIRST LINE output either:
   VERDICT: PASS
   (if the post is already 100%% publication-ready)
   OR:
   VERDICT: REVISE
   (if you fixed any grammar, spelling, phrasing, or cleanliness issue)
4. Starting on line 2, output ONLY the final publication-ready plain-text post (no notes or explanation).

DRAFT:
%s`, guide, current)

	verdict := "REVISE"
	if reply, err := ask(ctx, p3Prompt); err == nil {
		v, cleaned := parseVerdictAndText(reply)
		verdict = v
		if len([]rune(cleaned)) >= 120 && hasKhmerScript(cleaned) {
			current = cleaned
			passes++
			fixedLog = append(fixedLog, "pass3_khmer_grammar")
		}
	} else {
		log.Printf("[News QA] Pass 3 skipped: %v", err)
	}

	// Pass 4: Automatic Strict Final Polish if Pass 3 still made revisions OR local checks found any issue
	remainingIssues := detectNewsPostIssues(current)
	if verdict != "PASS" || len(remainingIssues) > 0 {
		issueNote := ""
		if len(remainingIssues) > 0 {
			issueNote = "\nRemaining issues detected that MUST be eliminated: " + strings.Join(remainingIssues, ", ") + "\n"
		}
		p4Prompt := fmt.Sprintf(`You are the Chief Editor (Final 4th QA Gate) for @devnewskh.%s
Do one final ultra-strict check before publishing to public channels:
- 0%% inappropriate or offensive words
- 0%% ". . .", "...", markdown (** / # / backticks), or AI boilerplate
- 100%% natural native Cambodian Khmer human writing
- 100%% accurate current Khmer grammar, spelling, and punctuation
Output ONLY the final publication-ready plain-text post.

DRAFT:
%s`, issueNote, current)

		if reply, err := ask(ctx, p4Prompt); err == nil {
			cleaned := sanitizeNewsPostText(reply)
			if len([]rune(cleaned)) >= 120 && hasKhmerScript(cleaned) {
				current = cleaned
				passes++
				fixedLog = append(fixedLog, "pass4_final_strict_gate")
			}
		} else {
			log.Printf("[News QA] Pass 4 skipped: %v", err)
		}
	}

	current = sanitizeNewsPostText(current)
	finalIssues := detectNewsPostIssues(current)
	passed := len(finalIssues) == 0
	summary := fmt.Sprintf("Deep QA passed (%d passes: Cleanliness → Native Khmer → Grammar)", passes)
	if !passed {
		summary = fmt.Sprintf("Deep QA flagged issues after %d passes: %s", passes, strings.Join(finalIssues, ", "))
	}

	return NewsQAResult{
		PostText:    current,
		Passes:      passes,
		Passed:      passed,
		Summary:     summary,
		IssuesFixed: fixedLog,
	}
}
