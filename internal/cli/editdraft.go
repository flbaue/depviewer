package cli

import (
	"errors"
	"io"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The draft of depviewer edit (spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md). The page sends its
// views, and the core resolves and checks them on the model it has.

// shownDraft is what the core found in one state of the draft.
type shownDraft struct {
	views string         // as the viewer gets them, "" without an architecture
	open  map[string]int // the violations the baseline does not accept, by fingerprint
	all   []*arch.Violation
}

// run is the state of the draft that counts.
func (a *editApp) run() *draftState { return a.steps[a.pos] }

// show resolves and checks the state that counts, once.
func (a *editApp) show() *shownDraft {
	if a.shown != nil {
		return a.shown
	}
	a.shown = &shownDraft{open: map[string]int{}}
	r := a.run()
	if r.arch == nil {
		return a.shown
	}
	found := r.check(a.model, io.Discard)
	r.markAccepted(found.all)
	a.shown.all = found.all
	for _, v := range found.all {
		if !v.Baselined {
			a.shown.open[v.Fingerprint]++
		}
	}
	a.shown.views = arch.Embed(r.arch.Root, a.model.nodes, found.byView, a.model.graph)
	return a.shown
}

// do takes one step of the page and returns the draft as it is then. A refused step changes nothing.
func (a *editApp) do(s edit.Step) (string, error) {
	if s.What == "rescan" && s.How != "show" {
		return a.rescanned(s.How) // without the lock: the draft takes other steps meanwhile
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if s.What == "try" {
		return a.try(s)
	}
	a.refreshBaseline()
	was, before := a.run(), a.show()
	state := jsonv.NewObject()
	err := a.step(s, state)
	if err != nil && !answers(err) {
		return "", err
	}
	now := a.show()
	state.Set("edit", a.mode()).Set("views", nil)
	if now.views != "" {
		views, e := jsonv.Parse(now.views)
		if e != nil {
			return "", e
		}
		state.Set("views", views)
	}
	if err != nil {
		state.Set("problem", err.Error())
	} else {
		state.Set("added", float64(more(now.open, before.open))).Set("removed", float64(more(before.open, now.open)))
		a.setRules(s, state, was, before, now)
	}
	text := jsonv.Write(state)
	if s.Scan != a.scans { // the page shows another model, also in a tab that did not ask for the scan
		text = `{"model":` + a.model.text + "," + text[1:]
	}
	return text, err
}

// setRules says which rules a step of the page changed the violations of, and where the new violations are.
func (a *editApp) setRules(s edit.Step, state *jsonv.Object, was *draftState, before, now *shownDraft) {
	if s.What != "draft" || a.run() == was {
		return
	}
	type rule struct{ view, id string }
	var order []rule
	counts := map[rule][2]int{}
	count := func(vs []*arch.Violation, i int) {
		for _, v := range vs {
			r := rule{v.View, v.Rule}
			c, known := counts[r]
			if !known {
				order = append(order, r)
			}
			c[i]++
			counts[r] = c
		}
	}
	fresh := beyond(now.notAccepted(), before.notAccepted())
	count(fresh, 0)
	count(beyond(before.notAccepted(), now.notAccepted()), 1)
	rules := make([]any, len(order))
	for i, r := range order {
		rules[i] = jsonv.NewObject().Set("view", r.view).Set("rule", r.id).Set("added", float64(counts[r][0])).Set("removed", float64(counts[r][1]))
	}
	state.Set("rules", rules).Set("places", placeList(arch.Places(fresh, a.model.graph)))
}

// answers tells whether a refusal comes with the draft as it is.
func answers(err error) bool {
	var refused *edit.Refused
	return errors.Is(err, edit.ErrStale) || errors.Is(err, edit.ErrStarted) || errors.As(err, &refused)
}

// more is how many violations a has that b has not.
func more(a, b map[string]int) int {
	n := 0
	for f, c := range a {
		n += max(0, c-b[f])
	}
	return n
}

// step changes the draft. What the page has to know besides the draft goes into the answer.
func (a *editApp) step(s edit.Step, answer *jsonv.Object) error {
	if s.At != a.at {
		return edit.ErrStale
	}
	switch s.What {
	case "undo":
		a.move(max(0, a.pos-1))
	case "redo":
		a.move(min(len(a.steps)-1, a.pos+1))
	case "discard":
		a.move(0) // the later states stay, so redo leads back to them
	case "start":
		return a.begin(s.How)
	case "draft":
		root, err := a.sent(s.Body)
		if err != nil {
			return &edit.Refused{Err: err}
		}
		return a.change(root)
	default:
		return a.answered(s, answer)
	}
	return nil
}

// answered takes a step that the page needs an answer to.
func (a *editApp) answered(s edit.Step, answer *jsonv.Object) error {
	if s.What != "save" && s.What != "rescan" && a.run().arch == nil {
		return edit.ErrUnknown
	}
	return map[string]func(edit.Step, *jsonv.Object) error{"save": a.save, "accept": a.accept, "rescan": a.showScan, "review": a.review, "keep": a.keep,
		"back": a.putBack, "take": a.take, "leave": a.leave}[s.What](s, answer)
}

// move makes another state count.
func (a *editApp) move(to int) {
	if to != a.pos {
		a.pos, a.shown = to, nil
		a.at++
	}
}

// change adds a state after the one that counts, and drops those that were undone.
func (a *editApp) change(root *jsonv.Object) error {
	was := a.run()
	if was.arch != nil && jsonv.Write(was.arch.Root) == jsonv.Write(root) {
		return nil
	}
	return a.add(root, was.file, was.left)
}

// add makes root the next state, with the file that is known then and the changes of it that are left out.
func (a *editApp) add(root *jsonv.Object, file knownFile, left map[string]bool) error {
	r, err := a.runOf(root)
	if err != nil {
		return err
	}
	a.steps = append(a.steps[:a.pos+1:a.pos+1], &draftState{r, file, left, a.run().next})
	a.move(a.pos + 1)
	return nil
}

// runOf is the check of another architecture, with the options and the baseline of the state that counts.
func (a *editApp) runOf(root *jsonv.Object) (*checkRun, error) {
	was := a.run()
	ar, err := arch.FromJSON(was.rules, jsonv.Write(root), root)
	if err != nil {
		return nil, &edit.Refused{Err: err}
	}
	r := &checkRun{checkOptions: was.checkOptions, arch: ar, inBaseline: was.inBaseline, baselineIn: was.baselineIn, noBaseline: was.noBaseline,
		checked: map[*jsonv.Object]bool{}, patterned: map[*jsonv.Object]bool{}}
	return r, r.pickViews()
}

// sent is the architecture with the views of the page. Every other field stays as it is. When there is no
// architecture yet, they come from the page too, such as those of an imported file.
func (a *editApp) sent(body string) (*jsonv.Object, error) {
	v, err := jsonv.Parse(body)
	if err != nil {
		return nil, err
	}
	page, ok := v.(*jsonv.Object)
	if !ok {
		return nil, errors.New(`expected a JSON object with a "views" array`)
	}
	views, ok := page.Get("views").([]any)
	if !ok {
		return nil, errors.New(`"views" must be an array`)
	}
	root := jsonv.NewObject()
	if was := a.run(); was.arch != nil {
		copyFields(root, was.arch.Root)
		root.Set("views", views)
	} else {
		copyFields(root, newArchitecture(was.scan.exclude))
		copyFields(root, page)
		if !root.Has("current") && len(views) > 0 {
			root.Set("current", viewID(views[0]))
		}
	}
	if root.Has("current") && !hasView(views, root.Get("current")) {
		root.Remove("current")
	}
	return root, nil
}

func copyFields(to, from *jsonv.Object) {
	for _, k := range from.Keys() {
		to.Set(k, from.Get(k))
	}
}

func viewID(view any) any {
	if o, ok := view.(*jsonv.Object); ok {
		return o.Get("id")
	}
	return nil
}

func hasView(views []any, id any) bool {
	for _, v := range views {
		if id != nil && jsonv.Write(viewID(v)) == jsonv.Write(id) {
			return true
		}
	}
	return false
}
