package cli

import (
	"fmt"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// The output of depviewer changes, as text and as JSON.

// ChangesFormat is the format of the JSON, schema/changes-report.schema.json.
const ChangesFormat = 1

// order is the entries of the views, then the fields of the whole file.
func (v *counted) order() []int {
	var views, fields []int
	for i, x := range v.Changes {
		if x.Kind == "field" {
			fields = append(fields, i)
		} else {
			views = append(views, i)
		}
	}
	return append(views, fields...)
}

func (b *baseFile) json() *jsonv.Object {
	o := jsonv.NewObject()
	if b.file != "" {
		return o.Set("file", b.file)
	}
	if b.opened { // only in edit mode
		if b.problem != "" {
			o.Set("problem", b.problem)
		}
		return o.Set("opened", true)
	}
	o.Set("commit", b.commit)
	if b.branch != "" {
		o.Set("branch", b.branch)
	}
	return o
}

func (v *counted) json(base *baseFile, gaps *arch.Gaps) *jsonv.Object {
	list := []any{}
	for _, i := range v.order() {
		x, n := v.Changes[i], v.entries[i]
		fields := make([]any, len(x.Fields))
		for j, f := range x.Fields {
			o := jsonv.NewObject().Set("name", f.Name)
			if f.Was {
				o.Set("before", f.Before)
			}
			if f.Is {
				o.Set("now", f.Now)
			}
			fields[j] = o
		}
		o := v.named(i).Set("what", x.What).Set("fields", fields)
		if n.why == "" {
			with := make([]any, len(n.with))
			for j, w := range n.with {
				with[j] = v.named(w)
			}
			o.Set("adds", float64(len(n.adds))).Set("removes", float64(len(n.removes))).Set("with", with)
		} else {
			o.Set("noNumbers", n.why)
		}
		list = append(list, o)
	}
	return jsonv.NewObject().Set("format", float64(ChangesFormat)).Set("base", base.json()).
		Set("summary", jsonv.NewObject().Set("changes", float64(len(list))).Set("violations", float64(len(v.now))).Set("before", float64(len(v.before)))).
		Set("gaps", gaps.JSON()).Set("changes", list)
}

// named is what identifies an entry: its kind, its view and its id, or the name of a field.
func (v *counted) named(i int) *jsonv.Object {
	x := v.Changes[i]
	o := jsonv.NewObject().Set("kind", x.Kind)
	switch x.Kind {
	case "field":
		return o.Set("name", x.Name)
	case "view":
	default:
		o.Set("view", v.ViewID(x))
	}
	o.Set("id", x.EntryID())
	if s := x.Label(); s != "" {
		o.Set("name", s)
	}
	return o
}

func (v *counted) summary(base *baseFile) string {
	since := base.name()
	if base.branch != "" {
		since += ", where the work left " + base.branch
	}
	return jsonv.OneLine(fmt.Sprintf("changes: %d since %s, violations: %d, before: %d", len(v.Changes), since, len(v.now), len(v.before)))
}

// idOf is an entry in one word: its id, or the name of a field.
func (v *counted) idOf(i int) string {
	if x := v.Changes[i]; x.Kind != "field" && x.EntryID() != nil {
		return jsonv.Show(x.EntryID())
	}
	return v.Changes[i].Name
}

// text is an entry per line, with what changed in it below.
func (v *counted) text(_ *baseFile) string {
	var sb strings.Builder
	wide, number := 0, 0
	for i, n := range v.entries {
		wide, number = min(24, max(wide, len(v.idOf(i)))), max(number, len(fmt.Sprintf("+%d  -%d", len(n.adds), len(n.removes))))
	}
	for _, i := range v.order() {
		x, n := v.Changes[i], v.entries[i]
		numbers := fmt.Sprintf("+%d  -%d", len(n.adds), len(n.removes))
		if n.why != "" {
			numbers = "no numbers, " + n.why
		}
		line := fmt.Sprintf("%-7s  %-5s  %-*s  %-*s  %s", x.What, x.Kind, wide, v.idOf(i), number, numbers, v.about(i))
		sb.WriteString(strings.TrimRight(jsonv.OneLine(line), " ") + "\n")
		for _, l := range fieldLines(x) {
			sb.WriteString("    " + jsonv.OneLine(l) + "\n")
		}
	}
	return sb.String()
}

// about is the name of an entry, its view and what the numbers include.
func (v *counted) about(i int) string {
	x := v.Changes[i]
	var parts []string
	if s := x.Label(); s != "" && s != v.idOf(i) {
		parts = append(parts, s)
	}
	if x.Kind != "field" && x.Kind != "view" {
		parts = append(parts, "(view "+jsonv.Show(v.ViewID(x))+")")
	}
	text := strings.Join(parts, " ")
	if with := v.entries[i].with; len(with) > 0 {
		names := make([]string, len(with))
		for j, w := range with {
			names[j] = v.Changes[w].Kind + " " + v.idOf(w)
		}
		text += ", counted with " + strings.Join(names, ", ")
	}
	return text
}

// inRuleText are the fields of a rule that its first line shows.
var inRuleText = map[string]bool{"kind": true, "from": true, "to": true, "order": true, "groups": true, "level": true, "within": true, "scope": true}

func fieldLines(x *arch.Change) []string {
	var out []string
	whole := x.What != "changed"
	kind, text, isRule := x.RuleText()
	if whole && isRule {
		out = append(out, labelled(kind, text))
	}
	for _, f := range x.Fields {
		if whole && (f.Name == "name" || isRule && inRuleText[f.Name]) { // stands above
			continue
		}
		out = append(out, linesOf(f, whole && x.Kind != "field", whole)...)
	}
	return out
}

func linesOf(f arch.Field, value, whole bool) []string {
	switch {
	case f.Name == "assign":
		return movedLines(f, whole)
	case value:
		return valueLines(f)
	}
	return changedLines(f)
}

func labelled(name, text string) string { return fmt.Sprintf("%-11s  %s", name, text) }

// valueLines are a field of an entry that is added or deleted.
func valueLines(f arch.Field) []string {
	v := f.Now
	if !f.Is {
		v = f.Before
	}
	l, ok := v.([]any)
	if !ok {
		return []string{labelled(f.Name, jsonv.Show(v))}
	}
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = labelled(f.Name, shortItem(x))
	}
	return out
}

// shortItem is an item of a list. A group or a rule of a new view is its id.
func shortItem(x any) string {
	if o, ok := x.(*jsonv.Object); ok && o.Has("id") {
		return jsonv.Show(o.Get("id"))
	}
	return jsonv.Show(x)
}

// changedLines are a field that differs: what a list gained and lost, or its two values.
func changedLines(f arch.Field) []string {
	b, wasList := f.Before.([]any)
	n, isList := f.Now.([]any)
	var out []string
	if (wasList || !f.Was) && (isList || !f.Is) {
		for _, x := range without(n, b) {
			out = append(out, labelled(f.Name, "added    "+x))
		}
		for _, x := range without(b, n) {
			out = append(out, labelled(f.Name, "removed  "+x))
		}
	}
	if len(out) == 0 { // one value, or a list in another order
		out = []string{labelled(f.Name, inLine(f.Before, f.Was)+" -> "+inLine(f.Now, f.Is))}
	}
	return out
}

// inLine is a value of a field in one line.
func inLine(v any, there bool) string {
	l, ok := v.([]any)
	if !there || ok && len(l) == 0 {
		return "(none)"
	}
	if !ok {
		return jsonv.Show(v)
	}
	items := make([]string, len(l))
	for i, x := range l {
		items[i] = shortItem(x)
	}
	return strings.Join(items, ", ")
}

// without is the items of a that b does not have, as text.
func without(a, b []any) []string {
	has := map[string]bool{}
	for _, x := range b {
		has[jsonv.Write(x)] = true
	}
	var out []string
	for _, x := range a {
		if !has[jsonv.Write(x)] {
			out = append(out, shortItem(x))
		}
	}
	return out
}

// movedLines are the assignments of an entry.
func movedLines(f arch.Field, whole bool) []string {
	b, _ := f.Before.(*jsonv.Object)
	n, _ := f.Now.(*jsonv.Object)
	if b == nil {
		b = jsonv.NewObject()
	}
	if n == nil {
		n = jsonv.NewObject()
	}
	group := func(o *jsonv.Object, k string) string {
		switch {
		case !o.Has(k):
			return "(none)"
		case o.Get(k) == "":
			return "(not in a group)"
		}
		return jsonv.Show(o.Get(k))
	}
	var out []string
	for _, k := range n.Keys() {
		if whole && !b.Has(k) {
			out = append(out, labelled("assign", k))
		} else {
			out = append(out, labelled("assign", k+": "+group(b, k)+" -> "+group(n, k)))
		}
	}
	for _, k := range b.Keys() {
		if !n.Has(k) {
			out = append(out, labelled("assign", k+": "+group(b, k)+" -> (none)"))
		}
	}
	return out
}
