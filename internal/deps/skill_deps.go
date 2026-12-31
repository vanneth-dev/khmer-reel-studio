package deps

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"khmer-reel-studio/go/internal/procutil"
)

// SkillDependencyStatus describes a single local tool, package, or font
// required or recommended by the Khmer Video Creator skill.
type SkillDependencyStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	NameKm      string `json:"nameKm"`
	Category    string `json:"category"` // "required" or "recommended"
	Purpose     string `json:"purpose"`
	PurposeKm   string `json:"purposeKm"`
	Ready       bool   `json:"ready"`
	CanInstall  bool   `json:"canInstall"`
	Path        string `json:"path,omitempty"`
	Version     string `json:"version,omitempty"`
	InstallHint string `json:"installHint,omitempty"`
}

// InstallDepResult records the outcome of installing one dependency.
type InstallDepResult struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Skipped bool   `json:"skipped,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
	Path    string `json:"path,omitempty"`
}

// FontsDir returns the local font directory used by skill scripts & HyperFrames.
func FontsDir(studioRoot string) string {
	return filepath.Join(studioRoot, ".video-template", "fonts")
}

// CheckSkillDependencies inspects all tools/packages/fonts required by the
// Khmer Video Creator skill (khmer-youtube-daily / skills/khmer-video).
func CheckSkillDependencies(studioRoot, browserPath string) []SkillDependencyStatus {
	var (
		ffmpegPath      string
		pythonPath      string
		pythonVer       string
		pyPkgsReady     bool
		pyPkgsDetail    string
		fontsReady      bool
		fontsPath       string
		blenderPath     string
		blenderVer      string
		nodePath        string
		nodeVer         string
		canWingetOrBrew bool
	)

	var wg sync.WaitGroup
	wg.Add(6)
	go func() { defer wg.Done(); ffmpegPath = FindFFmpeg(studioRoot) }()
	go func() {
		defer wg.Done()
		pythonPath, pythonVer, pyPkgsReady, pyPkgsDetail = FindPythonForStudio(studioRoot)
	}()
	go func() { defer wg.Done(); fontsReady, fontsPath = checkKhmerFonts(studioRoot) }()
	go func() { defer wg.Done(); blenderPath, blenderVer = FindBlender() }()
	go func() { defer wg.Done(); nodePath, nodeVer = FindNode() }()
	go func() { defer wg.Done(); canWingetOrBrew = canAutoInstallPackageManager() }()
	wg.Wait()

	return []SkillDependencyStatus{
		{
			ID:         "ffmpeg",
			Name:       "FFmpeg & FFprobe",
			NameKm:     "កម្មវិធីកាត់តវីដេអូ (FFmpeg & FFprobe)",
			Category:   "required",
			Purpose:    "Video rendering, -16 LUFS audio mixing, sync & QA checks",
			PurposeKm:  "កាត់ត ផ្គុំវីដេអូ លៃតម្រូវសំឡេង -16 LUFS និងពិនិត្យគុណភាព",
			Ready:      ffmpegPath != "",
			CanInstall: runtime.GOOS == "windows" || runtime.GOOS == "darwin" || canWingetOrBrew,
			Path:       ffmpegPath,
		},
		{
			ID:         "python",
			Name:       "Python 3",
			NameKm:     "កម្មវិធី Python 3",
			Category:   "required",
			Purpose:    "Runs caption alignment, sync verification, QA & render scripts",
			PurposeKm:  "ដំណើរការស្គ្រីបតម្រៀបអក្សររត់ ពិនិត្យសំឡេង និងកាត់តស្វ័យប្រវត្តិ",
			Ready:      pythonPath != "",
			CanInstall: canWingetOrBrew,
			Path:       pythonPath,
			Version:    pythonVer,
		},
		{
			ID:         "python_packages",
			Name:       "Python Media Libraries (NumPy, Pillow, Certifi)",
			NameKm:     "បណ្ណាល័យ Python (NumPy, Pillow, Certifi)",
			Category:   "required",
			Purpose:    "Audio waveform sync, thumbnails & native motion graphics",
			PurposeKm:  "គណនាជួរសំឡេង បង្កើតរូបគម្រប Thumbnail និងក្រាហ្វិក",
			Ready:      pyPkgsReady,
			CanInstall: pythonPath != "" || canWingetOrBrew,
			Version:    pyPkgsDetail,
		},
		{
			ID:         "fonts",
			Name:       "Khmer & Latin Fonts (Kantumruy Pro + Inter)",
			NameKm:     "ពុម្ពអក្សរខ្មែរ និងឡាតាំង (Kantumruy Pro + Inter)",
			Category:   "required",
			Purpose:    "Crisp Khmer Unicode shaping with zero broken boxes",
			PurposeKm:  "បង្ហាញអក្សរខ្មែរ និងលេខ/អង់គ្លេសច្បាស់ស្អាត មិនដាច់ជើង",
			Ready:      fontsReady,
			CanInstall: true,
			Path:       fontsPath,
		},
		{
			ID:         "browser",
			Name:       "Browser (Chrome / Edge)",
			NameKm:     "កម្មវិធីរុករក (Chrome / Edge)",
			Category:   "required",
			Purpose:    "1-click Gemini Charon voice sign-in & headless rendering",
			PurposeKm:  "ភ្ជាប់គណនី Gemini សំឡេង Charon និងបង្កើតក្រាហ្វិក HTML",
			Ready:      browserPath != "",
			CanInstall: canWingetOrBrew,
			Path:       browserPath,
		},
		{
			ID:         "blender",
			Name:       "Blender (3D / 2.5D Primary Engine)",
			NameKm:     "កម្មវិធី Blender (គំនូរជីវចល 3D / 2.5D)",
			Category:   "recommended",
			Purpose:    "Primary free 3D/2.5D & Grease Pencil renderer (EEVEE Next)",
			PurposeKm:  "បង្កើតឈុត 3D/2.5D ភូមិសប្បាយ និងគំនូរជីវចលដោយឥតគិតថ្លៃ",
			Ready:      blenderPath != "",
			CanInstall: canWingetOrBrew,
			Path:       blenderPath,
			Version:    blenderVer,
		},
		{
			ID:         "node",
			Name:       "Node.js & npx (HyperFrames / Maps)",
			NameKm:     "កម្មវិធី Node.js (HyperFrames & ផែនទី)",
			Category:   "recommended",
			Purpose:    "HTML/SVG/GSAP motion graphics & animated map documentaries",
			PurposeKm:  "បង្កើតក្រាហ្វិកចលនា HTML/Code និងផែនទីឯកសារ YouTube",
			Ready:      nodePath != "",
			CanInstall: canWingetOrBrew,
			Path:       nodePath,
			Version:    nodeVer,
		},
	}
}

// InstallSkillDependency installs a single skill dependency by ID.
func InstallSkillDependency(ctx context.Context, studioRoot, id string) (InstallDepResult, error) {
	installCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	ctx = installCtx

	switch strings.TrimSpace(id) {
	case "ffmpeg":
		p, err := InstallFFmpeg(ctx, studioRoot)
		if err != nil {
			return InstallDepResult{ID: "ffmpeg", Name: "FFmpeg & FFprobe", OK: false, Error: err.Error()}, err
		}
		return InstallDepResult{ID: "ffmpeg", Name: "FFmpeg & FFprobe", OK: true, Path: p, Message: "FFmpeg & FFprobe installed."}, nil

	case "python":
		if existing, _ := FindPython(); existing != "" {
			return InstallDepResult{ID: "python", Name: "Python 3", OK: true, Skipped: true, Path: existing, Message: "Python 3 already installed."}, nil
		}
		if err := installViaPackageManager(ctx, "Python.Python.3.12", "python@3.12", "python3"); err != nil {
			return InstallDepResult{ID: "python", Name: "Python 3", OK: false, Error: err.Error()}, err
		}
		p, _ := FindPython()
		if p == "" {
			return InstallDepResult{ID: "python", Name: "Python 3", OK: true, Message: "Python 3 installer finished. Click Refresh if it needs a moment to appear."}, nil
		}
		return InstallDepResult{ID: "python", Name: "Python 3", OK: true, Path: p, Message: "Python 3 installed."}, nil

	case "python_packages":
		py, _, pkgsReady, _ := FindPythonForStudio(studioRoot)
		if py == "" {
			if _, err := InstallSkillDependency(ctx, studioRoot, "python"); err != nil {
				return InstallDepResult{ID: "python_packages", Name: "Python Media Libraries", OK: false, Error: "Python 3 is required first: " + err.Error()}, err
			}
			py, _, pkgsReady, _ = FindPythonForStudio(studioRoot)
			if py == "" {
				err := errors.New("Python 3 was installed but could not be located yet; please click Refresh and retry")
				return InstallDepResult{ID: "python_packages", Name: "Python Media Libraries", OK: false, Error: err.Error()}, err
			}
		}
		if pkgsReady {
			return InstallDepResult{ID: "python_packages", Name: "Python Media Libraries", OK: true, Skipped: true, Message: "Python libraries already installed."}, nil
		}
		if err := installPythonPackages(ctx, py); err != nil {
			return InstallDepResult{ID: "python_packages", Name: "Python Media Libraries", OK: false, Error: err.Error()}, err
		}
		return InstallDepResult{ID: "python_packages", Name: "Python Media Libraries", OK: true, Message: "Installed numpy, Pillow, and certifi."}, nil

	case "fonts":
		dir, err := InstallKhmerFonts(ctx, studioRoot)
		if err != nil {
			return InstallDepResult{ID: "fonts", Name: "Khmer & Latin Fonts", OK: false, Error: err.Error()}, err
		}
		return InstallDepResult{ID: "fonts", Name: "Khmer & Latin Fonts", OK: true, Path: dir, Message: "Kantumruy Pro and Inter fonts installed."}, nil

	case "browser":
		if err := installViaPackageManager(ctx, "Google.Chrome", "--cask:google-chrome", "chromium"); err != nil {
			return InstallDepResult{ID: "browser", Name: "Browser (Chrome / Edge)", OK: false, Error: err.Error()}, err
		}
		return InstallDepResult{ID: "browser", Name: "Browser (Chrome / Edge)", OK: true, Message: "Google Chrome installed."}, nil

	case "blender":
		if existing, _ := FindBlender(); existing != "" {
			return InstallDepResult{ID: "blender", Name: "Blender", OK: true, Skipped: true, Path: existing, Message: "Blender already installed."}, nil
		}
		if err := installViaPackageManager(ctx, "BlenderFoundation.Blender", "--cask:blender", "blender"); err != nil {
			return InstallDepResult{ID: "blender", Name: "Blender", OK: false, Error: err.Error()}, err
		}
		p, _ := FindBlender()
		return InstallDepResult{ID: "blender", Name: "Blender", OK: true, Path: p, Message: "Blender installed."}, nil

	case "node":
		if existing, _ := FindNode(); existing != "" {
			return InstallDepResult{ID: "node", Name: "Node.js & npx", OK: true, Skipped: true, Path: existing, Message: "Node.js already installed."}, nil
		}
		if err := installViaPackageManager(ctx, "OpenJS.NodeJS.LTS", "node", "nodejs"); err != nil {
			return InstallDepResult{ID: "node", Name: "Node.js & npx", OK: false, Error: err.Error()}, err
		}
		p, _ := FindNode()
		return InstallDepResult{ID: "node", Name: "Node.js & npx", OK: true, Path: p, Message: "Node.js installed."}, nil

	default:
		err := fmt.Errorf("unknown dependency id: %s", id)
		return InstallDepResult{ID: id, OK: false, Error: err.Error()}, err
	}
}

// InstallAllSkillDependencies installs all missing required (and optionally recommended)
// skill dependencies in dependency order.
func InstallAllSkillDependencies(ctx context.Context, studioRoot, browserPath string, includeRecommended bool) []InstallDepResult {
	current := CheckSkillDependencies(studioRoot, browserPath)
	byID := make(map[string]SkillDependencyStatus, len(current))
	for _, d := range current {
		byID[d.ID] = d
	}

	order := []string{"ffmpeg", "python", "python_packages", "fonts", "browser"}
	if includeRecommended {
		order = append(order, "blender", "node")
	}

	results := make([]InstallDepResult, 0, len(order))
	for _, id := range order {
		st, ok := byID[id]
		if !ok {
			continue
		}
		if st.Ready {
			results = append(results, InstallDepResult{
				ID:      st.ID,
				Name:    st.Name,
				OK:      true,
				Skipped: true,
				Path:    st.Path,
				Message: "Already ready",
			})
			continue
		}
		res, _ := InstallSkillDependency(ctx, studioRoot, id)
		results = append(results, res)
	}
	return results
}

// FindPython locates a real Python 3 executable (ignoring Windows Store alias stubs).
func FindPython() (string, string) {
	path, ver, _, _ := FindPythonForStudio("")
	return path, ver
}

// FindPythonForStudio finds the best Python 3 interpreter for the studio,
// preferring one that already has numpy, Pillow, and certifi installed.
func FindPythonForStudio(studioRoot string) (path string, version string, pkgsReady bool, pkgsDetail string) {
	candidates := pythonCandidatesForStudio(studioRoot)
	return probePythonCandidates(candidates)
}

func pythonCandidatesForStudio(studioRoot string) []string {
	candidates := []string{}

	if root := strings.TrimSpace(studioRoot); root != "" {
		if runtime.GOOS == "windows" {
			candidates = append(candidates, filepath.Join(root, ".venv", "Scripts", "python.exe"))
		} else {
			candidates = append(candidates, filepath.Join(root, ".venv", "bin", "python3"))
		}
	}

	pathNames := []string{"python3", "python"}
	if runtime.GOOS == "windows" {
		pathNames = []string{"python3.exe", "python.exe"}
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		for _, name := range pathNames {
			candidates = append(candidates, filepath.Join(dir, name))
		}
	}

	if runtime.GOOS == "windows" {
		localApp := os.Getenv("LOCALAPPDATA")
		progFiles := os.Getenv("ProgramFiles")
		for _, base := range []string{
			filepath.Join(localApp, "Programs", "Python"),
			progFiles,
			`C:\`,
		} {
			if base == "" {
				continue
			}
			matches, _ := filepath.Glob(filepath.Join(base, "Python3*", "python.exe"))
			sort.Sort(sort.Reverse(sort.StringSlice(matches)))
			candidates = append(candidates, matches...)
		}
	} else if runtime.GOOS == "darwin" {
		candidates = append(candidates, "/Library/Frameworks/Python.framework/Versions/Current/bin/python3")
		frameworkMatches, _ := filepath.Glob("/Library/Frameworks/Python.framework/Versions/3.*/bin/python3")
		sort.Sort(sort.Reverse(sort.StringSlice(frameworkMatches)))
		candidates = append(candidates, frameworkMatches...)
		candidates = append(candidates,
			"/usr/local/bin/python3",
			"/opt/homebrew/bin/python3",
			"/usr/bin/python3",
		)
	} else {
		candidates = append(candidates, "/usr/local/bin/python3", "/usr/bin/python3")
	}

	return candidates
}

func probePythonCandidates(candidates []string) (path string, version string, pkgsReady bool, pkgsDetail string) {
	seen := map[string]bool{}
	firstPath := ""
	firstVer := ""

	for _, raw := range candidates {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		p := filepath.Clean(raw)
		if seen[p] {
			continue
		}
		seen[p] = true
		lower := strings.ToLower(p)
		if runtime.GOOS == "windows" && strings.Contains(lower, `\microsoft\windowsapps\`) {
			continue
		}
		info, err := os.Stat(p)
		if err != nil || info.IsDir() {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		cmd := procutil.HideWindow(exec.CommandContext(ctx, p, "--version"))
		cmd.Stdin = strings.NewReader("")
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			continue
		}
		ver := strings.TrimSpace(string(out))
		if !strings.HasPrefix(ver, "Python 3.") {
			continue
		}
		shortVer := strings.TrimPrefix(ver, "Python ")
		if firstPath == "" {
			firstPath = p
			firstVer = shortVer
		}
		if ok, detail := checkPythonPackages(p); ok {
			return p, shortVer, true, detail
		}
	}

	return firstPath, firstVer, false, ""
}

func checkPythonPackages(pythonPath string) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	script := "import numpy, PIL, certifi; print(f'numpy {numpy.__version__}, Pillow {PIL.__version__}')"
	cmd := procutil.HideWindow(exec.CommandContext(ctx, pythonPath, "-c", script))
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, ""
	}
	return true, strings.TrimSpace(string(out))
}

func installPythonPackages(ctx context.Context, pythonPath string) error {
	args := []string{"-m", "pip", "install", "--user", "--upgrade", "--disable-pip-version-check", "numpy", "pillow", "certifi"}
	cmd := procutil.HideWindow(exec.CommandContext(ctx, pythonPath, args...))
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "externally-managed-environment") {
			args2 := []string{"-m", "pip", "install", "--user", "--break-system-packages", "--upgrade", "--disable-pip-version-check", "numpy", "pillow", "certifi"}
			cmd2 := procutil.HideWindow(exec.CommandContext(ctx, pythonPath, args2...))
			cmd2.Stdin = strings.NewReader("")
			out2, err2 := cmd2.CombinedOutput()
			if err2 == nil {
				return nil
			}
			return fmt.Errorf("pip install failed: %s", truncateOutput(string(out2)))
		}
		return fmt.Errorf("pip install failed: %s", truncateOutput(string(out)))
	}
	return nil
}

// FindBlender locates Blender across Windows, macOS, and Linux.
func FindBlender() (string, string) {
	candidates := []string{}
	if p, err := exec.LookPath("blender"); err == nil {
		candidates = append(candidates, p)
	}
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), `C:\Program Files`} {
			if base == "" {
				continue
			}
			matches, _ := filepath.Glob(filepath.Join(base, "Blender Foundation", "Blender*", "blender.exe"))
			sort.Sort(sort.Reverse(sort.StringSlice(matches)))
			candidates = append(candidates, matches...)
		}
	case "darwin":
		candidates = append(candidates,
			"/Applications/Blender.app/Contents/MacOS/Blender",
			filepath.Join(os.Getenv("HOME"), "Applications", "Blender.app", "Contents", "MacOS", "Blender"),
		)
	default:
		candidates = append(candidates, "/usr/bin/blender", "/usr/local/bin/blender", "/snap/bin/blender")
	}

	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			ver := ""
			if runtime.GOOS == "windows" {
				parent := filepath.Base(filepath.Dir(p))
				if strings.HasPrefix(strings.ToLower(parent), "blender ") {
					ver = strings.TrimSpace(parent[len("blender "):])
				}
			}
			return p, ver
		}
	}
	return "", ""
}

// FindNode locates Node.js across Windows, macOS, and Linux.
func FindNode() (string, string) {
	candidates := []string{}
	if p, err := exec.LookPath("node"); err == nil {
		candidates = append(candidates, p)
	}
	switch runtime.GOOS {
	case "windows":
		candidates = append(candidates,
			filepath.Join(os.Getenv("ProgramFiles"), "nodejs", "node.exe"),
			`C:\Program Files\nodejs\node.exe`,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "nodejs", "node.exe"),
		)
	case "darwin":
		candidates = append(candidates, "/opt/homebrew/bin/node", "/usr/local/bin/node")
	default:
		candidates = append(candidates, "/usr/bin/node", "/usr/local/bin/node")
	}

	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			cmd := procutil.HideWindow(exec.CommandContext(ctx, p, "--version"))
			cmd.Stdin = strings.NewReader("")
			out, err := cmd.CombinedOutput()
			cancel()
			if err == nil {
				return p, strings.TrimSpace(string(out))
			}
			return p, ""
		}
	}
	return "", ""
}

const googleFontsCSSURL = "https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Kantumruy+Pro:wght@400;500;600;700&display=swap"

var (
	fontFaceBlockRe = regexp.MustCompile(`(?s)@font-face\s*\{([^}]+)\}`)
	fontFamilyRe    = regexp.MustCompile(`font-family:\s*['"]([^'"]+)['"]`)
	fontWeightRe    = regexp.MustCompile(`font-weight:\s*(\d+)`)
	fontURLRe       = regexp.MustCompile(`url\(([^)]+)\)`)
)

func checkKhmerFonts(studioRoot string) (bool, string) {
	dir := FontsDir(studioRoot)
	hasKantumruy := hasFontMatching(dir, "kantumruy")
	hasInter := hasFontMatching(dir, "inter")
	if hasKantumruy && hasInter {
		return true, dir
	}

	sysDirs := []string{}
	switch runtime.GOOS {
	case "windows":
		sysDirs = append(sysDirs,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
			`C:\Windows\Fonts`,
		)
	case "darwin":
		sysDirs = append(sysDirs,
			filepath.Join(os.Getenv("HOME"), "Library", "Fonts"),
			"/Library/Fonts",
		)
	default:
		sysDirs = append(sysDirs,
			filepath.Join(os.Getenv("HOME"), ".local", "share", "fonts"),
			"/usr/share/fonts",
		)
	}
	for _, sd := range sysDirs {
		if !hasKantumruy && hasFontMatching(sd, "kantumruy") {
			hasKantumruy = true
		}
		if !hasInter && hasFontMatching(sd, "inter") {
			hasInter = true
		}
	}
	if hasKantumruy && hasInter {
		return true, dir
	}
	return false, ""
}

func hasFontMatching(dir, substr string) bool {
	if dir == "" {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	needle := strings.ToLower(substr)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.ToLower(e.Name())
		if strings.Contains(name, needle) && (strings.HasSuffix(name, ".ttf") || strings.HasSuffix(name, ".otf")) {
			return true
		}
	}
	return false
}

// InstallKhmerFonts fetches Kantumruy Pro and Inter TTF files from Google Fonts CSS2
// into .video-template/fonts/.
func InstallKhmerFonts(ctx context.Context, studioRoot string) (string, error) {
	dir := FontsDir(studioRoot)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 60 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleFontsCSSURL, nil)
	if err != nil {
		return "", err
	}
	// Non-woff2 User-Agent causes Google Fonts CSS2 to return direct TTF URLs.
	req.Header.Set("User-Agent", "Go-http-client/1.1")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not fetch Google Fonts stylesheet: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Google Fonts returned HTTP %d", resp.StatusCode)
	}
	cssBytes, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", err
	}

	weightNames := map[string]string{
		"400": "Regular",
		"500": "Medium",
		"600": "SemiBold",
		"700": "Bold",
	}

	blocks := fontFaceBlockRe.FindAllStringSubmatch(string(cssBytes), -1)
	downloaded := 0
	for _, b := range blocks {
		body := b[1]
		famMatch := fontFamilyRe.FindStringSubmatch(body)
		wtMatch := fontWeightRe.FindStringSubmatch(body)
		urlMatch := fontURLRe.FindStringSubmatch(body)
		if len(famMatch) < 2 || len(urlMatch) < 2 {
			continue
		}
		family := strings.ReplaceAll(famMatch[1], " ", "")
		weight := "Regular"
		if len(wtMatch) >= 2 {
			if wn, ok := weightNames[wtMatch[1]]; ok {
				weight = wn
			}
		}
		fontURL := strings.Trim(strings.TrimSpace(urlMatch[1]), `"'`)
		ext := ".ttf"
		if strings.HasSuffix(strings.ToLower(fontURL), ".otf") {
			ext = ".otf"
		}
		dest := filepath.Join(dir, fmt.Sprintf("%s-%s%s", family, weight, ext))
		if info, err := os.Stat(dest); err == nil && info.Size() > 10_000 {
			downloaded++
			continue
		}
		fReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fontURL, nil)
		if err != nil {
			continue
		}
		fResp, err := client.Do(fReq)
		if err != nil {
			continue
		}
		if fResp.StatusCode != http.StatusOK {
			fResp.Body.Close()
			continue
		}
		tmp := dest + ".tmp"
		outFile, err := os.Create(tmp)
		if err != nil {
			fResp.Body.Close()
			return "", err
		}
		n, copyErr := io.Copy(outFile, fResp.Body)
		outFile.Close()
		fResp.Body.Close()
		if copyErr != nil || n < 10_000 {
			_ = os.Remove(tmp)
			continue
		}
		if err := os.Rename(tmp, dest); err != nil {
			_ = os.Remove(tmp)
			return "", err
		}
		downloaded++
	}

	if downloaded == 0 {
		return "", errors.New("could not download Kantumruy Pro and Inter fonts from Google Fonts")
	}
	return dir, nil
}

func canAutoInstallPackageManager() bool {
	switch runtime.GOOS {
	case "windows":
		if _, err := exec.LookPath("winget"); err == nil {
			return true
		}
		wg := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe")
		if _, statErr := os.Stat(wg); statErr == nil {
			return true
		}
		return false
	case "darwin":
		if _, err := exec.LookPath("brew"); err == nil {
			return true
		}
		for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
		return false
	default:
		if _, err := exec.LookPath("apt-get"); err == nil {
			return true
		}
		if _, err := exec.LookPath("dnf"); err == nil {
			return true
		}
		return false
	}
}

func findWinget() string {
	if p, err := exec.LookPath("winget"); err == nil {
		return p
	}
	wg := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe")
	if _, err := os.Stat(wg); err == nil {
		return wg
	}
	return ""
}

func findBrew() string {
	if p, err := exec.LookPath("brew"); err == nil {
		return p
	}
	for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

var (
	ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)
	pctTokenRe   = regexp.MustCompile(`(\d{1,3})%`)
	mbRatioRe    = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(MB|GB|KB)\s*/\s*(\d+(?:\.\d+)?)\s*(MB|GB|KB)`)
)

func cleanInstallLine(raw string) string {
	s := ansiEscapeRe.ReplaceAllString(raw, "")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Skip spinner-only or bar-only lines (e.g. "-", "\", "|", "/", "████")
	hasAlnum := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			hasAlnum = true
			break
		}
	}
	if !hasAlnum {
		return ""
	}
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

func parseInstallProgress(line string) (stage string, subPct int) {
	lower := strings.ToLower(line)
	subPct = -1

	if m := mbRatioRe.FindStringSubmatch(line); len(m) == 5 {
		cur, err1 := strconv.ParseFloat(m[1], 64)
		tot, err2 := strconv.ParseFloat(m[3], 64)
		unitScale := func(u string) float64 {
			switch strings.ToUpper(u) {
			case "GB":
				return 1024
			case "KB":
				return 1.0 / 1024.0
			default:
				return 1
			}
		}
		if err1 == nil && err2 == nil && tot > 0 {
			ratio := (cur * unitScale(m[2])) / (tot * unitScale(m[4]))
			if ratio >= 0 && ratio <= 1 {
				return "downloading", 20 + int(ratio*50)
			}
		}
	}

	if m := pctTokenRe.FindStringSubmatch(line); len(m) == 2 {
		if v, err := strconv.Atoi(m[1]); err == nil && v >= 0 && v <= 100 {
			return "downloading", 20 + (v*50)/100
		}
	}

	switch {
	case strings.Contains(lower, "successfully installed") || strings.Contains(lower, "already installed"):
		return "verifying", 96
	case strings.Contains(lower, "starting package install") || strings.Contains(lower, "installing") || strings.Contains(lower, "unpacking") || strings.Contains(lower, "pouring"):
		return "installing", 82
	case strings.Contains(lower, "verified installer") || strings.Contains(lower, "verifying") || strings.Contains(lower, "checksum"):
		return "verifying", 74
	case strings.Contains(lower, "downloading") || strings.Contains(lower, "fetching") || strings.Contains(lower, "http"):
		return "downloading", 30
	case strings.Contains(lower, "found "):
		return "downloading", 15
	}
	return "", -1
}

func runStreamingCommand(ctx context.Context, cmd *exec.Cmd) (string, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		out, runErr := cmd.CombinedOutput()
		return string(out), runErr
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		out, runErr := cmd.CombinedOutput()
		return string(out), runErr
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}

	var buf bytes.Buffer
	var bufMu sync.Mutex
	splitLines := func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		if atEOF && len(data) == 0 {
			return 0, nil, nil
		}
		if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF {
			return len(data), data, nil
		}
		return 0, nil, nil
	}

	readPipe := func(r io.Reader) {
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 16*1024), 256*1024)
		sc.Split(splitLines)
		for sc.Scan() {
			raw := sc.Text()
			cleaned := cleanInstallLine(raw)
			if cleaned == "" {
				continue
			}
			bufMu.Lock()
			buf.WriteString(cleaned)
			buf.WriteByte('\n')
			bufMu.Unlock()
			stage, subPct := parseInstallProgress(cleaned)
			reportInstallProgress(ctx, stage, cleaned, subPct)
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); readPipe(stdout) }()
	go func() { defer wg.Done(); readPipe(stderr) }()
	wg.Wait()
	waitErr := cmd.Wait()
	return buf.String(), waitErr
}

func installViaPackageManager(ctx context.Context, wingetID, brewPkg, linuxPkg string) error {
	switch runtime.GOOS {
	case "windows":
		wg := findWinget()
		if wg == "" {
			return errors.New("Windows Package Manager (winget) is not available on this PC")
		}
		reportInstallProgress(ctx, "downloading", fmt.Sprintf("Running winget install %s...", wingetID), 12)
		cmd := procutil.HideWindow(exec.CommandContext(ctx, wg,
			"install", "-e", "--id", wingetID,
			"--accept-package-agreements", "--accept-source-agreements",
			"--disable-interactivity",
			"--silent",
		))
		cmd.Stdin = strings.NewReader("")
		out, err := runStreamingCommand(ctx, cmd)
		if err != nil {
			lower := strings.ToLower(out)
			if strings.Contains(lower, "already installed") || strings.Contains(lower, "no available upgrade") {
				return nil
			}
			return fmt.Errorf("winget install %s failed: %s", wingetID, truncateOutput(out))
		}
		return nil

	case "darwin":
		brew := findBrew()
		if brew == "" {
			return errors.New("Homebrew is not installed on this Mac")
		}
		var args []string
		if strings.HasPrefix(brewPkg, "--cask:") {
			args = []string{"install", "--cask", strings.TrimPrefix(brewPkg, "--cask:")}
		} else {
			args = []string{"install", brewPkg}
		}
		reportInstallProgress(ctx, "downloading", fmt.Sprintf("Running brew %s...", strings.Join(args, " ")), 12)
		cmd := exec.CommandContext(ctx, brew, args...)
		out, err := runStreamingCommand(ctx, cmd)
		if err != nil {
			return fmt.Errorf("brew %s failed: %s", strings.Join(args, " "), truncateOutput(out))
		}
		return nil

	default:
		if apt, err := exec.LookPath("apt-get"); err == nil {
			reportInstallProgress(ctx, "downloading", fmt.Sprintf("Running apt-get install -y %s...", linuxPkg), 12)
			cmd := exec.CommandContext(ctx, apt, "install", "-y", linuxPkg)
			out, err := runStreamingCommand(ctx, cmd)
			if err != nil {
				return fmt.Errorf("apt-get install %s failed: %s", linuxPkg, truncateOutput(out))
			}
			return nil
		}
		return fmt.Errorf("automatic installation of %s is not supported on this Linux distro; please install it using your system package manager", linuxPkg)
	}
}

func truncateOutput(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 400 {
		return s[len(s)-400:]
	}
	return s
}
