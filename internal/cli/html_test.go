package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTML(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "A.java")
	chdir(t, e.dir)
	code, _, errOut := scanWith(p)
	if code != 0 {
		t.Fatal(errOut)
	}
	html := read(t, filepath.Join(e.dir, "deps.html"))
	if !strings.HasPrefix(html, `<script>const D = {"format":1,"title":"shop",`) || strings.Contains(html, "DEPS_DATA") || strings.Count(html, `"title":"shop"`) != 2 {
		t.Errorf("html = %s", html)
	}
	if !strings.Contains(errOut, "-> "+filepath.Join(e.dir, "deps.html")+"\n") {
		t.Errorf("log = %s", errOut)
	}
	tpl := filepath.Join(e.dir, "t.html")
	writeFile(t, tpl, "no marker", 0o644)
	// A template without a marker fails the scan; a file that does not exist is an invalid argument (FR-078).
	for args, want := range map[string]string{
		"--template " + tpl:                   "1 depviewer: template has no data marker: " + tpl + "\n",
		"--template " + e.dir + "//none.html": "2 depviewer: --template " + e.dir + "//none.html: no such file\n",
		"--rules v.json":                      "2 depviewer: --rules v.json: no such file\n",
	} {
		code, _, errOut := scanWith(append(strings.Fields(args), "-o", "x.html", p)...)
		if got := fmt.Sprint(code, " ", errOut[strings.LastIndex(strings.TrimSuffix(errOut, "\n"), "\n")+1:]); got != want {
			t.Errorf("%s: %q, want %q", args, got, want)
		}
	}
	if code, _, errOut := scanWith("--rules", "v.json", "-o", "x.json", p); code != 2 {
		t.Errorf("a --rules that does not exist, with .json: %d %s", code, errOut)
	}
}

func TestViews(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	// A file without patterns or rules is embedded like any other (FR-157).
	raw := "{\n  \"views\": [ { \"id\": \"v\", \"name\": \"V\", \"groups\": [], \"assign\": {} } ]\n}\n"
	writeFile(t, filepath.Join(e.dir, "raw.json"), raw, 0o644)
	out := filepath.Join(e.dir, "raw.html")
	if code, _, errOut := scanWith("--rules", filepath.Join(e.dir, "raw.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	html := read(t, out)
	if !strings.Contains(html, `const V = {`) || !strings.Contains(html, `"views":[{"id":"v","name":"V","groups":[],"assign":{}}]`) ||
		strings.Contains(html, "DEPS_VIEWS") {
		t.Errorf("views without patterns not embedded: %s", html)
	}
	// Patterns are resolved against the model and embedded as matched (FR-073, FR-041).
	arch := `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:a"]}], "assign": {}}]}`
	writeFile(t, filepath.Join(e.dir, "arch.json"), arch, 0o644)
	out = filepath.Join(e.dir, "arch.html")
	if code, _, errOut := scanWith("--rules", filepath.Join(e.dir, "arch.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	if html = read(t, out); !strings.Contains(html, `"matched":{"P:shop:a":"g"}`) {
		t.Errorf("resolved views missing: %s", html)
	}
	// An invalid architecture file: exit 2, with a message that names the file and the reason (FR-157).
	writeFile(t, filepath.Join(e.dir, "v2.json"), `{"version": 2, "views": []}`, 0o644)
	code, _, errOut := scanWith("--rules", filepath.Join(e.dir, "v2.json"), "-o", filepath.Join(e.dir, "x.html"), p)
	want := "depviewer: " + filepath.Join(e.dir, "v2.json") + ": version 2 is not supported (this depviewer reads version 1)\n"
	if code != 2 || !strings.HasSuffix(errOut, want) {
		t.Errorf("v2: %d %q, want suffix %q", code, errOut, want)
	}
	// A .json output holds the model only.
	if code, _, errOut := scanWith("--rules", filepath.Join(e.dir, "raw.json"), "-o", filepath.Join(e.dir, "x.json"), p); code != 0 {
		t.Errorf("--rules with .json: %d %s", code, errOut)
	}
}

// TestViewsNamesTheFile: a message names the --rules file as the user gave it.
func TestViewsNamesTheFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	writeFile(t, filepath.Join(e.dir, "v2.json"), `{"version": 2, "views": []}`, 0o644)
	code, _, errOut := scanWith("--rules", e.dir+"//v2.json", "-o", filepath.Join(e.dir, "x.html"), p)
	want := "depviewer: " + e.dir + "//v2.json: version 2 is not supported (this depviewer reads version 1)\n"
	if code != 2 || !strings.HasSuffix(errOut, want) {
		t.Errorf("%d %q, want suffix %q", code, errOut, want)
	}
	// An empty name is a name too, not a missing --rules.
	code, _, errOut = scanWith("--rules", "", "-o", filepath.Join(e.dir, "x.html"), p)
	if want := "depviewer: --rules : no such file\n"; code != 2 || errOut != want {
		t.Errorf("--rules \"\": %d %q, want suffix %q", code, errOut, want)
	}
}

// TestViewsCannotCloseTheScript: the names in an embedded file cannot end the viewer's script
// element, whatever its names hold.
func TestViewsCannotCloseTheScript(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	writeFile(t, filepath.Join(e.dir, "x.json"), `{"views": [{"id": "v", "name": "</script><img src=x>", "groups": [], "assign": {}}]}`, 0o644)
	out := filepath.Join(e.dir, "x.html")
	if code, _, errOut := scanWith("--rules", filepath.Join(e.dir, "x.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	if html := read(t, out); strings.Count(html, "</script>") != 1 || !strings.Contains(html, `\u003cimg src=x\u003e`) {
		t.Errorf("views can close the script element: %s", html)
	}
}
