package arch

import (
	"sort"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// ReportFormat is the version of the JSON report (spec FR-038).
const ReportFormat = 1

// Lines are the distinct lines of the violation's references, in order.
func (v *Violation) Lines() []int {
	seen := map[int]bool{}
	out := []int{}
	for _, r := range v.Refs {
		for _, l := range r.Lines {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	sort.Ints(out)
	return out
}

// Count is the number of references, each edge counted as often as the model counts it.
func (v *Violation) Count() int {
	n := 0
	for _, r := range v.Refs {
		n += r.Count
	}
	return n
}

// FirstPath is the element's file, or the first file below it by path: where an ungrouped
// package or module is reported.
func FirstPath(g *Graph, i int) string {
	if f := firstFile(g, i); f >= 0 {
		return g.Path(f)
	}
	return ""
}

// firstFile is the element itself if it has a file, else the first node below it by its file's path;
// -1 if there is none.
func firstFile(g *Graph, i int) int {
	if g.Path(i) != "" {
		return i
	}
	best := -1
	for j := i + 1; j < g.N; j++ {
		if p := g.Path(j); p != "" && (best < 0 || p < g.Path(best)) && g.IsAncestor(i, j) {
			best = j
		}
	}
	return best
}

// minLine is the smallest line, 0 when there is none.
func minLine(ls []int) int {
	if len(ls) == 0 {
		return 0
	}
	m := ls[0]
	for _, l := range ls[1:] {
		m = min(m, l)
	}
	return m
}

// firstRef is a cycle's first reference by file and line; references without a file come last, and
// references from a file check --changed lists come first (FR-050).
func firstRef(v *Violation, g *Graph) *Ref {
	best := v.Refs[0]
	for _, r := range v.Refs[1:] {
		if listed := v.lists(g, r.From); listed != v.lists(g, best.From) {
			if listed {
				best = r
			}
			continue
		}
		if refBefore(r, best, g) {
			best = r
		}
	}
	return best
}

func refBefore(a, b *Ref, g *Graph) bool {
	pa, pb := g.Path(a.From), g.Path(b.From)
	if pa != pb {
		return pb == "" || pa != "" && pa < pb
	}
	return minLine(a.Lines) < minLine(b.Lines)
}

// reportNode is the node whose file a violation is reported at: the source of a cycle's first
// reference, the ungrouped element or the first node below it with a file (with check --changed,
// the first listed one), or the source; -1 if there is none.
func reportNode(v *Violation, g *Graph) int {
	switch {
	case v.Members != nil:
		if len(v.Refs) == 0 {
			return -1
		}
		return firstRef(v, g).From
	case v.To < 0:
		if v.listed != nil && !v.lists(g, v.From) {
			if f := v.firstListed(g, v.From); f >= 0 {
				return f
			}
		}
		return firstFile(g, v.From)
	}
	return v.From
}

// reportPath is the file a violation is reported at, "" if there is none.
func reportPath(v *Violation, g *Graph) string {
	if i := reportNode(v, g); i >= 0 {
		return g.Path(i)
	}
	return ""
}

// reportLine is the line a violation is reported at, 0 if it has none.
func reportLine(v *Violation, g *Graph) int {
	switch {
	case v.Members != nil:
		if len(v.Refs) == 0 {
			return 0
		}
		return minLine(firstRef(v, g).Lines)
	case v.To < 0:
		return g.Line(v.From)
	}
	return minLine(v.Lines())
}

// sortKey orders violations as the reports list them.
type sortKey struct {
	v    *Violation
	path string
	line int
}

func (a sortKey) less(b sortKey) bool {
	if (a.path == "") != (b.path == "") {
		return b.path == ""
	}
	if a.path != b.path {
		return a.path < b.path
	}
	if a.line != b.line {
		return a.line < b.line
	}
	if a.v.View != b.v.View {
		return a.v.View < b.v.View
	}
	if a.v.Rule != b.v.Rule {
		return a.v.Rule < b.v.Rule
	}
	return a.v.Fingerprint < b.v.Fingerprint
}

// Sorted is the violations by file and line, as the reports list them; those without a file last.
func Sorted(vs []*Violation, g *Graph) []*Violation {
	keys := make([]sortKey, len(vs))
	for i, v := range vs {
		keys[i] = sortKey{v, reportPath(v, g), reportLine(v, g)}
	}
	sort.SliceStable(keys, func(i, j int) bool { return keys[i].less(keys[j]) })
	out := make([]*Violation, len(vs))
	for i, k := range keys {
		out[i] = k.v
	}
	return out
}

// groupLabel is how the text report names an element's group.
func groupLabel(i int, g *Graph, group []string) string {
	switch {
	case group != nil && group[i] != "":
		return group[i]
	case g.Ext[i]:
		return "(external)"
	}
	return "(ungrouped)"
}

func joinLines(ls []int) string {
	l := append([]int(nil), ls...)
	sort.Ints(l)
	parts := make([]string, len(l))
	for i, x := range l {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

// Text is the text report (spec FR-037): one header line per violation, then one indented line per
// reference with its kind. A line break in a name becomes a space. groups holds each checked view's Resolution.Group by view id.
func Text(vs []*Violation, g *Graph, groups map[string][]string) string {
	var sb strings.Builder
	for _, v := range Sorted(vs, g) {
		header(&sb, v, g, groups[v.View])
		for _, r := range textRefs(v, g) {
			sb.WriteString(jsonv.OneLine("    " + g.Name(r.From) + " -> " + g.Name(r.To) + " (" + r.Kind + ")"))
			if p := g.Path(r.From); v.Members != nil && p != "" {
				sb.WriteString("  " + jsonv.OneLine(p))
				if len(r.Lines) > 0 {
					sb.WriteString(":" + joinLines(r.Lines))
				}
			}
			if v.Marked && r.New {
				sb.WriteString("  new")
			}
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

func header(sb *strings.Builder, v *Violation, g *Graph, group []string) {
	p := reportPath(v, g)
	if p == "" {
		p = "-"
	}
	at := ""
	if l := reportLine(v, g); v.Members == nil && v.To >= 0 && len(v.Lines()) > 0 {
		at = ":" + joinLines(v.Lines())
	} else if l > 0 {
		at = ":" + strconv.Itoa(l)
	}
	sb.WriteString(jsonv.OneLine(p + at + "  " + v.Severity + "  " + v.Rule + "  " + what(v, g, group)))
	if v.Baselined {
		sb.WriteString("  baselined")
	}
	sb.WriteByte('\n')
}

// what names what the violation is about: the cycle's members, the ungrouped element, or the groups.
func what(v *Violation, g *Graph, group []string) string {
	switch {
	case v.Members != nil:
		names := make([]string, len(v.Members))
		for i, m := range v.Members {
			names[i] = g.Name(m)
		}
		return "cycle " + strings.Join(names, ", ")
	case v.To < 0:
		k := g.Kind[v.From]
		if TypeKinds[k] {
			k = "type"
		}
		return k + " " + g.Name(v.From) + " is in no group"
	}
	return groupLabel(v.From, g, group) + " -> " + groupLabel(v.To, g, group)
}

// textRefs is the references in report order: a cycle's by file and names, the others as found.
func textRefs(v *Violation, g *Graph) []*Ref {
	refs := append([]*Ref(nil), v.Refs...)
	if v.Members != nil {
		key := make(map[*Ref]string, len(refs))
		for _, r := range refs {
			key[r] = g.Path(r.From) + "\x00" + g.Name(r.From) + "\x00" + g.Name(r.To)
		}
		sort.SliceStable(refs, func(i, j int) bool { return key[refs[i]] < key[refs[j]] })
	}
	return refs
}

// Summary counts the violations that fail or warn, those in the baseline, and adds what the run found besides.
type Summary struct{ Error, Warning, Baselined, Resolved, Overlaps int }

// Summarize counts the violations by severity, without those in the baseline.
func Summarize(vs []*Violation, resolved, overlaps int) Summary {
	s := Summary{Resolved: resolved, Overlaps: overlaps}
	for _, v := range vs {
		switch {
		case v.Baselined:
			s.Baselined++
		case v.Severity == "error":
			s.Error++
		case v.Severity == "warning":
			s.Warning++
		}
	}
	return s
}

func ints(ls []int) []any {
	out := make([]any, len(ls))
	for i, l := range ls {
		out[i] = l
	}
	return out
}

func element(i int, g *Graph, group []string) *jsonv.Object {
	m := jsonv.NewObject()
	if g.Key[i] != "" {
		m.Set("key", g.Key[i])
	}
	m.Set("q", g.Name(i))
	if p := g.Path(i); p != "" {
		m.Set("path", p)
	}
	if group != nil && group[i] != "" {
		m.Set("group", group[i])
	}
	return m
}

// JSONReport is the JSON report, format 1 (spec FR-038). model and gaps are nil when the run read no model.
func JSONReport(model *jsonv.Object, vs []*Violation, g *Graph, groups map[string][]string, resolved []string, overlaps int, gaps *Gaps) *jsonv.Object {
	r := jsonv.NewObject().Set("format", ReportFormat)
	m := jsonv.NewObject()
	for _, k := range []string{"title", "generated", "analysis"} { // analysis is null for models from before FR-011
		var x any
		if model != nil {
			x = model.Get(k)
		}
		m.Set(k, x)
	}
	r.Set("model", m)
	s := Summarize(vs, len(resolved), overlaps)
	r.Set("summary", jsonv.NewObject().Set("error", s.Error).Set("warning", s.Warning).Set("baselined", s.Baselined).
		Set("resolved", s.Resolved).Set("overlaps", s.Overlaps))
	r.Set("gaps", gaps.JSON())
	list := []any{}
	for _, v := range Sorted(vs, g) {
		list = append(list, violationJSON(v, g, groups[v.View]))
	}
	r.Set("violations", list)
	res := []any{}
	for _, f := range resolved {
		res = append(res, f)
	}
	return r.Set("resolved", res)
}

func violationJSON(v *Violation, g *Graph, group []string) *jsonv.Object {
	o := jsonv.NewObject().Set("rule", v.Rule).Set("view", v.View).Set("severity", v.Severity).Set("kind", v.Kind)
	switch {
	case v.Members != nil:
		ms := []any{}
		for _, i := range v.Members {
			ms = append(ms, element(i, g, group))
		}
		o.Set("members", ms)
	case v.To >= 0:
		o.Set("from", element(v.From, g, group)).Set("to", element(v.To, g, group)).Set("lines", ints(v.Lines()))
	default:
		o.Set("from", element(v.From, g, group))
	}
	if len(v.Refs) > 0 {
		o.Set("count", v.Count())
	}
	o.Set("exact", v.Exact).Set("baselined", v.Baselined).Set("fingerprint", v.Fingerprint)
	if len(v.Refs) > 0 {
		refs := []any{}
		for _, r := range v.Refs {
			refs = append(refs, refJSON(v, r, g))
		}
		o.Set("refs", refs)
	}
	return o
}

func refJSON(v *Violation, r *Ref, g *Graph) *jsonv.Object {
	x := jsonv.NewObject().Set("kind", r.Kind)
	if v.Members == nil && r.To != v.To {
		x.Set("to", g.Name(r.To))
	}
	if v.Members != nil {
		x.Set("from", g.Name(r.From)).Set("to", g.Name(r.To))
		if p := g.Path(r.From); p != "" {
			x.Set("path", p)
		}
	}
	ls := append([]int(nil), r.Lines...)
	sort.Ints(ls)
	x.Set("lines", ints(ls)).Set("count", r.Count)
	if v.Marked {
		x.Set("new", r.New)
	}
	return x
}
