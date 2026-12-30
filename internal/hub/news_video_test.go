package hub

import (
	"testing"
)

func TestResolveNewsVideoStyleManualPassThrough(t *testing.T) {
	for _, code := range []string{"N1", "N2", "N3", "N4", "N5", "N6"} {
		got, reason := ResolveNewsVideoStyle(" "+code+" ", "Gold price hits record", "", "")
		if got != code {
			t.Errorf("manual %s: got %q, want %q", code, got, code)
		}
		if reason != "Manual selection" {
			t.Errorf("manual %s: got reason %q, want Manual selection", code, reason)
		}
	}
	got, reason := ResolveNewsVideoStyle("n4", "OpenAI releases GPT", "", "")
	if got != "N4" || reason != "Manual selection" {
		t.Errorf("lowercase manual n4: got (%q, %q)", got, reason)
	}
}

func TestResolveNewsVideoStyleAutoRouting(t *testing.T) {
	cases := []struct {
		name      string
		requested string
		title     string
		postText  string
		sourceURL string
		want      string
	}{
		{
			name:      "N6 economy gold and USD",
			requested: "AUTO",
			title:     "តម្លៃមាសថ្ងៃនេះឡើងខ្ពស់ និងអត្រាប្តូរប្រាក់ USD/KHR",
			want:      "N6",
		},
		{
			name:      "N5 Thailand border news must not false-match ai",
			requested: "AUTO",
			title:     "Thailand border news",
			postText:  "ASEAN officials review cross-border map updates",
			want:      "N5",
		},
		{
			name:      "N5 Khmer storm and province",
			requested: "SMART",
			title:     "ព្យុះថ្មីបក់បោកនៅខេត្តជាប់ព្រំដែន",
			want:      "N5",
		},
		{
			name:      "N3 Tech and AI digest",
			requested: "AUTO",
			title:     "OpenAI and Claude launch new AI coding tools for developers",
			sourceURL: "https://github.com/openai/example",
			want:      "N3",
		},
		{
			name:      "N4 official ministry report",
			requested: "AUTO_ROUTER",
			title:     "ក្រសួងចេញសេចក្ដីប្រកាស និងរបាយការណ៍ផ្លូវការថ្មី",
			want:      "N4",
		},
		{
			name:      "N2 breaking news flash",
			requested: "AUTO",
			title:     "ព័ត៌មានទាន់ហេតុការណ៍! Breaking urgent alert",
			want:      "N2",
		},
		{
			name:      "N1 daily summary desk",
			requested: "",
			title:     "ព័ត៌មានសង្ខេបប្រចាំថ្ងៃ Evening news roundup",
			want:      "N1",
		},
		{
			name:      "Word boundary protects app from matching happy",
			requested: "AUTO",
			title:     "Happy festival celebration in Phnom Penh",
			want:      "N2",
		},
	}

	for _, tc := range cases {
		got, reason := ResolveNewsVideoStyle(tc.requested, tc.title, tc.postText, tc.sourceURL)
		if got != tc.want {
			t.Errorf("%s: got %q (%s), want %q", tc.name, got, reason, tc.want)
		}
		if reason == "" {
			t.Errorf("%s: expected non-empty routeReason", tc.name)
		}
	}
}

func TestResolveNewsVideoStyleFallback(t *testing.T) {
	got, reason := ResolveNewsVideoStyle("AUTO", "", "", "")
	if got != "N2" || reason != "Default breaking news format" {
		t.Fatalf("empty AUTO fallback: got (%q, %q), want (N2, Default breaking news format)", got, reason)
	}

	got2, reason2 := ResolveNewsVideoStyle("UNKNOWN_STYLE", "OpenAI GPT chip", "", "")
	if got2 != "N2" || reason2 != "Default breaking news format" {
		t.Fatalf("unknown requested style fallback: got (%q, %q), want (N2, Default breaking news format)", got2, reason2)
	}
}
