package arch

import (
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Describe is the architecture file as short text, for a reader that needs it in a few lines
// (spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md): per view
// its groups, nested under their parents, with what puts code in them, and its rules in words.
// views are the views to describe, as Load read them.
func Describe(file string, views []*jsonv.Object) string {
	var sb strings.Builder
	if len(views) == 0 {
		sb.WriteString(jsonv.OneLine(file) + ": no views\n")
	}
	for i, v := range views {
		if i > 0 {
			sb.WriteByte('\n')
		}
		describeView(&sb, file, v, i+1)
	}
	return sb.String()
}

func describeView(sb *strings.Builder, file string, view *jsonv.Object, n int) {
	sb.WriteString(jsonv.OneLine(file+", view "+viewName(view, n)) + "\n")
	gs := groupList(view)
	if len(gs) == 0 {
		sb.WriteString("Groups: none\n")
	} else {
		sb.WriteString("Groups, with what puts code in them:\n")
		describeGroups(sb, view, gs)
	}
	rs, _ := view.Get("rules").([]any)
	if len(rs) == 0 {
		sb.WriteString("Rules: none\n")
		return
	}
	sb.WriteString("Rules:\n")
	for _, r := range rs {
		sb.WriteString("  " + jsonv.OneLine(describeRule(r.(*jsonv.Object))) + "\n")
	}
}

// viewName is the view's id, with its name when it has another one; the n-th view without an id.
func viewName(view *jsonv.Object, n int) string {
	id, ok := view.Get("id").(string)
	name, _ := view.Get("name").(string)
	switch {
	case !ok && name == "":
		return strconv.Itoa(n)
	case !ok:
		return strconv.Itoa(n) + " (" + name + ")"
	case name == "" || name == id:
		return id
	}
	return id + " (" + name + ")"
}

// group is one group of a view, as far as the text needs it.
type group struct {
	id, label string
	parent    string // "" for a top-level group, also for a missing parent or a parent loop
}

// groupList is the view's groups with a string id, the first of each id, in the file's order.
func groupList(view *jsonv.Object) []group {
	var out []group
	seen := map[string]bool{}
	list, _ := view.Get("groups").([]any)
	for _, g := range list {
		gm, ok := g.(*jsonv.Object)
		if !ok {
			continue
		}
		id, ok := gm.Get("id").(string)
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		parent, _ := gm.Get("parent").(string)
		out = append(out, group{id: id, label: describedGroup(gm, id), parent: parent})
	}
	return withParents(out)
}

func describedGroup(gm *jsonv.Object, id string) string {
	label := id
	if name, ok := gm.Get("name").(string); ok && name != "" && name != id {
		label += " (" + name + ")"
	}
	return label
}

// withParents keeps a parent only where it is a group of the view that is not inside the group
// itself: a missing parent or a parent loop makes a top-level group, as in the viewer.
func withParents(gs []group) []group {
	exists, parents := map[string]bool{}, map[string]string{}
	for _, g := range gs {
		exists[g.id] = true
		if g.parent != "" {
			parents[g.id] = g.parent
		}
	}
	for i, g := range gs {
		if !exists[g.parent] || g.parent == g.id || nested(parents, g.parent, g.id) {
			gs[i].parent = ""
		}
	}
	return gs
}

// describeGroups writes each group below its parent, with its patterns and the number of elements
// the view assigns to it by hand.
func describeGroups(sb *strings.Builder, view *jsonv.Object, gs []group) {
	byHand := map[string]int{}
	if a, ok := view.Get("assign").(*jsonv.Object); ok {
		for _, k := range a.Keys() {
			if g, ok := a.Get(k).(string); ok {
				byHand[g]++
			}
		}
	}
	match := matchOf(view)
	var write func(parent, indent string)
	write = func(parent, indent string) {
		for _, g := range gs {
			if g.parent != parent {
				continue
			}
			sb.WriteString(jsonv.OneLine(indent+g.label+selectedBy(match[g.id], byHand[g.id])) + "\n")
			write(g.id, indent+"  ")
		}
	}
	write("", "  ")
}

// matchOf is each group's match selectors.
func matchOf(view *jsonv.Object) map[string][]string {
	out := map[string][]string{}
	list, _ := view.Get("groups").([]any)
	for _, g := range list {
		gm, _ := g.(*jsonv.Object)
		if gm == nil {
			continue
		}
		id, _ := gm.Get("id").(string)
		if _, done := out[id]; done {
			continue
		}
		ms, _ := gm.Get("match").([]any)
		out[id] = []string{}
		for _, m := range ms {
			s, _ := m.(string)
			out[id] = append(out[id], s)
		}
	}
	return out
}

func selectedBy(match []string, byHand int) string {
	parts := append([]string{}, match...)
	switch byHand {
	case 0:
	case 1:
		parts = append(parts, "1 element by hand")
	default:
		parts = append(parts, strconv.Itoa(byHand)+" elements by hand")
	}
	if len(parts) == 0 {
		return ""
	}
	return ": " + strings.Join(parts, ", ")
}

// describeRule is one rule in words: its id, its kind and the options that change it, what it
// asks for, and its description.
func describeRule(r *jsonv.Object) string {
	kind, _ := r.Get("kind").(string)
	head := ruleID(r) + " (" + strings.Join(append([]string{kind}, ruleOptions(r)...), ", ") + "): "
	text := head + ruleWords(r, kind)
	if d, ok := r.Get("description").(string); ok && strings.TrimSpace(d) != "" {
		text += ". " + strings.TrimSpace(d)
	}
	return text
}

// ruleOptions are the settings that differ from a rule's defaults (FR-029).
func ruleOptions(r *jsonv.Object) []string {
	var out []string
	if severity(r) == "warning" {
		out = append(out, "warning")
	}
	if r.Get("tests") == true {
		out = append(out, "test code too")
	}
	if ks, ok := r.Get("edgeKinds").([]any); ok {
		var names []string
		for _, k := range ks {
			names = append(names, jsonv.Show(k))
		}
		out = append(out, "only "+strings.Join(names, ", "))
	}
	return out
}

func ruleWords(r *jsonv.Object, kind string) string {
	c := &check{rule: r}
	switch kind {
	case "layers":
		if r.Get("strict") == true {
			return strings.Join(c.list("order"), " > ") + ", no layer may depend on a layer above it or skip one"
		}
		return strings.Join(c.list("order"), " > ") + ", no layer may depend on a layer above it"
	case "forbid":
		return join(c.list("from")) + " must not depend on " + join(c.list("to"))
	case "allow-only":
		return join(c.list("from")) + " may depend only on " + join(c.list("to"))
	case "independent":
		return join(c.list("groups")) + " must not depend on each other"
	case "no-cycles":
		return cyclesWords(r)
	}
	if scope, ok := r.Get("scope").(string); ok {
		return "every element in " + scope + " is in a group"
	}
	return "every element is in a group"
}

func cyclesWords(r *jsonv.Object) string {
	level, _ := r.Get("level").(string)
	text := "no cycle between " + map[string]string{"package": "packages", "file": "files", "type": "types"}[level]
	if within, ok := r.Get("within").(string); ok {
		text += " inside " + within
	}
	return text
}

func join(items []string) string { return strings.Join(items, ", ") }
