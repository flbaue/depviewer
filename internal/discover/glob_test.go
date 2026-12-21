package discover

import "testing"

func TestGlobMatches(t *testing.T) {
	cases := []struct {
		glob    string
		path    string
		matches bool
	}{
		// Exact matches
		{"build", "build", true},
		{"build", "build/x", false},
		{"build", "other", false},
		{"packages/app", "packages/app", true},
		{"packages/app", "packages/app/src", false},
		{"packages/app", "packages/core", false},
		{"packages/core/src/price.ts", "packages/core/src/price.ts", true},
		{"packages/core/src/price.ts", "packages/core/src/index.ts", false},

		// Single * within one segment
		{"*.go", "foo.go", true},
		{"*.go", "foo.txt", false},
		{"*.go", "sub/foo.go", false},
		{"test*", "test", true},
		{"test*", "testing", true},
		{"test*", "test/x", false},
		{"packages/*", "packages/app", true},
		{"packages/*", "packages/app/src", false},

		// ** across segments
		{"test/**", "test", true},
		{"test/**", "test/", true},
		{"test/**", "test/a", true},
		{"test/**", "test/a/b", true},
		{"test/**", "test/a/b/c", true},
		{"test/**", "testing", false},
		{"test/**", "other/test", false},
		{"**/foo", "foo", true},
		{"**/foo", "a/foo", true},
		{"**/foo", "a/b/foo", true},
		{"**/foo", "foobar", false},
		{"**/foo", "a/foobar", false},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/b", true},
		{"a/**/b", "a/x/y/b", true},
		{"a/**/b", "a/x/y/c", false},
		{"a/**/b", "x/a/b", false},

		// ** alone
		{"**", "anything", true},
		{"**", "a/b/c", true},

		// Mixed * and **
		{"packages/*/src/**", "packages/app/src", true},
		{"packages/*/src/**", "packages/app/src/foo.ts", true},
		{"packages/*/src/**", "packages/app/other/foo.ts", false},
	}
	for _, c := range cases {
		g, err := compileGlob(c.glob)
		if err != nil {
			t.Errorf("compileGlob(%q): %v", c.glob, err)
			continue
		}
		if got := g.MatchString(c.path); got != c.matches {
			t.Errorf("glob %q vs path %q: got %v, want %v", c.glob, c.path, got, c.matches)
		}
	}
}

func TestCompileGlobInvalid(t *testing.T) {
	for _, glob := range []string{"", "a//b"} {
		if _, err := compileGlob(glob); err == nil {
			t.Errorf("compileGlob(%q): expected error", glob)
		}
	}
}

// TestGlobDoubleStarRuns: consecutive ** segments match like one (FR-116).
func TestGlobDoubleStarRuns(t *testing.T) {
	cases := []struct {
		glob, path string
		matches    bool
	}{
		{"a/**/**/b", "a/b", true},
		{"a/**/**/b", "a/x/b", true},
		{"a/**/**/b", "a/x/y/b", true},
		{"**/**", "a/b", true},
		{"**/**/b", "b", true},
		{"**/**/b", "a/b", true},
		{"x/**/**", "x", true},
		{"x/**/**", "x/y/z", true},
	}
	for _, c := range cases {
		re, err := compileGlob(c.glob)
		if err != nil {
			t.Errorf("compileGlob(%q): %v", c.glob, err)
			continue
		}
		if got := re.MatchString(c.path); got != c.matches {
			t.Errorf("glob %q vs path %q: got %v, want %v", c.glob, c.path, got, c.matches)
		}
	}
}

// TestGlobForms: a trailing / and a leading ./ are dropped; absolute globs and . or .. segments
// are rejected with a message that names the glob (FR-116).
func TestGlobForms(t *testing.T) {
	for _, c := range []struct{ glob, path string }{{"build/", "build"}, {"./build", "build"}, {"./a/b/", "a/b"}} {
		re, err := compileGlob(c.glob)
		if err != nil {
			t.Errorf("compileGlob(%q): %v", c.glob, err)
			continue
		}
		if !re.MatchString(c.path) {
			t.Errorf("glob %q should match %q", c.glob, c.path)
		}
	}
	for _, glob := range []string{"/repo/build", ".", "./", "a/../b", "a/./b", "/"} {
		if _, err := compileGlob(glob); err == nil {
			t.Errorf("compileGlob(%q): expected error", glob)
		}
	}
	if _, err := compileGlob("/abs"); err == nil {
		t.Error("compileGlob(/abs): expected error")
	}
}
