package arch

import (
	"slices"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// viewParts is one version of a view in its parts.
type viewParts struct {
	own           *jsonv.Object // the fields besides groups, rules and assign
	groups, rules *itemList
	assign        *jsonv.Object
}

func partsOf(view *jsonv.Object) *viewParts {
	p := &viewParts{own: copyObject(view), groups: listOf(view, "groups"), rules: listOf(view, "rules"), assign: jsonv.NewObject()}
	if a, ok := view.Get("assign").(*jsonv.Object); ok {
		p.assign = copyObject(a)
	}
	for _, k := range []string{"groups", "rules", "assign"} {
		p.own.Remove(k)
	}
	return p
}

// group is the group an element is assigned to, "" for none.
func (p *viewParts) group(key string) string {
	if !p.assign.Has(key) {
		return ""
	}
	id := "id " + fieldKey(p.assign, key) + " 1"
	if p.groups.at[id] == nil {
		return ""
	}
	return id
}

// moved is the assignments that differ from base, by the group they belong to: the new one, else the one the
// element left, else "" for the view.
func (p *viewParts) moved(base *viewParts) map[string][]string {
	by := map[string][]string{}
	for _, k := range union(p.assign.Keys(), base.assign.Keys()) {
		if fieldKey(p.assign, k) == fieldKey(base.assign, k) {
			continue
		}
		g := p.group(k)
		if g == "" {
			g = base.group(k)
		}
		by[g] = append(by[g], k)
	}
	return by
}

// viewMerge compares a view that all three versions have, and puts the result together.
type viewMerge struct {
	*Comparison
	id                   string
	b, m, t              *viewParts
	movedMine, movedFile map[string][]string
	own, assign          *jsonv.Object // the result, with m.groups and m.rules
	groupIDs, ruleIDs    []string      // the draft's order
	taken, asFile        bool          // was an entry taken, and with it the order of the file?
}

func newViewMerge(c *Comparison, id string, base, mine, theirs *jsonv.Object) *viewMerge {
	v := &viewMerge{Comparison: c, id: id, b: partsOf(base), m: partsOf(mine), t: partsOf(theirs)}
	v.movedMine, v.movedFile = v.m.moved(v.b), v.t.moved(v.b)
	v.own, v.assign = v.m.own, copyObject(v.m.assign)
	v.groupIDs, v.ruleIDs = v.m.groups.order, v.m.rules.order
	v.compareOwn()
	for _, g := range union(v.t.groups.order, v.b.groups.order) {
		v.item("group", g, func(p *viewParts) *itemList { return p.groups })
	}
	for _, r := range union(v.t.rules.order, v.b.rules.order) {
		v.item("rule", r, func(p *viewParts) *itemList { return p.rules })
	}
	return v
}

func differ(a, b *viewParts) bool {
	return valueKey(a.own) != valueKey(b.own) || reordered(a.groups, b.groups) || reordered(a.rules, b.rules)
}

// compareOwn is the entry of the view itself: its name and other fields, and the order of its groups and rules.
func (v *viewMerge) compareOwn() {
	if !differ(v.b, v.t) && len(v.movedFile[""]) == 0 || !differ(v.m, v.t) && v.agree("") {
		return
	}
	x := v.entry("view", "", v.b.own, v.m.own, v.t.own, differ(v.b, v.m))
	for _, l := range []struct {
		what    string
		b, m, t *itemList
	}{{"order of the groups", v.b.groups, v.m.groups, v.t.groups}, {"order of the rules", v.b.rules, v.m.rules, v.t.rules}} {
		if reordered(l.b, l.t) || x.Both && reordered(l.b, l.m) {
			x.addOrder(l.what, l.b, l.t, l.m)
		}
	}
	x.ID, x.Name, x.in, x.entry = "view "+v.id, v.viewName(v.id), v.id, v.t.own
	take := x.take
	x.take = func() { take(); v.own, v.asFile = v.t.own, true }
	v.add(x)
}

// item is the entry of a group or a rule.
func (v *viewMerge) item(kind, id string, list func(*viewParts) *itemList) {
	b, m, t := list(v.b).at[id], list(v.m).at[id], list(v.t).at[id]
	owner := ""
	if kind == "group" {
		owner = id
	}
	kb, km, kt := itemKey(b), itemKey(m), itemKey(t)
	if kb == kt && (owner == "" || len(v.movedFile[owner]) == 0) || km == kt && (owner == "" || v.agree(owner)) {
		return
	}
	x := v.entry(kind, owner, b, m, t, kb != km)
	from := list(v.t)
	if t == nil {
		from = list(v.b)
	}
	x.ID, x.Name, x.View = kind+" "+id+" of "+v.id, from.name(id), v.viewName(v.id)
	x.in, x.item, x.entry = v.id, id, from.at[id]
	take := x.take
	x.take = func() { take(); list(v.m).set(id, t) }
	v.add(x)
}

// agree tells whether the draft has the assignments of an entry as the file has them.
func (v *viewMerge) agree(owner string) bool {
	return !slices.ContainsFunc(slices.Concat(v.movedMine[owner], v.movedFile[owner]), func(k string) bool {
		return fieldKey(v.m.assign, k) != fieldKey(v.t.assign, k)
	})
}

// entry is a change with the assignments that belong to it. mineToo tells whether the draft changed the fields.
func (v *viewMerge) entry(kind, owner string, b, m, t any, mineToo bool) *Change {
	x := &Change{Kind: kind, What: happened(b != nil, t != nil)}
	mine, file := v.movedMine[owner], v.movedFile[owner]
	if kind == "rule" {
		mine, file = nil, nil
	}
	x.Both = mineToo || len(mine) > 0 || slices.ContainsFunc(file, func(k string) bool {
		now := fieldKey(v.m.assign, k)
		return now != fieldKey(v.b.assign, k) && now != fieldKey(v.t.assign, k)
	})
	x.Details = details(version{b, v.b}, version{t, v.t}, version{m, v.m}, x.Both)
	keys := file
	if x.Both {
		keys = union(file, mine)
	}
	x.Values = values(x.Both, itemKey(b), itemKey(t), itemKey(m))
	for _, k := range keys {
		v.addPlace(x, k)
	}
	x.Fields = append(fieldsBetween(kind, b, t), v.movedField(file)...)
	x.undo = func() {
		v.taken = true
		for _, k := range mine {
			if fieldKey(v.b.assign, k) == fieldKey(v.t.assign, k) { // else the entry that has it in the file decides
				setAs(v.assign, k, v.b.assign)
			}
		}
	}
	x.take = func() {
		for _, k := range file {
			setAs(v.assign, k, v.t.assign)
		}
	}
	return x
}

// addPlace adds where the three versions have an element.
func (v *viewMerge) addPlace(x *Change, k string) {
	b, t, m := fieldKey(v.b.assign, k), fieldKey(v.t.assign, k), fieldKey(v.m.assign, k)
	x.Values += "\x00" + k + values(x.Both, b, t, m)
	d := Detail{"assignment " + k, v.b.place(k), v.t.place(k), v.m.place(k)}
	if hides(d, b, t, m, x.Both) {
		id := func(p *viewParts) any { return (&viewParts{assign: p.assign}).place(k) }
		d = Detail{d.What, id(v.b), id(v.t), id(v.m)}
	}
	x.Details = append(x.Details, d)
}

// finish puts the view together. A view of which nothing was taken stays as it is in the draft.
func (v *viewMerge) finish() {
	if !v.taken {
		return
	}
	v.dropDangling()
	was := v.views.at[v.id].(*jsonv.Object)
	out := copyObject(v.own)
	groups, rules := v.m.groups.inOrder(v.groupIDs, v.t.groups.order, v.asFile), v.m.rules.inOrder(v.ruleIDs, v.t.rules.order, v.asFile)
	if len(groups) > 0 || was.Has("groups") {
		out.Set("groups", groups)
	}
	if v.assign.Len() > 0 || was.Has("assign") {
		out.Set("assign", v.assign)
	}
	if len(rules) > 0 || was.Has("rules") {
		out.Set("rules", rules)
	}
	v.views.set(v.id, out)
}

// dropDangling: what stood in a group that is gone goes back to where it was without it, as when the user deletes the
// group. What led nowhere in the file stays, because someone wrote it.
func (v *viewMerge) dropDangling() {
	for _, k := range slices.Clone(v.assign.Keys()) {
		if v.gone(v.assign, k, v.t.assign) {
			v.assign.Remove(k)
		}
	}
	for id, g := range v.m.groups.at {
		o, ok := g.(*jsonv.Object)
		if ok && v.gone(o, "parent", fieldsOf(v.t.groups.at[id])) {
			o = copyObject(o)
			o.Remove("parent")
			v.m.groups.at[id] = o
		}
	}
}

// gone tells whether a field names a group that one of the versions has and the result does not. file is the same
// object in the file.
func (v *viewMerge) gone(o *jsonv.Object, field string, file *jsonv.Object) bool {
	key := fieldKey(o, field)
	id := "id " + key + " 1"
	if v.m.groups.at[id] != nil || v.t.groups.at[id] == nil && fieldKey(file, field) == key {
		return false
	}
	return slices.Contains(slices.Concat(v.b.groups.order, v.t.groups.order, v.groupIDs), id)
}
