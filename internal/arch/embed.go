package arch

import (
	"sort"
	"strconv"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// ResolvedViews is the views with their pattern assignments and violations resolved against the
// model, as the viewer gets them embedded (spec FR-041, FR-042).
func ResolvedViews(a *Architecture, modelJSON string) (string, error) {
	v, err := jsonv.Parse(modelJSON)
	if err != nil {
		return "", err
	}
	root, ok := v.(*jsonv.Object)
	if !ok {
		return "", &Invalid{"model is not a JSON object"}
	}
	nodes, _ := root.Get("nodes").([]any)
	g := NewGraph(root)
	byView := map[string][]*Violation{}
	for _, view := range a.Views {
		if rs, ok := view.Get("rules").([]any); ok && len(rs) > 0 {
			id, _ := view.Get("id").(string) // a view with rules has a string id (FR-026)
			byView[id] = Check(view, g, Resolve(view, nodes))
		}
	}
	return Embed(a.Root, nodes, byView, g), nil
}

// Embed is the architecture file as the viewer gets it: each view with patterns gains matched (the
// persisted view keys whose group comes from a pattern), and each checked view gains violations
// (rule, severity, exact, kind and the edges as node index pairs).
func Embed(root *jsonv.Object, nodes []any, violations map[string][]*Violation, g *Graph) string {
	keys := viewerKeys(g)
	out := jsonv.NewObject()
	for _, k := range root.Keys() {
		out.Set(k, root.Get(k))
	}
	views := []any{}
	if vs, ok := root.Get("views").([]any); ok {
		for _, o := range vs {
			view := unresolved(o.(*jsonv.Object))
			if hasPatterns(view) {
				view.Set("matched", matched(view, nodes, keys))
				if ex := excluded(view, nodes, keys); ex.Len() > 0 {
					view.Set("excluded", ex)
				}
			}
			id, text := view.Get("id").(string)
			if list, ok := violations[id]; ok && text {
				view.Set("violations", ViolationList(list, g))
			}
			views = append(views, view)
		}
	}
	out.Set("views", views)
	return jsonv.Write(out)
}

func copyObject(o *jsonv.Object) *jsonv.Object {
	c := jsonv.NewObject()
	for _, k := range o.Keys() {
		c.Set(k, o.Get(k))
	}
	return c
}

func hasPatterns(view *jsonv.Object) bool {
	gs, ok := view.Get("groups").([]any)
	if !ok {
		return false
	}
	for _, gr := range gs {
		if gm, ok := gr.(*jsonv.Object); ok {
			if m, ok := gm.Get("match").([]any); ok && len(m) > 0 {
				return true
			}
		}
	}
	return false
}

// ViolationList is the violations as the viewer gets them, without those it cannot show.
func ViolationList(list []*Violation, g *Graph) []any {
	var vl []any
	for _, v := range list {
		if x, ok := violationEntry(v, g); ok {
			vl = append(vl, x)
		}
	}
	return vl
}

// violationEntry is one embedded violation, or not ok when the viewer cannot show it.
func violationEntry(v *Violation, g *Graph) (*jsonv.Object, bool) {
	if len(v.Refs) == 0 && v.From < 0 {
		return nil, false
	}
	x := jsonv.NewObject()
	x.Set("rule", v.Rule)
	x.Set("severity", v.Severity)
	x.Set("exact", v.Exact)
	x.Set("kind", v.Kind)
	if v.Baselined {
		x.Set("baselined", true)
	}
	if len(v.Refs) == 0 { // no-ungrouped: the element, by the key the viewer knows (a type: its file)
		e := v.From
		for e >= 0 && (TypeKinds[g.Kind[e]] || MemberKinds[g.Kind[e]]) {
			e = g.Parent[e]
		}
		if e < 0 || g.Key[e] == "" {
			return nil, false
		}
		x.Set("keys", []any{g.Key[e]})
		return x, true
	}
	x.Set("edges", edgePairs(v.Refs))
	return x, true
}

// edgePairs are the violation's references as distinct node index pairs, in order of first appearance.
func edgePairs(refs []*Ref) []any {
	seen := map[[2]int]bool{}
	var pairs []any
	for _, r := range refs {
		p := [2]int{r.From, r.To}
		if !seen[p] {
			seen[p] = true
			pairs = append(pairs, []any{r.From, r.To})
		}
	}
	return pairs
}

// viewerKeys is how matched and excluded name each node: by its persisted view key, "" for a
// member. Copies of a type in several source sets share a key but match patterns one by one, so each is "#" and
// its index in the model, which holds for this scan only (spec FR-132).
func viewerKeys(g *Graph) []string {
	count := map[string]int{}
	for i, k := range g.Key {
		if TypeKinds[g.Kind[i]] {
			count[k]++
		}
	}
	keys := make([]string, g.N)
	for i, k := range g.Key {
		switch {
		case MemberKinds[g.Kind[i]]: // moves with its type
		case count[k] > 1:
			keys[i] = "#" + strconv.Itoa(i)
		default:
			keys[i] = k
		}
	}
	return keys
}

// matched is the pattern assignments for the viewer: each element's first group whose match selects
// it directly. The viewer applies them as Resolve does.
func matched(view *jsonv.Object, nodes []any, keys []string) *jsonv.Object {
	direct := Resolve(view, nodes).Direct
	out := jsonv.NewObject()
	for i, key := range keys {
		if direct[i] != "" && key != "" {
			out.Set(key, direct[i])
		}
	}
	return out
}

// excluded is, per persisted view key, the groups whose ! selectors keep the element out, so it
// never inherits them.
func excluded(view *jsonv.Object, nodes []any, keys []string) *jsonv.Object {
	r := Resolve(view, nodes)
	out := jsonv.NewObject()
	for i, key := range keys {
		if key == "" {
			continue
		}
		var gs []string
		for id, bits := range r.Excluded {
			if bits[i] {
				gs = append(gs, id)
			}
		}
		if len(gs) == 0 {
			continue
		}
		sort.Strings(gs)
		vals := make([]any, len(gs))
		for a, s := range gs {
			vals[a] = s
		}
		out.Set(key, vals)
	}
	return out
}
