package cli

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Kotlin code that another version than the declared one read, in the reports
// (spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md).

const otherVersion = `{"language": "kotlin", "modules": ["m", "n"], "tool": "kotlinc", "version": "2.4.0", "source": "path",
  "declared": [{"version": "2.4.0", "modules": ["n"]}, {"version": "2.2.21", "modules": ["m"], "message": "M.", "fix": "F."}, {"version": null, "modules": ["o"], "message": "U.", "fix": null}]}`

func gapsIn(t *testing.T, report string) *jsonv.Object {
	t.Helper()
	v, err := jsonv.Parse(report)
	if err != nil {
		t.Fatalf("%v\n%s", err, report)
	}
	return v.(*jsonv.Object).Get("gaps").(*jsonv.Object)
}

func TestOtherVersionInTheReports(t *testing.T) {
	m, r := gapModel(t, "", otherVersion), writeArch(t, forbidNone)
	const versions = `[{"language":"kotlin","declared":"2.2.21","used":"2.4.0","source":"path","modules":["m"],"message":"M.","fix":"F."},` +
		`{"language":"kotlin","declared":null,"used":"2.4.0","source":"path","modules":["o"],"message":"U.","fix":null}]`
	code, out, errOut := scanWith("check", "--rules", r, "--model", m, "--require-complete")
	if code != 0 {
		t.Errorf("--require-complete: exit %d %s", code, errOut)
	}
	hasAll(t, "text", out, "gap  version  m (kotlin): M. F.\n", "gap  version  o (kotlin): U.\n")
	_, out, _ = scanWith("check", "--rules", r, "--model", m, "--format", "json")
	if got := jsonv.Write(gapsIn(t, out).Get("versions")); got != versions {
		t.Errorf("check: %s", got)
	}
	_, out, _ = scanWith("query", "--model", m, "--format", "json", "cycles")
	if got := jsonv.Write(gapsIn(t, out).Get("versions")); got != versions {
		t.Errorf("query: %s", got)
	}
	_, out, _ = scanWith("check", "--rules", r, "--model", m, "--format", "sarif")
	hasAll(t, "sarif", out, `"executionSuccessful":true`, `{"descriptor":{"id":"version"},"level":"note","message":{"text":"version m (kotlin): M. F."}}`)
}

// TestVersionsAreUnknown: a model that does not carry the declared versions has null, and the text report says nothing.
func TestVersionsAreUnknown(t *testing.T) {
	r := writeArch(t, forbidNone)
	kotlin := `{"language": "kotlin", "modules": ["m"], "version": "2.4.0", "source": "path"}`
	old := gapModel(t, "", kotlin)
	writeFile(t, old, strings.Replace(read(t, old), `"format": 1, `, "", 1), 0o644)
	for m, want := range map[string]string{old: "null", gapModel(t, "", kotlin): "null", gapModel(t, "", `{"language": "java", "modules": ["m"]}`): "[]",
		gapModel(t, "", strings.Replace(kotlin, `"source"`, `"declared": [{"version": "2.4.0", "modules": ["m"]}], "source"`, 1)): "[]"} {
		_, out, _ := scanWith("check", "--rules", r, "--model", m, "--format", "json")
		if got := jsonv.Write(gapsIn(t, out).Get("versions")); got != want {
			t.Errorf("%s, want %s:\n%s", got, want, read(t, m))
		}
		if _, out, _ = scanWith("check", "--rules", r, "--model", m); strings.Contains(out, "gap  version") {
			t.Error(out)
		}
	}
}

// TestVersionInOneLine: a module's name comes from a folder, which can have a line break in it.
func TestVersionInOneLine(t *testing.T) {
	m := gapModel(t, "", strings.ReplaceAll(otherVersion, `"m"`, `"m\r\n::error::x"`))
	_, out, _ := scanWith("check", "--rules", writeArch(t, forbidNone), "--model", m)
	hasAll(t, "text", out, "gap  version  m  ::error::x (kotlin): M. F.\n")
}
