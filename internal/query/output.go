package query

import (
	"sort"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Format is the version of the JSON output (spec FR-045), as for the report of check.
const Format = 1

// Answer is the answer to one query command.
type Answer struct {
	Command   string // dependents, dependencies, path, cycles or allowed
	Level     string
	Selectors []string
	Elements  []Element // dependents and dependencies
	Path      []Hop
	Cycles    []Cycle
	Breaches  []*arch.Breach // allowed: the rules the dependency would break
}

// Empty tells whether there is no dependent, no dependency, no path or no cycle: exit 1. Both
// answers of allowed are answers (spec FR-081).
func (a *Answer) Empty() bool {
	switch a.Command {
	case "allowed":
		return false
	case "path":
		return len(a.Path) == 0
	case "cycles":
		return len(a.Cycles) == 0
	}
	return len(a.Elements) == 0
}

// Text is the answer as text: each element with its dependencies below it.
func (q *Query) Text(a *Answer) string {
	if a.Command == "allowed" {
		return q.allowedText(a)
	}
	if a.Empty() {
		return jsonv.OneLine(emptyText(a)) + "\n"
	}
	var sb strings.Builder
	switch a.Command {
	case "path":
		for _, h := range a.Path {
			line(&sb, q.G.Name(h.From)+mark(h.FromTest, " (test)")+" -> "+q.G.Name(h.To)+mark(h.ToTest, " (test)"))
			q.depsText(&sb, h.Deps)
		}
	case "cycles":
		for _, c := range a.Cycles {
			var ms []string
			for i, m := range c.Members {
				ms = append(ms, q.G.Name(m)+mark(c.Test[i], " (test)"))
			}
			line(&sb, "cycle: "+strings.Join(ms, ", "))
			q.depsText(&sb, c.Deps)
		}
	default:
		for _, el := range a.Elements {
			line(&sb, q.G.Name(el.Node)+"  "+q.G.Kind[el.Node]+mark(el.Test, "  test"))
			q.depsText(&sb, el.Deps)
		}
	}
	return sb.String()
}

// line writes a line of the answer. A name in it can have a line break.
func line(sb *strings.Builder, text string) { sb.WriteString(jsonv.OneLine(text) + "\n") }

// emptyText is the line that says that there is no answer.
func emptyText(a *Answer) string {
	switch a.Command {
	case "path":
		return "no path from " + a.Selectors[0] + " to " + a.Selectors[1]
	case "cycles":
		return "no cycles at " + a.Level + " level"
	}
	return "no " + a.Command + " of " + a.Selectors[0]
}

func mark(on bool, s string) string {
	if on {
		return s
	}
	return ""
}

// depsText writes one line per dependency: from -> to, kind, file and lines, count, test, by name.
func (q *Query) depsText(sb *strings.Builder, deps []int) {
	g := q.G
	for _, e := range deps {
		f, t, count := g.Edges[e][0], g.Edges[e][1], g.Edges[e][3]
		text := "  " + g.Q[f] + " -> " + g.Q[t] + "  " + g.EdgeKind(e)
		if p := g.Path(f); p != "" {
			text += "  " + p + lineText(q.lines(e))
		}
		line(sb, text+mark(count > 1, "  ("+strconv.Itoa(count)+")")+mark(q.DepTest(e), "  test")+mark(!g.Exact(f), "  by name"))
	}
}

func lineText(ls []int) string {
	if len(ls) == 0 {
		return ""
	}
	s := make([]string, len(ls))
	for i, l := range ls {
		s[i] = strconv.Itoa(l)
	}
	return ":" + strings.Join(s, ",")
}

// lines are the dependency's lines in order.
func (q *Query) lines(e int) []int {
	ls := append([]int(nil), q.G.Lines[e]...)
	sort.Ints(ls)
	return ls
}

// JSON is the answer as a versioned document with the model's title, date and analysis and the gaps of its scan (spec FR-148); model is
// nil when there is none.
func (q *Query) JSON(model *jsonv.Object, a *Answer) *jsonv.Object {
	r := jsonv.NewObject().Set("format", Format)
	for _, k := range []string{"title", "generated", "analysis"} {
		var x any
		if model != nil {
			x = model.Get(k)
		}
		r.Set(k, x)
	}
	var gaps *arch.Gaps
	if model != nil {
		gaps = arch.GapsOf(model, q.G)
	}
	r.Set("gaps", gaps.JSON())
	sels := []any{}
	for _, s := range a.Selectors {
		sels = append(sels, s)
	}
	r.Set("command", a.Command).Set("selectors", sels).Set("level", a.Level)
	switch a.Command {
	case "allowed":
		return q.allowedJSON(r, a)
	case "path":
		return r.Set("path", q.hopsJSON(a.Path))
	case "cycles":
		return r.Set("cycles", q.cyclesJSON(a.Cycles))
	}
	els := []any{}
	for _, el := range a.Elements {
		els = append(els, q.elementJSON(el.Node, el.Test).Set("dependencies", q.depsJSON(el.Deps)))
	}
	return r.Set("elements", els)
}

func (q *Query) hopsJSON(hops []Hop) []any {
	out := []any{}
	for _, h := range hops {
		out = append(out, jsonv.NewObject().Set("from", q.elementJSON(h.From, h.FromTest)).
			Set("to", q.elementJSON(h.To, h.ToTest)).Set("dependencies", q.depsJSON(h.Deps)))
	}
	return out
}

func (q *Query) cyclesJSON(cycles []Cycle) []any {
	out := []any{}
	for _, c := range cycles {
		ms := []any{}
		for i, m := range c.Members {
			ms = append(ms, q.elementJSON(m, c.Test[i]))
		}
		out = append(out, jsonv.NewObject().Set("members", ms).Set("dependencies", q.depsJSON(c.Deps)))
	}
	return out
}

// elementJSON is an element: its view key, qualified name, file, kind and whether it is test code.
func (q *Query) elementJSON(i int, test bool) *jsonv.Object {
	o := jsonv.NewObject().Set("key", q.G.Key[i]).Set("q", q.G.Name(i)) // a file by its path, as in the report of check
	if p := q.G.Path(i); p != "" {
		o.Set("path", p)
	}
	return o.Set("kind", q.G.Kind[i]).Set("test", test)
}

func (q *Query) depsJSON(deps []int) []any {
	out := []any{}
	for _, e := range deps {
		f, t := q.G.Edges[e][0], q.G.Edges[e][1]
		ls := []any{}
		for _, l := range q.lines(e) {
			ls = append(ls, l)
		}
		out = append(out, jsonv.NewObject().Set("from", q.end(f)).Set("to", q.end(t)).Set("kind", q.G.EdgeKind(e)).
			Set("lines", ls).Set("count", q.G.Edges[e][3]).Set("exact", q.G.Exact(f)).Set("test", q.DepTest(e)))
	}
	return out
}

// end is one end of a dependency: its qualified name and file.
func (q *Query) end(i int) *jsonv.Object {
	o := jsonv.NewObject().Set("q", q.G.Name(i))
	if p := q.G.Path(i); p != "" {
		o.Set("path", p)
	}
	return o
}
