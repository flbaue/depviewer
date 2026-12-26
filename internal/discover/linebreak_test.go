package discover

import (
	"runtime"
	"testing"
)

// A folder or file name can have a line break. Its code is scanned like any other, and a glob matches it.
func TestTypeScriptFilesWithALineBreak(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows allows no line break in a name")
	}
	root := tree(t, map[string]string{
		"package.json":           `{"name": "web"}`,
		"a\nb/c.ts":              "",
		"d\ne.js":                "",
		"f\ng/types.d.ts":        "",
		"h\ni/tests/j.ts":        "",
		"k\nl/m.spec.ts":         "",
		"n\no/node_modules/p.js": "",
	})
	ts, _, err := ToolchainModules(root, nil)
	must(t, err)
	if len(ts) != 1 {
		t.Fatalf("modules = %v", ts)
	}
	got := map[string]bool{}
	for _, f := range ts[0].Files {
		got[f.Path] = f.Test
	}
	want := map[string]bool{"a\nb/c.ts": false, "d\ne.js": false, "h\ni/tests/j.ts": true, "k\nl/m.spec.ts": true}
	if len(got) != len(want) {
		t.Errorf("files = %v", got)
	}
	for path, test := range want {
		if is, ok := got[path]; !ok || is != test {
			t.Errorf("%q: scanned %v, test %v", path, ok, is)
		}
	}
}

func TestGlobMatchesALineBreak(t *testing.T) {
	for _, glob := range []string{"**", "**/c.ts", "x/**", "x/**/c.ts", "x/*/c.ts"} {
		re, err := compileGlob(glob)
		must(t, err)
		if !re.MatchString("x/a\nb/c.ts") {
			t.Errorf("%s does not match", glob)
		}
	}
}
