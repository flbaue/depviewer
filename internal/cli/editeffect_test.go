package cli

import (
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// TestDraftEffect: the answer to a step of the page names the rules whose violations it changed and where the new ones
// are. Other steps and a step that changes nothing name none, and what the baseline accepts does not count (FR-151).
func TestDraftEffect(t *testing.T) {
	const assigned = `{"current": "v", "views": [{"id": "v", "name": "V", "x-view": true,
		"groups": [{"id": "one", "name": "One", "x-group": "g", "match": ["package:a"]}, {"id": "two", "name": "Two"}], "assign": {"P:m:b": "two"},
		"rules": [{"id": "r", "kind": "forbid", "from": "one", "to": "two"}]}]}`
	const opened = `{"current": "v", "views": [{"id": "v", "name": "V", "x-view": true,
		"groups": [{"id": "one", "name": "One", "x-group": "g", "match": ["package:a"]}, {"id": "two", "name": "Two"}], "assign": {},
		"rules": [{"id": "r", "kind": "forbid", "from": "one", "to": "two"}]}]}`
	d := newDrafting(t, draftRules)
	names := func(after, rules, places string) {
		t.Helper()
		if r, p := jsonv.Write(d.last.Get("rules")), jsonv.Write(d.last.Get("places")); r != rules || p != places {
			t.Errorf("after %s the answer names %s and %s, want %s and %s", after, r, p, rules, places)
		}
	}
	d.take("draft", assigned)
	names("the assignment", `[{"view":"v","rule":"r","added":1,"removed":0}]`,
		`[{"view":"v","rule":"r","what":"A.java → B.java","at":"a/A.java:1","count":1,"edge":[3,6]}]`)
	d.take("draft", assigned)
	names("the same views", "null", "null")
	d.take("draft", opened)
	names("its end", `[{"view":"v","rule":"r","added":0,"removed":1}]`, "[]")
	d.take("undo", "")
	names("an undo", "null", "null")
	known := d.show().all[0].Fingerprint
	d = newDrafting(t, draftRules, known)
	d.take("draft", assigned)
	names("an accepted violation", "[]", "[]")
}
