package tts

import (
	"strings"
	"testing"
)

func TestCleanNewsTextForSpeech(t *testing.T) {
	raw := "🚀 Go 1.25 ចេញផ្សាយជាផ្លូវការ\n\n🔹 បង្កើនល្បឿន ២០%។\n💡 សម្រាប់អ្នកអភិវឌ្ឍន៍\nសាកល្បងប្រើថ្ងៃនេះ។\n\n🔗 Go Blog — https://go.dev/blog\n🗓 ២៨ ធ្នូ ២០២៦\n#devnewskh #Golang #Cambodia"
	got := CleanNewsTextForSpeech(raw)
	if strings.Contains(got, "https://") || strings.Contains(got, "#devnewskh") || strings.Contains(got, "🚀") || strings.Contains(got, "🗓") {
		t.Fatalf("expected URLs, hashtags, and emojis stripped, got: %q", got)
	}
	if !strings.Contains(got, "Go 1.25 ចេញផ្សាយជាផ្លូវការ") || !strings.Contains(got, "សាកល្បងប្រើថ្ងៃនេះ។") {
		t.Fatalf("expected core Khmer news text preserved, got: %q", got)
	}
}
