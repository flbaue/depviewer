// Package edit is the web server of depviewer edit
// (spec/wiki/building-blocks/BB-018-edit-server.md). It answers only the browser tab that has the key of the
// session (spec/wiki/quality-requirements/QR-015-edit-mode-answers-only-its-own-browser-tab.md).
package edit

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// KeyHeader carries the key in the requests of the page. A page of another origin cannot send it: the browser
// asks the server first, which refuses. It is no cookie, because servers on other ports would get that too.
const KeyHeader = "X-Depviewer-Key"

// The errors of Server.Start with a status of their own.
var (
	ErrStarted = errors.New("the project has an architecture already: reload the page")
	ErrUnknown = errors.New("unknown start")
)

// Server serves the app. Page and Start can be called at the same time.
type Server struct {
	Key   string
	Page  func() (string, error)
	Start func(how string) error // how the user starts an architecture: draft or empty (spec FR-150)
}

// NewKey is the secret of one session.
func NewKey() string { return rand.Text() }

// ServeHTTP checks every request before it looks at its path.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	if !s.allowed(r) {
		http.Error(w, "open the address that depviewer edit printed", http.StatusForbidden)
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("POST /start/{how}", s.start)
	mux.ServeHTTP(w, r)
}

func (s *Server) allowed(r *http.Request) bool {
	return loopback(r.Host) && ownOrigin(r.Header.Values("Origin")) && s.hasKey(r)
}

// hasKey tells whether the request carries the key: in the header, or for the page in its address.
func (s *Server) hasKey(r *http.Request) bool {
	keys := r.Header.Values(KeyHeader)
	if len(keys) == 0 && r.Method == http.MethodGet && r.URL.Path == "/" {
		keys = r.URL.Query()["key"]
	}
	return s.Key != "" && len(keys) == 1 && subtle.ConstantTimeCompare([]byte(keys[0]), []byte(s.Key)) == 1
}

// ownOrigin: a browser names one origin or none.
func ownOrigin(origins []string) bool {
	if len(origins) == 0 {
		return true
	}
	u, err := url.Parse(origins[0])
	return err == nil && len(origins) == 1 && (u.Scheme == "http" || u.Scheme == "https") && loopback(u.Host)
}

// loopback tells whether a host names this machine, with any port: a forwarded port can be another one. A name
// that only leads to 127.0.0.1 does not count, because any website can have one.
func loopback(host string) bool {
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		name = host
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			name = host[1 : len(host)-1]
		} else if strings.Contains(host, ":") {
			return false
		}
	}
	ip := net.ParseIP(name)
	return strings.EqualFold(name, "localhost") || ip != nil && ip.IsLoopback()
}

func (s *Server) page(w http.ResponseWriter, _ *http.Request) {
	html, err := s.Page()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, html)
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	err := s.Start(r.PathValue("how"))
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, ErrStarted):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrUnknown):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
