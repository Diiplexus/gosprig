package httpserver

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func assetVersion(fsys fs.FS) string {
	h := sha256.New()
	for _, name := range []string{
		"css/app.css",
		"js/htmx.min.js",
		"favicon.ico",
		"favicon-48.png",
		"favicon-192.png",
		"apple-touch-icon.png",
		"og.png",
	} {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			continue
		}
		h.Write([]byte(name))
		h.Write(b)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if len(sum) > 12 {
		return sum[:12]
	}
	return sum
}

func (s *Server) staticHandler(fsys fs.FS) http.Handler {
	fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(fsys)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, "/static/")
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		clean := path.Clean("/" + rel)
		if clean == "/" || strings.Contains(clean, "..") {
			http.NotFound(w, r)
			return
		}
		name := strings.TrimPrefix(clean, "/")
		info, err := fs.Stat(fsys, name)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		s.setStaticCache(w, r)
		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) handleFavicon(w http.ResponseWriter, r *http.Request) {
	s.serveStaticFile(w, r, "favicon.ico", "image/x-icon")
}

func (s *Server) handleAppleTouchIcon(w http.ResponseWriter, r *http.Request) {
	s.serveStaticFile(w, r, "apple-touch-icon.png", "image/png")
}

func (s *Server) serveStaticFile(w http.ResponseWriter, r *http.Request, name, contentType string) {
	static, err := fs.Sub(s.staticFS, "static")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	b, err := fs.ReadFile(static, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.setStaticCache(w, r)
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (s *Server) setStaticCache(w http.ResponseWriter, r *http.Request) {
	if s.assetVer != "" && r.URL.Query().Get("v") == s.assetVer {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300, must-revalidate")
}
