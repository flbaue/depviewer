package cli

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// editing is a running depviewer edit: the address it printed and what it wrote to stderr so far.
type editing struct {
	t    *testing.T
	addr *url.URL
	log  *syncBuffer
}

// syncBuffer is a buffer that a test reads while the command writes.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// until waits for something the command does beside the server.
func until(done func() bool) {
	for end := time.Now().Add(5 * time.Second); !done() && time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
	}
}

// editWith runs depviewer edit, calls do once it printed its address, interrupts it as Ctrl+C does and
// returns its exit code and what it wrote to stderr.
func editWith(t *testing.T, do func(*editing), args ...string) (int, string) {
	t.Helper()
	r, w := io.Pipe()
	var errOut syncBuffer
	code := make(chan int, 1)
	go func() {
		code <- Main(append([]string{"edit"}, args...), w, &errOut)
		_ = w.Close()
	}()
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		return <-code, errOut.String()
	}
	go func() { _, _ = io.Copy(io.Discard, r) }()
	u, err := url.Parse(regexp.MustCompile(`http://\S+`).FindString(line))
	must(t, err)
	if u.Hostname() != "127.0.0.1" || u.Port() == "" || u.Query().Get("key") == "" {
		t.Errorf("the address is %q", line)
	}
	do(&editing{t, u, &errOut})
	self, err := os.FindProcess(os.Getpid())
	must(t, err)
	must(t, self.Signal(os.Interrupt))
	select {
	case c := <-code:
		if _, err := net.Dial("tcp", u.Host); err == nil {
			t.Error("the port is still open")
		}
		return c, errOut.String()
	case <-time.After(20 * time.Second):
		t.Fatal("edit does not end after an interrupt")
	}
	return 0, ""
}

// page loads the app.
func (e *editing) page() string {
	e.t.Helper()
	res, err := http.Get(e.addr.String())
	must(e.t, err)
	return e.body(res, 200)
}

func (e *editing) body(res *http.Response, want int) string {
	e.t.Helper()
	b, err := io.ReadAll(res.Body)
	must(e.t, err)
	must(e.t, res.Body.Close())
	if res.StatusCode != want {
		e.t.Errorf("%s: status %d, want %d: %s", res.Request.URL.Path, res.StatusCode, want, b)
	}
	return string(b)
}

// start makes one of the two starts on the project as it was opened.
func (e *editing) start(how string, want int) string { return e.step("/start/"+how+"?at=0", "", want) }

// step sends a request that changes the draft.
func (e *editing) step(target, body string, want int) string {
	e.t.Helper()
	req, err := http.NewRequest("POST", "http://"+e.addr.Host+target, strings.NewReader(body))
	must(e.t, err)
	req.Header.Set("X-Depviewer-Key", e.addr.Query().Get("key"))
	res, err := http.DefaultClient.Do(req)
	must(e.t, err)
	return e.body(res, want)
}

func editProject(t *testing.T) (*env, string, string) {
	t.Helper()
	e, p, file := initProject(t)
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"),
		`<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null; const E = /*DEPS_EDIT*/null;</script>`, 0o644)
	return e, p, file
}

const editRules = `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:a"]}], "assign": {}, "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}`

// TestEditServesTheProject: the page holds the model, the groups and the violations, as check --out writes
// them, and Ctrl+C ends the command with exit code 0 (FR-150).
func TestEditServesTheProject(t *testing.T) {
	_, p, file := editProject(t)
	writeFile(t, file, editRules, 0o644)
	code, errOut := editWith(t, func(e *editing) {
		html := e.page()
		for _, want := range []string{`"title":"shop"`, `"matched":{"P:shop:a":"g"}`, `"violations":[`, `const E = {`} {
			if !strings.Contains(html, want) {
				t.Errorf("the page lacks %s: %s", want, html)
			}
		}
		if strings.Contains(html, `"start"`) {
			t.Error("the page offers a start although there is a file")
		}
		e.start("empty", 409)
	}, "--no-browser", "--title", "shop", p)
	if code != 0 {
		t.Errorf("exit %d: %s", code, errOut)
	}
	if got := read(t, file); got != editRules {
		t.Errorf("the file is now %s", got)
	}
}

// TestEditStarts: without an architecture file the app offers the draft of init or an empty view. Neither writes
// a file, and a reload keeps the choice (FR-150).
func TestEditStarts(t *testing.T) {
	_, p, file := editProject(t)
	for how, want := range map[string]string{"draft": `"id":"no-cycles"`, "empty": `"groups":[]`} {
		code, errOut := editWith(t, func(e *editing) {
			if html := e.page(); !strings.Contains(html, `"start":{"file":"`+file+`","draft":true}}`) || !strings.Contains(html, "/*DEPS_VIEWS*/null") {
				t.Errorf("%s: before the start: %s", how, html)
			}
			e.start("other", 404)
			e.start(how, 200)
			for range 2 {
				if html := e.page(); !strings.Contains(html, want) || !strings.Contains(html, `"exclude":["**/gen"]`) || strings.Contains(html, `"start"`) {
					t.Errorf("%s: after the start: %s", how, html)
				}
			}
			e.start(how, 409)
		}, "--no-browser", "--exclude", "**/gen", p)
		if code != 0 {
			t.Errorf("%s: exit %d: %s", how, code, errOut)
		}
		if got := files(t, p); !reflect.DeepEqual(got, []string{"src"}) {
			t.Errorf("%s: files %v", how, got)
		}
	}
}

// TestEditRulesFile: a file --rules names need not exist yet. Then the exclude list of architecture.json in the
// folder does not apply (FR-150).
func TestEditRulesFile(t *testing.T) {
	e, p, file := editProject(t)
	writeFile(t, file, `{"exclude": ["**"], "views": []}`, 0o644)
	mine := filepath.Join(e.dir, "mine.json")
	code, errOut := editWith(t, func(e *editing) {
		if html := e.page(); !strings.Contains(html, `"file":"`+mine+`"`) {
			t.Errorf("the page does not name the file: %s", html)
		}
	}, "--no-browser", "--rules", mine, p)
	if code != 0 || strings.Contains(errOut, " 0 Java") {
		t.Errorf("%d %s", code, errOut)
	}
}

// TestEditInvalid: arguments, an architecture file, a baseline and a port edit cannot use exit 2 before the
// scan, and a failed scan exits 2 as in check. Nothing is changed (FR-150).
func TestEditInvalid(t *testing.T) {
	e, p, file := editProject(t)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	defer func() { _ = taken.Close() }()
	_, port, _ := net.SplitHostPort(taken.Addr().String())
	broken := filepath.Join(e.dir, "broken.json")
	writeFile(t, broken, `{"views": [`, 0o644)
	link := filepath.Join(e.dir, "link.json")
	must(t, os.Symlink("nowhere.json", link))
	for want, args := range map[string][]string{
		"unknown option --model":                          {"--model", "m.json"},
		"unknown option --format":                         {"--format", "json", p},
		"--port needs a port":                             {p, "--port"},
		"--rules needs a file":                            {p, "--rules"},
		"--port must be a number from 0 to 65535":         {"--port", "70000", p},
		"not a directory: /nonexistent":                   {p, "/nonexistent"},
		"cannot listen on port " + port:                   {"--port", port, p},
		broken + ": ":                                     {"--rules", broken, p},
		"--rules needs a file name":                       {"--rules", "", p},
		"/nonexistent/a.json: no such folder":             {"--rules", "/nonexistent/a.json", p},
		link + " is a link to a file that cannot be read": {"--rules", link, p},
		"/nonexistent/b.json: no such folder":             {"--baseline", "/nonexistent/b.json", p},
		"--baseline needs a file name":                    {"--baseline", "", p},
		broken + ": invalid JSON":                         {"--baseline", broken, p},
		"--baseline: " + link + " is a link":              {"--baseline", link, p},
	} {
		want = strings.TrimPrefix(want, "--baseline: ") // the key tells it from the case of --rules
		code, out, errOut := scanWith(append([]string{"edit", "--no-browser"}, args...)...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer edit: "+want) || strings.Count(errOut, "\n") != 1 {
			t.Errorf("%v: %d %q %q, want %q", args, code, out, errOut, want)
		}
	}
	if code, _, errOut := scanWith("edit", "--no-browser", e.project(t, "none", "README.md")); code != 2 || !strings.Contains(errOut, "no source files") {
		t.Errorf("a failed scan: %d %s", code, errOut)
	}
	writeFile(t, file, `{"views": [`, 0o644)
	if code, _, _ := scanWith("edit", "--no-browser", p); code != 2 || read(t, file) != `{"views": [` {
		t.Errorf("a malformed file: %d %s", code, read(t, file))
	}
}

// TestEditBaseline: what the baseline lists shows as accepted, also after a start (FR-150, FR-143).
func TestEditBaseline(t *testing.T) {
	e, p, file := editProject(t)
	writeFile(t, file, strings.Replace(editRules, "package:a", "package:b", 1), 0o644) // nothing is in the group
	base := filepath.Join(e.dir, "base.json")
	if code, _, errOut := scanWith("check", "--allow-incomplete", "--baseline", base, "--update-baseline", p); code != 0 {
		t.Fatal(errOut)
	}
	accepted := func(want bool, args ...string) {
		t.Helper()
		if code, errOut := editWith(t, func(e *editing) {
			if html := e.page(); strings.Contains(html, `"baselined":true`) != want || !strings.Contains(html, `"violations":[{`) {
				t.Errorf("accepted, want %v: %s", want, html)
			}
		}, append(args, "--no-browser", p)...); code != 0 {
			t.Error(errOut)
		}
	}
	accepted(true, "--baseline", base)
	accepted(false)
}

// TestEditOnlyTests: with no code outside tests there is no draft, only the empty view (FR-150).
func TestEditOnlyTests(t *testing.T) {
	e, _, _ := editProject(t)
	fragment := filepath.Join(e.dir, "fragment-java.json")
	writeFile(t, fragment, strings.Replace(read(t, fragment), `"src/main/java/A.java",`, `"src/test/java/A.java", "test": true,`, 1), 0o644)
	p := e.project(t, "tests", "src/test/java/A.java")
	if code, errOut := editWith(t, func(e *editing) {
		if html := e.page(); !strings.Contains(html, `"draft":false`) {
			t.Errorf("the page offers a draft: %s", html)
		}
		e.start("draft", 404)
		e.start("empty", 200)
	}, "--no-browser", p); code != 0 {
		t.Error(errOut)
	}
}

// TestEditOpensAnIncompleteScan: skipped code does not keep the app from opening, unlike check, and the page
// says what was skipped (FR-150).
func TestEditOpensAnIncompleteScan(t *testing.T) {
	e, p, file := editProject(t)
	writeFile(t, file, editRules, 0o644)
	t.Setenv("DEPVIEWER_GO", filepath.Join(e.dir, "nogo"))
	writeFile(t, filepath.Join(p, "tool", "go.mod"), "module example.com/tool\n", 0o644)
	writeFile(t, filepath.Join(p, "tool", "a.go"), "package tool\n", 0o644)
	if code, out, _ := scanWith("check", p); code != 2 {
		t.Fatalf("check: %d %s", code, out)
	}
	if code, errOut := editWith(t, func(e *editing) {
		if html := e.page(); !strings.Contains(html, `"skipped":[{`) {
			t.Errorf("the page does not name what was skipped: %s", html)
		}
	}, "--no-browser", p); code != 0 {
		t.Error(errOut)
	}
}

// TestEditOpensTheBrowser: edit opens its address in the browser, and says so when it cannot (FR-150).
func TestEditOpensTheBrowser(t *testing.T) {
	e, p, _ := editProject(t)
	seen := filepath.Join(e.dir, "seen")
	written := func() bool { b, err := os.ReadFile(seen); return err == nil && len(b) > 0 }
	const note = "note: could not open the browser"
	_, errOut := editWith(t, func(e *editing) {
		until(func() bool { return strings.Contains(e.log.String(), note) })
	}, p)
	if !strings.Contains(errOut, note) {
		t.Errorf("without a browser: %s", errOut)
	}
	for _, name := range []string{"xdg-open", "open"} {
		writeFile(t, filepath.Join(e.dir, "tools", name), "#!/bin/sh\necho \"$1\" > "+seen+"\n", 0o755)
	}
	if editWith(t, func(*editing) { time.Sleep(200 * time.Millisecond) }, "--no-browser", p); written() {
		t.Error("--no-browser opened the browser")
	}
	addr := ""
	_, errOut = editWith(t, func(e *editing) { addr = e.addr.String(); until(written) }, p)
	if got := strings.TrimSpace(read(t, seen)); got != addr || strings.Contains(errOut, note) {
		t.Errorf("opened %q, want %q: %s", got, addr, errOut)
	}
}

// TestEditHelp: edit --help names its options and exit codes (FR-150, FR-077).
func TestEditHelp(t *testing.T) {
	mustName(t, helpOf(t, "edit", "--help"), "edit --help", "Usage: depviewer edit", "--rules", "--baseline", "--port", "--no-browser",
		"--cp", "--classes", "--no-tests", "--exclude", "--title", "Ctrl+C", "Exit codes", "0 ", "2 ")
	mustName(t, helpOf(t, "--help"), "--help", "depviewer edit", "edit --help")
}
