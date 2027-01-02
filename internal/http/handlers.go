package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Diiplexus/gosprig/internal/db"
	"github.com/Diiplexus/gosprig/web"
	"github.com/a-h/templ"
)

func (s *Server) page(r *http.Request) web.Page {
	prefs, chosen := ReadConsentPrefs(r)
	gpc := GPCEnabled(r)
	showPanel := r.URL.Query().Get("consent") == "customize"
	redirect := r.URL.RequestURI()
	if redirect == "" {
		redirect = "/"
	}
	if r.URL.Path == "/cookies" {
		redirect = "/cookies?saved=1#preferences"
	}
	if r.URL.Path == "/thanks" {
		redirect = "/thanks"
	}
	return web.Page{
		ProductName:        s.cfg.ProductName,
		CheckoutURL:        s.cfg.CheckoutURL,
		SupportEmail:       s.cfg.SupportEmail,
		Domain:             s.cfg.DisplayHost(),
		PublicURL:          s.cfg.PublicURL(),
		ProPriceEUR:        s.cfg.PriceEUR(),
		PolarPortalURL:     s.cfg.PolarPortalURL,
		UmamiWebsiteID:     s.cfg.UmamiWebsiteID,
		LiteRepoPublic:     s.cfg.LiteRepoPublic,
		LegalEntityName:    s.cfg.LegalEntityName,
		LegalAddress:       s.cfg.LegalAddressOrFallback(),
		LegalJurisdiction:  s.cfg.LegalJurisdiction,
		LegalContactEmail:  s.cfg.LegalContactEmail,
		LegalEffectiveDate: s.cfg.LegalEffectiveDate,
		ShowConsentBanner:  !chosen || showPanel,
		ShowConsentPanel:   showPanel,
		ConsentChosen:      chosen,
		AnalyticsConsent:   chosen && prefs.Analytics && !gpc,
		AnalyticsAllowed:   AnalyticsAllowed(r),
		GPCEnabled:         gpc,
		ConsentRedirect:    safeRedirectPath(redirect),
		ConsentSaved:       r.URL.Query().Get("saved") == "1",
		CanonicalPath:      canonicalPath(r.URL.Path),
		OGImageURL:         s.cfg.OGImageURL(),
		StaticVersion:      s.assetVer,
	}
}

func (s *Server) handleLanding(w http.ResponseWriter, r *http.Request) {
	p := s.page(r)
	p.JSONLD = web.LandingJSONLD(p)
	s.render(w, r, http.StatusOK, web.Landing(p))
}

func (s *Server) handlePrivacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, web.Privacy(s.page(r)))
}

func (s *Server) handleTerms(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, web.Terms(s.page(r)))
}

func (s *Server) handleCookies(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, web.Cookies(s.page(r)))
}

func (s *Server) handleThanks(w http.ResponseWriter, r *http.Request) {
	p := s.page(r)
	p.NoIndex = true
	p.CanonicalPath = ""
	p.ThanksPage = true
	s.render(w, r, http.StatusOK, web.Thanks(p))
}

func (s *Server) handleConsent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	action := strings.TrimSpace(r.FormValue("action"))
	analytics := false
	switch action {
	case "accept":
		analytics = true
	case "reject":
		analytics = false
	case "save":
		analytics = r.FormValue("analytics") == "1" || r.FormValue("analytics") == "on"
	default:
		http.Error(w, "unknown consent action", http.StatusBadRequest)
		return
	}
	if GPCEnabled(r) {
		analytics = false
	}
	writeConsentCookie(w, ConsentPrefs{
		V:         consentCookieVersion,
		Analytics: analytics,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}, s.cfg.CookieSecure())

	redirect := safeRedirectPath(r.FormValue("redirect"))
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", redirect)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	p := s.page(r)
	p.NoIndex = true
	p.CanonicalPath = ""
	s.render(w, r, http.StatusNotFound, web.NotFound(p))
}

func canonicalPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimRight(path, "/")
	if path == "" {
		return "/"
	}
	return path
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx, s.db); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "error"})
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleStatusPartial(w http.ResponseWriter, r *http.Request) {
	if s.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx, s.db); err != nil {
			s.render(w, r, http.StatusOK, web.StatusError())
			return
		}
	}
	s.render(w, r, http.StatusOK, web.StatusOK())
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
