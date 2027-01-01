package arch

import (
	"slices"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Change is one entry that differs between two versions of the architecture file: a view, a group with its
// assignments, a rule, or any other field (spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md).
type Change struct {
	ID         string // tells it from every other entry, also from one that looks the same
	Kind, Name string // view, group, rule or field
	View       string // the view a group or a rule is in
	What       string // added, changed or deleted
	Both       bool   // the draft changed the same entry in another way
	Details    []Detail
	Values     string // what the versions have, also where the text does not show it

	Fields []Field // what differs, as the versions have it

	in         string   // the view it is in or is itself, by its id in the list, "" for a field of the file
	item       string   // the group or rule, by its id in the list
	whole      bool     // one version does not have the view, so it is one entry
	entry      any      // the object itself, in the file, or in base when the file has it no more
	self       bool     // it differs besides its assignments
	places     []string // the assignments of a group, or of the view when they name none, that the file changed
	undo, take func()   // drop what the draft changed in the entry, and take the file's version
}

// Detail is one field of a changed entry as text, nil where a version does not have it.
type Detail struct {
	What             string
	Was, File, Draft any // Draft only when both changed the entry
}

// Comparison is what a file changed since base, seen from a draft that also started at base.
type Comparison struct {
	Changes            []*Change
	base, mine, theirs *jsonv.Object
	out                *jsonv.Object // the result: the fields of the draft
	views              *itemList     // and its views
	merging            []*viewMerge
	viewOrder          []string        // of the file, when its order counts
	wrote              []*jsonv.Object // the versions people wrote: what led nowhere there stays
	keeps              bool            // the result may name groups that are gone
	dropped            []dropped
}

// orderOfViews is the name of the entry for it.
const orderOfViews = "order of the views"

// Compare lists what theirs changed since base and mine does not have yet. base is nil when there was no file.
func Compare(base, mine, theirs *jsonv.Object) *Comparison {
	if base == nil {
		base = jsonv.NewObject()
	}
	c := &Comparison{base: base, mine: mine, theirs: theirs, out: copyObject(mine), views: listOf(mine, "views"),
		wrote: []*jsonv.Object{theirs}}
	c.fields()
	b, t := listOf(base, "views"), listOf(theirs, "views")
	for _, id := range union(t.order, b.order) {
		c.view(id, b.at[id], c.views.at[id], t.at[id])
	}
	if m := c.views; reordered(b, t) && reordered(m, t) {
		x := &Change{Kind: "field", Name: orderOfViews, What: "changed", Both: reordered(b, m), take: func() { c.viewOrder = t.order }}
		x.addOrder("value", b, t, m)
		c.add(x)
	}
	return c
}

// Merge is the draft with the entries it takes from the file. It has one answer per change, and is called once.
func (c *Comparison) Merge(take []bool) *jsonv.Object {
	for _, step := range []func(*Change) func(){func(x *Change) func() { return x.undo }, func(x *Change) func() { return x.take }} {
		for i, x := range c.Changes {
			if f := step(x); take[i] && f != nil {
				f()
			}
		}
	}
	return c.finish()
}

func (c *Comparison) finish() *jsonv.Object {
	t := listOf(c.theirs, "views")
	for _, v := range c.merging {
		v.finish()
	}
	if order := c.views.order; len(order) > 0 || len(t.order) > 0 {
		c.out.Set("views", c.views.inOrder(order, t.order, c.viewOrder != nil))
	}
	return c.out
}

func (c *Comparison) add(x *Change) {
	if !x.Both {
		for i := range x.Details {
			x.Details[i].Draft = nil
		}
	}
	if x.ID == "" { // a field of the file
		x.ID = x.Kind + " " + x.Name
	}
	c.Changes = append(c.Changes, x)
}

// fields compares what the file has besides its views.
func (c *Comparison) fields() {
	for _, k := range union(c.theirs.Keys(), c.base.Keys()) {
		if k == "views" {
			continue
		}
		b, m, t := fieldKey(c.base, k), fieldKey(c.mine, k), fieldKey(c.theirs, k)
		if b == t || m == t {
			continue
		}
		root := func(o *jsonv.Object) version { return version{o, &viewParts{}} } // no view: its lists stand in full
		c.add(&Change{Kind: "field", Name: k, What: happened(c.base.Has(k), c.theirs.Has(k)), Both: b != m,
			Details: []Detail{detail("value", k, root(c.base), root(c.theirs), root(c.mine), b != m)},
			Fields:  []Field{fieldOf(k, c.base, c.theirs)},
			Values:  values(b != m, b, t, m),
			take:    func() { setAs(c.out, k, c.theirs) }})
	}
}

// view compares one view: as a whole when one version does not have it, else entry by entry.
func (c *Comparison) view(id string, base, mine, theirs any) {
	b, m, t := itemKey(base), itemKey(mine), itemKey(theirs)
	if b == t || m == t {
		return
	}
	if b != "" && m != "" && t != "" && regular(base) && regular(mine) && regular(theirs) {
		c.merging = append(c.merging, newViewMerge(c, id, base.(*jsonv.Object), mine.(*jsonv.Object), theirs.(*jsonv.Object)))
		return
	}
	c.add(&Change{ID: "view " + id, Kind: "view", Name: c.viewName(id), What: happened(b != "", t != ""), Both: b != m,
		Details: details(version{base, nil}, version{theirs, nil}, version{mine, nil}, b != m),
		Fields:  fieldsBetween("view", base, theirs), in: id, whole: true, entry: either(theirs, base),
		Values: values(b != m, b, t, m),
		take:   func() { c.views.set(id, theirs) }})
}

// viewName is the name of a view in the file, else in the version before.
func (c *Comparison) viewName(id string) string {
	l := listOf(c.theirs, "views")
	if l.at[id] == nil {
		l = listOf(c.base, "views")
	}
	return l.name(id)
}

// values are the keys of what base, the file and the draft have. The draft counts when both changed the entry.
func values(both bool, base, file, draft string) string {
	if !both {
		draft = ""
	}
	return strings.Join([]string{base, file, draft}, "\x00")
}

func happened(before, after bool) string {
	switch {
	case !before:
		return "added"
	case !after:
		return "deleted"
	}
	return "changed"
}

// itemList is a list of the file whose items are found by their id.
type itemList struct {
	order []string
	at    map[string]any
	named map[string][]string // the items by their name, found when one is asked for
}

// listOf reads a list of o. An item is known by its id and how many before it have the same one, because a
// valid file can have groups and views without an id. What the core resolved is left out of a view.
func listOf(o *jsonv.Object, field string) *itemList {
	l := &itemList{at: map[string]any{}}
	items, _ := o.Get(field).([]any)
	seen := map[string]int{}
	for _, x := range items {
		id := "other"
		if io, ok := x.(*jsonv.Object); ok {
			id = "id " + fieldKey(io, "id")
			if field == "views" {
				x = unresolved(io)
			}
		}
		seen[id]++
		id += " " + strconv.Itoa(seen[id])
		l.order = append(l.order, id)
		l.at[id] = x
	}
	return l
}

func (l *itemList) set(id string, x any) {
	l.named = nil
	if x == nil {
		delete(l.at, id)
	} else {
		l.at[id] = x
	}
}

// inOrder is the items in the order of the draft, or in the file's. Each item that order does not have comes after the
// one before it in the other.
func (l *itemList) inOrder(mine, theirs []string, asTheirs bool) []any {
	if asTheirs {
		mine, theirs = theirs, mine
	}
	var ids []string
	for _, id := range mine {
		if _, ok := l.at[id]; ok {
			ids = append(ids, id)
		}
	}
	after := 0
	for _, id := range theirs {
		if _, ok := l.at[id]; !ok {
			continue
		}
		i := slices.Index(ids, id)
		if i < 0 {
			i = after
			ids = slices.Insert(ids, i, id)
		}
		after = i + 1
	}
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = l.at[id]
	}
	return out
}

// name is the name of an item. When another one has the same, the group around it and its id tell them apart.
func (l *itemList) name(id string) string {
	if l.named == nil {
		l.named = map[string][]string{}
		for i, x := range l.at {
			l.named[entryName(x)] = append(l.named[entryName(x)], i)
		}
	}
	name := entryName(l.at[id])
	if same := l.named[name]; len(same) == 0 || len(same) == 1 && same[0] == id {
		return name
	}
	o := fieldsOf(l.at[id])
	in := ""
	if parent := l.at["id "+fieldKey(o, "parent")+" 1"]; parent != nil && o.Has("parent") {
		in = "in " + entryName(parent) + ", "
	}
	return name + " (" + in + "id " + jsonv.Show(o.Get("id")) + ")"
}

func (l *itemList) names() any {
	names := make([]any, len(l.order))
	for i, id := range l.order {
		names[i] = l.name(id)
	}
	return asText(names, nil)
}

func (l *itemList) ids() any { return asText(l.idValues(), nil) }

func (l *itemList) idValues() []any {
	ids := make([]any, len(l.order))
	for i, id := range l.order {
		ids[i] = fieldsOf(l.at[id]).Get("id")
	}
	return ids
}

// addOrder adds the order of a list in the three versions.
func (x *Change) addOrder(what string, b, t, m *itemList) {
	key := func(l *itemList) string { return strings.Join(l.order, "\x00") }
	x.Values += "\x00" + what + values(x.Both, key(b), key(t), key(m))
	d := Detail{what, b.names(), t.names(), m.names()}
	if hides(d, key(b), key(t), key(m), x.Both) {
		d = Detail{what, b.ids(), t.ids(), m.ids()}
	}
	x.Details = append(x.Details, d)
	x.Fields = append(x.Fields, Field{Name: what, Before: b.idValues(), Now: t.idValues(), Was: true, Is: true})
}

// reordered tells whether the items both lists have come in another order.
func reordered(a, b *itemList) bool {
	common := func(l, other *itemList) []string {
		return slices.DeleteFunc(slices.Clone(l.order), func(id string) bool { return other.at[id] == nil })
	}
	return !slices.Equal(common(a, b), common(b, a))
}

// union is the first list and what only the second has.
func union(a, b []string) []string {
	out, in := slices.Clone(a), make(map[string]bool, len(a))
	for _, x := range a {
		in[x] = true
	}
	for _, x := range b {
		if !in[x] {
			out = append(out, x)
		}
	}
	return out
}

// fieldKey is equal for equal values, and "" for a missing field.
func fieldKey(o *jsonv.Object, k string) string {
	if !o.Has(k) {
		return ""
	}
	return valueKey(o.Get(k))
}

// itemKey is equal for items with the same meaning, and "" for a missing one. An empty list is as good as none.
func itemKey(x any) string {
	if x == nil {
		return ""
	}
	o, ok := x.(*jsonv.Object)
	if !ok || !regular(o) {
		return valueKey(x)
	}
	o = copyObject(o)
	for _, k := range viewLists {
		if l, ok := o.Get(k).([]any); ok && len(l) == 0 {
			o.Remove(k)
		}
	}
	if a, ok := o.Get("assign").(*jsonv.Object); ok && a.Len() == 0 {
		o.Remove("assign")
	}
	return valueKey(o)
}

var viewLists = []string{"groups", "rules"}

// regular tells whether the parts of a view can be compared one by one.
func regular(x any) bool {
	o, ok := x.(*jsonv.Object)
	if !ok {
		return false
	}
	for _, k := range viewLists {
		if _, ok := o.Get(k).([]any); !ok && o.Has(k) {
			return false
		}
	}
	_, ok = o.Get("assign").(*jsonv.Object)
	return ok || !o.Has("assign")
}

func setAs(to *jsonv.Object, k string, from *jsonv.Object) {
	if from.Has(k) {
		to.Set(k, from.Get(k))
	} else {
		to.Remove(k)
	}
}
