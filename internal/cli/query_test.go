package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// queryModel: package a depends on b, b on a (a cycle), and a test in b on a.
const queryModel = `{"title": "q", "generated": "2026-12-06 10:00", "edgeKinds": ["uses", "call"], "nodes": [
 {"n": "m", "k": "module"},
 {"n": "a", "k": "package", "p": 0, "q": "a"},
 {"n": "A.java", "k": "file", "p": 1, "path": "src/a/A.java"},
 {"n": "A", "k": "class", "p": 2, "q": "a.A"},
 {"n": "b", "k": "package", "p": 0, "q": "b"},
 {"n": "B.java", "k": "file", "p": 4, "path": "src/b/B.java"},
 {"n": "B", "k": "class", "p": 5, "q": "b.B"},
 {"n": "BTest.java", "k": "file", "p": 4, "t": 1, "path": "test/b/BTest.java"},
 {"n": "BTest", "k": "class", "p": 7, "q": "b.BTest"}
], "edges": [[3, 6, 0, 1, [3]], [6, 3, 1, 1, [4]], [8, 3, 0, 1, [5]]]}`

func queryWith(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	m := filepath.Join(t.TempDir(), "deps.json")
	writeFile(t, m, queryModel, 0o644)
	return scanWith(append(append([]string{"query"}, args...), "--model", m)...)
}

func TestQueryAnswers(t *testing.T) {
	code, out, _ := queryWith(t, "dependents", "package:a")
	wantRun(t, "dependents", code, out, 0, "b  package\n  b.B -> a.A  call  src/b/B.java:4\n  b.BTest -> a.A  uses  test/b/BTest.java:5  test\n")
	code, out, _ = queryWith(t, "dependents", "package:a", "--no-tests")
	wantRun(t, "dependents --no-tests", code, out, 0, "b  package\n  b.B -> a.A  call  src/b/B.java:4\n")
	code, out, _ = queryWith(t, "dependencies", "type:b.BTest", "--level", "file")
	wantRun(t, "dependencies --level file", code, out, 0, "src/a/A.java  file  test\n  b.BTest -> a.A  uses  test/b/BTest.java:5  test\n")
	code, out, _ = queryWith(t, "path", "type:b.BTest", "type:a.A")
	wantRun(t, "path", code, out, 0, "b.BTest (test) -> a.A (test)\n  b.BTest -> a.A  uses  test/b/BTest.java:5  test\n")
	code, out, _ = queryWith(t, "cycles", "--level", "type")
	wantRun(t, "cycles", code, out, 0, "cycle: a.A, b.B\n  a.A -> b.B  uses  src/a/A.java:3\n  b.B -> a.A  call  src/b/B.java:4\n")
	code, out, _ = queryWith(t, "cycles", "--format", "json")
	if code != 0 || !strings.HasPrefix(out, `{"format":1,"title":"q","generated":"2026-12-06 10:00","analysis":null,"command":"cycles","selectors":[],"level":"package","cycles":[{"members":[`) {
		t.Errorf("cycles json: %d %s", code, out)
	}
}

func TestQueryEmpty(t *testing.T) {
	code, out, _ := queryWith(t, "dependents", "module:m")
	wantRun(t, "dependents", code, out, 1, "no dependents of module:m\n")
	code, out, _ = queryWith(t, "path", "package:b", "type:b.BTest")
	wantRun(t, "path", code, out, 1, "no path from package:b to type:b.BTest\n")
	code, out, _ = queryWith(t, "dependencies", "package:a", "--format", "json")
	if code != 0 || !strings.Contains(out, `"command":"dependencies","selectors":["package:a"],"level":"package","elements":[{"key":"P:m:b"`) {
		t.Errorf("dependencies json: %d %s", code, out)
	}
	code, out, _ = queryWith(t, "path", "package:b", "package:b", "--format", "json")
	if code != 1 || !strings.HasSuffix(out, `"level":"package","path":[]}`+"\n") {
		t.Errorf("empty path json: %d %s", code, out)
	}
}

func TestQueryArguments(t *testing.T) {
	m := filepath.Join(t.TempDir(), "deps.json")
	writeFile(t, m, queryModel, 0o644)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"query"}, "query needs a command: dependents, dependencies, path, cycles or allowed"},
		{[]string{"query", "nope"}, `unknown query command "nope"`},
		{[]string{"query", "dependents", "--model", m}, "dependents needs a selector"},
		{[]string{"query", "path", "package:a", "--model", m}, "path needs two selectors"},
		{[]string{"query", "dependents", "package:a", "--level", "nope", "--model", m}, "--level must be module, package, file or type"},
		{[]string{"query", "cycles", "--level", "module", "--model", m}, "--level must be package, file or type for cycles"},
		{[]string{"query", "cycles", "--level", "nope", "--model", m}, "--level must be package, file or type for cycles"},
		{[]string{"query", "dependents", "package:a", "--format", "xml", "--model", m}, "--format must be text or json"},
		{[]string{"query", "dependents", "package:a", "--model", m, "--cp", "x"}, "--cp only applies when query scans project directories"},
		{[]string{"query", "dependents", "package:a", "--model", m, "--title", "x"}, "--title only applies when query scans project directories"},
		{[]string{"query", "dependents", "package:a", "--model", m, "--classes"}, "--classes only applies when query scans project directories"},
		{[]string{"query", "dependents", "package:a", "--model", m, "--trust-project"}, "--trust-project only applies when query scans project directories"},
		{[]string{"query", "dependents", "package:a", "--model", m, "dir"}, "query takes either project directories or --model, not both"},
		{[]string{"query", "dependents", "package:a", "--model"}, "--model needs a file"},
		{[]string{"query", "dependents", "package:a", "--nope"}, "unknown option --nope"},
		{[]string{"query", "dependents", "package:x", "--model", m}, `"package:x" selects nothing`},
		{[]string{"query", "dependents", "!package:a", "--model", m}, "cannot exclude"},
		{[]string{"query", "dependents", "nokind", "--model", m}, "must be <kind>:<pattern>"},
		{[]string{"query", "path", "package:a", "package:x", "--model", m}, `"package:x" selects nothing`},
		{[]string{"query", "cycles", "--model", filepath.Join(t.TempDir(), "none.json")}, "cannot read"},
	}
	for _, c := range cases {
		code, out, errOut := scanWith(c.args...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer query: ") || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q, want %q", c.args, code, out, errOut, c.want)
		}
	}
}

func TestQueryBrokenModelAndHelp(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.json")
	writeFile(t, bad, `{"nodes": [{"n": "x"}], "edges": []}`, 0o644)
	if code, _, errOut := scanWith("query", "cycles", "--model", bad); code != 2 || !strings.Contains(errOut, "not a depviewer model") {
		t.Errorf("broken model: %d %q", code, errOut)
	}
}

func TestQueryScan(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/A.java")
	code, out, errOut := scanWith("query", "cycles", "--title", "T", "--cp", "lib", "--no-tests", "--classes", "--trust-project", p)
	wantRun(t, "scan", code, out, 1, "no cycles at package level\n")
	if !strings.Contains(errOut, "Scanning 1 Java and 0 Kotlin files") {
		t.Errorf("scan log: %q", errOut)
	}
	if req := read(t, filepath.Join(e.dir, "request-java.json")); !strings.Contains(req, `"classpath":"lib"`) ||
		!strings.Contains(req, `"classes":true`) || !strings.Contains(req, `"trust":true`) || !strings.Contains(errOut, trustNote) {
		t.Errorf("--cp, --classes or --trust-project did not reach the scan: %s %s", req, errOut)
	}
	code, out, _ = scanWith("query", "cycles", "--title", "T", "--format", "json", p)
	if code != 1 || !strings.Contains(out, `"title":"T"`) {
		t.Errorf("scan json: %d %s", code, out)
	}
	empty := e.project(t, "empty", "README.md")
	if code, _, errOut := scanWith("query", "cycles", empty); code != 2 || !strings.Contains(errOut, "depviewer query: no source files found") {
		t.Errorf("failed scan: %d %q", code, errOut)
	}
}
