package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExcludesMatch(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()

	e, err := NewExcludes([]string{root}, []string{"build", "test/**"}, nil, "")
	must(t, err)

	cases := []struct {
		path  string
		match bool
	}{
		{filepath.Join(root, "build"), true},
		{filepath.Join(root, "build", "x.go"), true},
		{filepath.Join(root, "test"), true},
		{filepath.Join(root, "test", "foo"), true},
		{filepath.Join(root, "test", "foo", "bar.go"), true},
		{filepath.Join(root, "src"), false},
		{filepath.Join(root, "src", "main.go"), false},
		{filepath.Join(other, "build"), false}, // outside the input folder
	}
	for _, c := range cases {
		if got := e.match(c.path); got != c.match {
			t.Errorf("match(%q) = %v, want %v", c.path, got, c.match)
		}
	}
}

func TestExcludesArchFileGlobs(t *testing.T) {
	root := t.TempDir()
	archDir := filepath.Join(root, "sub")

	// CLI globs relative to root, arch file globs relative to archDir
	e, err := NewExcludes([]string{root}, []string{"build"}, []string{"packages/app"}, archDir)
	must(t, err)

	cases := []struct {
		path  string
		match bool
	}{
		{filepath.Join(root, "build"), true},                     // CLI glob
		{filepath.Join(archDir, "packages", "app"), true},        // arch glob
		{filepath.Join(archDir, "packages", "app", "src"), true}, // arch glob, below
		{filepath.Join(root, "packages", "app"), false},          // arch glob is relative to archDir, not root
		{filepath.Join(archDir, "packages", "core"), false},      // not excluded
	}
	for _, c := range cases {
		if got := e.match(c.path); got != c.match {
			t.Errorf("match(%q) = %v, want %v", c.path, got, c.match)
		}
	}
}

func TestExcludesNil(t *testing.T) {
	var e *Excludes
	if e.match("/any/path") {
		t.Error("nil Excludes should not match anything")
	}
}

func TestExcludesInvalidGlob(t *testing.T) {
	root := t.TempDir()
	if _, err := NewExcludes([]string{root}, []string{""}, nil, ""); err == nil {
		t.Error("expected error for empty glob")
	}
	if _, err := NewExcludes([]string{root}, nil, []string{"a//b"}, root); err == nil {
		t.Error("expected error for invalid arch glob")
	}
}

func TestExcludesMultipleInputs(t *testing.T) {
	root1 := t.TempDir()
	root2 := t.TempDir()

	e, err := NewExcludes([]string{root1, root2}, []string{"build"}, nil, "")
	must(t, err)

	// CLI globs apply to each input folder
	if !e.match(filepath.Join(root1, "build")) {
		t.Error("root1/build should match")
	}
	if !e.match(filepath.Join(root2, "build")) {
		t.Error("root2/build should match")
	}
	if e.match(filepath.Join(root1, "src")) {
		t.Error("root1/src should not match")
	}
}

// TestExcludesNeverMatchTheirBase: * or .* never exclude the folder the glob is relative to.
func TestExcludesNeverMatchTheirBase(t *testing.T) {
	root := t.TempDir()
	for _, glob := range []string{"*", ".*", "**"} {
		e, err := NewExcludes([]string{root}, []string{glob}, nil, "")
		must(t, err)
		if e.match(root) {
			t.Errorf("%q matches the scanned folder itself", glob)
		}
	}
	e, err := NewExcludes([]string{root}, []string{".*"}, nil, "")
	must(t, err)
	if !e.match(filepath.Join(root, ".git")) {
		t.Error(".* should match .git")
	}
	if e.match(filepath.Join(root, "src")) {
		t.Error(".* should not match src")
	}
}

// TestWalkWithHiddenExcluded: a scan with --exclude '.*' still finds the files of its folder.
func TestWalkWithHiddenExcluded(t *testing.T) {
	root := tree(t, map[string]string{"a/A.java": "", ".hidden/B.java": ""})
	e, err := NewExcludes([]string{root}, []string{".*"}, nil, "")
	must(t, err)
	roots, err := FindRoots(root, true, e)
	must(t, err)
	java, _, _, err := JVMFiles(roots, e)
	must(t, err)
	if len(java) != 1 || filepath.Base(java[0]) != "A.java" {
		t.Errorf("java = %v", java)
	}
}

// TestFindRootsAllExcluded: when every source root is excluded, the folder does not become a
// plain source root; a plain folder still is one when only other folders are excluded.
func TestFindRootsAllExcluded(t *testing.T) {
	root := tree(t, map[string]string{"legacy/src/main/java/X.java": "", "tools/Gen.java": ""})
	e, err := NewExcludes([]string{root}, []string{"legacy"}, nil, "")
	must(t, err)
	roots, err := FindRoots(root, true, e)
	must(t, err)
	if len(roots) != 0 {
		t.Errorf("roots = %+v, want none", roots)
	}
	plain := tree(t, map[string]string{"build/Out.java": "", "x/A.java": ""})
	e, err = NewExcludes([]string{plain}, []string{"build"}, nil, "")
	must(t, err)
	roots, err = FindRoots(plain, true, e)
	must(t, err)
	if len(roots) != 1 || roots[0].Dir != plain {
		t.Errorf("plain folder with an excluded build/ = %+v", roots)
	}
}

// TestFindRootsUnreadableExcluded: an excluded folder that cannot be read does not fail the scan
// of a folder without source roots.
func TestFindRootsUnreadableExcluded(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every folder")
	}
	root := tree(t, map[string]string{"pgdata/x": "", "a/A.java": "", "z/legacy/src/main/java/X.java": ""})
	locked := filepath.Join(root, "pgdata")
	must(t, os.Chmod(locked, 0))
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	e, err := NewExcludes([]string{root}, []string{"pgdata"}, nil, "")
	must(t, err)
	must(t, os.RemoveAll(filepath.Join(root, "z")))
	roots, err := FindRoots(root, true, e)
	if err != nil || len(roots) != 1 || roots[0].Dir != root {
		t.Errorf("roots = %+v, err = %v", roots, err)
	}
	// With a source folder excluded as well, the unreadable folder does not change the answer.
	must(t, os.MkdirAll(filepath.Join(root, "z", "legacy", "src", "main", "java"), 0o755))
	e, err = NewExcludes([]string{root}, []string{"pgdata", "z"}, nil, "")
	must(t, err)
	if roots, err = FindRoots(root, true, e); err != nil || len(roots) != 0 {
		t.Errorf("with z excluded: roots = %+v, err = %v", roots, err)
	}
}
