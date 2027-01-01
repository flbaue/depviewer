package cli

import (
	"path/filepath"
	"testing"

	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// startOf is a field of what the page knows about the two starts, as JSON.
func (d *drafting) startOf(field string) string {
	d.t.Helper()
	start, ok := d.editApp.mode().Get("start").(*jsonv.Object)
	if !ok {
		d.t.Fatal("there is no start")
	}
	return jsonv.Write(start.Get(field))
}

func (d *drafting) holds(want map[string]string) {
	d.t.Helper()
	for field, w := range want {
		if got := d.startOf(field); got != w {
			d.t.Errorf("%s: %s, want %s", field, got, w)
		}
	}
}

// TestStartSaysWhatTheDraftHolds: before the choice the page knows the groups of the draft and its violations. A rescan
// drafts anew, and what the baseline lists does not count (FR-150).
func TestStartSaysWhatTheDraftHolds(t *testing.T) {
	d := newDrafting(t, "")
	d.holds(map[string]string{"draft": "true", "per": `"package"`, "groups": `["a","b"]`, "violations": "0", "what": "[]"})
	d.scans(movedModel, nil)
	d.rescan("")
	d.step("show")
	d.holds(map[string]string{"groups": `["a","c"]`, "violations": "1", "what": `["cycle a, c"]`})
	known := newDrafting(t, "", d.proposal.found[0].Fingerprint)
	known.scans(movedModel, nil)
	known.rescan("")
	known.step("show")
	known.holds(map[string]string{"violations": "0", "what": "[]"})
}

// TestNextSteps: the start with a draft has next steps until the first save, also after other steps. Undo back to the
// starts takes them away, and redo brings them back. The empty view has none (FR-150).
func TestNextSteps(t *testing.T) {
	d := newDrafting(t, "")
	d.run().rules = filepath.Join(t.TempDir(), "a.json")
	next := func(after, want string) {
		t.Helper()
		got := ""
		if n, ok := d.mode().Get("next").(*jsonv.Object); ok {
			got = jsonv.Write(n.Get("shared"))
		}
		if got != want {
			t.Errorf("after %s the next steps are %q, want %q", after, got, want)
		}
	}
	d.scans(movedModel, nil)
	d.rescan("")
	d.step("show")
	next("the rescan", "")
	must(t, d.try(edit.Step{What: "start", How: "draft"}))
	next("the start", `["cycle"]`)
	d.take("draft", `{"views": []}`)
	next("a change", `["cycle"]`)
	d.take("undo", "")
	d.take("undo", "")
	next("undo", "")
	d.take("redo", "")
	next("redo", `["cycle"]`)
	d.take("save", "")
	next("the save", "")
	d.take("redo", "")
	next("redo after the save", "")
	d = newDrafting(t, "")
	must(t, d.try(edit.Step{What: "start", How: "empty"}))
	next("the empty view", "")
}
