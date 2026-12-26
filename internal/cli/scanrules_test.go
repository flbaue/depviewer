package cli

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The architecture on every scan (spec/wiki/functional-requirements/FR-157-show-the-architecture-on-every-scan.md).

const viewsTemplate = `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`

// aGroup has a rule that every element of the scan breaks: its group selects nothing.
const aGroup = `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:nothing.here"]}], "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}`

// embeddedViews is what a viewer written with viewsTemplate got as its views.
func embeddedViews(t *testing.T, file string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)const V = (.*);</script>`).FindStringSubmatch(read(t, file))
	if m == nil {
		t.Fatalf("%s has no views", file)
	}
	return m[1]
}

func rulesEnv(t *testing.T) (e *env, project string) {
	e = newEnv(t)
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), viewsTemplate, 0o644)
	return e, e.project(t, "shop", "src/main/java/A.java")
}

// TestScanShowsTheArchitecture: a scan finds architecture.json in the first folder, embeds what check --out
// embeds, and exits 0 although a rule is broken. --rules names another file.
func TestScanShowsTheArchitecture(t *testing.T) {
	e, p := rulesEnv(t)
	other := e.project(t, "other", "src/main/java/B.java")
	writeFile(t, filepath.Join(p, "architecture.json"), aGroup, 0o644)
	writeFile(t, filepath.Join(other, "architecture.json"), `{"version": 2}`, 0o644) // not in the first folder: not read
	scanned, checked := filepath.Join(e.dir, "scan.html"), filepath.Join(e.dir, "check.html")
	code, _, errOut := scanWith("-o", scanned, p, other)
	if code != 0 || strings.Contains(errOut, "depviewer edit") {
		t.Fatalf("scan: %d %s", code, errOut)
	}
	if code, _, errOut := scanWith("check", "--allow-incomplete", "--out", checked, p, other); code != 1 {
		t.Fatalf("check: %d %s", code, errOut)
	}
	got, want := embeddedViews(t, scanned), embeddedViews(t, checked)
	if got != want || !strings.Contains(got, `"violations":[{"rule":"all"`) {
		t.Errorf("the scan embeds\n%s\ncheck --out\n%s", got, want)
	}
	r := filepath.Join(e.dir, "mine.json")
	writeFile(t, r, `{"views": [{"id": "mine", "groups": []}]}`, 0o644)
	if code, _, errOut := scanWith("--rules", r, "-o", scanned, p); code != 0 || strings.Contains(errOut, "depviewer edit") {
		t.Fatalf("--rules: %d %s", code, errOut)
	}
	if got := embeddedViews(t, scanned); got != `{"views":[{"id":"mine","groups":[]}]}` {
		t.Errorf("--rules embeds %s", got)
	}
}

// TestScanTakesResultsFromTheScanOnly: what the core resolves never comes from the file, as in check --out.
func TestScanTakesResultsFromTheScanOnly(t *testing.T) {
	e, p := rulesEnv(t)
	writeFile(t, filepath.Join(p, "architecture.json"), `{"views": [{"id": "v", "groups": [], "violations": [{"rule": "forged"}], "matched": {"P:shop:a": "g"}}]}`, 0o644)
	out := filepath.Join(e.dir, "o.html")
	if code, _, errOut := scanWith("-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	if got := embeddedViews(t, out); got != `{"views":[{"id":"v","groups":[]}]}` {
		t.Errorf("embedded %s", got)
	}
}

// TestScanWithoutArchitecture: the viewer has no views, and one hint names depviewer edit. A model, check and
// query have no use for the hint.
func TestScanWithoutArchitecture(t *testing.T) {
	e, p := rulesEnv(t)
	out := filepath.Join(e.dir, "o.html")
	code, _, errOut := scanWith("-o", out, p)
	want := "note: no architecture.json in " + p + ", so the viewer shows no groups or rules; try some with: depviewer edit " + p + "\n"
	if code != 0 || strings.Count(errOut, "depviewer edit") != 1 || !strings.HasSuffix(errOut, want) {
		t.Errorf("%d %q, want suffix %q", code, errOut, want)
	}
	if got := embeddedViews(t, out); got != "/*DEPS_VIEWS*/null" {
		t.Errorf("embedded %s", got)
	}
	r := writeArch(t, aGroup)
	for _, args := range [][]string{{"-o", filepath.Join(e.dir, "o.json"), p}, {"query", "cycles", p}, {"check", "--rules", r, "--out", out, p}} {
		if _, _, errOut := scanWith(args...); strings.Contains(errOut, "depviewer edit") {
			t.Errorf("%v: %q", args, errOut)
		}
	}
}

// TestScanHintInOneLine: the folder's name can have a line break.
func TestScanHintInOneLine(t *testing.T) {
	e, _ := rulesEnv(t)
	p := e.project(t, "a\n::error::x", "src/main/java/A.java")
	if _, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.html"), p); strings.Contains(errOut, "\n::error::") || !strings.Contains(errOut, "depviewer edit") {
		t.Errorf("%q", errOut)
	}
}

// TestScanInvalidArchitecture: an invalid file ends the scan before it starts with exit 2 and the message of
// check, for the viewer and the model, found or named, and nothing is written.
func TestScanInvalidArchitecture(t *testing.T) {
	for _, text := range []string{`{"views": `, `not json`, `{"version": 2, "views": []}`, `{"exclude": ["a//b"]}`, `{"views": [{"id": "v", "rules": [{"id": "r"}]}]}`} {
		e, p := rulesEnv(t)
		f := filepath.Join(p, "architecture.json")
		writeFile(t, f, text, 0o644)
		_, _, checked := scanWith("check", p)
		want := "depviewer: " + strings.TrimPrefix(checked, "depviewer check: ")
		for _, name := range []string{"o.html", "o.json"} {
			out := filepath.Join(e.dir, name)
			for _, args := range [][]string{{"-o", out, p}, {"--rules", f, "-o", out, p}} {
				code, _, errOut := scanWith(args...)
				if code != 2 || errOut != want || !strings.Contains(errOut, f) || exists(out) {
					t.Errorf("%s %v: %d %q, want %q", text, args, code, errOut, want)
				}
			}
		}
	}
}

// TestViewsIsGone: scripts written for an earlier version learn what replaced --views.
func TestViewsIsGone(t *testing.T) {
	e, p := rulesEnv(t)
	chdir(t, e.dir)
	for _, args := range [][]string{{"--views", "x.json", p}, {p, "--views"}, {"--views", "x.json", "-o", "o.json", p}} {
		code, _, errOut := scanWith(args...)
		if want := "depviewer: --views is gone: use --rules <file>\n"; code != 2 || errOut != want || exists("deps.html") {
			t.Errorf("%v: %d %q, want %q", args, code, errOut, want)
		}
	}
}
