package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The files in testdata/check: a model with the structure of test/fixture's (the miniModel of
// internal/arch), an architecture file with three rules, and what the former Java core's check wrote for
// them (report.*), with the baseline of baselined.json (report-baselined.*) and after
// --update-baseline from ["other|x|y", "layers|layering|gone"] (baseline-updated.json), and for a
// model whose file nodes have no path, its rules and the two reports (nopath-*)
// (spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md).
func testdata(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("testdata", "check", name)
}

// kotlinLimit is in every text report of the test model, which has Kotlin code (FR-145).
const kotlinLimit = "gap  not recorded  kotlin: operator and infix calls that no compiled class shows\n"

const baselinedJSON = `["other|x|y", "layers|layering|gone", "layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)"]`

// checkWith runs check on the test model with the test rules and the given arguments.
func checkWith(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	return scanWith(append([]string{"check", "--model", testdata(t, "model.json"), "--rules", testdata(t, "rules.json")}, args...)...)
}

func wantRun(t *testing.T, what string, code int, out string, wantCode int, wantOut string) {
	t.Helper()
	if code != wantCode || out != wantOut {
		t.Errorf("%s: exit %d, want %d; output\n%s\nwant\n%s", what, code, wantCode, out, wantOut)
	}
}

// TestCheckReports: the text and JSON reports of the former Java core, byte for byte (FR-037, FR-038).
func TestCheckReports(t *testing.T) {
	code, out, _ := checkWith(t)
	wantRun(t, "text", code, out, 1, read(t, testdata(t, "report.txt")))
	code, out, errOut := checkWith(t, "--format", "json")
	wantRun(t, "json", code, out, 1, read(t, testdata(t, "report.json")))
	if errOut != "" {
		t.Errorf("json: stderr %q", errOut)
	}
	code, out, _ = scanWith("--template", "v.html", "check", "--model", testdata(t, "model.json"), "--rules", testdata(t, "rules.json"))
	wantRun(t, "after --template", code, out, 1, read(t, testdata(t, "report.txt")))
	for _, failOn := range []string{"never", "error", "warning"} {
		want := map[string]int{"never": 0, "error": 1, "warning": 1}[failOn]
		if code, _, _ := checkWith(t, "--fail-on", failOn); code != want {
			t.Errorf("--fail-on %s: exit %d, want %d", failOn, code, want)
		}
	}
}

// TestCheckBaseline: baselined violations, resolved entries and --update-baseline (FR-039).
func TestCheckBaseline(t *testing.T) {
	dir := t.TempDir()
	b := filepath.Join(dir, "b.json")
	writeFile(t, b, baselinedJSON, 0o644)
	code, out, _ := checkWith(t, "--baseline", b)
	wantRun(t, "baselined text", code, out, 1, read(t, testdata(t, "report-baselined.txt")))
	code, out, _ = checkWith(t, "--baseline", b, "--format", "json")
	wantRun(t, "baselined json", code, out, 1, read(t, testdata(t, "report-baselined.json")))

	writeFile(t, b, `["other|x|y", "layers|layering|gone"]`, 0o644)
	code, out, _ = checkWith(t, "--baseline", b, "--update-baseline")
	wantRun(t, "update", code, out, 0, "wrote 5 fingerprints to "+b+" (kept 1 of other views)\n")
	if got := read(t, b); got != read(t, testdata(t, "baseline-updated.json")) {
		t.Errorf("updated baseline:\n%s", got)
	}
	code, out, _ = checkWith(t, "--baseline", b)
	if code != 0 || !strings.HasSuffix(out, "errors: 0, warnings: 0, baselined: 5, resolved: 0, overlaps: 0\n") {
		t.Errorf("all baselined: exit %d\n%s", code, out)
	}
	// --update-baseline creates the file; the JSON report sends its message to stderr.
	nb := filepath.Join(dir, "new.json")
	code, out, errOut := checkWith(t, "--baseline", nb, "--update-baseline", "--format", "json")
	wantRun(t, "update a new file", code, out, 0, "")
	if errOut != "wrote 5 fingerprints to "+nb+"\n" {
		t.Errorf("update a new file: stderr %q", errOut)
	}
	// Without violations, the baseline is an empty array.
	nb = filepath.Join(dir, "empty.json")
	rules := filepath.Join(dir, "rules.json")
	writeFile(t, rules, `{"views": [{"id": "v", "groups": [{"id": "g"}], "rules": [{"id": "r", "kind": "forbid", "from": "g", "to": "g"}]}]}`, 0o644)
	if code, _, _ := scanWith("check", "--model", testdata(t, "model.json"), "--rules", rules, "--baseline", nb, "--update-baseline"); code != 0 || read(t, nb) != "[]\n" {
		t.Errorf("empty baseline: exit %d %q", code, read(t, nb))
	}
}

// TestCheckBadBaseline: a baseline that cannot be used is invalid input.
func TestCheckBadBaseline(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		`{"a": 1}`:   "a baseline is a JSON array of fingerprints",
		`["a", 1]`:   "a baseline is a JSON array of fingerprints",
		`[`:          "b.json: ",
		"[\"\xff\"]": "cannot read (not UTF-8)",
	}
	b := filepath.Join(dir, "b.json")
	for content, want := range cases {
		writeFile(t, b, content, 0o644)
		code, out, errOut := checkWith(t, "--baseline", b)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer check: "+b) || !strings.Contains(errOut, want) {
			t.Errorf("%q: exit %d %q %q", content, code, out, errOut)
		}
	}
	code, _, errOut := checkWith(t, "--baseline", filepath.Join(dir, "none.json"))
	if code != 2 || !strings.Contains(errOut, "none.json: cannot read (") {
		t.Errorf("missing baseline: %d %q", code, errOut)
	}
}

// TestCheckArguments: invalid arguments exit 2 with a message (FR-036).
func TestCheckArguments(t *testing.T) {
	m := testdata(t, "model.json")
	r := testdata(t, "rules.json")
	noArch := t.TempDir()
	cases := map[string][]string{
		"--rules needs a file":                                          {"--rules"},
		"--model needs a file":                                          {"--model"},
		"--view needs a view id":                                        {"--view"},
		"-o needs a file":                                               {"-o"},
		"--baseline needs a file":                                       {"--baseline"},
		"--fail-on needs error, warning or never":                       {"--fail-on"},
		"--cp needs a value":                                            {"--cp"},
		"unknown option --nope":                                         {"--rules", r, "--nope", "x"},
		"--fail-on must be error, warning or never":                     {"--rules", r, "--fail-on", "all", "--model", m},
		"--update-baseline needs --baseline <file>":                     {"--rules", r, "--update-baseline", "--model", m},
		"check takes either project directories or --model, not both":   {"--rules", r, "--model", m, "x"},
		"--title only applies when check scans project directories":     {"--rules", r, "--model", m, "--title", "t", "--cp", "c"},
		"--no-tests only applies when check scans project directories":  {"--rules", r, "--model", m, "--no-tests", "--title", "t"},
		"--classpath only applies when check scans project directories": {"--rules", r, "--model", m, "--classpath", "c"},
		"--classes only applies when check scans project directories":   {"--rules", r, "--model", m, "--classes"},
		"check --model needs --rules":                                   {"--model", m},
		`no view "nope" in ` + r:                                        {"--rules", r, "--view", "nope", "--model", m},
		"no architecture.json in " + noArch + " (pass --rules <file>)":  {"--no-tests", noArch},
		"version 2 is not supported":                                    {"--rules", writeArch(t, `{"version": 2, "views": []}`), "--model", m},
		"no architecture.json in . (pass --rules <file>)":               {},
		"no architecture.json in nosuch/.. (pass --rules <file>)":       {"nosuch/.."},
	}
	for want, args := range cases {
		code, out, errOut := scanWith(append([]string{"check"}, args...)...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer check: ") || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d %q %q, want %q", args, code, out, errOut, want)
		}
	}
}

func writeArch(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "arch.json")
	writeFile(t, p, content, 0o644)
	return p
}

// TestCheckBrokenModel: a model check cannot use is invalid input, not a failing check (FR-036).
func TestCheckBrokenModel(t *testing.T) {
	r := testdata(t, "rules.json")
	cases := map[string]string{
		`{"nodes":[{"n":"x"}],"edges":[]}`:                       `not a depviewer model (node 0 needs "n" and "k")`,
		`{"nodes":[{"n":"x","k":"module"}],"edges":[[0,5,0,1]]}`: "not a depviewer model (edge 0 names a node that does not exist)",
		`[1]`:              "not a depviewer model (expected a JSON object)",
		`{"nodes":`:        "model.json: ",
		"{\"n\":\"\xff\"}": "cannot read (not UTF-8)",
	}
	for content, want := range cases {
		m := filepath.Join(t.TempDir(), "model.json")
		writeFile(t, m, content, 0o644)
		code, out, errOut := scanWith("check", "--rules", r, "--model", m)
		if code != 2 || out != "" || !strings.Contains(errOut, m+": ") || !strings.Contains(errOut, want) {
			t.Errorf("%s: exit %d %q %q", content, code, out, errOut)
		}
	}
	code, _, errOut := scanWith("check", "--rules", r, "--model", filepath.Join(t.TempDir(), "none.json"))
	if code != 2 || !strings.Contains(errOut, "cannot read (") {
		t.Errorf("missing model: %d %q", code, errOut)
	}
}

// TestCheckNoRules: a file without rules and patterns in the views checked reports nothing and passes.
func TestCheckNoRules(t *testing.T) {
	r := writeArch(t, `{"views": [{"id": "v", "groups": []}]}`)
	code, out, _ := scanWith("check", "--rules", r, "--model", "no-model-needed.json")
	wantRun(t, "text", code, out, 0, "no rules in "+r+"\n")
	empty := writeArch(t, `{"views": [{"id": "v", "groups": [], "rules": []}]}`)
	code, out, _ = scanWith("check", "--rules", empty, "--model", "no-model-needed.json")
	wantRun(t, "empty rules", code, out, 0, "no rules in "+empty+"\n")
	code, out, _ = scanWith("check", "--rules", r, "--model", "no-model-needed.json", "--format", "json")
	wantRun(t, "json", code, out, 0, `{"format":1,"model":{"title":null,"generated":null,"analysis":null},"summary":{"error":0,"warning":0,"baselined":0,"resolved":0,"overlaps":0},"gaps":null,"violations":[],"resolved":[]}`+"\n")
}

// TestCheckOverlaps: overlaps go to stdout with the text report and to stderr with JSON, and
// --view checks only that view. A view with patterns and no rules is resolved but not checked.
func TestCheckOverlaps(t *testing.T) {
	r := writeArch(t, `{"views": [{"id": "v", "groups": [{"id": "a", "match": ["package:com.example.**"]}, {"id": "b", "match": ["package:com.example.domain"]}],
	  "rules": [{"id": "w", "kind": "forbid", "from": "b", "to": "a", "severity": "warning"}]},
	  {"id": "p", "groups": [{"id": "x", "match": ["path:**/Order.java"]}, {"id": "y", "match": ["type:**Order"]}]}]}`)
	m := testdata(t, "model.json")
	overlapV := "warning  overlap  P:fixture:com.example.domain  selected by a and b, goes to a (view v)\n"
	overlapP := "warning  overlap  T:fixture:com.example.domain.Order  selected by y and by x through F:fixture:src/main/java/com/example/domain/Order.java, goes to y (view p)\n"
	code, out, _ := scanWith("check", "--rules", r, "--model", m)
	wantRun(t, "text", code, out, 0, overlapV+overlapP+kotlinLimit+"errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 2\n")
	code, out, errOut := scanWith("check", "--rules", r, "--model", m, "--format", "json", "--view", "p")
	if code != 0 || errOut != overlapP || !strings.Contains(out, `"overlaps":1}`) {
		t.Errorf("json --view p: %d %q %q", code, out, errOut)
	}
	code, out, _ = scanWith("check", "--rules", r, "--model", m, "--view", "p")
	wantRun(t, "--view p", code, out, 0, overlapP+"no rules in "+r+"\n"+kotlinLimit+"errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 1\n")
}

// TestCheckWarnings: a warning fails only with --fail-on warning.
func TestCheckWarnings(t *testing.T) {
	r := writeArch(t, `{"views": [{"id": "v", "groups": [{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}],
	  "rules": [{"id": "up", "kind": "layers", "order": ["svc", "dom"], "severity": "warning"}]}]}`)
	m := testdata(t, "model.json")
	code, out, _ := scanWith("check", "--rules", r, "--model", m)
	wantRun(t, "warning", code, out, 0, "src/main/java/com/example/domain/Order.java:25  warning  up  dom -> svc\n"+
		"    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)\n"+
		kotlinLimit+"errors: 0, warnings: 1, baselined: 0, resolved: 0, overlaps: 0\n")
	if code, _, _ := scanWith("check", "--rules", r, "--model", m, "--fail-on", "warning"); code != 1 {
		t.Errorf("--fail-on warning: exit %d", code)
	}
}

// TestCheckOut: --out writes the viewer with the model and the resolved views (FR-040).
func TestCheckOut(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), "<script>D = /*DEPS_DATA*/null; V = /*DEPS_VIEWS*/null;</script>", 0o644)
	html := filepath.Join(e.dir, "check.html")
	code, _, _ := checkWith(t, "--out", html)
	got := read(t, html)
	if code != 1 || !strings.Contains(got, `"violations":[{"rule":"layering"`) || !strings.Contains(got, `"matched":{`) ||
		!strings.Contains(got, `"title":"fixture"`) || strings.Contains(got, "DEPS_") {
		t.Errorf("--out: exit %d\n%s", code, got)
	}
}

// TestCheckOutOptions: --out without rules, after --template, unwritable, and without a home.
func TestCheckOutOptions(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), "<script>D = /*DEPS_DATA*/null; V = /*DEPS_VIEWS*/null;</script>", 0o644)
	// Without violations or patterns, --out still writes the viewer.
	r := writeArch(t, `{"views": [{"id": "v", "groups": []}]}`)
	other := filepath.Join(e.dir, "plain.html")
	if code, _, errOut := scanWith("check", "--rules", r, "--model", testdata(t, "model.json"), "-o", other); code != 0 || !strings.Contains(read(t, other), `"views":[{"id":"v","groups":[]}]`) {
		t.Errorf("-o without rules: exit %d %q", code, errOut)
	}
	// --template before check wins over the home.
	tpl := filepath.Join(e.dir, "t.html")
	writeFile(t, tpl, "T /*DEPS_DATA*/null /*DEPS_VIEWS*/null", 0o644)
	if code, _, _ := scanWith("--template", tpl, "check", "--rules", r, "--model", testdata(t, "model.json"), "-o", other); code != 0 || !strings.HasPrefix(read(t, other), "T {") {
		t.Errorf("--template: exit %d %q", code, read(t, other))
	}
	if code, _, errOut := checkWith(t, "--out", filepath.Join(e.dir, "no", "such", "x.html")); code != 2 || !strings.Contains(errOut, "cannot write (") {
		t.Errorf("unwritable --out: %d %q", code, errOut)
	}
	t.Setenv("DEPVIEWER_HOME", "")
	if code, _, errOut := checkWith(t, "--out", filepath.Join(e.dir, "check.html")); code != 2 || !strings.Contains(errOut, "DEPVIEWER_HOME") {
		t.Errorf("no home: %d %q", code, errOut)
	}
}

// scanOptionsReached: --cp lib and --classes reached the scan's request.
func scanOptionsReached(req string) bool {
	return strings.Contains(req, `"classpath":"lib"`) && strings.Contains(req, `"classes":true`)
}

// TestCheckScan: without --model, check scans the project directories with the scan options and
// reads architecture.json in the first one; a failed scan is invalid input (FR-035, FR-036).
func TestCheckScan(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/A.java")
	writeFile(t, filepath.Join(p, "architecture.json"), `{"views": [{"id": "v", "groups": [], "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}`, 0o644)
	code, out, errOut := scanWith("check", "--title", "T", "--cp", "lib", "--classes", p)
	wantRun(t, "scan", code, out, 1, "src/main/java/A.java  error  all  module p is in no group\n"+
		"gap  empty  p (jvm): every file was left out, the messages of the scan say why\ngap  errors  jvm: 1 (other-errors)\n"+
		"errors: 1, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n")
	if !strings.Contains(errOut, "Scanning 1 Java and 0 Kotlin files") {
		t.Errorf("scan log: %q", errOut)
	}
	req := read(t, filepath.Join(e.dir, "request-java.json"))
	if !scanOptionsReached(req) {
		t.Errorf("--cp or --classes did not reach the scan: %s %s", req, errOut)
	}
	code, out, _ = scanWith("check", "--format", "json", p)
	if code != 1 || !strings.Contains(out, `"title":"p"`) {
		t.Errorf("scan json: %d %s", code, out)
	}
	tmp, _ := filepath.Glob(filepath.Join(os.TempDir(), "depviewer-check*.json"))
	for _, f := range tmp {
		if info, err := os.Stat(f); err == nil && info.ModTime().After(time.Now().Add(-time.Minute)) {
			t.Errorf("temporary model left: %s", f)
		}
	}
	empty := e.project(t, "empty", "README.md")
	writeFile(t, filepath.Join(empty, "architecture.json"), `{"views": [{"id": "v", "groups": [], "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}`, 0o644)
	code, _, errOut = scanWith("check", empty)
	if code != 2 || !strings.Contains(errOut, "depviewer check: no source files found") {
		t.Errorf("failed scan: %d %q", code, errOut)
	}
}

// TestCheckReviewCases: input on which the former Java core's results were not matched at first.
func TestCheckReviewCases(t *testing.T) {
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.json")
	writeFile(t, broken, "{broken", 0o644)
	// --view picks a view without rules or patterns: another view's patterns need no model.
	two := writeArch(t, `{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:**"]}]}, {"id": "b", "groups": []}]}`)
	code, out, errOut := scanWith("check", "--rules", two, "--model", broken, "--view", "b")
	if code != 0 || out != "no rules in "+two+"\n" {
		t.Errorf("--view b with a broken model: %d %q %q", code, out, errOut)
	}
}

// TestCheckEntryWithoutPipe: a baseline entry without "|" belongs to no view: it is kept, never resolved.
func TestCheckEntryWithoutPipe(t *testing.T) {
	b := filepath.Join(t.TempDir(), "b.json")
	writeFile(t, b, `["layers"]`, 0o644)
	code, out, _ := checkWith(t, "--baseline", b, "--format", "json")
	if code != 1 || !strings.Contains(out, `"resolved":0`) || !strings.HasSuffix(out, `"resolved":[]}`+"\n") {
		t.Errorf("entry without |: %d %s", code, out)
	}
	code, out, _ = checkWith(t, "--baseline", b, "--update-baseline")
	if code != 0 || out != "wrote 5 fingerprints to "+b+" (kept 1 of other views)\n" || !strings.Contains(read(t, b), `"layers"`) {
		t.Errorf("update with an entry without |: %d %q %s", code, out, read(t, b))
	}
}

// TestCheckEmptyValues: an empty value is a file that cannot be used, not a missing option, and
// --view "" names no view without a string id.
func TestCheckEmptyValues(t *testing.T) {
	m, r := testdata(t, "model.json"), testdata(t, "rules.json")
	for _, args := range [][]string{{"--rules", r, "--model", m, "--baseline", ""}, {"--rules", r, "--model", m, "--out", ""},
		{"--rules", r, "--model", ""}, {"--rules", "", "--model", m}, {"--rules", r, "--model", m, "--baseline", "", "--update-baseline"}} {
		if code, _, errOut := scanWith(append([]string{"check"}, args...)...); code != 2 {
			t.Errorf("%q: exit %d %q", args, code, errOut)
		}
	}
	if code, _, errOut := scanWith("check", "--model", "", "x"); code != 2 || !strings.Contains(errOut, "not both") {
		t.Errorf("--model \"\" with a directory: %d %q", code, errOut)
	}
	// --view "" names no view without a string id.
	noID := writeArch(t, `{"views": [{"name": "N", "groups": []}, {"id": 5, "groups": []}]}`)
	if code, _, errOut := scanWith("check", "--rules", noID, "--model", m, "--view", ""); code != 2 || !strings.Contains(errOut, `no view "" in`) {
		t.Errorf(`--view "": %d %q`, code, errOut)
	}
}

// TestCheckFileWithoutPath: a file node without "path" is named by its name, as in the former Java core,
// whose reports for it are in testdata/check/nopath-*.
func TestCheckFileWithoutPath(t *testing.T) {
	args := []string{"check", "--allow-incomplete", "--model", testdata(t, "nopath-model.json"), "--rules", testdata(t, "nopath-rules.json")}
	code, out, _ := scanWith(args...)
	wantRun(t, "text", code, out, 1, read(t, testdata(t, "nopath-report.txt")))
	code, out, _ = scanWith(append(args, "--format", "json")...)
	wantRun(t, "json", code, out, 1, read(t, testdata(t, "nopath-report.json")))
}

// TestCheckGoResults pins the Go core's results that FR-074 lists where the former Java core's differed.
func TestCheckGoResults(t *testing.T) {
	m := testdata(t, "model.json")
	// The groups of a checked view with the id "null", beside a view without an id.
	r := writeArch(t, `{"views": [{"id": "null", "groups": [{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}],
	  "rules": [{"id": "layering", "kind": "layers", "order": ["svc", "dom"]}]}, {"groups": [{"id": "zz", "match": ["package:com.example.**"]}]}]}`)
	if code, out, _ := scanWith("check", "--rules", r, "--model", m); code != 1 || !strings.Contains(out, "  error  layering  dom -> svc\n") {
		t.Errorf(`view "null": %d %s`, code, out)
	}
	// Text in the order of its UTF-8 bytes: U+FF21 before U+1D49C, which UTF-16 puts first.
	view := `"groups": [{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}], "rules": [{"id": "x", "kind": "layers", "order": ["svc", "dom"]}]`
	r = writeArch(t, `{"views": [{"id": "𝒜", `+view+`}, {"id": "Ａ", `+view+`}]}`)
	b := filepath.Join(t.TempDir(), "b.json")
	writeFile(t, b, `["𝒜|x|gone", "Ａ|x|gone"]`, 0o644)
	code, out, _ := scanWith("check", "--rules", r, "--model", m, "--baseline", b)
	if code != 1 || !strings.Contains(out, "resolved  Ａ|x|gone\nresolved  𝒜|x|gone\n") {
		t.Errorf("resolved order: %d %s", code, out)
	}
	if code, _, _ := scanWith("check", "--rules", r, "--model", m, "--baseline", b, "--update-baseline"); code != 0 ||
		!strings.Contains(read(t, b), `"Ａ|x|`) || strings.Index(read(t, b), `"Ａ|x|`) > strings.Index(read(t, b), `"𝒜|x|`) {
		t.Errorf("baseline order: %d %s", code, read(t, b))
	}
	// A report that cannot be written is exit 2.
	if code := Main([]string{"check", "--model", m, "--rules", testdata(t, "rules.json")}, failingWriter{}, &strings.Builder{}); code != 2 {
		t.Errorf("failed write: exit %d", code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

// TestCheckOutBaseline: --out marks the violations the baseline accepts, and only those (FR-143).
func TestCheckOutBaseline(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.home, "viewer", "10-page.html"), "<script>D = /*DEPS_DATA*/null; V = /*DEPS_VIEWS*/null;</script>", 0o644)
	html, baseline := filepath.Join(e.dir, "check.html"), filepath.Join(e.dir, "baseline.json")
	marks := func(want bool, args ...string) {
		t.Helper()
		checkWith(t, append([]string{"--out", html}, args...)...)
		got := read(t, html)
		if all, marked := strings.Count(got, `"exact":true,"kind"`), strings.Count(got, `"kind":"layers","baselined":true`)+strings.Count(got, `"kind":"no-cycles","baselined":true`)+strings.Count(got, `"kind":"no-ungrouped","baselined":true`); all == 0 || want != (marked == all) || !want && marked != 0 {
			t.Errorf("%v: %d of %d violations are marked", args, marked, all)
		}
	}
	marks(false)
	checkWith(t, "--baseline", baseline, "--update-baseline")
	marks(true, "--baseline", baseline)
	marks(true, "--baseline", baseline, "--update-baseline")
}
