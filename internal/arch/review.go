package arch

import (
	"crypto/sha256"
	"fmt"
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
	fromFile, fromBase := Compare(r.theirs, r.theirs, draft).Changes, Compare(r.base, r.base, draft).Changes
	out := make([]State, len(r.Changes))
	for i, x := range r.Changes {
		switch {
		case !touched(fromFile, x):
		case !touched(fromBase, x):
			out[i] = Back
		default:
			out[i] = Edited
		}
	}
	return out
}

func touched(changes []*Change, x *Change) bool {
	return slices.ContainsFunc(changes, func(c *Change) bool {
		return c.ID == x.ID || x.in != "" && c.in == x.in && (c.whole || x.whole)
	})
}

// with is the file with these entries as base has them.
func (r *Review) with(back []bool) *jsonv.Object {
	take := make([]bool, len(back))
	for i, b := range back {
		take[i] = !b
	}
	return Compare(r.base, r.base, r.theirs).Merge(take)
}

// Turn puts entry i of the draft back to what base has, or gives it what the file has. others are the entries that turn
// with it, because a rule needs each group it names.
func (r *Review) Turn(draft *jsonv.Object, i int, back bool) (out *jsonv.Object, others []int, err error) {
	t := &turning{Review: r, from: make([]bool, len(r.Changes)), to: make([]bool, len(r.Changes)), turned: map[int]bool{}}
	for j, s := range r.States(draft) {
		t.from[j] = s == Back
		t.to[j] = s == Back
	}
	t.turn(i, back)
	for {
		c := Compare(r.with(t.from), draft, r.with(t.to))
		out = c.Merge(yes(len(c.Changes)))
		view, rule, group := missingGroup(out)
		if view == "" {
			delete(t.turned, i)
			for j := range r.Changes {
				if t.turned[j] {
					others = append(others, j)
				}
			}
			return out, others, nil
		}
		if !t.repair(view, rule, group) {
			return nil, nil, fmt.Errorf("the rule %s names the group %s. Change or delete that rule first", ruleName(out, view, rule), showID(group))
		}
	}
}

// turning is the entries on their way from one version to the other.
type turning struct {
	*Review
	from, to []bool // as base has them?
	turned   map[int]bool
}

func (t *turning) turn(i int, back bool) { t.from[i], t.to[i], t.turned[i] = !back, back, true }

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

func yes(n int) []bool {
	l := make([]bool, n)
	for i := range l {
		l[i] = true
	}
	return l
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
	v, err := jsonv.Parse(item[len("id s") : len(item)-len(" 1")])
	if err != nil {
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
