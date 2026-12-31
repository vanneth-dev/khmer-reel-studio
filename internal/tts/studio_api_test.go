package tts

import (
	"bytes"
	"encoding/json"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/memory"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestTTSCatalogAndRenameAndSidecars(t *testing.T) {
	tmp := t.TempDir()
	outDir := filepath.Join(tmp, "audio")
	_ = os.MkdirAll(outDir, 0o755)

	cfg := config.AppConfig{
		StudioRoot: tmp,
		OutputDir:  outDir,
		MemoryPath: filepath.Join(tmp, "memory.json"),
	}
	mem := memory.NewStore(cfg.MemoryPath)
	h := NewHandler(cfg, mem, nil, &http.Client{})
	mux := http.NewServeMux()
	h.Register(mux)

	// 1. Catalog returns native Phnom Penh default + voices + tones + example scripts
	catReq := httptest.NewRequest(http.MethodGet, "/api/tts/catalog", nil)
	catRec := httptest.NewRecorder()
	mux.ServeHTTP(catRec, catReq)
	if catRec.Code != http.StatusOK {
		t.Fatalf("catalog failed: %d %s", catRec.Code, catRec.Body.String())
	}
	var cat struct {
		OK             bool                `json:"ok"`
		DefaultModel   string              `json:"defaultModel"`
		DefaultVoice   string              `json:"defaultVoice"`
		Voices         []VoiceCatalogItem  `json:"voices"`
		TonePresets    []TonePresetItem    `json:"tonePresets"`
		ExampleScripts []ExampleScriptItem `json:"exampleScripts"`
	}
	if err := json.Unmarshal(catRec.Body.Bytes(), &cat); err != nil {
		t.Fatal(err)
	}
	if !cat.OK || cat.DefaultVoice != config.DesktopTTSVoice || cat.DefaultModel != config.DesktopTTSModel {
		t.Fatalf("unexpected catalog defaults: %+v", cat)
	}
	if len(cat.Voices) < 8 || len(cat.TonePresets) < 5 || len(cat.ExampleScripts) < 5 {
		t.Fatalf("expected rich catalog, got voices=%d tones=%d examples=%d", len(cat.Voices), len(cat.TonePresets), len(cat.ExampleScripts))
	}

	// 2. Write sidecars + fake mp3 and verify /api/files + /api/audio/*.json + PATCH rename
	itemDir := filepath.Join(outDir, "take_one")
	_ = os.MkdirAll(itemDir, 0o755)
	_ = os.WriteFile(filepath.Join(itemDir, "take_one.mp3"), []byte("ID3fake"), 0o644)
	txtName, jsonName := writeTranscriptSidecars(itemDir, "take_one", VoiceSidecarJSON{
		BaseName:    "take_one",
		Mode:        "single",
		Voice:       "Charon",
		Model:       "gemini-3.8-flash-tts",
		DurationSec: 4.5,
		Script:      "សួស្តីបងប្អូន",
		Cues: []VoiceSidecarCue{
			{Index: 1, StartSec: 0, EndSec: 4.5, Voice: "Charon", Text: "សួស្តីបងប្អូន"},
		},
	})
	if txtName != "take_one.txt" || jsonName != "take_one.json" {
		t.Fatalf("unexpected sidecar names: %q %q", txtName, jsonName)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/files", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list files failed: %d", listRec.Code)
	}
	var listed struct {
		Files []AudioGroup `json:"files"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Files) != 1 || listed.Files[0].Voice != "Charon" || listed.Files[0].JSONFile != "take_one.json" {
		t.Fatalf("unexpected listed files: %+v", listed.Files)
	}

	// 3. Rename saved take
	renReq := httptest.NewRequest(http.MethodPatch, "/api/files/take_one", bytes.NewBufferString(`{"newName":"take_renamed"}`))
	renRec := httptest.NewRecorder()
	mux.ServeHTTP(renRec, renReq)
	if renRec.Code != http.StatusOK {
		t.Fatalf("rename failed: %d %s", renRec.Code, renRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "take_renamed", "take_renamed.json")); err != nil {
		t.Fatalf("expected renamed json file: %v", err)
	}
}
