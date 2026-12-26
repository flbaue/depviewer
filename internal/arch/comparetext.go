package arch

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// version is an entry in one version of the file, and the view whose groups it names.
type version struct {
	entry any
	view  *viewParts
}

// labels are the names the viewer has for fields.
var labels = map[string]string{"match": "patterns", "color": "colour", "": "value"}

func fieldLabel(field string) string {
	if l, ok := labels[field]; ok {
		return l
	}
	return field
}

// details lists the fields that differ between base and the file, and with both also those the draft changed.
func details(base, file, draft version, both bool) []Detail {
	var out []Detail
	b, f, d := fieldsOf(base.entry), fieldsOf(file.entry), fieldsOf(draft.entry)
	if !both {
		d = b // its fields do not count
	}
	for _, k := range union(union(f.Keys(), b.Keys()), d.Keys()) {
		if kb := fieldKey(b, k); k == "id" || kb == fieldKey(f, k) && kb == fieldKey(d, k) {
			continue
		}
		out = append(out, detail(fieldLabel(k), k, version{b, base.view}, version{f, file.view}, version{d, draft.view}, both))
	}
	return out
}

// detail is field k of three objects, in full where the text would hide a difference.
func detail(what, k string, base, file, draft version, both bool) Detail {
	b, f, d := fieldsOf(base.entry), fieldsOf(file.entry), fieldsOf(draft.entry)
	x := Detail{what, shown(b, k, base.view), shown(f, k, file.view), shown(d, k, draft.view)}
	if hides(x, fieldKey(b, k), fieldKey(f, k), fieldKey(d, k), both) || both && file.view == nil && hasNames[k] {
		x = Detail{what, inFull(b, k), inFull(f, k), inFull(d, k)}
	}
	return x
}

// hasNames are the lists of a view that stand as names, since an added or deleted view has them whole.
var hasNames = map[string]bool{"groups": true, "rules": true}

// hides tells whether the text of a detail hides that the file differs from base, or from a draft that counts.
func hides(x Detail, base, file, draft string, both bool) bool {
	return looksSame(x.File, x.Was, file, base) || both && looksSame(x.File, x.Draft, file, draft)
}

// looksSame tells whether two values that differ have the same text, such as groups with the same names.
func looksSame(a, b any, keyA, keyB string) bool { return a == b && keyA != keyB }

// fieldsOf is an entry as an object, also one that is missing or no object.
func fieldsOf(entry any) *jsonv.Object {
	if o, ok := entry.(*jsonv.Object); ok {
		return o
	}
	o := jsonv.NewObject()
	if entry != nil {
		o.Set("", entry)
	}
	return o
}

func inFull(o *jsonv.Object, k string) any {
	if !o.Has(k) {
		return nil
	}
	return jsonv.Write(o.Get(k))
}

// namesGroups are the fields of a group and a rule that name groups.
var namesGroups = map[string]bool{"parent": true, "order": true, "groups": true, "within": true, "from": true, "to": true}

// shown is a field as text, nil when it is missing. The groups of the view stand with their names.
func shown(o *jsonv.Object, k string, view *viewParts) any {
	if !o.Has(k) {
		return nil
	}
	if l, ok := o.Get(k).([]any); ok && view == nil && hasNames[k] {
		names := make([]any, len(l))
		for i, x := range l {
			names[i] = entryName(x)
		}
		return asText(names, nil)
	}
	if view == nil || !namesGroups[k] {
		return asText(o.Get(k), nil)
	}
	return asText(o.Get(k), view.groups)
}

func asText(v any, groups *itemList) string {
	l, ok := v.([]any)
	if !ok {
		return item(v, groups)
	}
	lines := make([]string, len(l))
	for i, x := range l {
		lines[i] = item(x, groups)
	}
	return strings.Join(lines, "\n")
}

func item(v any, groups *itemList) string {
	if groups != nil {
		if id := "id " + valueKey(v) + " 1"; groups.at[id] != nil {
			return groups.name(id)
		}
	}
	return jsonv.Show(v)
}

// place is where an element is assigned to, nil for nowhere.
func (p *viewParts) place(key string) any {
	switch {
	case !p.assign.Has(key):
		return nil
	case p.assign.Get(key) == "":
		return "not in a group"
	}
	return item(p.assign.Get(key), p.groups)
}

// nameOf is what the viewer calls an entry: its name, else its id. A rule has no name.
func entryName(x any) string {
	o, ok := x.(*jsonv.Object)
	if !ok {
		return jsonv.Show(x)
	}
	for _, k := range []string{"name", "id"} {
		if s, ok := o.Get(k).(string); ok && s != "" {
			return s
		}
	}
	return "without a name"
}

// resolvedFields are what Embed adds to a view.
var resolvedFields = []string{"matched", "violations", "excluded"}

func unresolved(view *jsonv.Object) *jsonv.Object {
	c := copyObject(view)
	for _, k := range resolvedFields {
		c.Remove(k)
	}
	return c
}

// Unresolved is the architecture as a file has it: without what the core resolved.
func Unresolved(root *jsonv.Object) *jsonv.Object {
	out := copyObject(root)
	if views, ok := root.Get("views").([]any); ok {
		kept := make([]any, len(views))
		for i, v := range views {
			kept[i] = v
			if o, ok := v.(*jsonv.Object); ok {
				kept[i] = unresolved(o)
			}
		}
		out.Set("views", kept)
	}
	return out
}

// Same tells whether two files have the same JSON values.
func Same(a, b *jsonv.Object) bool { return valueKey(a) == valueKey(b) }

// FileText is the text of an architecture file.
func FileText(root *jsonv.Object) string {
	var b bytes.Buffer
	_ = json.Indent(&b, []byte(readable(jsonv.Write(Unresolved(root)))), "", "  ") // what jsonv writes is valid JSON
	return b.String() + "\n"
}

// readable writes <, > and & as themselves. jsonv escapes them for a page, which a file is not.
func readable(text string) string {
	return strings.NewReplacer(`\\`, `\\`, `\u003c`, "<", `\u003e`, ">", `\u0026`, "&").Replace(text)
}
