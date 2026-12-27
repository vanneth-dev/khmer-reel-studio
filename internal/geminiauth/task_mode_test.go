package geminiauth

import (
	"strings"
	"testing"
)

func TestGeminiTasksURL(t *testing.T) {
	got := geminiTasksURL()
	if !strings.HasSuffix(got, "/tasks") {
		t.Fatalf("expected tasks URL ending in /tasks, got %q", got)
	}
	if !isGeminiTaskURL(got) {
		t.Fatalf("expected isGeminiTaskURL(%q) to be true", got)
	}
}

func TestIsGeminiTaskURL(t *testing.T) {
	base := strings.TrimSuffix(geminiAppURL, "/app")
	cases := []struct {
		url  string
		want bool
	}{
		{base + "/tasks", true},
		{base + "/tasks/abc123", true},
		{base + "/task/xyz", true},
		{base + "/u/0/tasks", true},
		{base + "/app", false},
		{base + "/app/123456", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isGeminiTaskURL(tc.url); got != tc.want {
			t.Errorf("isGeminiTaskURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}
