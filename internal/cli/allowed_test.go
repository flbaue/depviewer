package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// queryArch puts queryModel's package a above b and forbids package cycles; view w has no rules.
const queryArch = `{"views": [{"id": "v", "groups": [{"id": "ga", "match": ["package:a"]}, {"id": "gb", "match": ["package:b"]}],
  "rules": [{"id": "down", "kind": "layers", "order": ["ga", "gb"]}, {"id": "acyclic", "kind": "no-cycles", "level": "package"}]},
  {"id": "w", "groups": [], "rules": []}]}`

// allowedFiles writes queryModel and queryArch and returns their paths.
func allowedFiles(t *testing.T) (model, rules string) {
	dir := t.TempDir()
	model, rules = filepath.Join(dir, "deps.json"), filepath.Join(dir, "arch.json")
	writeFile(t, model, queryModel, 0o644)
	writeFile(t, rules, queryArch, 0o644)
	return model, rules
}

// TestQueryAllowed: either answer exits 0 (spec FR-081).
func TestQueryAllowed(t *testing.T) {
	m, r := allowedFiles(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"package:b", "package:a"}, "not allowed: package:b -> package:a\n  down (layers, view v): gb -> ga\n" +
			"  acyclic (no-cycles, view v): closes a cycle of a, b\n"},
		{[]string{"package:b", "package:a", "--view", "v"}, "not allowed: package:b -> package:a\n  down (layers, view v): gb -> ga\n"},
		{[]string{"type:b.BTest", "type:a.A"}, "allowed: type:b.BTest -> type:a.A breaks no rule\n"}, // test code
		{[]string{"type:b.BTest", "type:a.A", "--no-tests"}, ""},
	} {
		args := append(append([]string{"query", "allowed"}, c.args...), "--rules", r, "--model", m)
		code, out, errOut := scanWith(args...)
		if c.want == "" { // --no-tests drops BTest
			if code != 2 || !strings.Contains(errOut, `"type:b.BTest" selects nothing`) {
				t.Errorf("%v: %d %q %q", c.args, code, out, errOut)
			}
			continue
		}
		if code != 0 || !strings.HasPrefix(out, c.want) || errOut != "" {
			t.Errorf("%v: %d %q %q\nwant %q", c.args, code, out, errOut, c.want)
		}
	}
	code, out, _ := scanWith("query", "allowed", "package:a", "package:b", "--rules", r, "--model", m, "--format", "json")
	if code != 0 || !strings.Contains(out, `"command":"allowed","selectors":["package:a","package:b"],"level":"package","allowed":false,"rules":[{"view":"v","rule":"acyclic"`) {
		t.Errorf("json: %d %s", code, out)
	}
}

// TestQueryAllowedFindsTheArchitectureFile: without --rules, architecture.json in the first project
// folder, read before the scan.
func TestQueryAllowedFindsTheArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/A.java")
	if code, _, errOut := scanWith("query", "allowed", "type:a.A", "type:a.A", p); code != 2 ||
		!strings.Contains(errOut, "no architecture.json in "+p+" (pass --rules <file>)") || strings.Contains(errOut, "Scanning") {
		t.Errorf("no file: %d %q", code, errOut)
	}
	writeFile(t, filepath.Join(p, "architecture.json"), queryArch, 0o644)
	code, out, errOut := scanWith("query", "allowed", "type:a.A", "type:a.A", p)
	if code != 0 || out != "allowed: type:a.A -> type:a.A breaks no rule\n" || !strings.Contains(errOut, "Scanning") {
		t.Errorf("%d %q %q", code, out, errOut)
	}
}

func TestQueryAllowedArguments(t *testing.T) {
	m, r := allowedFiles(t)
	bad := filepath.Join(filepath.Dir(r), "v2.json")
	writeFile(t, bad, `{"version": 2}`, 0o644)
	notJSON := filepath.Join(filepath.Dir(r), "not.json")
	writeFile(t, notJSON, `not json`, 0o644) // the other queries read only "exclude" (FR-116)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"allowed", "package:a", "--rules", r, "--model", m}, "allowed needs two selectors"},
		{[]string{"allowed", "package:a", "package:b", "--model", m}, "query allowed --model needs --rules"},
		{[]string{"allowed", "package:a", "package:b", "--rules", r, "--view", "w", "--model", m}, `no view "w" with rules in ` + r},
		{[]string{"allowed", "package:a", "package:b", "--rules", bad, "--model", m}, "version 2 is not supported"},
		{[]string{"allowed", "package:a", "package:b", "--rules", r, "--level", "file", "--model", m}, "--level does not apply to query allowed"},
		{[]string{"dependents", "package:a", "--rules", notJSON, "--model", m}, "not.json: invalid JSON"},
		{[]string{"cycles", "--view", "v", "--model", m}, "--view only applies to query allowed"},
		{[]string{"allowed", "package:a", "package:b", "--rules"}, "--rules needs a file"},
		{[]string{"allowed", "package:a", "package:b", "--view"}, "--view needs a view id"},
	} {
		code, out, errOut := scanWith(append([]string{"query"}, c.args...)...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer query: ") || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q, want %q", c.args, code, out, errOut, c.want)
		}
	}
	mustName(t, helpOf(t, "query", "--help"), "query --help", "allowed <a> <b>", "--rules", "--view")
}

// TestQueryAllowedWithoutTests: with --no-tests, a dependency from test code closes no cycle, also
// for a no-cycles rule with tests: true, as query cycles --no-tests finds none.
func TestQueryAllowedWithoutTests(t *testing.T) {
	dir := t.TempDir()
	m, r := filepath.Join(dir, "m.json"), filepath.Join(dir, "r.json")
	writeFile(t, m, `{"nodes": [{"n": "m", "k": "module"},
	  {"n": "a", "k": "package", "p": 0, "q": "a"}, {"n": "A.java", "k": "file", "p": 1, "path": "src/a/A.java"}, {"n": "A", "k": "class", "p": 2, "q": "a.A"},
	  {"n": "b", "k": "package", "p": 0, "q": "b"}, {"n": "B.java", "k": "file", "p": 4, "path": "src/b/B.java"}, {"n": "B", "k": "class", "p": 5, "q": "b.B"},
	  {"n": "BTest.java", "k": "file", "p": 4, "t": 1, "path": "test/b/BTest.java"}, {"n": "BTest", "k": "class", "p": 7, "q": "b.BTest"}],
	  "edges": [[8, 3, 0, 1, [5]]]}`, 0o644)
	writeFile(t, r, `{"views": [{"id": "v", "rules": [{"id": "c", "kind": "no-cycles", "level": "package", "tests": true}]}]}`, 0o644)
	code, out, _ := scanWith("query", "allowed", "package:a", "package:b", "--rules", r, "--model", m, "--no-tests")
	if code != 0 || out != "allowed: package:a -> package:b breaks no rule\n" {
		t.Errorf("--no-tests: %d %q", code, out)
	}
	code, out, _ = scanWith("query", "allowed", "package:a", "package:b", "--rules", r, "--model", m)
	if code != 0 || !strings.Contains(out, "c (no-cycles, view v): closes a cycle of a, b") {
		t.Errorf("with test code: %d %q", code, out)
	}
}
