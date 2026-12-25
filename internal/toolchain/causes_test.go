package toolchain

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Why a scan is not complete (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md).

func dartFile(name string) discover.Module {
	return module(name, "/"+name, discover.File{Path: "lib/" + name + ".dart"})
}

// codes lists what the model says about the causes: "language module code", entries in order.
func codes(entries []any) string {
	var out []string
	for _, e := range entries {
		o := e.(*jsonv.Object)
		causes, _ := o.Get("causes").([]any)
		for _, c := range causes {
			c := c.(*jsonv.Object)
			m, _ := c.Get("module").(string)
			out = append(out, jsonv.Show(o.Get("language"))+" "+m+" "+jsonv.Show(c.Get("code")))
		}
	}
	return strings.Join(out, ", ")
}

// TestCausesOfErrors: the causes of a fragment go to the entry their errors are in, with the core's
// texts; errors without a usable cause are other-errors.
func TestCausesOfErrors(t *testing.T) {
	two := `"languages": [{"language": "java", "modules": ["a"], "errors": 2}, {"language": "kotlin", "modules": ["b"], "errors": 1}]`
	for name, c := range map[string]struct{ fragment, want string }{
		"by module":        {`"errors": 3, ` + two + `, "causes": [{"code": "java-library-missing", "language": "java", "module": "a"}, {"code": "other-errors", "language": "kotlin", "module": "b"}]`, "java a java-library-missing, kotlin b other-errors"},
		"twice":            {`"errors": 1, "causes": [{"code": "other-errors", "module": "a"}, {"code": "other-errors", "module": "a"}]`, "jvm a other-errors"},
		"in one order":     {`"errors": 9, "causes": [{"code": "other-errors", "module": "a"}, {"code": "processor-crashed", "module": "a"}, {"code": "java-library-missing", "module": "a"}, {"code": "go-too-old", "module": "a"}]`, "jvm a go-too-old, jvm a java-library-missing, jvm a processor-crashed, jvm a other-errors"},
		"no module":        {`"errors": 1, "causes": [{"code": "processor-crashed"}]`, "jvm  processor-crashed"},
		"none":             {`"errors": 3, ` + two, "java a other-errors, kotlin b other-errors"},
		"none, two":        {`"errors": 3`, "jvm  other-errors"},
		"unknown code":     {`"errors": 1, "causes": [{"code": "x", "module": "a"}]`, "jvm  other-errors"},
		"unknown module":   {`"errors": 1, "causes": [{"code": "go-too-old", "module": "zz"}]`, "jvm  other-errors"},
		"no errors":        {`"errors": 0, "causes": [{"code": "other-errors", "module": "a"}]`, ""},
		"module not named": {`"errors": 1, "languages": [{"language": "go", "modules": ["a"]}, {"language": "go", "modules": [], "errors": 1}], "causes": [{"code": "go-too-old", "module": "b"}]`, "go b go-too-old"},
	} {
		r := newRig(t, "jvm", "Java/Kotlin")
		r.jvm(t, describeJSON("17.0.1", true, ""), `{"contract": 1, `+c.fragment+`}`)
		must(t, r.tc.Scan([]discover.Module{module("a", "/a", discover.File{Path: "A.java"}), module("b", "/b", discover.File{Path: "B.kt"})}, true))
		if got := codes(r.m.Analysis); got != c.want {
			t.Errorf("%s: causes = %q, want %q", name, got, c.want)
		}
	}
}

// TestCauseTexts: a cause says what happened and what to try, and names what is missing.
func TestCauseTexts(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17.0.1", true, ""), `{"contract": 1, "errors": 2, "causes": [
	  {"code": "java-library-missing", "module": "a", "names": ["org.x", 1, "org.y"]}, {"code": "processor-crashed", "module": "a"}]}`)
	must(t, r.tc.Scan([]discover.Module{module("a", "/a", discover.File{Path: "A.java"})}, true))
	got := jsonv.Write(r.m.Analysis)
	for _, want := range []string{`"code":"java-library-missing","module":"a","message":"A library is not on the classpath: org.x, org.y.`, `--cp`,
		`"code":"processor-crashed","module":"a","message":"`, `"fix":"Check that the project`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
}

// TestSkippedKotlin: the jvm extractor leaves Kotlin out without a supported compiler and scans the Java code
// next to it. The errors of that code have the same cause, with a text of its own (FR-052).
func TestSkippedKotlin(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17.0.1", true, ""), `{"contract": 1, "errors": 2, "languages": [{"language": "java", "modules": ["a"], "errors": 2}],
	  "skipped": [{"module": "a", "language": "kotlin", "reason": "no compiler"}],
	  "causes": [{"code": "toolchain-missing", "language": "java", "module": "a", "names": ["Kotlin 2.2 is needed"]}, {"code": "toolchain-missing", "language": "kotlin", "module": "a"}]}`)
	must(t, r.tc.Scan([]discover.Module{module("a", "/a", discover.File{Path: "A.java"}, discover.File{Path: "B.kt"})}, true))
	skipped := jsonv.Write(r.m.Skipped)
	if !strings.HasPrefix(skipped, `[{"module":"a","language":"kotlin","reason":"no compiler","causes":[{"code":"toolchain-missing"`) || strings.Count(skipped, `"code"`) != 1 ||
		!strings.Contains(skipped, "The module's Kotlin code is not scanned.") {
		t.Errorf("skipped = %s", skipped)
	}
	if got := codes(r.m.Analysis); got != "java a toolchain-missing" {
		t.Errorf("causes of the errors = %q", got)
	}
	if got := jsonv.Write(r.m.Analysis); !strings.Contains(got, "No supported Kotlin compiler was found: Kotlin 2.2 is needed. References to the project's Kotlin code are unresolved.") ||
		!strings.Contains(got, "DEPVIEWER_KOTLIN") {
		t.Errorf("analysis = %s", got)
	}
}

// TestCausesOfSkippedModules: each reason for leaving a module out has its cause.
func TestCausesOfSkippedModules(t *testing.T) {
	want := func(t *testing.T, r *rig, want string) {
		t.Helper()
		if got := codes(r.m.Skipped); got != want {
			t.Errorf("causes = %q, want %q", got, want)
		}
	}
	one := []discover.Module{dartFile("a")}
	r := newRig(t, "dart", "Dart")
	must(t, r.tc.Scan(one, true))
	want(t, r, "dart a toolchain-missing")
	if got := jsonv.Write(r.m.Skipped); !strings.Contains(got, `"fix":"Install Dart 3.11 or later or set DEPVIEWER_DART."`) {
		t.Errorf("no fix in %s", got)
	}

	r = newRig(t, "typescript", "TypeScript/JavaScript")
	t.Setenv("DEPVIEWER_NODE", filepath.Join(r.dir, "no-node"))
	must(t, r.tc.Scan(one, true))
	want(t, r, "typescript a toolchain-missing")

	r = newRig(t, "typescript", "TypeScript/JavaScript") // Node.js is there, but the pinned TypeScript cannot be installed
	t.Setenv("DEPVIEWER_NODE", fake(t, r.dir, "node"))
	write(t, filepath.Join(r.dir, "describe.json"), `{}`)
	must(t, r.tc.Scan(one, true))
	want(t, r, "typescript a extractor-not-prepared")

	describe := func(contract string) string {
		return `{"name": "d", "version": "9", "contract": ` + contract + `, "toolchain": {"tool": "dart", "version": "3.11.0", "source": "override", "path": "/d", "supported": true}}`
	}
	for name, c := range map[string]struct{ contract, fragment, exit, installed, want string }{
		"no pub get":       {"1", `{}`, "3", "", "dart a extractor-not-prepared"},
		"another contract": {"2", `{}`, "", "yes", "dart a extractor-not-prepared"},
		"crash":            {"1", `{}`, "3", "yes", "dart a extractor-failed"},
		"no JSON":          {"1", `{`, "", "yes", "dart a extractor-failed"},
		"broken causes":    {"1", `{"contract": 1, "causes": [1]}`, "", "yes", "dart a extractor-failed"},
		"by itself":        {"1", `{"contract": 1, "skipped": [{"module": "a", "reason": "r"}], "causes": [{"code": "go-too-old", "module": "a"}]}`, "", "yes", "dart a go-too-old"},
		"no cause":         {"1", `{"contract": 1, "skipped": [{"module": "a", "reason": "r"}]}`, "", "yes", "dart a other-errors"},
	} {
		r := newRig(t, "dart", "Dart")
		t.Setenv("DEPVIEWER_DART", script(t, filepath.Join(r.dir, "sdk"), `[ "$1" != pub ] || exit 1; exec "`+fake(t, r.dir, "dart")+`" "$@"`))
		t.Setenv("RUN_EXIT", c.exit)
		must(t, os.MkdirAll(filepath.Join(r.dir, "home", "extractors", "dart"), 0o755))
		if c.installed != "" {
			write(t, filepath.Join(r.dir, "home", "extractors", "dart", ".dart_tool", "package_config.json"), "{}")
		}
		write(t, filepath.Join(r.dir, "describe.json"), describe(c.contract))
		write(t, filepath.Join(r.dir, "fragment.json"), c.fragment)
		must(t, r.tc.Scan(one, true))
		t.Log(name)
		want(t, r, c.want)
	}
}

// TestEveryCauseIsDocumented: docs/incomplete-results.md has a row for each code of the core and no other.
func TestEveryCauseIsDocumented(t *testing.T) {
	source, err := os.ReadFile("causes.go")
	must(t, err)
	docs, err := os.ReadFile("../../docs/incomplete-results.md")
	must(t, err)
	inCore, inDocs := map[string]bool{}, map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\t"([a-z-]+)": +\{`).FindAllSubmatch(source, -1) {
		inCore[string(m[1])] = true
	}
	for _, m := range regexp.MustCompile("(?m)^\\| `([a-z-]+-[a-z-]+)` \\|").FindAllSubmatch(docs, -1) {
		inDocs[string(m[1])] = true
	}
	if len(inCore) != 11 {
		t.Errorf("found %d codes in causes.go", len(inCore))
	}
	for c := range inCore {
		if !inDocs[c] {
			t.Errorf("docs/incomplete-results.md does not explain %s", c)
		}
	}
	for c := range inDocs {
		if !inCore[c] {
			t.Errorf("docs/incomplete-results.md explains %s, which the core does not have", c)
		}
	}
}
