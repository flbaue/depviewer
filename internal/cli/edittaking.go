package cli

import (
	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The numbers of the two lists of changes (editreview.go). Those of a changed file are for the file. Those of a save
// say what taking an entry does to the draft (spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md),
// so they change with each step.

// taking finds the numbers of a save. The entries of the list hold the latest.
type taking struct {
	*counter
	known []bool        // has the entry numbers?
	draft *jsonv.Object // the one they are for
}

// countTaking brings the numbers up to the draft. An answered entry keeps those it had before its answer.
func (a *editApp) countTaking(l *changeList) error {
	t, draft := l.taking, a.run().arch.Root
	if t.draft == draft {
		return nil
	}
	now, err := t.open(draft)
	if err != nil {
		return err
	}
	for i, s := range l.States(draft) {
		if how := a.answerOf(l, i, s, true); t.known[i] && how != "open" && how != "both" {
			continue
		}
		l.counted.entries[i] = t.entry(l.Review, draft, i, s == arch.AsFile, now)
		t.known[i] = true
	}
	t.draft = draft
	return nil
}

// numbers adds to o what an entry adds and removes, with the places, or why there are no numbers.
func (a *editApp) numbers(o *jsonv.Object, n entryCount) *jsonv.Object {
	if n.why != "" {
		return o.Set("why", n.why)
	}
	with := make([]any, len(n.with))
	for i, w := range n.with {
		with[i] = float64(w)
	}
	return o.Set("added", float64(len(n.adds))).Set("removed", float64(len(n.removes))).Set("with", with).
		Set("adds", a.markedPlaces(n.adds)).Set("removes", a.markedPlaces(n.removes))
}

// markedPlaces is the places of an entry. The page marks their arcs while the entry is open, so it gets all references.
func (a *editApp) markedPlaces(vs []*arch.Violation) []any {
	places := arch.Places(vs, a.model.graph)
	list := placeList(places)
	for i, p := range places {
		if found := p.Found(a.model.graph); found != nil {
			list[i].(*jsonv.Object).Set("found", found)
		}
	}
	return list
}
