package httpserver

import (
	"database/sql"
	"io/fs"
	"net/http"

	"github.com/Diiplexus/gosprig/web"
)

// Server is the Lite HTTP application.
type Server struct {
	cfg      Config
	db       *sql.DB
	mux      *http.ServeMux
	staticFS fs.FS
	assetVer string
}

// New builds the Lite router: landing, healthcheck, static assets, and 404.
func New(cfg Config, sqlDB *sql.DB) *Server {
	static, err := fs.Sub(web.Static, "static")
	if err != nil {
		panic(err)
	}
	s := &Server{
		cfg:      cfg,
		db:       sqlDB,
		mux:      http.NewServeMux(),
		staticFS: web.Static,
		assetVer: assetVersion(static),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	static, err := fs.Sub(web.Static, "static")
	if err != nil {
		panic(err)
	}
	s.mux.Handle("GET /static/", s.staticHandler(static))
	s.mux.HandleFunc("GET /favicon.ico", s.handleFavicon)
	s.mux.HandleFunc("GET /apple-touch-icon.png", s.handleAppleTouchIcon)
	s.mux.HandleFunc("GET /{$}", s.handleLanding)
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /partials/status", s.handleStatusPartial)
	s.mux.HandleFunc("GET /privacy", s.handlePrivacy)
	s.mux.HandleFunc("GET /terms", s.handleTerms)
	s.mux.HandleFunc("GET /cookies", s.handleCookies)
	s.mux.HandleFunc("GET /thanks", s.handleThanks)
	s.mux.HandleFunc("POST /consent", s.handleConsent)
	s.mux.HandleFunc("GET /robots.txt", s.handleRobots)
	s.mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	s.mux.HandleFunc("GET /llms.txt", s.handleLLMs)
	s.mux.HandleFunc("GET /llms-full.txt", s.handleLLMsFull)
	s.mux.HandleFunc("/", s.handleNotFound)
}

// Handler returns the root handler with middleware applied.
func (s *Server) Handler() http.Handler {
	return recoverer(s.securityHeaders(logging(s.canonicalRedirect(s.mux))))
}
