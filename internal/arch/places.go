package arch

import (
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Place is where violations of one rule are, for a person to read: What names the two files, the cycle or the code in
// no group, and At is a file and its lines, or "". The page of depviewer edit lists them
// (spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md).
type Place struct {
	View, Rule, What, At string
	Count                int    // the violations there
	Edge                 []any  // a reference of the first one, as the viewer gets it (embed.go)
	Key                  string // or the code in no group

	found []*Violation
}

// Found is the violations of a place as one, in the form the viewer gets them (embed.go), nil when it cannot show them.
func (p *Place) Found(g *Graph) *jsonv.Object {
	if len(p.found) == 0 {
		return nil // read from a baseline
	}
	x, ok := violationEntry(p.found[0], g)
	if !ok {
		return nil
	}
	var refs []*Ref
	exact := true
	for _, v := range p.found {
		refs, exact = append(refs, v.Refs...), exact && v.Exact
	}
	if len(refs) > 0 {
		x.Set("edges", edgePairs(refs))
	}
	return x.Set("exact", exact)
}

// Places groups violations by what they are about, in the order of the reports. One from a file to a file or to an
// external package is a place (DT-027).
func Places(vs []*Violation, g *Graph) []*Place {
	type key struct{ view, rule, from, to string }
	at := map[key]*Place{}
	var out []*Place
	for _, v := range Sorted(vs, g) {
		k := key{v.View, v.Rule, v.Fingerprint, ""}
		if v.Members == nil && v.To >= 0 {
			k.from, k.to = placeID(v.From, g), placeID(v.To, g)
		}
		if at[k] == nil {
			at[k] = &Place{View: v.View, Rule: v.Rule, What: placeText(v, g)}
			at[k].Edge, at[k].Key = shownAt(v, g)
			out = append(out, at[k])
		}
		at[k].Count++
		at[k].found = append(at[k].found, v)
	}
	for _, p := range out {
		p.At = placeAt(p.found, g)
	}
	return out
}

// shownAt is where the viewer shows a violation: a pair of node indexes, or a key.
func shownAt(v *Violation, g *Graph) ([]any, string) {
	x, ok := violationEntry(v, g)
	if !ok {
		return nil, ""
	}
	if edges, _ := x.Get("edges").([]any); len(edges) > 0 {
		pair, _ := edges[0].([]any)
		return pair, ""
	}
	keys, _ := x.Get("keys").([]any)
	key, _ := keys[0].(string)
	return nil, key
}

// outside is the package of a type outside the project, or i itself.
func outside(i int, g *Graph) int {
	for p := i; p >= 0 && g.Ext[p]; p = g.Parent[p] {
		if g.Kind[p] == "ext-package" {
			return p
		}
	}
	return i
}

func placeID(i int, g *Graph) string {
	i = outside(i, g)
	if p := g.Path(i); p != "" {
		return g.Module[i] + ":" + p
	}
	return g.ID[i]
}

func placeText(v *Violation, g *Graph) string {
	if v.Members != nil || v.To < 0 {
		return what(v, g, nil)
	}
	return fileName(v.From, g) + " → " + fileName(v.To, g)
}

func fileName(i int, g *Graph) string {
	i = outside(i, g)
	if p := g.Path(i); p != "" {
		return path.Base(p)
	}
	if g.Ext[i] && g.Q[i] != "" {
		return g.Q[i]
	}
	return g.Name(i)
}

// placeAt is where the violations of a place are reported, with each line once. That of a cycle is its first one.
func placeAt(vs []*Violation, g *Graph) string {
	p, lines := reportPath(vs[0], g), []int{}
	for _, v := range vs {
		if v.Members != nil || v.To < 0 {
			lines = append(lines, reportLine(v, g))
		} else {
			lines = append(lines, v.Lines()...)
		}
	}
	slices.Sort(lines)
	var texts []string
	for _, l := range slices.Compact(lines) {
		if l > 0 {
			texts = append(texts, strconv.Itoa(l))
		}
	}
	if p == "" || len(texts) == 0 {
		return p
	}
	return p + ":" + strings.Join(texts, ", ")
}

// PlaceOf reads the place from an entry of a baseline, whose code can be gone. An entry in another form is its own text.
func PlaceOf(fingerprint string) *Place {
	parts := strings.Split(fingerprint, "|")
	if len(parts) < 3 {
		return &Place{What: fingerprint, Count: 1}
	}
	var ends []string
	for _, e := range endsOf(parts[2:]) {
		if members, ok := strings.CutPrefix(e, "cycle:"); ok {
			ends = append(ends, "cycle "+memberNames(members))
		} else {
			ends = append(ends, elementName(e))
		}
	}
	return &Place{View: parts[0], Rule: parts[1], What: strings.Join(ends, " → "), Count: 1}
}

// DroppedPlaces groups entries of a baseline by what they are about, as Places does with violations.
func DroppedPlaces(fingerprints []string, g *Graph) []*Place {
	ids := make(map[string]int, len(g.ID))
	for i, id := range g.ID {
		ids[id] = i
	}
	at := map[string]*Place{}
	var out []*Place
	for _, f := range fingerprints {
		p, k := PlaceOf(f), f
		if parts := strings.Split(f, "|"); len(parts) > 3 {
			if ends := endsOf(parts[2:]); len(ends) == 2 {
				from, fromID := droppedEnd(ends[0], ids, g)
				to, toID := droppedEnd(ends[1], ids, g)
				p.What, k = from+" → "+to, strings.Join([]string{p.View, p.Rule, fromID, toID}, "|")
			}
		}
		if at[k] != nil {
			at[k].Count++
			continue
		}
		at[k] = p
		out = append(out, p)
	}
	return out
}

// droppedEnd is the short name of an end and what tells it from others, as placeID does. Without its code the key has
// to do: it names the file or else the type.
func droppedEnd(key string, ids map[string]int, g *Graph) (name, id string) {
	kind, rest, _ := strings.Cut(key, ":")
	module, q, _ := strings.Cut(rest, ":")
	file := ""
	if kind == "F" || kind == "T" {
		file = fileIn(q)
	}
	for k := key; ; { // the element, or the nearest one around it that is still there
		if i, ok := ids[k]; ok {
			return fileName(i, g), placeID(i, g)
		}
		i := strings.LastIndexByte(k, '#')
		if i < len(kind)+len(module)+2+len(file) {
			break
		}
		k = k[:i]
	}
	if file != "" {
		return path.Base(file), module + ":" + file
	}
	return goneEnd(kind, key)
}

// goneEnd is an end that is in no file that its key names: a type or something outside the project.
func goneEnd(kind, key string) (name, id string) {
	element, _, _ := strings.Cut(key, "#")
	name = elementName(element)
	switch {
	case kind == "T":
		_, short := splitType(name)
		return short, element
	case kind == "XT" && strings.HasPrefix(name, "?"):
		return "(unresolved)", "XP:(unresolved)"
	case kind == "XT":
		if pkg, _ := splitType(name); pkg != "" {
			return pkg, "XP:" + pkg
		}
	}
	return name, element
}

// fileIn is the path of the source file that a key starts with, before its first element, or "". A folder can have a "#"
// or the extension of a file in its name, and an element the name of a file: only what has a "/" goes on with the path.
func fileIn(q string) string {
	file := ""
	for i := 0; i <= len(q); i++ {
		if i < len(q) && q[i] != '#' || file != "" && !strings.Contains(q[len(file):i], "/") {
			continue
		}
		switch path.Ext(q[:i]) {
		case ".java", ".kt", ".go", ".dart", ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs":
			file = q[:i]
		}
	}
	return file
}

// splitType parts a qualified name into package and type. By convention a type starts with a capital letter. Without
// one the last part is the type.
func splitType(q string) (pkg, name string) {
	end := len(q)
	if i := strings.IndexByte(q, '<'); i >= 0 {
		end = i
	}
	last := 0
	for i := strings.LastIndexByte(q[:end], '/') + 1; i < end; {
		n := strings.IndexByte(q[i:end], '.')
		if r, _ := utf8.DecodeRuneInString(q[i:]); unicode.IsUpper(r) || n < 0 {
			last = i
			break
		}
		i += n + 1
	}
	return strings.TrimRight(q[:last], "./"), q[last:]
}

// endsOf joins what a "|" in a path or a name split: an end starts with the kind of its key.
func endsOf(parts []string) []string {
	ends := parts[:1:1]
	for _, p := range parts[1:] {
		if elementName(p) != p {
			ends = append(ends, p)
		} else {
			ends[len(ends)-1] += "|" + p
		}
	}
	return ends
}

// memberNames reads the members of a cycle: packages, files or types. A comma can also be in a name.
func memberNames(list string) string {
	var names []string
	for _, s := range strings.Split(list, ",") {
		if name := elementName(s); name != s || len(names) == 0 {
			names = append(names, name)
		} else {
			names[len(names)-1] += "," + s
		}
	}
	return strings.Join(names, ", ")
}

// elementName is an element's key (model.Key) without its kind and module.
func elementName(key string) string {
	kind, rest, _ := strings.Cut(key, ":")
	switch kind {
	case "XP", "XT", "R":
		return rest
	case "P", "F", "T":
		if _, name, ok := strings.Cut(rest, ":"); ok {
			return name
		}
	}
	return key
}
