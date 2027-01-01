package arch

import (
	"path"
	"strconv"
	"strings"
)

// Place is where violations of one rule are, for a person to read: What names the two files, the cycle or the code in
// no group, and At is a file and its line, or "". The page of depviewer edit lists them
// (spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md).
type Place struct {
	View, Rule, What, At string
	Count                int    // the violations there
	Edge                 []any  // a reference of the first one, as the viewer gets it (embed.go)
	Key                  string // or the code in no group
}

// Places groups violations by what they are about, in the order of the reports. At is that of the first one.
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
			at[k] = &Place{View: v.View, Rule: v.Rule, What: placeText(v, g), At: placeAt(v, g)}
			at[k].Edge, at[k].Key = shownAt(v, g)
			out = append(out, at[k])
		}
		at[k].Count++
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

func placeID(i int, g *Graph) string {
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
	if p := g.Path(i); p != "" {
		return path.Base(p)
	}
	return g.Name(i)
}

func placeAt(v *Violation, g *Graph) string {
	p, l := reportPath(v, g), reportLine(v, g)
	if p == "" || l <= 0 {
		return p
	}
	return p + ":" + strconv.Itoa(l)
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
