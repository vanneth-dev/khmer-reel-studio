package server

import (
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) registerRoutes(mux *http.ServeMux, webRoot fs.FS) {
	s.tts.Register(mux)
	s.memory.Register(mux)
	s.video.Register(mux)
	s.geminiAuth.Register(mux)
	s.settings.Register(mux)
	s.facebook.Register(mux)
	s.youtube.Register(mux)
	s.activity.Register(mux)
	s.hub.Register(mux)
	s.projects.Register(mux)

	docsDir := filepath.Join(s.cfg.StudioRoot, "docs")
	docsIndex := filepath.Join(docsDir, "index.html")
	docsFileServer := http.StripPrefix("/docs/", http.FileServer(http.Dir(docsDir)))
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusFound)
	})
	mux.HandleFunc("GET /docs/", func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, "/docs/")
		if rel == "" || rel == "/" {
			http.ServeFile(w, r, docsIndex)
			return
		}
		cleanRel := filepath.Clean(rel)
		candidate := filepath.Join(docsDir, cleanRel)
		if strings.HasPrefix(candidate, docsDir+string(filepath.Separator)) {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				docsFileServer.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFile(w, r, docsIndex)
	})

	distDir := filepath.Join(s.cfg.StudioRoot, "frontend", "dist")
	if info, err := os.Stat(filepath.Join(distDir, "index.html")); err == nil && !info.IsDir() {
		mux.Handle("GET /", spaFileHandler(distDir))
		return
	}
	mux.Handle("GET /", spaFSHandler(webRoot))
}

func spaFSHandler(root fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		cleanPath := strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+r.URL.Path)), "/")
		if cleanPath != "" && cleanPath != "." {
			if info, err := fs.Stat(root, cleanPath); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		indexBytes, err := fs.ReadFile(root, "index.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexBytes)
	})
}

func spaFileHandler(distDir string) http.Handler {
	fileServer := http.FileServer(http.Dir(distDir))
	indexPath := filepath.Join(distDir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		cleanPath := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if cleanPath != "." && cleanPath != "" {
			candidate := filepath.Join(distDir, cleanPath)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		http.ServeFile(w, r, indexPath)
	})
}

func withLocalCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if parsed, err := url.Parse(origin); err == nil {
				host := parsed.Hostname()
				if host == "localhost" || host == "127.0.0.1" || host == "wails.localhost" || strings.HasSuffix(host, ".localhost") {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Vary", "Origin")
					w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				}
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
