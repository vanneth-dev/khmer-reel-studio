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

func TestBuildNewsVoiceStyleForbidsSFX(t *testing.T) {
	def := BuildNewsVoiceStyle("")
	if !strings.Contains(def, "ZERO sound effects") || !strings.Contains(def, "ZERO outro jingles") {
		t.Fatalf("default news voice style must forbid SFX/jingles, got: %q", def)
	}
	if strings.Contains(strings.ToLower(def), "chuckle") && !strings.Contains(def, "ZERO laughter or chuckles") {
		t.Fatalf("default news voice style should not request chuckles, got: %q", def)
	}

	custom := BuildNewsVoiceStyle("Speak in a polished broadcast voice.")
	if strings.Contains(strings.ToLower(custom), "broadcast") {
		t.Fatalf("expected 'broadcast' trigger word removed, got: %q", custom)
	}
	if !strings.Contains(custom, "ZERO sound effects") {
		t.Fatalf("expected dry-voice rule appended to custom style, got: %q", custom)
	}
}
