package hub

import "testing"

func TestFindDuplicateNewsStory_SameMeaningDifferentOutlet(t *testing.T) {
	recent := []recentNewsRecord{
		{
			Title:     "🤖 គណៈរដ្ឋមន្ត្រីកម្ពុជាអនុម័តយុទ្ធសាស្ត្រជាតិ AI ២០២៦-២០៣០ ផ្តោតលើ Local AI និងការគ្រប់គ្រងហានិភ័យ។",
			SourceURL: "https://theopenfrontier.org/ledger/cambodia-national-ai-strategy-2026-2030/",
			Lead:      "កិច្ចប្រជុំពេញអង្គគណៈរដ្ឋមន្ត្រីកម្ពុជាបានអនុម័តជាផ្លូវការនូវសេចក្តីព្រាង «យុទ្ធសាស្ត្រជាតិស្តីពីបញ្ញាសិប្បនិម្មិត ២០២៦-២០៣០» ដើម្បីជំរុញសេដ្ឋកិច្ចឌីជីថល។",
		},
		{
			Title:     "🛡️ ធនាគារជាតិនៃកម្ពុជាកំណត់ដែនកំណត់ KHQR ត្រឹម $500",
			SourceURL: "https://kiripost.com/stories/cambodian-banks-reaffirm",
			Lead:      "ធនាគារជាតិនៃកម្ពុជាកំណត់ដែនកំណត់ KHQR ដើម្បីការពារសុវត្ថិភាពអ្នកប្រើប្រាស់។",
		},
	}

	// Same event rewritten from a different news outlet with different Khmer words
	candTitle := "🤖 រដ្ឋាភិបាលកម្ពុជាអនុម័តយុទ្ធសាស្ត្រជាតិស្តីពីបញ្ញាសិប្បនិម្មិត (AI) ឆ្នាំ 2026-2030"
	candURL := "https://english.news.cn/20261225/90856bc652d74f83affef43866ea.html"
	candText := candTitle + "\n\nរដ្ឋាភិបាលកម្ពុជាបានអនុម័តជាផ្លូវការនូវយុទ្ធសាស្ត្រជាតិស្តីពីបញ្ញាសិប្បនិម្មិត ២០២៦-២០៣០ ដើម្បីអភិវឌ្ឍសេដ្ឋកិច្ចឌីជីថល។"

	matched, reason, isDup := findDuplicateNewsStory(candTitle, candURL, candText, recent)
	if !isDup {
		t.Fatalf("expected same-meaning Cambodia AI Strategy rewrite to be detected as duplicate")
	}
	if matched.SourceURL != recent[0].SourceURL || reason == "" {
		t.Fatalf("unexpected duplicate match: %+v reason=%q", matched, reason)
	}

	// Completely different story must NOT be flagged as duplicate
	freshTitle := "🚨 PaperCut បញ្ចេញកញ្ចប់ patch បន្ទាន់សម្រាប់ចន្លោះប្រហោងសុវត្ថិភាព CVE-2026-1234"
	freshURL := "https://www.papercut.com/kb/Main/papercut-ng-mf-security"
	freshText := freshTitle + "\n\nPaperCut បានដាក់ឱ្យទាញយក patch បន្ទាន់ដើម្បីបិទចន្លោះប្រហោង RCE លើម៉ាស៊ីនមេបោះពុម្ព។"

	if dupMatch, dupReason, dup := findDuplicateNewsStory(freshTitle, freshURL, freshText, recent); dup {
		t.Fatalf("unexpected false-positive duplicate for distinct story: matched=%q reason=%q", dupMatch.Title, dupReason)
	}

	// Same URL with tracking query params MUST be detected as duplicate
	if _, _, dup := findDuplicateNewsStory("ចំណងជើងផ្សេង", "https://www.kiripost.com/stories/cambodian-banks-reaffirm/?utm_source=fb", "body", recent); !dup {
		t.Fatalf("expected canonical URL match to be detected as duplicate")
	}
}
