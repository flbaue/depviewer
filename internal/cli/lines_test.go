package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestTextOutputInOneLine: a name from the project or an option can have a line break. It stays in its line
// (spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md).
func TestTextOutputInOneLine(t *testing.T) {
	const x = "x\n::error::y"
	dir := t.TempDir()
	rules := filepath.Join(dir, "a.json")
	writeFile(t, rules, `{"views": [{"id": "v\n::error::y", "name": "V", "groups": [{"id": "g\n::error::y", "name": "G\n::error::y", "match": ["package:a"]}],
	  "rules": [{"id": "r\n::error::y", "kind": "no-cycles", "level": "package"}]}]}`, 0o644)
	none := filepath.Join(dir, x)
	// Groups with match need a model, so check does not stop before its report.
	noRules := filepath.Join(dir, x+".json")
	writeFile(t, noRules, `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:a"]}]}]}`, 0o644)
	model := filepath.Join(dir, "m.json")
	writeFile(t, model, `{"nodes": [{"n": "m", "k": "module"}], "edges": [], "edgeKinds": []}`, 0o644)
	for _, args := range [][]string{
		{"describe", "--rules", rules},
		{"describe", "--rules", none},
		{"check", "--rules", none, dir},
		{"check", "--rules", noRules, "--model", model},
		{"init", none},
		{"query", "dependents", "type:A", "--model", none},
		{"--" + x},
	} {
		_, out, errOut := scanWith(args...)
		if text := out + errOut; !strings.Contains(text, " ::error::y") || strings.Contains(text, "\n::error::y") {
			t.Errorf("%q: %q", args[0], text)
		}
	}
}
