package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// formatModel is queryModel as a model of format 1; the key of A.java is changed by hand.
var formatModel = strings.NewReplacer(`{"title"`, `{"format": 1, "skipped": [], "title"`,
	`"k": "module"`, `"k": "module", "key": "R:m"`,
	`"q": "a"`, `"q": "a", "key": "P:m:a"`, `"q": "b"`, `"q": "b", "key": "P:m:b"`,
	`"path": "src/a/A.java"`, `"path": "src/a/A.java", "key": "F:m:changed", "lang": "java"`,
	`"path": "src/b/B.java"`, `"path": "src/b/B.java", "key": "F:m:src/b/B.java", "lang": "java"`,
	`"path": "test/b/BTest.java"`, `"path": "test/b/BTest.java", "key": "F:m:test/b/BTest.java", "lang": "java"`,
	`"q": "a.A"`, `"q": "a.A", "key": "T:m:a.A"`, `"q": "b.B"`, `"q": "b.B", "key": "T:m:b.B"`, `"q": "b.BTest"`, `"q": "b.BTest", "key": "T:m:b.BTest"`).Replace(queryModel)

// TestANewerFormatIsRefused: every command that reads a model exits 2 and names both numbers (spec FR-160).
func TestANewerFormatIsRefused(t *testing.T) {
	newEnv(t)
	dir := t.TempDir()
	m, old := filepath.Join(dir, "new.json"), filepath.Join(dir, "old.json")
	writeFile(t, m, `{"format": 2, "elements": {}}`, 0o644)
	writeFile(t, old, queryModel, 0o644)
	r := writeArch(t, `{"views": [{"id": "v", "groups": [], "rules": [{"id": "c", "kind": "no-cycles", "level": "package"}]}]}`)
	const want = "the model has format 2, this depviewer reads up to format 1"
	for _, args := range [][]string{
		{"check", "--rules", r, "--model", m},
		{"check", "--rules", r, "--model", old, "--before", m},
		{"query", "cycles", "--model", m},
	} {
		code, out, errOut := scanWith(args...)
		if code != 2 || !strings.Contains(errOut, m+": "+want) || strings.Contains(errOut, "not a depviewer model") {
			t.Errorf("%v: %d %s%s", args, code, out, errOut)
		}
	}
}

// TestCheckUsesTheKeysOfTheModel: an assignment by the changed key counts, one by the key of the path does not.
func TestCheckUsesTheKeysOfTheModel(t *testing.T) {
	newEnv(t)
	m := filepath.Join(t.TempDir(), "m.json")
	const rule = `"groups": [{"id": "g", "name": "G"}, {"id": "h", "name": "H"}], "rules": [{"id": "r", "kind": "forbid", "from": "g", "to": "h"}]`
	for key, want := range map[string]int{"F:m:changed": 1, "F:m:src/a/A.java": 0} {
		r := writeArch(t, `{"views": [{"id": "v", `+rule+`, "assign": {"`+key+`": "g", "P:m:b": "h"}}]}`)
		writeFile(t, m, formatModel, 0o644)
		if code, out, errOut := scanWith("check", "--rules", r, "--model", m); code != want {
			t.Errorf("format 1, %s: %d %s%s", key, code, out, errOut)
		}
		writeFile(t, m, strings.Replace(formatModel, `"format": 1, `, "", 1), 0o644)
		if code, out, errOut := scanWith("check", "--allow-incomplete", "--rules", r, "--model", m); code != 1-want {
			t.Errorf("no format, %s: %d %s%s", key, code, out, errOut)
		}
	}
}
