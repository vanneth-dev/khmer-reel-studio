package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type newsLinkMeta struct {
	Available   bool
	Status      int
	URL         string
	Title       string
	Description string
	Image       string
	SiteName    string
	Err         string
}

func resolveNewsImageURL(baseRaw, imgRaw string) string {
	imgRaw = strings.TrimSpace(imgRaw)
	if imgRaw == "" {
		return ""
	}
	if strings.HasPrefix(imgRaw, "http://") || strings.HasPrefix(imgRaw, "https://") {
		return imgRaw
	}
	base, err := url.Parse(baseRaw)
	if err != nil {
		return imgRaw
	}
	ref, err := url.Parse(imgRaw)
	if err != nil {
		return imgRaw
	}
	return base.ResolveReference(ref).String()
}

func fetchNewsLinkMeta(ctx context.Context, rawURL string) newsLinkMeta {
	rawURL = strings.TrimSpace(rawURL)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return newsLinkMeta{URL: rawURL}
	}
	client := telegramIPv4Client()
	client.Timeout = 8 * time.Second
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return newsLinkMeta{URL: rawURL, Err: err.Error()}
	}
	httpReq.Header.Set("User-Agent", "TelegramBot (like TwitterBot)")
	resp, err := client.Do(httpReq)
	if err != nil {
		return newsLinkMeta{URL: rawURL, Err: err.Error()}
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	page := string(body)
	meta := map[string]string{}
	for _, tag := range metaTagRE.FindAllString(page, 140) {
		pm := attrPropRE.FindStringSubmatch(tag)
		cm := attrContRE.FindStringSubmatch(tag)
		if len(pm) == 2 && len(cm) == 2 {
			k := strings.ToLower(strings.TrimSpace(pm[1]))
			if _, exists := meta[k]; !exists {
				meta[k] = html.UnescapeString(strings.TrimSpace(cm[1]))
			}
		}
	}
	ogImage := resolveNewsImageURL(rawURL, firstNonEmpty(meta["og:image"], meta["twitter:image"], meta["og:image:secure_url"]))
	ogTitle := firstNonEmpty(meta["og:title"], meta["twitter:title"])
	ogDesc := firstNonEmpty(meta["og:description"], meta["twitter:description"], meta["description"])
	siteName := meta["og:site_name"]
	available := resp.StatusCode >= 200 && resp.StatusCode < 300 && (ogImage != "" || ogTitle != "")

	return newsLinkMeta{
		Available:   available,
		Status:      resp.StatusCode,
		URL:         rawURL,
		Title:       ogTitle,
		Description: ogDesc,
		Image:       ogImage,
		SiteName:    siteName,
	}
}

// fitImageCoverJPEG center-crops and smoothly scales src into a crisp dstW x dstH JPEG
// (1200x630 is Facebook's standard pro news feed aspect ratio 1.91:1).
func fitImageCoverJPEG(rawBytes []byte, dstW, dstH int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(rawBytes))
	if err != nil {
		return nil, err
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw < 200 || sh < 120 {
		return nil, fmt.Errorf("image too small (%dx%d)", sw, sh)
	}

	// Compute center-crop rectangle matching target aspect ratio (cover fit)
	targetAspect := float64(dstW) / float64(dstH)
	srcAspect := float64(sw) / float64(sh)
	cropW, cropH := float64(sw), float64(sh)
	if srcAspect > targetAspect {
		cropW = float64(sh) * targetAspect
	} else {
		cropH = float64(sw) / targetAspect
	}
	cropX0 := float64(sb.Min.X) + (float64(sw)-cropW)/2.0
	cropY0 := float64(sb.Min.Y) + (float64(sh)-cropH)/2.0

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := cropY0 + (float64(y)+0.5)*cropH/float64(dstH) - 0.5
		y0 := int(sy)
		if y0 < sb.Min.Y {
			y0 = sb.Min.Y
		}
		y1 := y0 + 1
		if y1 >= sb.Max.Y {
			y1 = sb.Max.Y - 1
		}
		wy := sy - float64(y0)
		if wy < 0 {
			wy = 0
		}

		for x := 0; x < dstW; x++ {
			sx := cropX0 + (float64(x)+0.5)*cropW/float64(dstW) - 0.5
			x0 := int(sx)
			if x0 < sb.Min.X {
				x0 = sb.Min.X
			}
			x1 := x0 + 1
			if x1 >= sb.Max.X {
				x1 = sb.Max.X - 1
			}
			wx := sx - float64(x0)
			if wx < 0 {
				wx = 0
			}

			r00, g00, b00, _ := src.At(x0, y0).RGBA()
			r10, g10, b10, _ := src.At(x1, y0).RGBA()
			r01, g01, b01, _ := src.At(x0, y1).RGBA()
			r11, g11, b11, _ := src.At(x1, y1).RGBA()

			w00 := (1 - wx) * (1 - wy)
			w10 := wx * (1 - wy)
			w01 := (1 - wx) * wy
			w11 := wx * wy

			r := uint8((float64(r00)*w00 + float64(r10)*w10 + float64(r01)*w01 + float64(r11)*w11) / 257.0)
			g := uint8((float64(g00)*w00 + float64(g10)*w10 + float64(g01)*w01 + float64(g11)*w11) / 257.0)
			b := uint8((float64(b00)*w00 + float64(b10)*w10 + float64(b01)*w01 + float64(b11)*w11) / 257.0)
			dst.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func buildFacebookNewsCoverPrompt(message string) string {
	cleaned := strings.TrimSpace(message)
	lines := strings.Split(cleaned, "\n")
	var summaryLines []string
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if strings.HasPrefix(ln, "🔗") || strings.HasPrefix(ln, "🗓") || strings.HasPrefix(ln, "#") || strings.HasPrefix(ln, "http") {
			continue
		}
		summaryLines = append(summaryLines, ln)
		if len(summaryLines) >= 3 {
			break
		}
	}
	summary := strings.Join(summaryLines, " ")
	if runes := []rune(summary); len(runes) > 360 {
		summary = string(runes[:360])
	}
	if summary == "" {
		summary = "Breaking technology, AI, software engineering, and cybersecurity update"
	}
	return fmt.Sprintf(`Generate a single clean, high-resolution 16:9 editorial tech-news cover illustration for this story:
%s

Visual style: Modern tech newsroom / sleek futuristic editorial illustration, rich deep-navy and electric-indigo/cyan lighting, crisp focal subject clearly representing the story, cinematic depth of field, high contrast suitable for a 1200x630 Facebook news post cover.
STRICT RULES: NO text, NO words, NO letters, NO Khmer characters, NO numbers, NO watermarks, NO UI screenshots or logos anywhere in the image.`, summary)
}

func (h *Handler) generateFacebookNewsCoverWithGemini(ctx context.Context, message string) ([]byte, error) {
	if h.geminiAuth == nil {
		return nil, fmt.Errorf("Gemini Web Auth not initialized")
	}
	genCtx, cancel := context.WithTimeout(ctx, 95*time.Second)
	defer cancel()

	prompt := buildFacebookNewsCoverPrompt(message)
	rawImg, _, _, err := h.geminiAuth.GenerateImageGeminiWeb(genCtx, "", prompt)
	if err != nil {
		return nil, err
	}
	if len(rawImg) == 0 {
		return nil, fmt.Errorf("empty image from Gemini Web Auth")
	}
	if fitted, fitErr := fitImageCoverJPEG(rawImg, 1200, 630); fitErr == nil && len(fitted) > 0 {
		return fitted, nil
	}
	return rawImg, nil
}

func downloadFittedNewsCover(ctx context.Context, imageURL string) ([]byte, error) {
	imageURL = strings.TrimSpace(imageURL)
	if !strings.HasPrefix(imageURL, "http://") && !strings.HasPrefix(imageURL, "https://") {
		return nil, fmt.Errorf("invalid image url")
	}
	client := telegramIPv4Client()
	client.Timeout = 12 * time.Second
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/126.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("image HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil || len(raw) == 0 {
		return nil, fmt.Errorf("empty image body")
	}
	return fitImageCoverJPEG(raw, 1200, 630)
}

func (h *Handler) publishFacebookPhotoBytes(ctx context.Context, graphVer, pageID, token, caption string, jpgBytes []byte) (AdapterPublishResult, error) {
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s/photos", graphVer, url.PathEscape(pageID))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("caption", caption)
	_ = mw.WriteField("published", "true")
	_ = mw.WriteField("access_token", token)
	part, err := mw.CreateFormFile("source", "devnewskh-cover.jpg")
	if err != nil {
		return AdapterPublishResult{}, err
	}
	if _, err := part.Write(jpgBytes); err != nil {
		return AdapterPublishResult{}, err
	}
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return AdapterPublishResult{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return AdapterPublishResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return AdapterPublishResult{}, fmt.Errorf("Facebook /photos HTTP %d: %s", resp.StatusCode, truncateErr(raw))
	}
	var out struct {
		ID     string `json:"id"`
		PostID string `json:"post_id"`
	}
	_ = json.Unmarshal(raw, &out)
	remoteID := firstNonEmpty(out.PostID, out.ID)
	remoteURL := ""
	if remoteID != "" {
		remoteURL = "https://www.facebook.com/" + remoteID
	}
	return AdapterPublishResult{Status: "published", RemoteID: remoteID, RemoteURL: remoteURL}, nil
}

func (h *Handler) publishFacebookPhotoURL(ctx context.Context, graphVer, pageID, token, caption, imageURL string) (AdapterPublishResult, error) {
	endpoint := fmt.Sprintf("https://graph.facebook.com/%s/%s/photos", graphVer, url.PathEscape(pageID))
	form := url.Values{}
	form.Set("url", imageURL)
	form.Set("caption", caption)
	form.Set("published", "true")
	form.Set("access_token", token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return AdapterPublishResult{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := h.httpClient.Do(req)
	if err != nil {
		return AdapterPublishResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return AdapterPublishResult{}, fmt.Errorf("Facebook /photos URL HTTP %d: %s", resp.StatusCode, truncateErr(raw))
	}
	var out struct {
		ID     string `json:"id"`
		PostID string `json:"post_id"`
	}
	_ = json.Unmarshal(raw, &out)
	remoteID := firstNonEmpty(out.PostID, out.ID)
	remoteURL := ""
	if remoteID != "" {
		remoteURL = "https://www.facebook.com/" + remoteID
	}
	return AdapterPublishResult{Status: "published", RemoteID: remoteID, RemoteURL: remoteURL}, nil
}
