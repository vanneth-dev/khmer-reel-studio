package server

import (
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"khmer-reel-studio/go/internal/activity"
	"khmer-reel-studio/go/internal/config"
	"khmer-reel-studio/go/internal/crypto"
	"khmer-reel-studio/go/internal/db"
	"khmer-reel-studio/go/internal/deps"
	"khmer-reel-studio/go/internal/facebook"
	"khmer-reel-studio/go/internal/geminiauth"
	"khmer-reel-studio/go/internal/hub"
	"khmer-reel-studio/go/internal/memory"
	"khmer-reel-studio/go/internal/migration"
	"khmer-reel-studio/go/internal/procutil"
	"khmer-reel-studio/go/internal/projects"
	"khmer-reel-studio/go/internal/settings"
	"khmer-reel-studio/go/internal/tts"
	"khmer-reel-studio/go/internal/updater"
	"khmer-reel-studio/go/internal/video"
	"khmer-reel-studio/go/internal/youtube"
)

type Server struct {
	cfg        config.AppConfig
	activity   *activity.Handler
	memory     *memory.Handler
	tts        *tts.Handler
	video      *video.Handler
	geminiAuth *geminiauth.Handler
	settings   *settings.Handler
	facebook   *facebook.Handler
	youtube    *youtube.Handler
	hub        *hub.Handler
	projects   *projects.Handler
}

func IsAlreadyRunning(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func isReactStudioRunning(studioURL string) bool {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(studioURL + "/")
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return false
	}
	html := string(body)
	if !strings.Contains(html, `<div id="root"></div>`) || strings.Contains(html, "<title>Gemini TTS Studio</title>") {
		return false
	}
	// Verify the running server exposes the current API rather than an older binary serving fresh frontend/dist from disk.
	apiResp, err := client.Get(studioURL + "/api/settings/local-agents")
	if err != nil {
		return false
	}
	_ = apiResp.Body.Close()
	if apiResp.StatusCode != http.StatusOK {
		return false
	}
	intelResp, err := client.Get(studioURL + "/api/activity/intelligence?days=7")
	if err != nil {
		return false
	}
	_ = intelResp.Body.Close()
	return intelResp.StatusCode == http.StatusOK
}

func openBrowserURL(target string) {
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("open", target).Start()
	case "windows":
		_ = procutil.HideWindow(exec.Command("cmd", "/c", "start", "", target)).Start()
	default:
		_ = exec.Command("xdg-open", target).Start()
	}
}

func runStartupBootstrap(cfg config.AppConfig) {
	deps.EnsurePathIncludesLocalBin(cfg.StudioRoot)
	res := migration.RunSafeMigration(cfg.StudioRoot)
	if res.CopiedAudioFiles > 0 {
		log.Printf("Safe migration completed: %d legacy audio file(s) copied", res.CopiedAudioFiles)
	}
	if rolledBack, msg := updater.VerifyPostUpdateOrRollback(cfg.StudioRoot); msg != "" {
		if rolledBack {
			log.Printf("UPDATE ROLLBACK: %s", msg)
		} else {
			log.Printf("UPDATE CHECK: %s", msg)
		}
	}
}

func New(cfg config.AppConfig) *Server {
	runStartupBootstrap(cfg)

	socialDB := db.NewSocialDB(cfg.DBPath)
	socialDB.InitHubSchema()
	socialDB.InitResearchSchema()
	socialDB.InitActivitySchema()
	socialDB.InitGeminiAuthSchema()
	socialDB.InitSettingsSchema()
	socialDB.InitNewsLogSchema()

	cipher := crypto.NewTokenCipher(cfg.StudioRoot)
	memStore := memory.NewStore(cfg.MemoryPath)
	httpClient := &http.Client{Timeout: 5 * time.Minute}

	geminiAuthMgr := geminiauth.NewManager(cfg, socialDB, httpClient)
	geminiAuthMgr.StartKeepAliveWorker()
	geminiAuthHandler := geminiauth.NewHandler(geminiAuthMgr)

	settingsHandler := settings.NewHandler(cfg, socialDB, cipher, geminiAuthMgr)
	settingsHandler.ApplyToEnv()

	projHandler := projects.NewHandler(filepath.Join("studio", "projects"))
	activityHandler := activity.NewHandler(cfg, socialDB)
	memoryHandler := memory.NewHandler(cfg, memStore)
	ttsHandler := tts.NewHandler(cfg, memStore, geminiAuthMgr, httpClient)
	ttsHandler.SetDB(socialDB)
	videoHandler := video.NewHandler(cfg, video.NewJobManager(), geminiAuthMgr)
	videoHandler.SetDB(socialDB)
	fbHandler := facebook.NewHandler(cfg, socialDB, cipher, projHandler, httpClient)
	ytHandler := youtube.NewHandler(cfg, socialDB, cipher, projHandler, httpClient)
	hubHandler := hub.NewHandler(cfg, socialDB, cipher, projHandler, videoHandler, fbHandler, ytHandler, geminiAuthMgr, httpClient)
	hubHandler.SetTTS(ttsHandler)

	hubHandler.SeedEnvDestinations()
	hubHandler.ReencryptLegacyDestinations()
	hubHandler.StartWorker()
	updater.StartAutoUpdateWorker(cfg.StudioRoot)

	return &Server{
		cfg:        cfg,
		activity:   activityHandler,
		memory:     memoryHandler,
		tts:        ttsHandler,
		video:      videoHandler,
		geminiAuth: geminiAuthHandler,
		settings:   settingsHandler,
		facebook:   fbHandler,
		youtube:    ytHandler,
		hub:        hubHandler,
		projects:   projHandler,
	}
}

func (s *Server) Handler(webFS fs.FS) (http.Handler, error) {
	webRoot := webFS
	if sub, err := fs.Sub(webFS, "dist"); err == nil {
		if _, statErr := fs.Stat(sub, "index.html"); statErr == nil {
			webRoot = sub
		}
	}
	mux := http.NewServeMux()
	s.registerRoutes(mux, webRoot)
	return withLocalCORS(s.activity.WithLogging(mux)), nil
}

func StartBackground(webFS fs.FS) (*http.Server, http.Handler, string, error) {
	cfg := config.Load()
	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return nil, nil, "", err
	}

	addr := cfg.Host + ":" + cfg.Port
	studioURL := "http://" + addr

	srv := New(cfg)
	handler, err := srv.Handler(webFS)
	if err != nil {
		return nil, nil, "", err
	}

	if IsAlreadyRunning(addr) {
		if isReactStudioRunning(studioURL) {
			log.Printf("Khmer Reel Studio is already running on %s — attaching desktop window to existing instance", studioURL)
			return nil, handler, studioURL, nil
		}
		// Port is occupied by an older/legacy server (e.g. old web/index.html) or another app.
		// Pick a free local port so the desktop window always loads the current React frontend.
		ln, listenErr := net.Listen("tcp", cfg.Host+":0")
		if listenErr != nil {
			return nil, nil, "", listenErr
		}
		addr = ln.Addr().String()
		studioURL = "http://" + addr
		log.Printf("Port %s:%s is occupied by a legacy server; starting fresh React Khmer Reel Studio on %s", cfg.Host, cfg.Port, studioURL)

		httpSrv := &http.Server{
			Addr:    addr,
			Handler: handler,
		}
		go func() {
			if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
				log.Printf("http server notice (%s): %v", addr, err)
			}
		}()
		return httpSrv, handler, studioURL, nil
	}

	httpSrv := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	var agentNames []string
	for _, a := range cfg.LocalAgents {
		agentNames = append(agentNames, a.ID)
	}
	log.Printf(
		"Khmer Reel Studio listening on %s (audio: %s, videos: %s, keys: %d, localAgents: [%s])",
		studioURL,
		cfg.OutputDir,
		cfg.VideoOutputDir,
		len(cfg.APIKeys),
		strings.Join(agentNames, ", "),
	)

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("http server notice (%s): %v", addr, err)
		}
	}()

	return httpSrv, handler, studioURL, nil
}

func Run(webFS fs.FS) {
	cfg := config.Load()
	addr := cfg.Host + ":" + cfg.Port
	studioURL := "http://" + addr

	if IsAlreadyRunning(addr) {
		log.Printf("Khmer Reel Studio is already running at %s — opening in your browser...", studioURL)
		openBrowserURL(studioURL)
		return
	}

	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		log.Fatalf("failed to ensure output dir %s: %v", cfg.OutputDir, err)
	}

	srv := New(cfg)
	handler, err := srv.Handler(webFS)
	if err != nil {
		log.Fatalf("embedded web fs error: %v", err)
	}

	var agentNames []string
	for _, a := range cfg.LocalAgents {
		agentNames = append(agentNames, a.ID)
	}
	log.Printf(
		"Khmer Reel Studio listening on %s (audio: %s, videos: %s, keys: %d, localAgents: [%s])",
		studioURL,
		cfg.OutputDir,
		cfg.VideoOutputDir,
		len(cfg.APIKeys),
		strings.Join(agentNames, ", "),
	)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
