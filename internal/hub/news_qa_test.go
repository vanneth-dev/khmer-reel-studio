package hub

import (
	"context"
	"strings"
	"testing"
)

func TestDeepQANewsPost_ThreePassesClean(t *testing.T) {
	calls := 0
	cleanKhmer := "🚀 Go 1.25 ចេញផ្សាយជាផ្លូវការជាមួយល្បឿនលឿនជាងមុន\n\n" +
		"ក្រុមអ្នកអភិវឌ្ឍន៍ Go បានប្រកាសចេញផ្សាយកំណែថ្មី Go 1.25 ដែលផ្តោតលើការបង្កើនល្បឿនដំណើរការ និងសុវត្ថិភាពខ្ពស់សម្រាប់ប្រព័ន្ធ Backend។\n\n" +
		"🔹 ការគ្រប់គ្រង Memory លឿនជាងមុន ២០% ដោយកាត់បន្ថយ GC pause។\n" +
		"🔹 បន្ថែម API ថ្មីសម្រាប់ការធ្វើតេស្ត Concurrency កាន់តែងាយស្រួល។\n\n" +
		"💡 សម្រាប់អ្នកអភិវឌ្ឍន៍\nអ្នកអាចសាកល្បងអាប់ដេតលើគម្រោងតេស្តជាមុន ដើម្បីពិនិត្យល្បឿនជាក់ស្តែង។\n\n" +
		"🔗 Go Blog — https://go.dev/blog\n🗓 ២៨ ធ្នូ ២០២៦\n#devnewskh #Golang #TechNews #Cambodia"

	res := deepQANewsPost(context.Background(), "**Draft** . . . "+cleanKhmer, func(_ context.Context, _ string) (string, error) {
		calls++
		if calls == 3 {
			return "VERDICT: PASS\n" + cleanKhmer, nil
		}
		return cleanKhmer, nil
	})

	if calls != 3 || res.Passes != 3 {
		t.Fatalf("expected exactly 3 QA passes when Pass 3 returns PASS, got calls=%d passes=%d", calls, res.Passes)
	}
	if !res.Passed {
		t.Fatalf("expected Passed=true, got summary=%q", res.Summary)
	}
	if strings.Contains(res.PostText, "VERDICT:") || strings.Contains(res.PostText, ". . .") || strings.Contains(res.PostText, "**") {
		t.Fatalf("expected clean output without verdict/markdown/ellipsis, got: %q", res.PostText)
	}
}

func TestDeepQANewsPost_TriggersFourthPassOnRevise(t *testing.T) {
	calls := 0
	cleanKhmer := "🚀 កំណែថ្មីសម្រាប់អ្នកអភិវឌ្ឍន៍កម្មវិធីនៅកម្ពុជា និងពិភពលោក\n\n" +
		"ក្រុមហ៊ុនបច្ចេកវិទ្យាបានបញ្ចេញឧបករណ៍ AI ថ្មីដែលជួយអ្នកសរសេរកូដពិនិត្យកំហុស និងបង្កើនល្បឿនការងារប្រចាំថ្ងៃបានយ៉ាងច្រើន។\n\n" +
		"🔹 គាំទ្រភាសាសរសេរកូដជាច្រើនដូចជា Go, TypeScript និង Python។\n" +
		"🔹 កាត់បន្ថយពេលវេលាពិនិត្យកូដរហូតដល់ ៤០%។\n\n" +
		"💡 សម្រាប់អ្នកអភិវឌ្ឍន៍\nសាកល្បងប្រើប្រាស់ក្នុងគម្រោងផ្ទាល់ខ្លួន ដើម្បីបង្កើនគុណភាពកូដ។\n\n" +
		"🔗 Official Blog — https://example.com/news\n🗓 ២៨ ធ្នូ ២០២៦\n#devnewskh #AI #Coding #Cambodia"

	res := deepQANewsPost(context.Background(), cleanKhmer, func(_ context.Context, _ string) (string, error) {
		calls++
		if calls == 3 {
			return "VERDICT: REVISE\n" + cleanKhmer + " . . .", nil
		}
		return cleanKhmer, nil
	})

	if calls != 4 || res.Passes != 4 {
		t.Fatalf("expected 4 QA passes when Pass 3 returns REVISE, got calls=%d passes=%d", calls, res.Passes)
	}
	if !res.Passed {
		t.Fatalf("expected Passed=true after 4th pass, got summary=%q", res.Summary)
	}
}

func TestDetectNewsPostIssues_BlocksInappropriateWords(t *testing.T) {
	bad := "🚀 ព័ត៌មានបច្ចេកវិទ្យាថ្មីថ្ងៃនេះ\n\nនេះជាអត្ថបទដែលមានពាក្យមិនសមរម្យ casino និង fuck នៅខាងក្នុង។ អត្ថបទនេះត្រូវតែត្រូវបានបដិសេធដោយប្រព័ន្ធពិនិត្យគុណភាពមុនពេលបង្ហោះជាសាធារណៈ។"
	issues := detectNewsPostIssues(bad)
	if len(issues) == 0 {
		t.Fatal("expected inappropriate words to be flagged")
	}

	// Normal Khmer words containing ក្ត (សេចក្តី, ក្តៅ, ក្តារចុច, ក្តី) must NEVER false-positive
	cleanNormal := "🚀 ព័ត៌មានក្តៅៗអំពីសេចក្តីប្រកាសថ្មីសម្រាប់អ្នកអភិវឌ្ឍន៍\n\nក្រុមហ៊ុនបានចេញសេចក្តីជូនដំណឹងថ្មីអំពីការកែលម្អក្តារចុច និងល្បឿនកម្មវិធីដោយក្តីរីករាយសម្រាប់អ្នកប្រើប្រាស់ទូទាំងប្រទេសកម្ពុជា។"
	if got := detectNewsPostIssues(cleanNormal); len(got) != 0 {
		t.Fatalf("normal Khmer words false-positived: %v", got)
	}
}
