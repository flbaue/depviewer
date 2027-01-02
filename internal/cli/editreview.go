package cli

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"math"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The two lists of changes in depviewer edit, which work alike. One is what the architecture file changed since the
// last commit (spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md): the user
// keeps each change or puts it back. The other is what the file changed on disk while it was open
// (spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md): the user takes each change
// into the draft or leaves it out.

// reviewing is what the app knows about both lists.
type reviewing struct {
	readBase func(rules string) (*baseFile, error)
	opened   knownFile       // what the file is compared with when there is no commit
	base     *baseFile       // what it is compared with now
	outside  *knownFile      // the file on disk, when it is another one than the draft knows
	kept     map[string]bool // the changes the user keeps, by key, until edit mode ends
	lists    map[bool]*changeList
}

// changeList is one of the lists with its numbers. They are found when the page shows it.
type changeList struct {
	id string
	*arch.Review
	counted *counted
	taking  *taking // of the list of a save, whose numbers are about the draft
}

// refreshBase reads the commit anew, as the user can commit at any time.
func (a *editApp) refreshBase() {
	v := &a.reviewing
	b, err := v.readBase(a.run().rules)
	unusable := b != nil && b.problem != "" // the commit is there, and its file is none
	switch {
	case err == nil:
		v.base = b
	case unusable:
		v.base = &baseFile{root: v.opened.root, text: v.opened.text, opened: true, problem: b.problem}
	case v.base == nil || v.base.opened:
		v.base = &baseFile{root: v.opened.root, text: v.opened.text, opened: true}
	}
}

// refreshOutside reads the file on disk anew.
func (a *editApp) refreshOutside() error {
	r := a.run()
	now, err := onDisk(r.rules)
	a.outside = nil
	if err == nil && now.root != nil && r.arch != nil && now.text != r.file.text {
		a.outside = &now
		if len(a.list(true).Changes) == 0 { // only its format changed
			a.outside = nil
		}
	}
	return err
}

// list is the changes since the commit, or those outside, without numbers. nil when there is no file to compare.
func (a *editApp) list(outside bool) *changeList {
	v, r := &a.reviewing, a.run()
	before, now := v.base.root, r.file
	text := v.base.text
	if outside {
		if v.outside == nil {
			return nil
		}
		before, text, now = r.file.root, r.file.text, *v.outside
	}
	if now.root == nil {
		return nil
	}
	id := fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%d\x00%v\x00%s\x00%s", a.scans, r.baselineIn, text, now.text)))
	if l := v.lists[outside]; l != nil && l.id == id {
		return l
	}
	v.lists[outside] = &changeList{id: id, Review: arch.NewReview(before, now.root)}
	return v.lists[outside]
}

// count finds the numbers of a list.
func (a *editApp) count(l *changeList, outside bool) error {
	if l.counted != nil {
		return nil
	}
	c := newCounter(a.run().checkRun, a.model)
	if outside {
		l.taking = &taking{counter: c, known: make([]bool, len(l.Changes))}
		l.counted = &counted{Review: l.Review, entries: make([]entryCount, len(l.Changes))}
		return a.countTaking(l)
	}
	var err error
	l.counted, err = c.review(a.base.root, a.run().file.root)
	return err
}

// answerOf is how an entry stands: open, kept, back or edited since the commit, and open, both, taken, left or mine outside.
func (a *editApp) answerOf(l *changeList, i int, s arch.State, outside bool) string {
	if !outside {
		if s == arch.AsFile && a.kept[l.Keys[i]] {
			return "kept"
		}
		return [...]string{"open", "back", "edited"}[s]
	}
	left := a.run().left[l.Keys[i]]
	switch {
	case s == arch.AsFile:
		return "taken"
	case s == arch.Edited && left:
		return "mine"
	case s == arch.Edited:
		return "both"
	case left:
		return "left"
	}
	return "open"
}

// states is what the page shows of a list beside the draft, nil without one.
func (a *editApp) states(outside bool) *jsonv.Object {
	l := a.list(outside)
	if l == nil {
		return nil
	}
	open, states := 0, make([]any, len(l.Changes))
	for i, s := range l.States(a.run().arch.Root) {
		states[i] = a.answerOf(l, i, s, outside)
		if states[i] == "open" || states[i] == "both" {
			open++
		}
	}
	o := jsonv.NewObject().Set("id", l.id).Set("open", float64(open)).Set("states", states)
	if outside {
		o.Set("both", a.bothChanged(l))
	} else {
		o.Set("edited", a.bothChanged(l))
	}
	if l.counted != nil {
		a.addNumbers(o, l, outside)
	}
	return o
}

// addNumbers adds to the states of a list with numbers what they are beside the draft: how many of the added violations
// it has, or what taking each entry of a save does to it.
func (a *editApp) addNumbers(o *jsonv.Object, l *changeList, outside bool) {
	list := make([]any, len(l.Changes))
	if !outside {
		for i, n := range l.counted.entries {
			list[i] = float64(a.stillOpen(n.adds))
		}
		o.Set("left", list)
		return
	}
	if a.countTaking(l) != nil {
		return // the page keeps the numbers it has
	}
	for i, n := range l.counted.entries {
		list[i] = a.numbers(jsonv.NewObject(), n)
	}
	o.Set("numbers", list)
}

// stillOpen is how many of these violations the draft has.
func (a *editApp) stillOpen(vs []*arch.Violation) int {
	n, seen := 0, map[string]int{}
	for _, v := range vs {
		if seen[v.Fingerprint]++; seen[v.Fingerprint] <= a.show().open[v.Fingerprint] {
			n++
		}
	}
	return n
}

// bothChanged is the three versions of each entry that the draft changed too, by the number of the entry.
func (a *editApp) bothChanged(l *changeList) *jsonv.Object {
	out := jsonv.NewObject()
	r := a.run()
	for i, x := range l.Both(r.arch.Root) {
		out.Set(fmt.Sprint(i), detailList(x))
	}
	return out
}

func detailList(x *arch.Change) []any {
	out := make([]any, len(x.Details))
	for i, d := range x.Details {
		out[i] = jsonv.NewObject().Set("what", d.What).Set("was", d.Was).Set("file", d.File).Set("draft", d.Draft)
	}
	return out
}

// review gives the page a list with its numbers. It changes nothing.
func (a *editApp) review(s edit.Step, answer *jsonv.Object) error {
	outside := s.How == "file"
	if s.How != "" && !outside {
		return edit.ErrUnknown
	}
	a.refreshBase()
	if err := a.refreshOutside(); err != nil && outside {
		answer.Set("problem", err.Error())
		return nil
	}
	l := a.list(outside)
	if l == nil {
		answer.Set("review", nil)
		return nil
	}
	if err := a.count(l, outside); err != nil {
		answer.Set("problem", err.Error())
		return nil
	}
	answer.Set("review", a.shownList(l, outside))
	return nil
}

func (a *editApp) shownList(l *changeList, outside bool) *jsonv.Object {
	c := l.counted
	entries := make([]any, len(l.Changes))
	for i, x := range l.Changes {
		rule, _, _ := x.RuleText()
		o := jsonv.NewObject().Set("kind", x.Kind).Set("what", x.What).Set("name", x.Name).Set("viewName", x.View).
			Set("view", l.ViewID(x)).Set("id", x.EntryID()).Set("reason", x.Reason()).Set("rule", rule).Set("details", detailList(x))
		entries[i] = a.numbers(o, c.entries[i])
	}
	out := jsonv.NewObject().Set("id", l.id).Set("outside", outside).Set("file", a.run().rules).Set("violations", float64(len(c.now))).
		Set("before", float64(len(c.before))).Set("entries", entries)
	if !outside {
		base := a.base.json()
		if a.base.named {
			base.Set("named", true)
		}
		out.Set("base", base)
	}
	return out
}

// chosen is the entry an answer of the page is about: { "id": of the list, "entry": its number, "sure": the user knows
// which entries turn with it }.
type chosen struct {
	*changeList
	entry   int
	sure    bool
	outside bool
}

// choose reads an answer. When the list is another one by now, the page gets the new one and nothing is chosen.
func (a *editApp) choose(s edit.Step, outside bool, answer *jsonv.Object) (*chosen, error) {
	v, err := jsonv.Parse(s.Body)
	o, ok := v.(*jsonv.Object)
	if err != nil || !ok {
		return nil, &edit.Refused{Err: errors.New("expected a JSON object with an entry")}
	}
	if outside {
		if err := a.refreshOutside(); err != nil {
			return nil, &edit.Refused{Err: err}
		}
	} else {
		a.refreshBase()
	}
	l := a.list(outside)
	if l == nil || o.Get("id") != l.id {
		answer.Set("problem", "The file changed meanwhile, so nothing was done. This is the new list.")
		return nil, a.review(edit.Step{How: map[bool]string{true: "file"}[outside]}, answer)
	}
	n := 0
	if s.What != "keep" || s.How != "all" { // that is about no entry
		if n, err = entryOf(o, len(l.Changes)); err != nil {
			return nil, err
		}
	}
	return &chosen{l, n, o.Get("sure") == true, outside}, nil
}

// entryOf is the number of the entry that an answer names, of a list with so many.
func entryOf(answer *jsonv.Object, entries int) (int, error) {
	n, isNumber := answer.Get("entry").(float64)
	if !isNumber || n != math.Trunc(n) || n < 0 || n >= float64(entries) {
		return 0, &edit.Refused{Err: errors.New("there is no such change")}
	}
	return int(n), nil
}

// turn gives an entry of the draft what base or the file has. When others turn with it, the page asks first.
func (a *editApp) turn(c *chosen, back bool, answer *jsonv.Object) error {
	r := a.run()
	root, others, err := c.Turn(r.arch.Root, c.entry, back)
	if err != nil {
		return &edit.Refused{Err: err}
	}
	if len(others) > 0 && !c.sure {
		needs := make([]any, len(others))
		for i, x := range others {
			needs[i] = float64(x)
		}
		answer.Set("needs", needs)
		return nil
	}
	if err := a.add(root, r.file, r.left); err != nil {
		return err
	}
	if !c.outside && !back {
		for _, i := range append(others, c.entry) {
			a.kept[c.Keys[i]] = true
		}
	}
	return nil
}

// keep marks a change as kept, and brings it again when it was put back. keep/all marks those that are open.
func (a *editApp) keep(s edit.Step, answer *jsonv.Object) error {
	if s.How != "" && s.How != "all" {
		return edit.ErrUnknown
	}
	c, err := a.choose(s, false, answer)
	if c == nil {
		return err
	}
	states := c.States(a.run().arch.Root)
	if s.How == "all" {
		for i, x := range states {
			if x == arch.AsFile {
				a.kept[c.Keys[i]] = true
			}
		}
		return nil
	}
	if states[c.entry] == arch.AsFile {
		a.kept[c.Keys[c.entry]] = true
		return nil
	}
	return a.turn(c, false, answer)
}

// putBack is a step that puts a change back to what the commit has.
func (a *editApp) putBack(s edit.Step, answer *jsonv.Object) error {
	c, err := a.choose(s, false, answer)
	if c == nil {
		return err
	}
	return a.turn(c, true, answer)
}

// take is a step that gives the draft what the file on disk has.
func (a *editApp) take(s edit.Step, answer *jsonv.Object) error {
	c, err := a.choose(s, true, answer)
	if c == nil {
		return err
	}
	return a.turn(c, false, answer)
}

// leave is a step that leaves a change of the file on disk out. The draft stays, so the next save undoes the change there.
func (a *editApp) leave(s edit.Step, answer *jsonv.Object) error {
	c, err := a.choose(s, true, answer)
	if c == nil {
		return err
	}
	r := a.run()
	left := map[string]bool{c.Keys[c.entry]: true}
	maps.Copy(left, r.left)
	return a.add(r.arch.Root, r.file, left)
}

// saved notes that the file is the draft now. What the user brought in with the save needs no answer any more. before is
// the list against the same commit, so that what differs is the save alone.
func (a *editApp) saved(before *changeList) {
	a.outside = nil
	had := map[string]bool{}
	if before != nil {
		for _, k := range before.Keys {
			had[k] = true
		}
	}
	if l := a.list(false); l != nil {
		for _, k := range l.Keys {
			if !had[k] {
				a.kept[k] = true
			}
		}
	}
}
