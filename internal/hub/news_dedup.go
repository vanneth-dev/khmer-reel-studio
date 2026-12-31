package hub

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

type recentNewsRecord struct {
	Title     string
	SourceURL string
	Lead      string
}

var (
	latinEntityRE  = regexp.MustCompile(`[a-z0-9][a-z0-9._-]{1,}`)
	commonNewsStop = map[string]bool{
		"the": true, "and": true, "for": true, "with": true, "from": true,
		"that": true, "this": true, "new": true, "news": true, "tech": true,
		"devnewskh": true, "cambodia": true, "https": true, "http": true,
		"www": true, "com": true, "org": true, "net": true, "202": true,
	}
)

func normalizeKhmerDigits(s string) string {
	return strings.NewReplacer(
		"០", "0", "១", "1", "២", "2", "៣", "3", "៤", "4",
		"៥", "5", "៦", "6", "៧", "7", "៨", "8", "៩", "9",
	).Replace(s)
}

func canonicalNewsURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return strings.ToLower(strings.TrimRight(s, "/"))
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	path := strings.TrimRight(strings.ToLower(u.Path), "/")
	return host + path
}

func normalizeHeadlineForExact(s string) string {
	s = normalizeKhmerDigits(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (r >= 0x1780 && r <= 0x17FF) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func extractKhmerNGrams(s string, n int) map[string]struct{} {
	out := map[string]struct{}{}
	var khRunes []rune
	for _, r := range s {
		if r >= 0x1780 && r <= 0x17DF {
			khRunes = append(khRunes, r)
		}
	}
	if len(khRunes) < n {
		if len(khRunes) >= 2 {
			out[string(khRunes)] = struct{}{}
		}
		return out
	}
	for i := 0; i <= len(khRunes)-n; i++ {
		out[string(khRunes[i:i+n])] = struct{}{}
	}
	return out
}

func extractLatinEntities(s string) map[string]struct{} {
	norm := normalizeKhmerDigits(strings.ToLower(s))
	matches := latinEntityRE.FindAllString(norm, -1)
	out := map[string]struct{}{}
	for _, m := range matches {
		m = strings.Trim(m, "._-")
		if len(m) < 2 || commonNewsStop[m] {
			continue
		}
		out[m] = struct{}{}
	}
	return out
}

func overlapCoefficient(a, b map[string]struct{}) (float64, int) {
	if len(a) == 0 || len(b) == 0 {
		return 0, 0
	}
	smaller, larger := a, b
	if len(b) < len(a) {
		smaller, larger = b, a
	}
	shared := 0
	for k := range smaller {
		if _, ok := larger[k]; ok {
			shared++
		}
	}
	return float64(shared) / float64(len(smaller)), shared
}

func extractLeadSnippet(postText string) string {
	lines := strings.Split(strings.ReplaceAll(postText, "\r\n", "\n"), "\n")
	var kept []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "🔗") || strings.HasPrefix(t, "🗓") || strings.HasPrefix(t, "#") {
			continue
		}
		kept = append(kept, t)
		if len(kept) >= 2 {
			break
		}
	}
	return strings.Join(kept, " ")
}

func isDuplicateNewsPair(candTitle, candURL, candText string, prev recentNewsRecord) (bool, string) {
	if cURL, pURL := canonicalNewsURL(candURL), canonicalNewsURL(prev.SourceURL); cURL != "" && pURL != "" && cURL == pURL {
		return true, "same source URL"
	}

	cExact := normalizeHeadlineForExact(candTitle)
	pExact := normalizeHeadlineForExact(prev.Title)
	if cExact != "" && pExact != "" && cExact == pExact {
		return true, "exact headline match"
	}

	cTitleGrams := extractKhmerNGrams(candTitle, 4)
	pTitleGrams := extractKhmerNGrams(prev.Title, 4)
	titleKhOverlap, titleKhShared := overlapCoefficient(cTitleGrams, pTitleGrams)

	cEntities := extractLatinEntities(candTitle + " " + extractLeadSnippet(candText))
	pEntities := extractLatinEntities(prev.Title + " " + prev.Lead)
	entOverlap, entShared := overlapCoefficient(cEntities, pEntities)

	if titleKhOverlap >= 0.44 && titleKhShared >= 12 {
		return true, fmt.Sprintf("similar headline meaning (kh=%.0f%%)", titleKhOverlap*100)
	}
	if titleKhOverlap >= 0.28 && titleKhShared >= 8 && entShared >= 2 && entOverlap >= 0.35 {
		return true, fmt.Sprintf("same event/entities (kh=%.0f%%, entities=%d)", titleKhOverlap*100, entShared)
	}

	cLeadGrams := extractKhmerNGrams(candTitle+" "+extractLeadSnippet(candText), 5)
	pLeadGrams := extractKhmerNGrams(prev.Title+" "+prev.Lead, 5)
	leadKhOverlap, leadKhShared := overlapCoefficient(cLeadGrams, pLeadGrams)
	if leadKhOverlap >= 0.34 && leadKhShared >= 18 && (entShared >= 2 || titleKhOverlap >= 0.22) {
		return true, fmt.Sprintf("similar story meaning (lead=%.0f%%)", leadKhOverlap*100)
	}

	return false, ""
}

func findDuplicateNewsStory(candTitle, candURL, candText string, recent []recentNewsRecord) (recentNewsRecord, string, bool) {
	for _, prev := range recent {
		if dup, reason := isDuplicateNewsPair(candTitle, candURL, candText, prev); dup {
			return prev, reason, true
		}
	}
	return recentNewsRecord{}, "", false
}

func (h *Handler) collectRecentNewsRecords(history []DevNewsHistoryItem) []recentNewsRecord {
	var out []recentNewsRecord
	seen := map[string]bool{}
	add := func(title, srcURL, lead string) {
		t := strings.TrimSpace(title)
		if t == "" || strings.HasPrefix(strings.ToLower(t), "skipped") || strings.HasPrefix(t, "Blocked by Deep QA") {
			return
		}
		// Skip previous error/refusal placeholder entries
		if strings.HasPrefix(t, "មិនអាច") {
			return
		}
		key := normalizeHeadlineForExact(t)
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, recentNewsRecord{
			Title:     t,
			SourceURL: strings.TrimSpace(srcURL),
			Lead:      strings.TrimSpace(lead),
		})
	}

	if h != nil && h.socialDB != nil {
		if logs, err := h.socialDB.ListNewsPostLogs(25); err == nil {
			for _, item := range logs {
				add(item.Title, item.SourceURL, extractLeadSnippet(item.PostText))
			}
		}
		if runs, err := h.socialDB.ListAutomationRuns(30); err == nil {
			for _, rr := range runs {
				if (rr.RunType == "news_text_auto_post" || rr.RunType == "news_text_research") &&
					(rr.Status == "completed" || rr.Status == "ok") {
					add(rr.Topic, "", "")
				}
			}
		}
	}

	for _, item := range history {
		add(item.Title, item.SourceURL, extractLeadSnippet(item.PostText))
	}

	if len(out) > 25 {
		out = out[:25]
	}
	return out
}

func buildNewsDedupPromptBlock(recent []recentNewsRecord) string {
	if len(recent) == 0 {
		return ""
	}
	limit := len(recent)
	if limit > 16 {
		limit = 16
	}
	var lines []string
	for i := 0; i < limit; i++ {
		entry := "- " + recent[i].Title
		if recent[i].SourceURL != "" {
			entry += " (" + recent[i].SourceURL + ")"
		}
		lines = append(lines, entry)
	}
	return "\nSTRICT ANTI-DUPLICATE RULE: Do NOT repeat ANY of the stories, events, announcements, or topics listed below — NOT even rewritten with different Khmer words, a different headline, or a different news outlet/URL. You MUST choose a completely different fresh event:\n" +
		strings.Join(lines, "\n") + "\n"
}
