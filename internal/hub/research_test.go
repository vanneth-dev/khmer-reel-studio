package hub

import (
	"bytes"
	"encoding/json"
	"khmer-reel-studio/go/internal/config"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResearchAPIFallbackAndChatHistory(t *testing.T) {
	var seenPrompt string
	mockGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Contents []struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"contents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if len(body.Contents) > 0 && len(body.Contents[0].Parts) > 0 {
			seenPrompt = body.Contents[0].Parts[0].Text
		}
		topicsJSON := `[{"titleKhmer":"គន្លឹះ AI សម្រាប់សិស្សខ្មែរ","category":"AI","hookKhmer":"តើអ្នកដឹងទេថា AI ជួយសន្សំពេលបានច្រើន?","summary":"Practical AI tips for Khmer students.","recommendedSlot":"19:30 ICT","suggestedStyle":"coding-tutorial","whyCambodia":"High student interest in Phnom Penh.","relevanceScore":92,"sourceUrls":[]}]`
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{
				{
					"content": map[string]any{
						"parts": []map[string]any{{"text": topicsJSON}},
					},
				},
			},
		})
	}))
	defer mockGemini.Close()

	var cfg config.AppConfig
	cfg.GeminiBaseURL = mockGemini.URL
	cfg.APIKeys = []string{"test-gemini-key"}
	h, mux := newTestChannelHub(t, cfg)
	h.socialDB.InitResearchSchema()

	req := httptest.NewRequest(http.MethodPost, "/api/research/cambodia-topics", bytes.NewBufferString(`{"niche":"Khmer AI Tips","aiEngine":"gemini_web"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 via Gemini API fallback, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(seenPrompt, "[Khmer Reel Studio Project]") {
		t.Fatalf("expected prompt to include [Khmer Reel Studio Project] remark, got: %q", seenPrompt)
	}

	histReq := httptest.NewRequest(http.MethodGet, "/api/research/chat-history?search=Khmer", nil)
	histRec := httptest.NewRecorder()
	mux.ServeHTTP(histRec, histReq)
	if histRec.Code != http.StatusOK {
		t.Fatalf("chat history list failed: %d %s", histRec.Code, histRec.Body.String())
	}
	var histResp struct {
		OK      bool `json:"ok"`
		History []struct {
			ID            string `json:"id"`
			ProjectRemark string `json:"projectRemark"`
			Status        string `json:"status"`
			Title         string `json:"title"`
		} `json:"history"`
	}
	if err := json.Unmarshal(histRec.Body.Bytes(), &histResp); err != nil {
		t.Fatal(err)
	}
	if len(histResp.History) != 1 || histResp.History[0].ProjectRemark != "Khmer Reel Studio Project" || histResp.History[0].Status != "ok" {
		t.Fatalf("unexpected chat history: %+v", histResp.History)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/research/chat-history/"+histResp.History[0].ID, nil)
	delRec := httptest.NewRecorder()
	mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("chat history delete failed: %d %s", delRec.Code, delRec.Body.String())
	}
}
