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
	"strconv"
	"strings"
)

// KeyHeader carries the key in the requests of the page. A page of another origin cannot send it: the browser
// asks the server first, which refuses. It is no cookie, because servers on other ports would get that too.
const KeyHeader = "X-Depviewer-Key"

// The errors of Server.Do with a status of their own.
var (
	ErrStarted = errors.New("the project has an architecture already")
	ErrStale   = errors.New("the draft changed in another tab, so this step was not taken. This page shows the draft now")
	ErrUnknown = errors.New("unknown step")
)

// Refused is a change the draft does not take, because it would be no valid architecture file.
type Refused struct{ Err error }

func (e *Refused) Error() string { return e.Err.Error() }

// Step is one request to change the draft (spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md).
type Step struct {
	What string // start, draft, undo, redo, discard, save, accept, rescan, review, keep, back, take, leave or try
	How  string // of a start: draft or empty. Of a save: anew, when the file is gone. Of accept: write, after its numbers. Of rescan: wait for the scan that runs, or show its model. Of review: file, for the changes made outside. Of keep: all
	At   int    // the number of the state the page shows, -1 for none
	Scan int    // the number of the model the page shows
	Body string // of draft: the architecture as the page has it. Of keep, back, take and leave: an entry of a list. Of accept/write: which numbers. Of try: a view and a rule
}

// Server serves the app. Page and Do can be called at the same time.
type Server struct {
	Key  string
	Page func() (string, error)
	Do   func(Step) (state string, err error) // state is JSON, also with ErrStarted, ErrStale and Refused
}

// maxBody is the largest draft the server reads.
var maxBody int64 = 256 << 20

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
	mux.HandleFunc("POST /start/{how}", s.step("start"))
	mux.HandleFunc("POST /save/{how}", s.step("save"))
	mux.HandleFunc("POST /accept/{how}", s.step("accept"))
	mux.HandleFunc("POST /rescan/{how}", s.step("rescan"))
	mux.HandleFunc("POST /review/{how}", s.step("review"))
	mux.HandleFunc("POST /keep/{how}", s.step("keep"))
	for _, what := range []string{"draft", "undo", "redo", "discard", "save", "accept", "rescan", "review", "keep", "back", "take", "leave", "try"} {
		mux.HandleFunc("POST /"+what, s.step(what))
	}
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

// step answers a request to change the draft with the draft as it is then.
func (s *Server) step(what string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			http.Error(w, "the draft cannot be read: "+err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		at, err := strconv.Atoi(r.URL.Query().Get("at"))
		if err != nil {
			at = -1
		}
		scan, err := strconv.Atoi(r.URL.Query().Get("scan"))
		if err != nil {
			scan = -1
		}
		state, err := s.Do(Step{What: what, How: r.PathValue("how"), At: at, Scan: scan, Body: string(body)})
		code := status(err)
		if code == http.StatusNotFound || code == http.StatusInternalServerError {
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, state)
	}
}

func status(err error) int {
	var refused *Refused
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrStarted), errors.Is(err, ErrStale):
		return http.StatusConflict
	case errors.As(err, &refused):
		return http.StatusUnprocessableEntity
	case errors.Is(err, ErrUnknown):
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}
