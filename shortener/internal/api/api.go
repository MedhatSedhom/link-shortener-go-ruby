// Package api exposes the HTTP redirect endpoint and the JSON REST API.
package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"regexp"

	"github.com/MedhatSedhom/link-shortener-go-ruby/shortener/internal/store"
)

var codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Server holds the HTTP handlers.
type Server struct {
	Store   *store.Store
	BaseURL string // public base for short links, e.g. http://localhost:8080
}

// Routes returns the HTTP handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/links", s.list)
	mux.HandleFunc("POST /api/links", s.create)
	mux.HandleFunc("GET /api/links/{code}", s.get)
	mux.HandleFunc("DELETE /api/links/{code}", s.delete)
	mux.HandleFunc("GET /{code}", s.redirect)
	return mux
}

type createReq struct {
	URL  string `json:"url"`
	Code string `json:"code,omitempty"`
}

type linkResp struct {
	store.Link
	ShortURL string `json:"short_url"`
}

func (s *Server) wrap(l store.Link) linkResp {
	return linkResp{Link: l, ShortURL: s.BaseURL + "/" + l.Code}
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var req createReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !validURL(req.URL) {
		writeErr(w, http.StatusUnprocessableEntity, "url must be an absolute http(s) URL")
		return
	}
	if req.Code != "" && !codePattern.MatchString(req.Code) {
		writeErr(w, http.StatusUnprocessableEntity, "code must be 3-32 chars: letters, digits, - or _")
		return
	}
	code := req.Code
	for attempt := 0; attempt < 5; attempt++ {
		if req.Code == "" {
			code = randomCode(6)
		}
		l, err := s.Store.Create(code, req.URL)
		if err == nil {
			writeJSON(w, http.StatusCreated, s.wrap(l))
			return
		}
		if !errors.Is(err, store.ErrCodeTaken) {
			writeErr(w, http.StatusInternalServerError, "could not save link")
			return
		}
		if req.Code != "" {
			writeErr(w, http.StatusConflict, "code already taken")
			return
		}
	}
	writeErr(w, http.StatusInternalServerError, "could not generate a unique code")
}

func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	links, err := s.Store.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not list links")
		return
	}
	out := make([]linkResp, 0, len(links))
	for _, l := range links {
		out = append(out, s.wrap(l))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	l, err := s.Store.Get(r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "link not found")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, s.wrap(l))
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	err := s.Store.Delete(r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "link not found")
		return
	} else if err != nil {
		writeErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	target, err := s.Store.Hit(r.PathValue("code"))
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func validURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func randomCode(n int) string {
	b := make([]byte, n)
	max := big.NewInt(int64(len(alphabet)))
	for i := range b {
		idx, _ := rand.Int(rand.Reader, max)
		b[i] = alphabet[idx.Int64()]
	}
	return string(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
