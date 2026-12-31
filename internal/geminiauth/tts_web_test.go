package geminiauth

import (
	"strings"
	"testing"
)

func TestSplitGeminiWebTTSChunks_FullKhmerNewsPost(t *testing.T) {
	article := strings.Join([]string{
		"គណៈរដ្ឋមន្ត្រីកម្ពុជាអនុម័តយុទ្ធសាស្ត្រជាតិ AI ២០២៦-២០៣០ ផ្តោតលើ Local AI និងការគ្រប់គ្រងហានិភ័យ។",
		"",
		"កិច្ចប្រជុំពេញអង្គគណៈរដ្ឋមន្ត្រីកម្ពុជាបានអនុម័តជាផ្លូវការនូវសេចក្តីព្រាង «យុទ្ធសាស្ត្រជាតិស្តីពីបញ្ញាសិប្បនិម្មិត ២០២៦-២០៣០» ដើម្បីជំរុញសេដ្ឋកិច្ចឌីជីថល និងបង្កើនផលិតភាពជាតិ។ ផែនទីបង្ហាញផ្លូវនេះដាក់ចេញទិសដៅច្បាស់លាស់សម្រាប់ស្ថាប័នរដ្ឋ វិស័យឯកជន និងសហគមន៍បច្ចេកវិទ្យា។",
		"",
		"គោលដៅយុទ្ធសាស្ត្រទាំង ៥ រួមមាន៖ ការបង្កើនអក្ខរកម្ម និងជំនាញ AI ការពង្រឹងរដ្ឋាភិបាលឌីជីថល ការបង្កើនផលិតភាព និងភាពធន់សេដ្ឋកិច្ច ការវិនិយោគលើប្រព័ន្ធអេកូឡូស៊ី AI និងការគ្រប់គ្រងហានិភ័យ។",
		"",
		"សម្រាប់អ្នកអភិវឌ្ឍន៍៖ ក្រុមហ៊ុន Startup និងអ្នកអភិវឌ្ឍន៍នៅកម្ពុជាមានឱកាសធំក្នុងការផ្តោតលើ Fine-tuning, RAG និងការរៀបចំទិន្នន័យភាសាខ្មែរសម្រាប់ម៉ូដែល Open-Weight ជំនួសឱ្យការចំណាយធនធានធំហ្វឹកហាត់ម៉ូដែលពីសូន្យ។",
	}, "\n")

	chunks := splitGeminiWebTTSChunks(article, 320)
	if len(chunks) < 3 {
		t.Fatalf("expected long Khmer article to split into multiple chunks, got %d: %+v", len(chunks), chunks)
	}
	for i, c := range chunks {
		if strings.Contains(c, "\n") {
			t.Fatalf("chunk %d must not contain embedded newlines: %q", i, c)
		}
		runes := []rune(c)
		if len(runes) > 320 {
			t.Fatalf("chunk %d exceeded maxRunes (got %d > 320): %q", i, len(runes), c)
		}
		if len(runes) > 0 && isKhmerCombiningRune(runes[0]) {
			t.Fatalf("chunk %d started with combining Khmer rune %U: %q", i, runes[0], c)
		}
	}

	joined := strings.Join(chunks, " ")
	for _, mustKeep := range []string{"យុទ្ធសាស្ត្រជាតិ", "គោលដៅយុទ្ធសាស្ត្រទាំង ៥", "Fine-tuning, RAG", "ពីសូន្យ"} {
		if !strings.Contains(joined, mustKeep) {
			t.Fatalf("expected chunks to preserve %q, got: %s", mustKeep, joined)
		}
	}
}
