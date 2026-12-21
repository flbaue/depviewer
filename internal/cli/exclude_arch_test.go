package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// The architecture file's "exclude" list in the scan, check and query (FR-116), seen through the
// scan log's file count: the fake extractor returns a fixed fragment.

// genProject is a project whose gen/ folder holds one of its two Java files.
func genProject(t *testing.T, e *env) string {
	return e.project(t, "p", "src/main/java/a/A.java", "src/main/java/gen/C.java")
}

// TestExcludeScanReadsOnlyExclude: without --views the scan reads only "exclude": what else the
// file holds is not checked.
func TestExcludeScanReadsOnlyExclude(t *testing.T) {
	e := newEnv(t)
	p := genProject(t, e)
	writeFile(t, filepath.Join(p, "architecture.json"), `{"version": 2, "views": 1, "exclude": ["**/gen"]}`, 0o644)
	code, _, errOut := scanWith("-o", filepath.Join(e.dir, "deps.json"), p)
	if code != 0 || !strings.Contains(errOut, "1 Java and 0 Kotlin files") || strings.Contains(errOut, "warning") {
		t.Errorf("scan: %d %q", code, errOut)
	}
}

// TestExcludeAutoFoundUnusable: an auto-found file whose "exclude" cannot be used gives a warning
// that names the file, not --exclude, and the scan goes on without it.
func TestExcludeAutoFoundUnusable(t *testing.T) {
	for _, text := range []string{`{"exclude": ["a//b"]}`, `{"exclude": "gen"}`} {
		e := newEnv(t)
		p := genProject(t, e)
		writeFile(t, filepath.Join(p, "architecture.json"), text, 0o644)
		code, _, errOut := scanWith("-o", filepath.Join(e.dir, "deps.json"), p)
		if code != 0 || !strings.Contains(errOut, "warning: ") || !strings.Contains(errOut, "architecture.json") ||
			strings.Contains(errOut, "--exclude") || !strings.Contains(errOut, "2 Java and 0 Kotlin files") {
			t.Errorf("%s: %d %q", text, code, errOut)
		}
	}
}

// TestExcludeViewsFile: the scan reads "exclude" from the file given with --views, relative to its
// folder, and an unusable list there fails as any unusable --views file does (exit 1), naming the file.
func TestExcludeViewsFile(t *testing.T) {
	e := newEnv(t)
	p := genProject(t, e)
	views := filepath.Join(e.dir, "arch.json")
	writeFile(t, views, `{"exclude": ["p/**/gen"], "views": []}`, 0o644)
	out := filepath.Join(e.dir, "deps.json")
	code, _, errOut := scanWith("-o", out, "--views", views, p)
	if code != 0 || !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("--views: %d %q", code, errOut)
	}
	writeFile(t, views, `{"exclude": ["a//b"], "views": []}`, 0o644)
	code, _, errOut = scanWith("-o", out, "--views", views, p)
	if code != 1 || !strings.Contains(errOut, views) || strings.Contains(errOut, "--exclude") {
		t.Errorf("--views with a bad glob: %d %q", code, errOut)
	}
}

// TestExcludeQueryWarnsOnce: query next to an unreadable architecture.json warns once.
func TestExcludeQueryWarnsOnce(t *testing.T) {
	e := newEnv(t)
	p := genProject(t, e)
	writeFile(t, filepath.Join(p, "architecture.json"), `not json`, 0o644)
	code, _, errOut := scanWith("query", "cycles", p)
	if code == 2 || strings.Count(errOut, "warning") != 1 {
		t.Errorf("query cycles: %d %q", code, errOut)
	}
}

// TestExcludeQueryArchitectureFile: every query reads "exclude", from the auto-found file and from
// --rules, and only "exclude".
func TestExcludeQueryArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := genProject(t, e)
	writeFile(t, filepath.Join(p, "architecture.json"), `{"exclude": ["**/gen"]}`, 0o644)
	code, _, errOut := scanWith("query", "cycles", p)
	if code == 2 || !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("auto-found: %d %q", code, errOut)
	}
	r := filepath.Join(e.dir, "rules.json")
	writeFile(t, r, `{"version": 2, "exclude": ["a/**"]}`, 0o644)
	code, _, errOut = scanWith("query", "cycles", "--rules", r, p)
	if code == 2 || !strings.Contains(errOut, "2 Java and 0 Kotlin files") {
		t.Errorf("--rules beside the folder: %d %q", code, errOut)
	}
	writeFile(t, r, `{"version": 2, "exclude": ["p/**/a"]}`, 0o644)
	code, _, errOut = scanWith("query", "cycles", "--rules", r, p)
	if code == 2 || !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("--rules: %d %q", code, errOut)
	}
	writeFile(t, r, `{"exclude": ["/abs"]}`, 0o644)
	if code, _, errOut = scanWith("query", "cycles", "--rules", r, p); code != 2 || !strings.Contains(errOut, r) {
		t.Errorf("--rules with a bad glob: %d %q", code, errOut)
	}
}

// TestExcludeCheckInvalidArchitectureFile: check next to an architecture.json that is not valid
// JSON exits 2.
func TestExcludeCheckInvalidArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := genProject(t, e)
	writeFile(t, filepath.Join(p, "architecture.json"), `not json`, 0o644)
	if code, _, errOut := scanWith("check", p); code != 2 {
		t.Errorf("check: %d %q", code, errOut)
	}
}
