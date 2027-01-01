package arch

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Reviewing what an architecture file changed since base, one entry at a time
// (spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md).

// Field is a field of an entry that differs, with its values. Was and Is tell whether the versions have it.
type Field struct {
	Name        string
	Before, Now any
	Was, Is     bool
}

// ruleDefaults are what a rule without the field has.
var ruleDefaults = map[string]any{"strict": false, "tests": false, "severity": "error"}

func fieldOf(k string, b, f *jsonv.Object) Field {
	return Field{Name: k, Before: b.Get(k), Now: f.Get(k), Was: b.Has(k), Is: f.Has(k)}
}

// fieldsBetween are the fields of an entry that differ between base and the file.
func fieldsBetween(kind string, base, file any) []Field {
	b, f := fieldsOf(base), fieldsOf(file)
	var out []Field
	for _, k := range union(f.Keys(), b.Keys()) {
		if k == "id" || fieldKey(b, k) == fieldKey(f, k) {
			continue
		}
		x := fieldOf(k, b, f)
		if def, ok := ruleDefaults[k]; ok && kind == "rule" && base != nil && file != nil {
			if !x.Was {
				x.Before, x.Was = def, true
			} else if !x.Is {
				x.Now, x.Is = def, true
			}
		}
		out = append(out, x)
	}
	return out
}

// movedField is the assignments that belong to an entry, as the field assign.
func (v *viewMerge) movedField(keys []string) []Field {
	if len(keys) == 0 {
		return nil
	}
	b, t := jsonv.NewObject(), jsonv.NewObject()
	for _, k := range keys {
		setAs(b, k, v.b.assign)
		setAs(t, k, v.t.assign)
	}
	return []Field{{Name: "assign", Before: b, Now: t, Was: b.Len() > 0, Is: t.Len() > 0}}
}

func either(a, b any) any {
	if a != nil {
		return a
	}
	return b
}

// EntryID is the id the file gives the entry, nil for a field of the file.
func (x *Change) EntryID() any {
	if x.Kind == "field" {
		return nil
	}
	return fieldsOf(x.entry).Get("id")
}

// ViewID is the id of the view the entry is in, nil for a field of the file.
func (c *Comparison) ViewID(x *Change) any {
	for _, o := range []*jsonv.Object{c.theirs, c.base} {
		if v := listOf(o, "views").at[x.in]; v != nil {
			return fieldsOf(v).Get("id")
		}
	}
	return nil
}

// Reason is why the entry is there, as its description says.
func (x *Change) Reason() string {
	s, _ := fieldsOf(x.entry).Get("description").(string)
	return s
}

// Label is the name of a group or a view, and "" for what has only an id.
func (x *Change) Label() string {
	s, _ := fieldsOf(x.entry).Get("name").(string)
	return s
}

// RuleText is the rule of the entry: its kind and what it asks for, and ok is false for another entry.
func (x *Change) RuleText() (kind, text string, ok bool) {
	r, isObject := x.entry.(*jsonv.Object)
	if x.Kind != "rule" || !isObject {
		return "", "", false
	}
	kind, _ = r.Get("kind").(string)
	return kind, ruleEnds(r, kind), true
}

// Review is the entries a file changed since base. Any of them can be put back.
type Review struct {
	*Comparison
	Keys []string // for each entry a text that stands for it and for what changed in it

	draft  *jsonv.Object // the last one States was asked for, as each Turn of it asks again
	states []State
}

// NewReview compares a file with base, which is nil when there was none.
func NewReview(base, file *jsonv.Object) *Review {
	if base == nil {
		base = jsonv.NewObject()
	}
	r := &Review{Comparison: Compare(base, base, file)}
	for _, x := range r.Changes {
		r.Keys = append(r.Keys, fmt.Sprintf("%x", sha256.Sum256([]byte(x.ID+"\x00"+x.Values))))
	}
	return r
}

// State is how a draft has an entry of a review.
type State int

// AsFile: as the file has it. Back: as base has it. Edited: in another way.
const (
	AsFile State = iota
	Back
	Edited
)

// States tells how the draft has each entry.
func (r *Review) States(draft *jsonv.Object) []State {
	if r.states == nil || r.draft != draft {
		r.draft, r.states = draft, r.statesOf(draft)
	}
	return r.states
}

func (r *Review) statesOf(draft *jsonv.Object) []State {
	fromFile, fromBase := r.touched(r.theirs, draft), r.touched(r.base, draft)
	out := make([]State, len(r.Changes))
	for i := range r.Changes {
		switch {
		case !fromFile[i]:
		case !fromBase[i]:
			out[i] = Back
		default:
			out[i] = Edited
		}
	}
	return out
}

// touched is the entries that the draft has in another way than a version.
func (r *Review) touched(version, draft *jsonv.Object) map[int]bool {
	out := map[int]bool{}
	for _, c := range Compare(version, version, draft).Changes {
		for i, x := range r.Changes {
			if c.covers(x) {
				out[i] = true
			}
		}
		for _, k := range c.places { // it belongs to one entry, whatever group the draft has it in
			i, ok := r.holder(c.in, k)
			if !ok {
				i, ok = r.entry(c.ID)
			}
			if ok {
				out[i] = true
			}
		}
	}
	return out
}

// covers tells whether a change is one of the same entry, besides its assignments.
func (c *Change) covers(x *Change) bool {
	if c.whole || x.whole {
		return c.in == x.in
	}
	return c.ID == x.ID && (c.self || c.Kind == "field")
}

// viewGone tells whether an entry is a part of a view that the draft does not have, or not with parts to compare.
func (r *Review) viewGone(x *Change, draft *jsonv.Object) bool {
	return x.in != "" && !x.whole && !regular(listOf(draft, "views").at[x.in])
}

// Both is the three versions of each entry that the draft and the file changed in different ways, by its number. What
// stands in another entry is not in it.
func (r *Review) Both(draft *jsonv.Object) map[int]*Change {
	out, states := map[int]*Change{}, r.States(draft)
	for _, x := range Compare(r.base, draft, r.theirs).Changes {
		if i, ok := r.entry(x.ID); ok && x.Both && states[i] == Edited {
			x.Details = slices.DeleteFunc(x.Details, func(d Detail) bool { return r.elsewhere(i, d) })
			out[i] = x
		}
	}
	for i, x := range r.Changes {
		if states[i] == Edited && r.viewGone(x, draft) {
			out[i] = x // the draft has nothing of it
		}
	}
	return out
}

// elsewhere tells whether a detail is an assignment of another entry than i.
func (r *Review) elsewhere(i int, d Detail) bool {
	k, isPlace := strings.CutPrefix(d.What, placeLabel)
	h, held := r.holder(r.Changes[i].in, k)
	return isPlace && held && h != i
}

func (r *Review) entry(id string) (int, bool) {
	i := slices.IndexFunc(r.Changes, func(x *Change) bool { return x.ID == id })
	return i, i >= 0
}

// holder is the entry an assignment belongs to.
func (r *Review) holder(view, key string) (int, bool) {
	i := slices.IndexFunc(r.Changes, func(x *Change) bool { return x.in == view && slices.Contains(x.places, key) })
	return i, i >= 0
}

// with is the file with these entries as base has them.
func (r *Review) with(back []bool) *jsonv.Object {
	if !slices.Contains(back, true) {
		return r.theirs
	}
	take := make([]bool, len(back))
	for i, b := range back {
		take[i] = !b
	}
	c := Compare(r.base, r.base, r.theirs)
	c.keeps = true
	return c.Merge(take)
}

// Turn puts entry i of the draft back to what base has, or gives it what the file has. others are the entries that turn
// with it, because a rule, a group or an assignment needs the group it names.
func (r *Review) Turn(draft *jsonv.Object, i int, back bool) (out *jsonv.Object, others []int, err error) {
	t := &turning{Review: r, to: make([]bool, len(r.Changes)), turned: map[int]bool{}, before: r.States(draft)}
	for j, s := range t.before {
		t.to[j] = s == Back
	}
	t.turn(i, back)
	if r.viewGone(r.Changes[i], draft) { // it comes back as a whole
		for j, y := range r.Changes {
			if y.in == r.Changes[i].in {
				t.turn(j, back)
			}
		}
	}
	for {
		c := t.apply(draft)
		out = c.finish()
		if view, rule, group := missingGroup(out); view != "" {
			if !t.repair(view, rule, group) {
				return nil, nil, fmt.Errorf("the rule %s names the group %s. Change or delete that rule first", ruleName(out, view, rule), showID(group))
			}
		} else if !slices.ContainsFunc(c.dropped, t.restore) {
			break
		}
	}
	delete(t.turned, i)
	return out, slices.Sorted(maps.Keys(t.turned)), nil
}

// turning is the entries on their way from one version to the other.
type turning struct {
	*Review
	to     []bool // as base has them?
	turned map[int]bool
	before []State // of the draft
}

func (t *turning) turn(i int, back bool) { t.to[i], t.turned[i] = back, true }

// apply gives the draft the entries that turned, and leaves everything else in it.
func (t *turning) apply(draft *jsonv.Object) *Comparison {
	to := t.with(t.to)
	c := Compare(draft, draft, to)
	c.wrote = []*jsonv.Object{t.base, t.theirs}
	views, merging, moved := listOf(to, "views"), map[string]*viewMerge{}, map[string]map[string][]string{}
	for _, v := range c.merging {
		merging[v.id], moved[v.id] = v, v.m.moved(v.t)
	}
	for i, x := range t.Changes {
		v := merging[x.in]
		switch {
		case !t.turned[i]:
		case x.Kind == "field" && x.Name == orderOfViews:
			c.viewOrder = views.order
		case x.Kind == "field":
			setAs(c.out, x.Name, to)
		case v == nil || x.whole: // the draft does not have the view, or as it is to be
			c.views.set(x.in, views.at[x.in])
		default:
			v.give(x, slices.Concat(x.places, t.free(x, moved[x.in])))
		}
	}
	return c
}

// free is the assignments that moved into or out of the group of an entry, or are in none, and belong to no entry.
func (t *turning) free(x *Change, moved map[string][]string) []string {
	if x.Kind == "rule" { // its id can be that of a group
		return nil
	}
	return slices.DeleteFunc(slices.Clone(moved[x.item]), func(k string) bool { _, held := t.holder(x.in, k); return held })
}

// give gives the draft an entry as the file has it, with these assignments.
func (v *viewMerge) give(x *Change, places []string) {
	v.taken = true
	switch x.Kind {
	case "view":
		v.own, v.asFile = v.t.own, true
	case "group":
		v.m.groups.set(x.item, v.t.groups.at[x.item])
	case "rule":
		v.m.rules.set(x.item, v.t.rules.at[x.item])
	}
	for _, k := range places {
		setAs(v.assign, k, v.t.assign)
	}
}

// repair turns the entry of the group, else the one of the rule that names it, and is false when neither helps.
func (t *turning) repair(view, rule, group string) bool {
	for _, x := range []struct{ kind, item string }{{"group", group}, {"rule", rule}} {
		for i, c := range t.Changes {
			if t.turned[i] || c.in != view || c.Kind != x.kind || c.item != x.item {
				continue
			}
			t.turn(i, t.helps(c, x.kind, group))
			return true
		}
	}
	return false
}

// helps tells whether base's version of an entry has the group, or is a rule that does not name it.
func (t *turning) helps(c *Change, kind, group string) bool {
	if kind == "group" {
		return c.What == "deleted"
	}
	rule := listOf(fieldsOf(listOf(t.base, "views").at[c.in]), "rules").at[c.item]
	return !slices.Contains(groupsNamed(fieldsOf(rule)), group)
}

// restore turns the entry of a group that is gone, else the one of what stood in it, and is false when neither helps. What
// only the draft has in the group goes to the top, as when the user deletes the group.
func (t *turning) restore(d dropped) bool {
	h, ok := t.holder(d.view, d.item)
	if d.kind == "group" {
		h, ok = t.entry("group " + d.item + " of " + d.view)
	}
	if !ok || t.before[h] == Edited && !t.turned[h] {
		return false
	}
	if g, ok := t.entry("group " + d.group + " of " + d.view); ok && !t.turned[g] {
		t.turn(g, t.helps(t.Changes[g], "group", d.group))
		return true
	}
	if t.turned[h] {
		return false
	}
	base := partsOf(fieldsOf(listOf(t.base, "views").at[d.view]))
	o, field := base.assign, d.item
	if d.kind == "group" {
		o, field = fieldsOf(base.groups.at[d.item]), "parent"
	}
	t.turn(h, "id "+fieldKey(o, field)+" 1" != d.group)
	return true
}

// missingGroup is a rule that names a group its view does not have, by their ids in the lists, or three times "".
func missingGroup(root *jsonv.Object) (view, rule, group string) {
	views := listOf(root, "views")
	for _, v := range views.order {
		o := fieldsOf(views.at[v])
		groups, rules := listOf(o, "groups"), listOf(o, "rules")
		for _, r := range rules.order {
			for _, g := range groupsNamed(fieldsOf(rules.at[r])) {
				if groups.at[g] == nil {
					return v, r, g
				}
			}
		}
	}
	return "", "", ""
}

// groupsNamed are the groups a rule names, by their ids in the list.
func groupsNamed(rule *jsonv.Object) []string {
	var out []string
	for _, k := range rule.Keys() {
		if !namesGroups[k] {
			continue
		}
		l, ok := rule.Get(k).([]any)
		if !ok {
			l = []any{rule.Get(k)}
		}
		for _, x := range l {
			if s, ok := x.(string); ok && !strings.HasPrefix(s, "ext:") {
				out = append(out, "id "+valueKey(s)+" 1")
			}
		}
	}
	return out
}

func ruleName(root *jsonv.Object, view, rule string) string {
	return listOf(fieldsOf(listOf(root, "views").at[view]), "rules").name(rule)
}

func showID(item string) string {
	id, isID := strings.CutPrefix(item, "id s")
	id, isFirst := strings.CutSuffix(id, " 1")
	v, err := jsonv.Parse(id)
	if !isID || !isFirst || err != nil {
		return item
	}
	return jsonv.Show(v)
}

// ruleEnds is what a rule is about: the groups, or the level of its cycles.
func ruleEnds(r *jsonv.Object, kind string) string {
	c := &check{rule: r}
	switch kind {
	case "layers":
		return strings.Join(c.list("order"), " > ")
	case "forbid", "allow-only":
		return join(c.list("from")) + " -> " + join(c.list("to"))
	case "independent":
		return join(c.list("groups"))
	case "no-cycles":
		level, _ := r.Get("level").(string)
		if within, ok := r.Get("within").(string); ok {
			return level + " inside " + within
		}
		return level
	}
	scope, _ := r.Get("scope").(string)
	return scope
}
