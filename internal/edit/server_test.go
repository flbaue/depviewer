package edit

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ask sends a request to a server with the key "k" and returns the answer and the steps it took.
func ask(method, target string, change func(*http.Request)) (*http.Response, string, []string) {
	var steps []string
	s := &Server{Key: "k", Page: func() (string, error) { return "<p>page</p>", nil }, Do: func(st Step) (string, error) {
		steps = append(steps, fmt.Sprintf("%s %s %d %s", st.What, st.How, st.At, st.Body))
		return `{"at":1}`, nil
	}}
	r := httptest.NewRequest(method, "http://127.0.0.1:4000"+target, strings.NewReader("body"))
	if change != nil {
		change(r)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Result(), w.Body.String(), steps
}

func withKey(key string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set(KeyHeader, key) }
}

// TestKey: only a request with the key of the session gets an answer, on every path (QR-015).
func TestKey(t *testing.T) {
	for _, path := range []string{"/", "/start/draft", "/draft", "/undo", "/redo", "/discard", "/save", "/save/anew", "/review", "/review/file", "/keep", "/keep/all", "/back", "/take", "/leave", "/accept", "/accept/write", "/rescan", "/rescan/show", "/favicon.ico", "/other"} {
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
	for _, path := range []string{"/start/draft", "/draft", "/undo", "/redo", "/discard", "/save", "/save/anew", "/review", "/review/file", "/keep", "/keep/all", "/back", "/take", "/leave", "/accept", "/accept/write", "/rescan", "/rescan/show"} {
		if res, _, steps := ask("POST", path+"?at=0&key=k", nil); res.StatusCode != 403 || len(steps) != 0 {
			t.Errorf("%s with the key in the address: %d %v", path, res.StatusCode, steps)
		}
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

// TestSteps: each path hands its step to the app and answers with the draft (FR-151).
func TestSteps(t *testing.T) {
	for target, want := range map[string]string{
		"/start/draft?at=0":  "start draft 0 body",
		"/draft?at=12":       "draft  12 body",
		"/undo?at=3":         "undo  3 body",
		"/redo?at=3":         "redo  3 body",
		"/discard?at=3":      "discard  3 body",
		"/save?at=3":         "save  3 body",
		"/save/anew?at=3":    "save anew 3 body",
		"/take?at=3":         "take  3 body",
		"/leave?at=3":        "leave  3 body",
		"/back?at=3":         "back  3 body",
		"/review?at=3":       "review  3 body",
		"/review/file?at=3":  "review file 3 body",
		"/keep/all?at=3":     "keep all 3 body",
		"/try?at=3":          "try  3 body",
		"/accept?at=3":       "accept  3 body",
		"/accept/write?at=3": "accept write 3 body",
		"/rescan?at=3":       "rescan  3 body",
		"/rescan/show?at=3":  "rescan show 3 body",
		"/undo":              "undo  -1 body", // no state has this number, so the app refuses it
		"/undo?at=x":         "undo  -1 body",
	} {
		res, body, steps := ask("POST", target, withKey("k"))
		if res.StatusCode != 200 || body != `{"at":1}` || res.Header.Get("Content-Type") != "application/json" || len(steps) != 1 || steps[0] != want {
			t.Errorf("%s: %d %q %q, want %q", target, res.StatusCode, body, steps, want)
		}
	}
}

// TestAnswers: an unknown path and method, and the errors of the app. A refusal carries the draft as it is (FR-151).
func TestAnswers(t *testing.T) {
	for path, want := range map[string]int{"/other": 404, "/start/draft": 405, "/draft": 405, "/undo": 405, "/save": 405, "/save/anew": 405, "/take": 405, "/leave": 405, "/back": 405, "/review": 405, "/review/file": 405, "/keep": 405, "/keep/all": 405, "/try": 405, "/accept": 405, "/accept/write": 405, "/rescan": 405, "/rescan/wait": 405} {
		if res, _, steps := ask("GET", path, withKey("k")); res.StatusCode != want || len(steps) != 0 {
			t.Errorf("GET %s: %d, want %d", path, res.StatusCode, want)
		}
	}
	errs := map[string]error{"draft": ErrStarted, "x": ErrUnknown, "old": ErrStale, "bad": &Refused{errors.New("no selector")}, "broken": errors.New("oops")}
	s := &Server{Key: "k", Page: func() (string, error) { return "", errors.New("no template") }, Do: func(st Step) (string, error) {
		return `{"at":7}`, errs[st.How]
	}}
	for req, want := range map[[2]string]int{{"GET", "/"}: 500, {"POST", "/start/draft"}: 409, {"POST", "/start/x"}: 404,
		{"POST", "/start/old"}: 409, {"POST", "/start/bad"}: 422, {"POST", "/start/broken"}: 500} {
		r, w := httptest.NewRequest(req[0], "http://localhost"+req[1], nil), httptest.NewRecorder()
		r.Header.Set(KeyHeader, "k")
		s.ServeHTTP(w, r)
		if w.Code != want || strings.TrimSpace(w.Body.String()) == "" {
			t.Errorf("%v: %d %q, want %d", req, w.Code, w.Body, want)
		}
		if state := strings.Contains(w.Body.String(), `"at":7`); state != (want == 409 || want == 422) {
			t.Errorf("%v: the draft in the answer: %v", req, state)
		}
	}
}

// TestBodyTooLarge: a body above the limit is refused before the app sees it (FR-151).
func TestBodyTooLarge(t *testing.T) {
	defer func(n int64) { maxBody = n }(maxBody)
	maxBody = 3
	if res, _, steps := ask("POST", "/draft?at=0", withKey("k")); res.StatusCode != 413 || len(steps) != 0 {
		t.Errorf("%d %v", res.StatusCode, steps)
	}
	maxBody = 4
	if res, _, _ := ask("POST", "/draft?at=0", withKey("k")); res.StatusCode != 200 {
		t.Errorf("at the limit: %d", res.StatusCode)
	}
}

// TestNewKey: each session has a key of its own that nobody can guess.
func TestNewKey(t *testing.T) {
	if a, b := NewKey(), NewKey(); a == b || len(a) < 26 {
		t.Errorf("keys %q %q", a, b)
	}
}
