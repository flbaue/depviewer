package query

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
)

// TestTextInOneLine: a name of the scanned code can have a line break. It stays in its line of the text
// (spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md).
func TestTextInOneLine(t *testing.T) {
	const x = `\n::error::x`
	q := load(t, `{"nodes": [
 {"n": "m", "k": "module"},
 {"n": "a`+x+`", "k": "file", "p": 0, "path": "a`+x+`"},
 {"n": "A", "k": "class", "p": 1, "q": "A`+x+`"},
 {"n": "b`+x+`", "k": "file", "p": 0, "path": "b`+x+`"},
 {"n": "B", "k": "class", "p": 3, "q": "B`+x+`"}
], "edgeKinds": ["uses"], "edges": [[2, 4, 0, 1, [5]], [4, 2, 0, 1, [6]]]}`, false)
	sel := []string{"type:A\n::error::x", "type:B\n::error::x"}
	deps := []int{0}
	for _, a := range []*Answer{
		{Command: "dependencies", Selectors: sel, Elements: []Element{{Node: 4, Deps: deps}}},
		{Command: "dependencies", Selectors: sel},
		{Command: "path", Selectors: sel, Path: []Hop{{From: 2, To: 4, Deps: deps}}},
		{Command: "path", Selectors: sel},
		{Command: "cycles", Selectors: sel, Cycles: []Cycle{{Members: []int{2, 4}, Test: []bool{false, false}, Deps: deps}}},
		{Command: "allowed", Selectors: sel},
		{Command: "allowed", Selectors: sel, Breaches: []*arch.Breach{{Rule: "r\n::error::x", Kind: "forbid", Severity: "error", View: "v\n::error::x"}}},
	} {
		text := q.Text(a)
		if !strings.Contains(text, " ::error::x") || strings.Contains(text, "\n::error::x") {
			t.Errorf("%s: %q", a.Command, text)
		}
	}
}
