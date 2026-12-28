package video

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"khmer-reel-studio/go/internal/procutil"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type srtCue struct {
	StartSec float64
	EndSec   float64
	Text     string
}

type renderSegment struct {
	StartSec     float64
	EndSec       float64
	DurationSec  float64
	SceneIndex   int
	TotalScenes  int
	SceneHeading string
	SceneCaption string
	VisualPrompt string
	SubtitleText string
	Progress     float64
}

var scenePalettes = []struct {
	BgA    string
	BgB    string
	Glow   string
	Accent string
}{
	{"#090D1F", "#1B1F4B", "rgba(99, 102, 241, 0.34)", "#818CF8"},
	{"#071A1D", "#0E333A", "rgba(20, 184, 166, 0.30)", "#2DD4BF"},
	{"#190E29", "#30194D", "rgba(168, 85, 247, 0.32)", "#C084FC"},
	{"#1C120B", "#3B2212", "rgba(245, 158, 11, 0.28)", "#FBBF24"},
	{"#0B1628", "#162D4D", "rgba(56, 189, 248, 0.30)", "#38BDF8"},
	{"#1F0D18", "#3D172E", "rgba(244, 63, 94, 0.28)", "#FB7185"},
}

func parseSRTTimestamp(ts string) (float64, bool) {
	ts = strings.TrimSpace(strings.ReplaceAll(ts, ".", ","))
	parts := strings.Split(ts, ",")
	if len(parts) != 2 {
		return 0, false
	}
	hms := strings.Split(parts[0], ":")
	if len(hms) != 3 {
		return 0, false
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(hms[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(hms[1]))
	s, err3 := strconv.Atoi(strings.TrimSpace(hms[2]))
	ms, err4 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return 0, false
	}
	return float64(h*3600+m*60+s) + float64(ms)/1000.0, true
}

func parseSRTCuesFile(path string) []srtCue {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	blocks := strings.Split(strings.TrimSpace(text), "\n\n")
	var cues []srtCue
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 2 {
			continue
		}
		timeLineIdx := -1
		for i, ln := range lines {
			if strings.Contains(ln, "-->") {
				timeLineIdx = i
				break
			}
		}
		if timeLineIdx < 0 || timeLineIdx+1 >= len(lines) {
			continue
		}
		se := strings.Split(lines[timeLineIdx], "-->")
		if len(se) != 2 {
			continue
		}
		start, ok1 := parseSRTTimestamp(se[0])
		end, ok2 := parseSRTTimestamp(se[1])
		if !ok1 || !ok2 || end <= start {
			continue
		}
		body := strings.TrimSpace(strings.Join(lines[timeLineIdx+1:], "\n"))
		if body == "" {
			continue
		}
		cues = append(cues, srtCue{StartSec: start, EndSec: end, Text: body})
	}
	return cues
}

func probeAudioDuration(ctx context.Context, audioPath string) float64 {
	ffprobePath, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0
	}
	out, err := procutil.HideWindow(exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		audioPath,
	)).Output()
	if err != nil {
		return 0
	}
	val, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil || val <= 0 {
		return 0
	}
	return val
}

func buildRenderSegments(pkg geminiVideoPackage, cues []srtCue, totalDur float64) []renderSegment {
	if totalDur <= 0 {
		if len(cues) > 0 {
			totalDur = cues[len(cues)-1].EndSec
		}
	}
	if totalDur <= 0 {
		for _, sc := range pkg.Scenes {
			if sc.DurationSec > 0 {
				totalDur += sc.DurationSec
			}
		}
	}
	if totalDur <= 0 {
		totalDur = 30.0
	}

	type sceneWindow struct {
		StartSec     float64
		EndSec       float64
		Index        int
		Heading      string
		Caption      string
		VisualPrompt string
	}

	var scenes []sceneWindow
	if len(pkg.Scenes) == 0 {
		scenes = append(scenes, sceneWindow{
			StartSec: 0,
			EndSec:   totalDur,
			Index:    0,
			Heading:  strings.TrimSpace(pkg.Title),
			Caption:  "",
		})
	} else {
		var weightSum float64
		weights := make([]float64, len(pkg.Scenes))
		for i, sc := range pkg.Scenes {
			w := sc.DurationSec
			if w <= 0 {
				w = 6.0
			}
			weights[i] = w
			weightSum += w
		}
		cursor := 0.0
		for i, sc := range pkg.Scenes {
			span := totalDur * (weights[i] / weightSum)
			end := cursor + span
			if i == len(pkg.Scenes)-1 {
				end = totalDur
			}
			scenes = append(scenes, sceneWindow{
				StartSec:     cursor,
				EndSec:       end,
				Index:        i,
				Heading:      strings.TrimSpace(sc.Heading),
				Caption:      strings.TrimSpace(sc.Caption),
				VisualPrompt: strings.TrimSpace(sc.VisualPrompt),
			})
			cursor = end
		}
	}

	rawBounds := []float64{0, totalDur}
	for _, sc := range scenes {
		if sc.StartSec > 0 && sc.StartSec < totalDur {
			rawBounds = append(rawBounds, sc.StartSec)
		}
	}
	for _, c := range cues {
		if c.StartSec > 0 && c.StartSec < totalDur {
			rawBounds = append(rawBounds, c.StartSec)
		}
		if c.EndSec > 0 && c.EndSec < totalDur {
			rawBounds = append(rawBounds, c.EndSec)
		}
	}
	sort.Float64s(rawBounds)

	bounds := []float64{0}
	for _, b := range rawBounds {
		if b-bounds[len(bounds)-1] >= 0.08 {
			bounds = append(bounds, b)
		}
	}
	if totalDur-bounds[len(bounds)-1] > 0.02 {
		bounds = append(bounds, totalDur)
	} else if len(bounds) > 1 {
		bounds[len(bounds)-1] = totalDur
	}

	var segments []renderSegment
	for i := 0; i < len(bounds)-1; i++ {
		start := bounds[i]
		end := bounds[i+1]
		if end-start <= 0.02 {
			continue
		}
		mid := (start + end) / 2.0

		activeScene := scenes[0]
		for _, sc := range scenes {
			if mid >= sc.StartSec && mid <= sc.EndSec {
				activeScene = sc
				break
			}
		}

		subText := ""
		for _, c := range cues {
			if mid >= c.StartSec && mid <= c.EndSec {
				subText = c.Text
				break
			}
		}

		segments = append(segments, renderSegment{
			StartSec:     start,
			EndSec:       end,
			DurationSec:  end - start,
			SceneIndex:   activeScene.Index,
			TotalScenes:  len(scenes),
			SceneHeading: activeScene.Heading,
			SceneCaption: activeScene.Caption,
			VisualPrompt: activeScene.VisualPrompt,
			SubtitleText: subText,
			Progress:     math.Min(1.0, math.Max(0.0, mid/totalDur)),
		})
	}
	return segments
}

func findRenderBrowser(preferred string) string {
	if preferred != "" {
		if _, err := os.Stat(preferred); err == nil {
			return preferred
		}
	}
	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
	}
	for _, c := range candidates {
		if c != "" {
			if _, err := os.Stat(c); err == nil {
				return c
			}
		}
	}
	for _, bin := range []string{"chrome.exe", "msedge.exe", "google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(bin); err == nil {
			return p
		}
	}
	return ""
}

func renderHTMLToPNG(ctx context.Context, browserPath string, width, height int, htmlContent, tmpHTMLPath, outPNGPath string) error {
	if err := os.WriteFile(tmpHTMLPath, []byte(htmlContent), 0o600); err != nil {
		return err
	}
	fileURL := (&url.URL{Scheme: "file", Path: tmpHTMLPath}).String()
	cmd := procutil.HideWindow(exec.CommandContext(ctx, browserPath,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--hide-scrollbars",
		"--force-device-scale-factor=1",
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--screenshot="+outPNGPath,
		fileURL,
	))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("headless browser screenshot failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	info, err := os.Stat(outPNGPath)
	if err != nil || info.Size() == 0 {
		return fmt.Errorf("screenshot file missing or empty: %s", outPNGPath)
	}
	return nil
}

func buildFrameHTML(width, height int, title string, seg renderSegment) string {
	isPortrait := height > width
	pal := scenePalettes[seg.SceneIndex%len(scenePalettes)]

	safeTitle := html.EscapeString(strings.TrimSpace(title))
	safeHeading := html.EscapeString(strings.TrimSpace(seg.SceneHeading))
	safeCaption := html.EscapeString(strings.TrimSpace(seg.SceneCaption))
	safeSub := html.EscapeString(strings.TrimSpace(seg.SubtitleText))
	if safeHeading == "" {
		safeHeading = safeTitle
	}

	subtitleBlock := ""
	if safeSub != "" {
		subtitleBlock = fmt.Sprintf(`<div class="subtitle-wrap"><div class="subtitle-pill">%s</div></div>`, strings.ReplaceAll(safeSub, "\n", "<br/>"))
	}

	sceneSubBlock := ""
	if safeCaption != "" && safeCaption != safeSub {
		sceneSubBlock = fmt.Sprintf(`<div class="scene-note">%s</div>`, safeCaption)
	}

	progressPct := fmt.Sprintf("%.2f%%", seg.Progress*100)

	if isPortrait {
		return fmt.Sprintf(`<!doctype html>
<html lang="km">
<head>
<meta charset="UTF-8" />
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body {
    width: %dpx;
    height: %dpx;
    overflow: hidden;
    font-family: "Kantumruy Pro", "Khmer Sangam MN", "Khmer MN", "Noto Sans Khmer", -apple-system, BlinkMacSystemFont, sans-serif;
    background: linear-gradient(160deg, %s 0%%, %s 100%%);
    color: #F8FAFC;
    position: relative;
  }
  .glow-a {
    position: absolute;
    width: 780px;
    height: 780px;
    border-radius: 50%%;
    background: radial-gradient(circle, %s 0%%, transparent 70%%);
    top: -120px;
    right: -180px;
  }
  .glow-b {
    position: absolute;
    width: 680px;
    height: 680px;
    border-radius: 50%%;
    background: radial-gradient(circle, %s 0%%, transparent 70%%);
    bottom: 120px;
    left: -200px;
    opacity: 0.7;
  }
  .grid-overlay {
    position: absolute;
    inset: 0;
    background-image:
      linear-gradient(rgba(255,255,255,0.035) 1px, transparent 1px),
      linear-gradient(90deg, rgba(255,255,255,0.035) 1px, transparent 1px);
    background-size: 64px 64px;
  }
  .progress-track {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 10px;
    background: rgba(255,255,255,0.12);
    z-index: 10;
  }
  .progress-fill {
    height: 100%%;
    width: %s;
    background: %s;
  }
  .stage {
    position: relative;
    z-index: 2;
    width: 100%%;
    height: 100%%;
    padding: 120px 72px 320px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }
  .top-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 12px;
    padding: 14px 26px;
    border-radius: 999px;
    background: rgba(15, 23, 42, 0.58);
    border: 2px solid rgba(255, 255, 255, 0.16);
    font-size: 28px;
    font-weight: 600;
    color: #E2E8F0;
    letter-spacing: 0.02em;
  }
  .dot {
    width: 14px;
    height: 14px;
    border-radius: 50%%;
    background: %s;
  }
  .center-card {
    background: rgba(15, 23, 42, 0.56);
    border: 2px solid rgba(255, 255, 255, 0.14);
    border-radius: 40px;
    padding: 64px 56px;
    display: flex;
    flex-direction: column;
    gap: 28px;
  }
  .eyebrow {
    font-size: 30px;
    font-weight: 700;
    color: %s;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .scene-heading {
    font-size: 62px;
    font-weight: 700;
    line-height: 1.48;
    color: #FFFFFF;
  }
  .scene-note {
    font-size: 36px;
    font-weight: 500;
    line-height: 1.65;
    color: #CBD5E1;
  }
  .title-footer {
    font-size: 30px;
    font-weight: 500;
    color: rgba(226, 232, 240, 0.78);
    line-height: 1.5;
    padding-top: 20px;
    border-top: 2px solid rgba(255,255,255,0.12);
  }
  .subtitle-wrap {
    position: absolute;
    left: 56px;
    right: 56px;
    bottom: 290px;
    z-index: 6;
    display: flex;
    justify-content: center;
  }
  .subtitle-pill {
    max-width: 100%%;
    background: rgba(2, 6, 23, 0.88);
    border: 2px solid rgba(255, 255, 255, 0.22);
    border-radius: 28px;
    padding: 28px 40px;
    font-size: 46px;
    font-weight: 700;
    line-height: 1.6;
    text-align: center;
    color: #FFFFFF;
  }
</style>
</head>
<body>
  <div class="progress-track"><div class="progress-fill"></div></div>
  <div class="glow-a"></div>
  <div class="glow-b"></div>
  <div class="grid-overlay"></div>
  <div class="stage">
    <div class="top-meta">
      <div class="badge"><span class="dot"></span>Khmer Reel Studio</div>
      <div class="badge">Scene %d / %d</div>
    </div>
    <div class="center-card">
      <div class="eyebrow">Scene %02d</div>
      <div class="scene-heading">%s</div>
      %s
      <div class="title-footer">%s</div>
    </div>
    <div></div>
  </div>
  %s
</body>
</html>`,
			width, height,
			pal.BgA, pal.BgB,
			pal.Glow, pal.Glow,
			progressPct, pal.Accent,
			pal.Accent, pal.Accent,
			seg.SceneIndex+1, seg.TotalScenes,
			seg.SceneIndex+1,
			safeHeading,
			sceneSubBlock,
			safeTitle,
			subtitleBlock,
		)
	}

	return fmt.Sprintf(`<!doctype html>
<html lang="km">
<head>
<meta charset="UTF-8" />
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body {
    width: %dpx;
    height: %dpx;
    overflow: hidden;
    font-family: "Kantumruy Pro", "Khmer Sangam MN", "Khmer MN", "Noto Sans Khmer", -apple-system, BlinkMacSystemFont, sans-serif;
    background: linear-gradient(135deg, %s 0%%, %s 100%%);
    color: #F8FAFC;
    position: relative;
  }
  .glow-a {
    position: absolute;
    width: 900px;
    height: 900px;
    border-radius: 50%%;
    background: radial-gradient(circle, %s 0%%, transparent 70%%);
    top: -220px;
    right: -120px;
  }
  .grid-overlay {
    position: absolute;
    inset: 0;
    background-image:
      linear-gradient(rgba(255,255,255,0.03) 1px, transparent 1px),
      linear-gradient(90deg, rgba(255,255,255,0.03) 1px, transparent 1px);
    background-size: 64px 64px;
  }
  .progress-track {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 8px;
    background: rgba(255,255,255,0.12);
    z-index: 10;
  }
  .progress-fill {
    height: 100%%;
    width: %s;
    background: %s;
  }
  .stage {
    position: relative;
    z-index: 2;
    width: 100%%;
    height: 100%%;
    padding: 64px 110px 210px;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }
  .top-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 10px 22px;
    border-radius: 999px;
    background: rgba(15, 23, 42, 0.6);
    border: 2px solid rgba(255, 255, 255, 0.16);
    font-size: 24px;
    font-weight: 600;
    color: #E2E8F0;
  }
  .dot {
    width: 12px;
    height: 12px;
    border-radius: 50%%;
    background: %s;
  }
  .center-card {
    background: rgba(15, 23, 42, 0.56);
    border: 2px solid rgba(255, 255, 255, 0.14);
    border-radius: 32px;
    padding: 52px 60px;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }
  .eyebrow {
    font-size: 24px;
    font-weight: 700;
    color: %s;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }
  .scene-heading {
    font-size: 54px;
    font-weight: 700;
    line-height: 1.45;
    color: #FFFFFF;
  }
  .scene-note {
    font-size: 32px;
    font-weight: 500;
    line-height: 1.6;
    color: #CBD5E1;
  }
  .title-footer {
    font-size: 24px;
    color: rgba(226, 232, 240, 0.78);
    padding-top: 16px;
    border-top: 1px solid rgba(255,255,255,0.14);
  }
  .subtitle-wrap {
    position: absolute;
    left: 110px;
    right: 110px;
    bottom: 64px;
    z-index: 6;
    display: flex;
    justify-content: center;
  }
  .subtitle-pill {
    max-width: 100%%;
    background: rgba(2, 6, 23, 0.88);
    border: 2px solid rgba(255, 255, 255, 0.22);
    border-radius: 22px;
    padding: 22px 36px;
    font-size: 40px;
    font-weight: 700;
    line-height: 1.55;
    text-align: center;
    color: #FFFFFF;
  }
</style>
</head>
<body>
  <div class="progress-track"><div class="progress-fill"></div></div>
  <div class="glow-a"></div>
  <div class="grid-overlay"></div>
  <div class="stage">
    <div class="top-meta">
      <div class="badge"><span class="dot"></span>Khmer Reel Studio</div>
      <div class="badge">Scene %d / %d</div>
    </div>
    <div class="center-card">
      <div class="eyebrow">Scene %02d</div>
      <div class="scene-heading">%s</div>
      %s
      <div class="title-footer">%s</div>
    </div>
  </div>
  %s
</body>
</html>`,
		width, height,
		pal.BgA, pal.BgB,
		pal.Glow,
		progressPct, pal.Accent,
		pal.Accent, pal.Accent,
		seg.SceneIndex+1, seg.TotalScenes,
		seg.SceneIndex+1,
		safeHeading,
		sceneSubBlock,
		safeTitle,
		subtitleBlock,
	)
}

func buildThumbnailHTML(width, height int, title, subtitle string) string {
	safeTitle := html.EscapeString(strings.TrimSpace(title))
	safeSub := html.EscapeString(strings.TrimSpace(subtitle))
	titleSize := 74
	subSize := 36
	pad := "120px 84px"
	if width > height {
		titleSize = 68
		subSize = 32
		pad = "90px 120px"
	}
	subBlock := ""
	if safeSub != "" {
		subBlock = fmt.Sprintf(`<div class="sub">%s</div>`, safeSub)
	}
	return fmt.Sprintf(`<!doctype html>
<html lang="km">
<head>
<meta charset="UTF-8" />
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body {
    width: %dpx;
    height: %dpx;
    overflow: hidden;
    font-family: "Kantumruy Pro", "Khmer Sangam MN", "Khmer MN", "Noto Sans Khmer", -apple-system, BlinkMacSystemFont, sans-serif;
    background: linear-gradient(155deg, #090D1F 0%%, #1E1B4B 55%%, #0F172A 100%%);
    color: #FFFFFF;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: %s;
    position: relative;
  }
  .glow {
    position: absolute;
    width: 900px;
    height: 900px;
    border-radius: 50%%;
    background: radial-gradient(circle, rgba(99, 102, 241, 0.42) 0%%, transparent 70%%);
    top: -180px;
    right: -180px;
  }
  .card {
    position: relative;
    z-index: 2;
    width: 100%%;
    background: rgba(15, 23, 42, 0.65);
    border: 2px solid rgba(165, 180, 252, 0.35);
    border-radius: 42px;
    padding: 72px 64px;
    display: flex;
    flex-direction: column;
    gap: 32px;
  }
  .tag {
    display: inline-flex;
    align-self: flex-start;
    padding: 12px 26px;
    border-radius: 999px;
    background: #4F46E5;
    font-size: 28px;
    font-weight: 700;
    color: #FFFFFF;
  }
  .title {
    font-size: %dpx;
    font-weight: 700;
    line-height: 1.45;
    color: #FFFFFF;
  }
  .sub {
    font-size: %dpx;
    font-weight: 500;
    line-height: 1.6;
    color: #CBD5E1;
  }
</style>
</head>
<body>
  <div class="glow"></div>
  <div class="card">
    <div class="tag">Khmer Reel Studio</div>
    <div class="title">%s</div>
    %s
  </div>
</body>
</html>`, width, height, pad, titleSize, subSize, safeTitle, subBlock)
}

func renderSceneVideoWithBrowser(
	ctx context.Context,
	preferredBrowser, ffmpegPath, format string,
	pkg geminiVideoPackage,
	voiceoverPath, srtPath, mp4File, thumbFile string,
	logFn func(string),
) error {
	browserPath := findRenderBrowser(preferredBrowser)
	if browserPath == "" {
		return fmt.Errorf("no Chromium/Chrome browser found for scene frame rendering")
	}

	width, height := 1080, 1920
	if format == "16:9" {
		width, height = 1920, 1080
	}

	cues := parseSRTCuesFile(srtPath)
	totalDur := probeAudioDuration(ctx, voiceoverPath)
	segments := buildRenderSegments(pkg, cues, totalDur)
	if len(segments) == 0 {
		return fmt.Errorf("no render segments built")
	}

	tmpDir, err := os.MkdirTemp("", "krs-render-frames-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	if logFn != nil {
		logFn(fmt.Sprintf("Rendering %d scene + Khmer subtitle frames (%dx%d) via headless Chrome...", len(segments), width, height))
	}

	// Render designed cover thumbnail
	firstNote := ""
	if len(pkg.Scenes) > 0 {
		firstNote = pkg.Scenes[0].Heading
	}
	thumbHTML := buildThumbnailHTML(width, height, pkg.Title, firstNote)
	_ = renderHTMLToPNG(ctx, browserPath, width, height, thumbHTML, filepath.Join(tmpDir, "thumb.html"), thumbFile)

	// Render all timeline frames with bounded concurrency
	framePaths := make([]string, len(segments))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	var errMu sync.Mutex
	var firstErr error

	for i, seg := range segments {
		wg.Add(1)
		go func(idx int, s renderSegment) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			errMu.Lock()
			if firstErr != nil {
				errMu.Unlock()
				return
			}
			errMu.Unlock()

			htmlPath := filepath.Join(tmpDir, fmt.Sprintf("frame_%04d.html", idx))
			pngPath := filepath.Join(tmpDir, fmt.Sprintf("frame_%04d.png", idx))
			frameHTML := buildFrameHTML(width, height, pkg.Title, s)
			if rErr := renderHTMLToPNG(ctx, browserPath, width, height, frameHTML, htmlPath, pngPath); rErr != nil {
				errMu.Lock()
				if firstErr == nil {
					firstErr = rErr
				}
				errMu.Unlock()
				return
			}
			framePaths[idx] = pngPath
		}(i, seg)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}

	var concatBuf bytes.Buffer
	for i, p := range framePaths {
		escaped := strings.ReplaceAll(p, "'", "'\\''")
		fmt.Fprintf(&concatBuf, "file '%s'\n", escaped)
		fmt.Fprintf(&concatBuf, "duration %.3f\n", segments[i].DurationSec)
	}
	lastEscaped := strings.ReplaceAll(framePaths[len(framePaths)-1], "'", "'\\''")
	fmt.Fprintf(&concatBuf, "file '%s'\n", lastEscaped)

	concatPath := filepath.Join(tmpDir, "frames.txt")
	if err := os.WriteFile(concatPath, concatBuf.Bytes(), 0o600); err != nil {
		return err
	}

	ffArgs := []string{
		"-y",
		"-hide_banner",
		"-loglevel", "error",
		"-f", "concat",
		"-safe", "0",
		"-i", concatPath,
		"-i", voiceoverPath,
		"-vf", "fps=30,format=yuv420p",
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "20",
		"-pix_fmt", "yuv420p",
		"-c:a", "aac",
		"-b:a", "192k",
		"-movflags", "+faststart",
		"-shortest",
		mp4File,
	}
	ffCmd := procutil.HideWindow(exec.CommandContext(ctx, ffmpegPath, ffArgs...))
	if out, err := ffCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg concat render failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
