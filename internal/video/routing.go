package video

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/tts"
)

type parentRule struct {
	parent   string
	keywords []string
}

var defaultParentRules = []parentRule{
	{parent: "c++", keywords: []string{"c++", "cpp", "g++", "msys2", "std::", "pointers-memory", "arrays-vectors"}},
	{parent: "python", keywords: []string{"python", "fastapi", "django", "pytest"}},
	{parent: "go", keywords: []string{"golang", "goroutine", "go-gin"}},
	{parent: "docker", keywords: []string{"docker", "kubernetes", "k8s", "container", "compose"}},
	{parent: "git", keywords: []string{"merge-conflict", "rebase", "pull-request", "git-"}},
	{parent: "web-dev", keywords: []string{"react", "nextjs", "typescript", "javascript", "tailwind", "frontend", "backend"}},
	{parent: "ai-tools", keywords: []string{"gemini", "claude", "chatgpt", "copilot", "vibe-coding", "mcp", "llm"}},
	{parent: "dev-tools", keywords: []string{"github-student", "vscode", "terminal", "linux", "postman", "devtools"}},
	{parent: "dev-comedy", keywords: []string{"-3d", "-2d", "comedy", "skit", "meme", "funny", "lgtm", "pixar", "cartoon", "stickman"}},
	{parent: "khmer-stories", keywords: []string{"cambodia", "khmer-story", "phnom-penh", "everyday", "cinematic"}},
}

func sanitizeParentSegment(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '+' || r == '-' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "-")
}

func existingParentFolders(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var parents []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "assets")); err == nil {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "output")); err == nil {
			continue
		}
		parents = append(parents, e.Name())
	}
	return parents
}

func slugifyEnglishTopic(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	var b strings.Builder
	lastDash := false
	alnumCount := 0
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			alnumCount++
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if alnumCount < 2 || slug == "" {
		return ""
	}
	const maxSlugLen = 56
	if len(slug) > maxSlugLen {
		cut := slug[:maxSlugLen]
		if idx := strings.LastIndexByte(cut, '-'); idx >= 12 {
			cut = cut[:idx]
		}
		slug = strings.Trim(cut, "-")
	}
	return slug
}

func uniqueProjectDir(parentDir, desiredSlug string) (string, string) {
	candidateSlug := desiredSlug
	candidateDir := filepath.Join(parentDir, candidateSlug)
	if _, err := os.Stat(candidateDir); os.IsNotExist(err) {
		return candidateDir, candidateSlug
	}
	for i := 2; i <= 99; i++ {
		nextSlug := desiredSlug + "-" + string(rune('0'+i/10)) + string(rune('0'+i%10))
		if i < 10 {
			nextSlug = desiredSlug + "-" + string(rune('0'+i))
		}
		nextDir := filepath.Join(parentDir, nextSlug)
		if _, err := os.Stat(nextDir); os.IsNotExist(err) {
			return nextDir, nextSlug
		}
	}
	fallback := desiredSlug + "-" + time.Now().Format("150405")
	return filepath.Join(parentDir, fallback), fallback
}

func resolveProjectParentAndSlug(videoRoot string, req VideoGenRequest) (string, string) {
	rawName := strings.Trim(strings.TrimSpace(req.ProjectName), "/")
	explicitParent := ""
	childRaw := rawName
	if strings.Contains(rawName, "/") {
		parts := strings.SplitN(rawName, "/", 2)
		explicitParent = sanitizeParentSegment(parts[0])
		childRaw = parts[1]
	}

	slug := tts.SanitizeBaseName(childRaw)
	if slug == "" {
		slug = tts.SanitizeBaseName(req.SourceBaseName)
	}
	if slug == "" {
		slug = slugifyEnglishTopic(req.Topic)
	}
	if slug == "" {
		slug = "video_" + time.Now().Format("20060102_150405")
	}

	if explicitParent != "" {
		return explicitParent, slug
	}

	style := strings.ToLower(req.VisualStyle)
	if strings.Contains(style, "folktale") || strings.Contains(style, "cambodia") {
		return "khmer-stories", slug
	}
	if strings.Contains(style, "comedy") || strings.Contains(style, "3d") || strings.Contains(style, "pixar") || strings.Contains(style, "cartoon") || strings.Contains(style, "stickman") || strings.HasSuffix(strings.ToLower(slug), "-3d") || strings.HasSuffix(strings.ToLower(slug), "-2d") {
		return "dev-comedy", slug
	}

	haystack := strings.ToLower(strings.Join([]string{slug, req.Topic, req.VisualStyle, req.Theme}, " "))

	for _, existing := range existingParentFolders(videoRoot) {
		if strings.Contains(haystack, strings.ToLower(existing)) {
			return existing, slug
		}
	}

	for _, rule := range defaultParentRules {
		for _, kw := range rule.keywords {
			if strings.Contains(haystack, kw) {
				return rule.parent, slug
			}
		}
	}

	if strings.Contains(style, "story") || strings.Contains(style, "cinematic") {
		return "khmer-stories", slug
	}
	if strings.Contains(style, "coding") || strings.Contains(style, "tutorial") || strings.Contains(style, "tech") {
		return "dev-tools", slug
	}

	return "general", slug
}
