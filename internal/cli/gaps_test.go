package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// The gaps of a scan in the reports of check and in its exit code
// (spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md).

const (
	skippedDart = `{"module": "app", "language": "dart", "reason": "no supported Dart SDK found"}`
	forbidAB    = `{"views": [{"id": "v", "groups": [{"id": "g", "name": "G"}, {"id": "h", "name": "H"}],
	  "rules": [{"id": "r", "kind": "forbid", "from": "g", "to": "h"}], "assign": {"P:m:a": "g", "P:m:b": "h"}}]}`
	forbidNone = `{"views": [{"id": "v", "groups": [{"id": "g", "name": "G"}, {"id": "h", "name": "H"}],
	  "rules": [{"id": "r", "kind": "forbid", "from": "g", "to": "h"}], "assign": {"P:m:a": "g"}}]}`
)

// gapModel writes formatModel with the skipped inputs and the analysis entries.
func gapModel(t *testing.T, skipped, analysis string) string {
	t.Helper()
	m := filepath.Join(t.TempDir(), "m.json")
	writeFile(t, m, strings.Replace(formatModel, `"skipped": [], `, `"skipped": [`+skipped+`], "analysis": [`+analysis+`], `, 1), 0o644)
	return m
}

func hasAll(t *testing.T, what, got string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(got, p) {
			t.Errorf("%s: no %q in\n%s", what, p, got)
		}
	}
}

// TestSkippedInputFailsTheCheck: exit 2 with the full report, also with violations and --fail-on never;
// --allow-incomplete gives the exit code of the violations and the same gaps.
func TestSkippedInputFailsTheCheck(t *testing.T) {
	m := gapModel(t, skippedDart, "")
	broken, clean := writeArch(t, forbidAB), writeArch(t, forbidNone)
	const gap = "gap  skipped  app (dart): no supported Dart SDK found\n"
	for _, c := range []struct {
		rules string
		args  []string
		code  int
	}{
		{broken, nil, 2}, {clean, nil, 2}, {broken, []string{"--fail-on", "never"}, 2},
		{broken, []string{"--allow-incomplete"}, 1}, {clean, []string{"--allow-incomplete"}, 0},
		{broken, []string{"--require-complete"}, 2},
	} {
		code, out, errOut := scanWith(append([]string{"check", "--rules", c.rules, "--model", m}, c.args...)...)
		if code != c.code {
			t.Errorf("%v: exit %d, want %d\n%s%s", c.args, code, c.code, out, errOut)
		}
		hasAll(t, "text", out, gap+"errors: ")
		if c.rules == broken {
			hasAll(t, "text", out, "  error  r  g -> h\n")
		}
		if c.code == 2 {
			hasAll(t, "stderr", errOut, "skipped", "--allow-incomplete")
		}
	}
	code, out, _ := scanWith("check", "--rules", broken, "--model", m, "--format", "json")
	if code != 2 {
		t.Errorf("json: exit %d", code)
	}
	hasAll(t, "json", out, `"gaps":{"skipped":[{"module":"app","language":"dart","reason":"no supported Dart SDK found","causes":[]}],"empty":[],"errors":[],"limits":[],"versions":[]}`, `"summary":{"error":1,`)
	code, out, _ = scanWith("check", "--rules", broken, "--model", m, "--format", "sarif")
	if code != 2 {
		t.Errorf("sarif: exit %d", code)
	}
	hasAll(t, "sarif", out, `"invocations":[{"executionSuccessful":false,"toolExecutionNotifications":[{"descriptor":{"id":"skipped"},"level":"error","message":{"text":"skipped app (dart): no supported Dart SDK found"}}]}]`)
	if n := len(sarifResults(t, out)); n != 1 {
		t.Errorf("sarif: %d results", n)
	}
}

// TestUnknownSkippedInputs: a model without format does not say what was skipped.
func TestUnknownSkippedInputs(t *testing.T) {
	m := filepath.Join(t.TempDir(), "old.json")
	writeFile(t, m, queryModel, 0o644)
	r := writeArch(t, forbidNone)
	code, out, errOut := scanWith("check", "--rules", r, "--model", m)
	if code != 2 {
		t.Errorf("exit %d", code)
	}
	hasAll(t, "text", out, "gap  skipped  unknown: ")
	hasAll(t, "stderr", errOut, "--allow-incomplete")
	if code, out, _ = scanWith("check", "--rules", r, "--model", m, "--allow-incomplete", "--format", "json"); code != 0 {
		t.Errorf("--allow-incomplete: exit %d", code)
	}
	hasAll(t, "json", out, `"gaps":{"skipped":null,`)
	if _, out, _ = scanWith("check", "--rules", r, "--model", m, "--allow-incomplete", "--format", "sarif"); !strings.Contains(out, `"executionSuccessful":true`) {
		t.Errorf("sarif: %s", out)
	}
	hasAll(t, "sarif", out, `{"descriptor":{"id":"skipped"},"level":"error","message":{"text":"skipped unknown: `)
}

// TestErrorsFailOnlyWhenRequired: errors are listed per language, limits and empty modules too, and only
// --require-complete fails on errors, never on limits or empty modules.
func TestErrorsFailOnlyWhenRequired(t *testing.T) {
	r := writeArch(t, forbidNone)
	java := `{"language": "java", "modules": ["m"], "errors": 2}, {"language": "java", "modules": [], "errors": 3}`
	m := gapModel(t, "", java)
	code, out, _ := scanWith("check", "--rules", r, "--model", m)
	if code != 0 {
		t.Errorf("errors: exit %d", code)
	}
	hasAll(t, "text", out, "gap  errors  java: 5\n")
	if code, _, errOut := scanWith("check", "--rules", r, "--model", m, "--require-complete"); code != 2 || !strings.Contains(errOut, "java") {
		t.Errorf("--require-complete: exit %d %s", code, errOut)
	}
	m = gapModel(t, "", `{"language": "java", "modules": ["m"]}, {"language": "go", "modules": ["m", "ex.com/b"]}`)
	code, out, errOut := scanWith("check", "--rules", r, "--model", m, "--require-complete")
	if code != 0 {
		t.Errorf("limits: exit %d %s", code, errOut)
	}
	hasAll(t, "text", out, "gap  empty  m (go): ", "gap  empty  ex.com/b (go): ", "gap  not recorded  go: side-effect imports\n")
	_, out, _ = scanWith("check", "--rules", r, "--model", m, "--format", "json")
	hasAll(t, "json", out, `"empty":[{"module":"m","language":"go"},{"module":"ex.com/b","language":"go"}],"errors":[],"limits":[{"language":"go","kind":"side-effect imports"}]`)
}

// TestCompletenessOptions: the two options exclude each other.
func TestCompletenessOptions(t *testing.T) {
	code, out, errOut := scanWith("check", "--rules", writeArch(t, forbidAB), "--model", gapModel(t, "", ""), "--allow-incomplete", "--require-complete")
	if code != 2 || out != "" {
		t.Errorf("both: exit %d %s", code, out)
	}
	hasAll(t, "both", errOut, "--allow-incomplete", "--require-complete")
}

// TestIncompleteScanKeepsTheBaseline: --update-baseline leaves the file alone, else it would drop the
// entries of the code it did not see.
func TestIncompleteScanKeepsTheBaseline(t *testing.T) {
	r, b := writeArch(t, forbidAB), filepath.Join(t.TempDir(), "b.json")
	const before = `[ "v|r|x|y" ]`
	writeFile(t, b, before, 0o644)
	args := func(m string, more ...string) []string {
		return append([]string{"check", "--rules", r, "--model", m, "--baseline", b, "--update-baseline"}, more...)
	}
	m := gapModel(t, skippedDart, "")
	code, _, errOut := scanWith(args(m)...)
	if code != 2 || read(t, b) != before {
		t.Errorf("exit %d, baseline %s", code, read(t, b))
	}
	hasAll(t, "stderr", errOut, "app (dart): no supported Dart SDK found", "--allow-incomplete")
	missing := filepath.Join(t.TempDir(), "new.json")
	if code, _, _ := scanWith("check", "--rules", r, "--model", m, "--baseline", missing, "--update-baseline"); code != 2 {
		t.Errorf("new baseline: exit %d", code)
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("a new baseline was written")
	}
	if code, _, errOut := scanWith(args(m, "--allow-incomplete")...); code != 0 || !strings.Contains(read(t, b), "v|r|T:m:a.A") {
		t.Errorf("--allow-incomplete: exit %d %s, baseline %s", code, errOut, read(t, b))
	}
	writeFile(t, b, before, 0o644)
	if code, _, _ := scanWith(args(gapModel(t, "", `{"language": "java", "modules": ["m"], "errors": 2}`), "--require-complete")...); code != 2 || read(t, b) != before {
		t.Errorf("--require-complete: exit %d, baseline %s", code, read(t, b))
	}
}

// TestNothingToCheckHasNoGaps: without rules and patterns check reads no model (FR-036).
func TestNothingToCheckHasNoGaps(t *testing.T) {
	r, m := writeArch(t, `{"views": []}`), gapModel(t, skippedDart, "")
	code, out, _ := scanWith("check", "--rules", r, "--model", m, "--format", "json")
	if v, err := jsonv.Parse(out); code != 0 || err != nil || v.(*jsonv.Object).Get("gaps") != nil {
		t.Errorf("exit %d %s", code, out)
	}
	hasAll(t, "json", out, `"gaps":null`)
}

// TestMCPIncompleteCheck: an incomplete scan is a report, invalid input an error (FR-047).
func TestMCPIncompleteCheck(t *testing.T) {
	fakeCLI(t, `{"gaps":{}}`+"\n", "depviewer check: code was skipped\n", 2)
	if text, isError := resultText(t, serve(t, call("check", `{}`))[0]); isError || strings.TrimPrefix(text, untrustedWarning) != `{"gaps":{}}`+"\n" {
		t.Errorf("incomplete: %v %s", isError, text)
	}
	if text, isError := resultText(t, serve(t, call("update_baseline", `{"baseline": "b.json"}`))[0]); !isError || !strings.Contains(text, "code was skipped") {
		t.Errorf("update_baseline: %v %s", isError, text)
	}
	fakeCLI(t, "", "depviewer check: no such file\n", 2)
	if text, isError := resultText(t, serve(t, call("check", `{}`))[0]); !isError || !strings.Contains(text, "no such file") {
		t.Errorf("invalid: %v %s", isError, text)
	}
}

// TestUnusableSkippedList: a model whose list of skipped modules cannot be read does not pass as complete.
func TestUnusableSkippedList(t *testing.T) {
	for _, list := range []string{``, `"skipped": null, `, `"skipped": {}, `, `"skipped": [1], `, `"skipped": [{"module": 5}], `} {
		m := filepath.Join(t.TempDir(), "m.json")
		writeFile(t, m, strings.Replace(formatModel, `"skipped": [], `, list, 1), 0o644)
		code, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
		if code != 2 || !strings.Contains(out, "gap  skipped  unknown: ") {
			t.Errorf("%s: exit %d\n%s", list, code, out)
		}
	}
}

// TestSkippedModuleWithoutName: a package.json can have an empty name. The module is listed, and so are the others.
func TestSkippedModuleWithoutName(t *testing.T) {
	m := gapModel(t, `{"module": "", "language": "typescript", "reason": "Node.js not found"}, `+skippedDart, "")
	code, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
	if code != 2 || strings.Contains(out, "unknown") {
		t.Errorf("exit %d\n%s", code, out)
	}
	hasAll(t, "text", out, "gap  skipped  (no name) (typescript): Node.js not found\n", "gap  skipped  app (dart): ")
}

// TestErrorsWithoutALanguage: models from before FR-119 have an analysis and only the sum of the errors.
// What the entries do not account for is listed without a language.
func TestErrorsWithoutALanguage(t *testing.T) {
	for analysis, want := range map[string]string{
		`{"language": "java", "modules": ["m"]}`:              "gap  errors  unknown language: 7\n",
		`{"language": "java", "modules": ["m"], "errors": 5}`: "gap  errors  java: 5\ngap  errors  unknown language: 2\n",
		`{"language": "java", "modules": ["m"], "errors": 7}`: "gap  errors  java: 7\n",
	} {
		m := filepath.Join(t.TempDir(), "m.json")
		writeFile(t, m, strings.Replace(formatModel, `"skipped": [], `, `"skipped": [], "errors": 7, "analysis": [`+analysis+`], `, 1), 0o644)
		code, out, errOut := scanWith("check", "--rules", writeArch(t, forbidNone), "--require-complete", "--model", m)
		if code != 2 || !strings.HasPrefix(out[strings.Index(out, "gap  errors"):], want+"errors: 0") {
			t.Errorf("%s: exit %d\n%s%s", analysis, code, out, errOut)
		}
	}
}

// TestCausesInTheReports: check and query name the causes of the gaps (spec FR-148). A model of an
// earlier version names none.
func TestCausesInTheReports(t *testing.T) {
	const cause = `{"code":"java-library-missing","module":"m","message":"M.","fix":null}`
	m := gapModel(t, `{"module": "app", "language": "dart", "reason": "r", "causes": [`+cause+`, 7, {"code": 1}]}, {"module": "b", "language": "go", "reason": "r"}`,
		`{"language": "java", "modules": ["m"], "errors": 2, "causes": [`+cause+`]}, {"language": "java", "modules": ["m"], "errors": 1, "causes": [`+cause+`]}`)
	const gaps = `"gaps":{"skipped":[{"module":"app","language":"dart","reason":"r","causes":[` + cause + `]},{"module":"b","language":"go","reason":"r","causes":[]}],` +
		`"empty":[],"errors":[{"language":"java","count":3,"causes":[` + cause + `]}],"limits":[],"versions":[]}`
	_, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m, "--format", "json")
	hasAll(t, "check", out, gaps)
	for _, q := range [][]string{{"dependents", "package:b"}, {"path", "package:a", "package:b"}, {"cycles"}, {"allowed", "package:a", "package:b", "--rules", writeArch(t, forbidNone)}} {
		_, out, errOut := scanWith(append([]string{"query", "--model", m, "--format", "json"}, q...)...)
		hasAll(t, "query "+q[0]+errOut, out, gaps)
	}
	_, out, _ = scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
	hasAll(t, "text", out, "gap  skipped  app (dart): r (java-library-missing)\n", "gap  skipped  b (go): r\n", "gap  errors  java: 3 (java-library-missing)\n")
}

// TestKotlinReturnsAreALimit: with Java references to Kotlin code, calls on what it returns are not recorded.
func TestKotlinReturnsAreALimit(t *testing.T) {
	for code, want := range map[string]string{"java-kotlin-references": "gap  not recorded  java: some calls and accesses in expressions that use Kotlin code or its types\n", "other-errors": "errors: 0"} {
		m := gapModel(t, "", `{"language": "java", "modules": ["m"], "errors": 1, "causes": [{"code": "`+code+`", "module": "m", "message": "M.", "fix": null}]}`)
		_, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
		hasAll(t, code, out, want)
		if code == "other-errors" && strings.Contains(out, "not recorded") {
			t.Errorf("a limit without Kotlin references:\n%s", out)
		}
	}
}

// TestGapsInOneLine: a module's name comes from a folder, which can have a line break in it.
func TestGapsInOneLine(t *testing.T) {
	m := gapModel(t, `{"module": "s\n::error::x", "language": "java", "reason": "r"}`, `{"language": "java", "modules": ["e\r\n::error::y"], "tool": "javac"}`)
	_, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
	hasAll(t, "text", out, "gap  skipped  s ::error::x (java): r", "gap  empty  e  ::error::y (java): ")
	if strings.Contains(out, "\n::error::") {
		t.Error(out)
	}
}

// TestResolvedInOneLine: a baseline names elements, and the name of one can have a line break in it.
func TestResolvedInOneLine(t *testing.T) {
	b := filepath.Join(t.TempDir(), "b.json")
	writeFile(t, b, `["v|x|R:m\n::error::y"]`, 0o644)
	_, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", gapModel(t, "", ""), "--baseline", b)
	hasAll(t, "text", out, "resolved  v|x|R:m ::error::y\n")
}
