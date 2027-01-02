package cli

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// TestSaveNumbers: the numbers of an entry say what taking it does to the draft, follow each step, and stay once it is
// answered (FR-153).
func TestSaveNumbers(t *testing.T) {
	d, file := newSaving(t, draftRules)
	writeFile(t, file, with(`{"id": "r", "kind": "forbid", "from": "one", "to": "two"}`, `{"id": "q", "kind": "forbid", "from": "two", "to": "one"}, {"id": "s", "kind": "no-cycles", "level": "file"}`), 0o644)
	d.take("draft", matching)
	d.take("save", "")
	numbers := func(want string) {
		t.Helper()
		var got []any
		for _, x := range d.mode().Get("outside").(*jsonv.Object).Get("numbers").([]any) {
			o := x.(*jsonv.Object)
			got = append(got, []any{o.Get("added"), o.Get("removed"), float64(len(o.Get("removes").([]any)))})
		}
		if s := jsonv.Write(got); s != want {
			t.Errorf("numbers: %s, want %s", s, want)
		}
	}
	names, id := d.list("file")
	if got := strings.Join(names, ", "); got != "added q, added s, deleted r" {
		t.Fatalf("%s", got)
	}
	d.take("leave", d.about(id, 0, false))
	numbers("[[0,0,0],[0,0,0],[0,1,1]]") // the file alone breaks nothing, with and without the rule
	d.take("take", d.about(id, 2, false))
	d.stands("outside", "1 of left open taken")
	numbers("[[0,0,0],[0,0,0],[0,1,1]]")
	d.take("undo", "")
	d.take("draft", draftRules)
	numbers("[[0,0,0],[0,0,0],[0,0,0]]")
}
