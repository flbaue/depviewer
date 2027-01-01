package cli

import (
	"io"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The two starts of depviewer edit without an architecture file (spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md).

// proposal is the draft init would write, with the violations it has in the model.
type proposal struct {
	draft *arch.Draft
	found []*arch.Violation
}

// propose drafts an architecture for the model that counts.
func (a *editApp) propose() {
	a.proposal = nil
	d := arch.NewDraft(a.model.graph, a.run().scan.exclude)
	if d == nil {
		return
	}
	a.proposal = &proposal{draft: d}
	if r, err := a.runOf(d.Root); err == nil {
		a.proposal.found = r.check(a.model, io.Discard).all
	}
}

// starts is what the page says about the two starts.
func (a *editApp) starts() *jsonv.Object {
	r, p := a.run(), a.proposal
	o := jsonv.NewObject().Set("file", r.rules).Set("draft", p != nil)
	if p == nil {
		return o
	}
	r.markAccepted(p.found)
	open := (&shownDraft{all: p.found}).notAccepted()
	what := []any{}
	for _, x := range arch.Places(open, a.model.graph) {
		what = append(what, x.What)
	}
	parents := p.shared()
	names := []any{}
	for _, g := range p.groups() {
		if !containsID(parents, g.Get("id")) {
			names = append(names, g.Get("name"))
		}
	}
	return o.Set("per", p.draft.Per).Set("below", p.draft.Below).Set("ungrouped", p.draft.Ungrouped).Set("groups", names).
		Set("violations", float64(len(open))).Set("accepted", float64(len(p.found)-len(open))).Set("what", what)
}

// groups are the groups of the draft's only view.
func (p *proposal) groups() []*jsonv.Object {
	var out []*jsonv.Object
	views, _ := p.draft.Root.Get("views").([]any)
	for _, v := range views {
		groups, _ := v.(*jsonv.Object).Get("groups").([]any)
		for _, g := range groups {
			out = append(out, g.(*jsonv.Object))
		}
	}
	return out
}

// shared are the ids of the groups that hold others, because those depend on each other and share a layer.
func (p *proposal) shared() []any {
	ids := []any{}
	for _, g := range p.groups() {
		if up := g.Get("parent"); up != nil && !containsID(ids, up) {
			ids = append(ids, up)
		}
	}
	return ids
}

func containsID(ids []any, id any) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// begin makes one of the two starts the next state. That of the draft has next steps until the first save.
func (a *editApp) begin(how string) error {
	root, err := a.started(how)
	if err != nil {
		return err
	}
	if err := a.change(root); err != nil {
		return err
	}
	if how == "draft" {
		r, p := a.run(), a.proposal // a rescan can replace the proposal
		r.next = jsonv.NewObject().Set("file", r.rules).Set("per", p.draft.Per).Set("shared", p.shared())
	}
	return nil
}

// started is the architecture of one of the two starts.
func (a *editApp) started(how string) (*jsonv.Object, error) {
	switch {
	case how != "empty" && (how != "draft" || a.proposal == nil):
		return nil, edit.ErrUnknown
	case a.run().arch != nil:
		return nil, edit.ErrStarted
	case how == "empty":
		return emptyArchitecture(a.run().scan.exclude), nil
	}
	return a.proposal.draft.Root, nil
}

// emptyArchitecture has one view without groups, and the globs of --exclude, as a draft has them.
func emptyArchitecture(exclude []string) *jsonv.Object {
	root := newArchitecture(exclude)
	view := jsonv.NewObject().Set("id", "architecture").Set("name", "Architecture").Set("groups", []any{}).Set("assign", jsonv.NewObject())
	return root.Set("current", "architecture").Set("views", []any{view})
}

// newArchitecture is an architecture file without views.
func newArchitecture(exclude []string) *jsonv.Object {
	root := jsonv.NewObject().Set("version", float64(arch.Version))
	if len(exclude) > 0 {
		globs := make([]any, len(exclude))
		for i, x := range exclude {
			globs[i] = x
		}
		root.Set("exclude", globs)
	}
	return root
}
