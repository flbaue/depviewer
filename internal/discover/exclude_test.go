package discover

import (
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
