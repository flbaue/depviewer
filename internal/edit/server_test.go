package edit

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ask sends a request to a server with the key "k" and returns the answer and the starts it took.
func ask(method, target string, change func(*http.Request)) (*http.Response, string, []string) {
	var starts []string
	s := &Server{Key: "k", Page: func() (string, error) { return "<p>page</p>", nil }, Start: func(how string) error {
		starts = append(starts, how)
		return nil
	}}
	r := httptest.NewRequest(method, "http://127.0.0.1:4000"+target, nil)
	if change != nil {
		change(r)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Result(), w.Body.String(), starts
}

func withKey(key string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set(KeyHeader, key) }
}

// TestKey: only a request with the key of the session gets an answer, on every path (QR-015).
func TestKey(t *testing.T) {
	for _, path := range []string{"/", "/start/draft", "/favicon.ico", "/other"} {
		for _, method := range []string{"GET", "POST", "OPTIONS"} {
			for _, key := range []string{"", "x", "kk", "K"} {
				res, body, starts := ask(method, path, withKey(key))
				if res.StatusCode != 403 || strings.Contains(body, "page") || len(starts) != 0 {
					t.Errorf("%s %s with the key %q: %d %q %v", method, path, key, res.StatusCode, body, starts)
				}
			}
		}
	}
}

// TestKeyInTheAddress: the address opens the page and nothing else (QR-015).
func TestKeyInTheAddress(t *testing.T) {
	for _, q := range []string{"/?key=x", "/?key=", "/?key=x&key=k", "/start/draft?key=k"} {
		if res, _, _ := ask("GET", q, nil); res.StatusCode != 403 {
			t.Errorf("%s: %d", q, res.StatusCode)
		}
	}
	if res, _, starts := ask("POST", "/start/draft?key=k", nil); res.StatusCode != 403 || len(starts) != 0 {
		t.Errorf("a start with the key in the address: %d %v", res.StatusCode, starts)
	}
	if res, body, _ := ask("GET", "/?level=1&key=k", nil); res.StatusCode != 200 || body != "<p>page</p>" {
		t.Errorf("the address: %d %q", res.StatusCode, body)
	}
}

// TestKeyInTheHeader: one key, and never the empty one (QR-015).
func TestKeyInTheHeader(t *testing.T) {
	if res, _, _ := ask("GET", "/", func(r *http.Request) { r.Header[KeyHeader] = []string{"k", "x"} }); res.StatusCode != 403 {
		t.Errorf("two keys: %d", res.StatusCode)
	}
	if res, _, starts := ask("POST", "/start/draft", withKey("k")); res.StatusCode != 204 || len(starts) != 1 || starts[0] != "draft" {
		t.Errorf("a start: %d %v", res.StatusCode, starts)
	}
	if (&Server{}).allowed(httptest.NewRequest("GET", "http://127.0.0.1/?key=", nil)) {
		t.Error("a server without a key answers")
	}
}

// TestHostAndOrigin: also with the key, Host and Origin must name a loopback address, with any port (QR-015).
func TestHostAndOrigin(t *testing.T) {
	good := []string{"127.0.0.1", "127.0.0.1:1", "localhost:8080", "LOCALHOST", "[::1]:80", "[::1]", "127.1.2.3:9"}
	foreign := []string{"", "example.com", "example.com:4000", "127.0.0.1.example.com", "localhost.example.com:4000", "192.168.0.1", "0.0.0.0:4000", "[::]:1", "::1", "127.0.0.1:1:2", "localhost."}
	status := func(host string, origins ...string) int {
		res, _, _ := ask("GET", "/?key=k", func(r *http.Request) {
			r.Host = host
			r.Header["Origin"] = origins
		})
		return res.StatusCode
	}
	for _, h := range good {
		if got := status(h); got != 200 {
			t.Errorf("Host %q: %d", h, got)
		}
		if got := status("127.0.0.1:4000", "http://"+h); got != 200 {
			t.Errorf("Origin http://%s: %d", h, got)
		}
	}
	for _, h := range foreign {
		if got := status(h); got != 403 {
			t.Errorf("Host %q: %d", h, got)
		}
		if got := status("127.0.0.1:4000", "http://"+h); got != 403 {
			t.Errorf("Origin http://%s: %d", h, got)
		}
	}
	for _, o := range []string{"null", "", "file://", "127.0.0.1", "ftp://127.0.0.1", "http://a@example.com"} {
		if got := status("127.0.0.1:4000", o); got != 403 {
			t.Errorf("Origin %q: %d", o, got)
		}
	}
	if got := status("127.0.0.1:4000", "http://127.0.0.1", "http://example.com"); got != 403 {
		t.Errorf("two origins: %d", got)
	}
}

// TestHeaders: no other page can frame the app, and neither a cache nor a referrer keeps the key (QR-015).
func TestHeaders(t *testing.T) {
	res, _, _ := ask("GET", "/?key=k", nil)
	for name, want := range map[string]string{"Cache-Control": "no-store", "Referrer-Policy": "same-origin", "X-Content-Type-Options": "nosniff",
		"Content-Type": "text/html; charset=utf-8", "Content-Security-Policy": "frame-ancestors 'none'"} {
		if got := res.Header.Get(name); !strings.Contains(got, want) {
			t.Errorf("%s: %q", name, got)
		}
	}
	if res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("another origin may read the page")
	}
}

// TestAnswers: an unknown path and method, and the errors of the app.
func TestAnswers(t *testing.T) {
	for want, req := range map[int][2]string{404: {"GET", "/other"}, 405: {"GET", "/start/draft"}} {
		if res, _, _ := ask(req[0], req[1], withKey("k")); res.StatusCode != want {
			t.Errorf("%v: %d, want %d", req, res.StatusCode, want)
		}
	}
	s := &Server{Key: "k", Page: func() (string, error) { return "", errors.New("no template") }, Start: func(how string) error {
		if how == "draft" {
			return ErrStarted
		}
		return ErrUnknown
	}}
	for want, req := range map[int][2]string{500: {"GET", "/"}, 409: {"POST", "/start/draft"}, 404: {"POST", "/start/x"}} {
		r, w := httptest.NewRequest(req[0], "http://localhost"+req[1], nil), httptest.NewRecorder()
		r.Header.Set(KeyHeader, "k")
		s.ServeHTTP(w, r)
		if w.Code != want || strings.TrimSpace(w.Body.String()) == "" {
			t.Errorf("%v: %d %q, want %d", req, w.Code, w.Body, want)
		}
	}
}

// TestNewKey: each session has a key of its own that nobody can guess.
func TestNewKey(t *testing.T) {
	if a, b := NewKey(), NewKey(); a == b || len(a) < 26 {
		t.Errorf("keys %q %q", a, b)
	}
}
