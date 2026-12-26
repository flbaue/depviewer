package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestExcludeScanFiltersFiles: --exclude leaves matched files and folders out of the scan (FR-116).
// Verified through the scan log's file count, since the fake extractor returns a fixed fragment.
// All files are under src/main/java (the only source root the current discovery finds).
func TestExcludeScanFiltersFiles(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p",
		"src/main/java/a/A.java",
		"src/main/java/a/B.java",
		"src/main/java/gen/C.java",
	)
	out := filepath.Join(e.dir, "deps.json")

	// Without exclude: 3 files found
	code, _, errOut := scanWith("-o", out, p)
	if code != 0 {
		t.Fatalf("scan: %d %q", code, errOut)
	}
	if !strings.Contains(errOut, "3 Java and 0 Kotlin files") {
		t.Errorf("expected 3 Java files without exclude: %q", errOut)
	}

	// With --exclude '**/gen': 2 files found (C.java excluded)
	code, _, errOut = scanWith("-o", out, "--exclude", "**/gen", p)
	if code != 0 {
		t.Fatalf("scan --exclude **/gen: %d %q", code, errOut)
	}
	if !strings.Contains(errOut, "2 Java and 0 Kotlin files") {
		t.Errorf("expected 2 Java files with --exclude **/gen: %q", errOut)
	}

	// With --exclude '**/a/**': 1 file found (A.java and B.java excluded)
	code, _, errOut = scanWith("-o", out, "--exclude", "**/a/**", p)
	if code != 0 {
		t.Fatalf("scan --exclude **/a/**: %d %q", code, errOut)
	}
	if !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("expected 1 Java file with --exclude **/a/**: %q", errOut)
	}
}

// TestExcludeArchitectureFile: the "exclude" list of an auto-found architecture.json applies (FR-116).
func TestExcludeArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p",
		"src/main/java/a/A.java",
		"src/main/java/gen/C.java",
	)
	writeFile(t, filepath.Join(p, "architecture.json"), `{"exclude": ["**/gen"]}`, 0o644)
	out := filepath.Join(e.dir, "deps.json")

	code, _, errOut := scanWith("-o", out, p)
	if code != 0 {
		t.Fatalf("scan: %d %q", code, errOut)
	}
	// gen/C.java is excluded by the architecture file: only 1 file remains
	if !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("expected 1 Java file with architecture.json exclude: %q", errOut)
	}
}

// TestExcludeArchitectureFileUnreadable: next to an architecture.json that cannot be read, query prints
// a warning and goes on (FR-116). A scan exits 2 (FR-157).
func TestExcludeArchitectureFileUnreadable(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/a/A.java")
	usual, _, _ := scanWith("query", "cycles", p)
	writeFile(t, filepath.Join(p, "architecture.json"), `not json`, 0o644)
	code, _, errOut := scanWith("query", "cycles", p)
	if code != usual {
		t.Errorf("query with unreadable architecture.json should exit %d: %d %q", usual, code, errOut)
	}
	if !strings.Contains(errOut, "warning") {
		t.Errorf("expected a warning about the unreadable architecture.json: %q", errOut)
	}
}

// TestExcludeNoArchitectureFile: without an architecture.json, the scan prints no warning (FR-116).
func TestExcludeNoArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/a/A.java")
	out := filepath.Join(e.dir, "deps.json")

	code, _, errOut := scanWith("-o", out, p)
	if code != 0 {
		t.Fatalf("scan: %d %q", code, errOut)
	}
	if strings.Contains(errOut, "warning") {
		t.Errorf("no warning expected without architecture.json: %q", errOut)
	}
}

// TestExcludeWithModel: --exclude together with --model exits 2 (FR-116).
func TestExcludeWithModel(t *testing.T) {
	dir := t.TempDir()
	m := filepath.Join(dir, "m.json")
	r := filepath.Join(dir, "r.json")
	writeFile(t, m, `{"nodes": [], "edges": []}`, 0o644)
	writeFile(t, r, `{"views": []}`, 0o644)

	// check --model --exclude
	code, _, errOut := scanWith("check", "--model", m, "--rules", r, "--exclude", "test")
	if code != 2 || !strings.Contains(errOut, "--exclude") {
		t.Errorf("check --model --exclude: exit %d, stderr %q", code, errOut)
	}

	// query cycles --model --exclude
	code, _, errOut = scanWith("query", "cycles", "--model", m, "--exclude", "test")
	if code != 2 || !strings.Contains(errOut, "--exclude") {
		t.Errorf("query cycles --model --exclude: exit %d, stderr %q", code, errOut)
	}
}

// TestExcludeQueryRulesUnreadable: an explicit --rules that cannot be read exits 2 for
// query commands other than allowed (FR-116).
func TestExcludeQueryRulesUnreadable(t *testing.T) {
	dir := t.TempDir()
	m := filepath.Join(dir, "m.json")
	writeFile(t, m, `{"nodes": [], "edges": []}`, 0o644)
	bad := filepath.Join(dir, "bad.json")
	writeFile(t, bad, `not json`, 0o644)

	code, _, errOut := scanWith("query", "cycles", "--rules", bad, "--model", m)
	if code != 2 {
		t.Errorf("query cycles --rules <unreadable>: exit %d, want 2; stderr %q", code, errOut)
	}
}

// TestExcludeQueryAutoFoundUnreadable: an unreadable auto-found architecture.json prints a
// warning and query goes on with its usual exit code (FR-116).
func TestExcludeQueryAutoFoundUnreadable(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/a/A.java")
	writeFile(t, filepath.Join(p, "architecture.json"), `not json`, 0o644)

	code, _, errOut := scanWith("query", "cycles", p)
	// The query itself may exit 0 or 1 (empty answer), but not 2
	if code == 2 {
		t.Errorf("query cycles with unreadable auto-found architecture.json should not exit 2: %q", errOut)
	}
	if !strings.Contains(errOut, "warning") {
		t.Errorf("expected a warning about the unreadable architecture.json: %q", errOut)
	}
}

// TestExcludeQueryRulesAccepted: --rules is accepted for every query command (FR-116).
func TestExcludeQueryRulesAccepted(t *testing.T) {
	dir := t.TempDir()
	m := filepath.Join(dir, "m.json")
	r := filepath.Join(dir, "r.json")
	writeFile(t, m, `{"nodes": [{"n": "a", "k": "module"}, {"n": "A", "k": "class", "p": 0}], "edges": []}`, 0o644)
	writeFile(t, r, `{"exclude": ["build"], "views": []}`, 0o644)

	// --rules is accepted for cycles (not just allowed)
	code, _, errOut := scanWith("query", "cycles", "--rules", r, "--model", m)
	if code == 2 && strings.Contains(errOut, "--rules only applies") {
		t.Errorf("--rules should be accepted for query cycles: %q", errOut)
	}
}

// TestExcludeCheckArchitectureFile: check reads the exclude list from its architecture file (FR-116).
func TestExcludeCheckArchitectureFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p",
		"src/main/java/a/A.java",
		"src/main/java/gen/C.java",
	)
	r := filepath.Join(e.dir, "rules.json")
	writeFile(t, r, `{"exclude": ["**/gen"], "views": [{"id": "v", "groups": [{"id": "g", "match": ["type:**"]}], "rules": [{"id": "r", "kind": "no-cycles", "level": "package"}]}]}`, 0o644)

	// check scans with the exclude globs from the rules file: only 1 file is found
	code, _, errOut := scanWith("check", "--rules", r, p)
	// check may exit 0 or 1 depending on violations; the scan should not fail with exit 2
	if code == 2 {
		t.Fatalf("check: %d %q", code, errOut)
	}
	if !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Errorf("expected 1 Java file with check --rules exclude: %q", errOut)
	}
}

// TestExcludeInvalidGlob: an invalid glob exits 2 (FR-116).
func TestExcludeInvalidGlob(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/a/A.java")
	out := filepath.Join(e.dir, "deps.json")

	code, _, errOut := scanWith("-o", out, "--exclude", "", p)
	if code != 2 {
		t.Errorf("empty glob should exit 2: %d %q", code, errOut)
	}

	code, _, errOut = scanWith("-o", out, "--exclude", "a//b", p)
	if code != 2 {
		t.Errorf("glob with empty segment should exit 2: %d %q", code, errOut)
	}
}
