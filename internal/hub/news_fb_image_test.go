package hub

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestFitImageCoverJPEG_ResizesAndCropsTo1200x630(t *testing.T) {
	// Create a 800x800 square source PNG
	src := image.NewRGBA(image.Rect(0, 0, 800, 800))
	for y := 0; y < 800; y++ {
		for x := 0; x < 800; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 30, G: 110, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}

	jpgBytes, err := fitImageCoverJPEG(buf.Bytes(), 1200, 630)
	if err != nil {
		t.Fatalf("fitImageCoverJPEG failed: %v", err)
	}
	decoded, format, err := image.Decode(bytes.NewReader(jpgBytes))
	if err != nil {
		t.Fatalf("failed to decode fitted JPEG: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("expected jpeg format, got %q", format)
	}
	if decoded.Bounds().Dx() != 1200 || decoded.Bounds().Dy() != 630 {
		t.Fatalf("expected 1200x630 fitted cover, got %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}
}

func TestResolveNewsImageURL(t *testing.T) {
	got := resolveNewsImageURL("https://blog.example.com/posts/go-125", "/assets/og-cover.png")
	if got != "https://blog.example.com/assets/og-cover.png" {
		t.Fatalf("unexpected resolved URL: %q", got)
	}
}
