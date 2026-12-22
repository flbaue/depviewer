package arch

import (
	"sort"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Ref is one reference: an edge of the model, with its kind.
type Ref struct {
	Edge            int // the edge's index in the model
	From, To, Count int
	Kind            string
	Lines           []int
	New             bool // not in the model from before the change (MarkNew)
}

// Violation is one rule broken: the innermost elements of the model's edges, as Resolve groups them.
type Violation struct {
	View, Rule, Kind, Severity string
	From, To                   int // innermost elements, -1 where there is none: To for no-ungrouped, both for no-cycles
	Members                    []int
	Refs                       []*Ref
	Exact                      bool
	Baselined                  bool // its fingerprint is in the baseline (spec FR-039)
	Marked                     bool // its refs carry New: a no-cycles violation compared with an earlier model (FR-080)
	Fingerprint                string
	tests                      bool   // a no-ungrouped rule that checks test code
	listed                     []bool // the files check --changed lists, set by Touches (FR-050)
}

// Check applies one view's rules to the model. The view must have passed Validate.
func Check(view *jsonv.Object, g *Graph, res *Resolution) []*Violation {
	viewID := Show(view.Get("id"))
	parentGroup := parentGroups(view)
	var out []*Violation
	rs, ok := view.Get("rules").([]any)
	if !ok {
		return out
	}
	for _, o := range rs {
		rule, _ := o.(*jsonv.Object)
		c := newCheck(viewID, rule, g, res.Group, parentGroup)
		switch rule.Get("kind") {
		case "no-cycles":
			c.cycles(&out)
		case "no-ungrouped":
			c.ungrouped(&out)
		default:
			c.edges(&out)
		}
	}
	for _, v := range out {
		v.Fingerprint = fingerprint(v, g)
	}
	return out
}

func parentGroups(view *jsonv.Object) map[string]string {
	parentGroup := map[string]string{}
	if gs, ok := view.Get("groups").([]any); ok {
		for _, o := range gs {
			gm, ok := o.(*jsonv.Object)
			if !ok {
				continue
			}
			if id, ok := gm.Get("id").(string); ok {
				if p, ok := gm.Get("parent").(string); ok {
					if _, done := parentGroup[id]; !done {
						parentGroup[id] = p
					}
				}
			}
		}
	}
	return parentGroup
}

// fingerprint is view, rule, source and target: no line numbers and no dependency kinds (DT-018).
func fingerprint(v *Violation, g *Graph) string {
	var sb strings.Builder
	sb.WriteString(v.View)
	sb.WriteByte('|')
	sb.WriteString(v.Rule)
	sb.WriteByte('|')
	switch {
	case v.Members != nil:
		sb.WriteString("cycle")
		for i, m := range v.Members {
			if i > 0 {
				sb.WriteByte(',')
			} else {
				sb.WriteByte(':')
			}
			sb.WriteString(g.ID[m])
		}
	case v.To < 0:
		sb.WriteString(g.ID[v.From])
	default:
		sb.WriteString(g.ID[v.From])
		sb.WriteByte('|')
		sb.WriteString(g.ID[v.To])
	}
	return sb.String()
}

// check is one rule applied to the model.
type check struct {
	viewID      string
	rule        *jsonv.Object
	g           *Graph
	group       []string
	parentGroup map[string]string
	tests       bool
	keep        func(e int) bool // nil, or the edges the check may look at
	kinds       map[int]bool
	extHits     map[string][]bool
}

func newCheck(viewID string, rule *jsonv.Object, g *Graph, group []string, parentGroup map[string]string) *check {
	c := &check{viewID: viewID, rule: rule, g: g, group: group, parentGroup: parentGroup,
		tests: rule.Get("tests") == true, extHits: map[string][]bool{}}
	if ek, ok := rule.Get("edgeKinds").([]any); ok {
		c.kinds = map[int]bool{}
		for _, k := range ek {
			s, _ := k.(string)
			for i, e := range g.EdgeKinds {
				if e == s {
					c.kinds[i] = true
				}
			}
		}
	}
	return c
}

// applies tells whether the rule looks at this edge: its dependency kinds, and test code only with tests: true.
func (c *check) applies(e int) bool {
	a := c.g.Edges[e]
	if c.kinds != nil && !c.kinds[a[2]] || c.keep != nil && !c.keep(e) {
		return false
	}
	return c.tests || !c.g.Test[a[0]] && !c.g.Test[a[1]]
}

// in tells whether group id is ancestor or nested in it.
func (c *check) in(id, ancestor string) bool {
	return id != "" && (id == ancestor || nested(c.parentGroup, id, ancestor))
}

// matches tells whether an endpoint of a rule holds for the node: a group (with its subgroups) or an
// ext: selector on the node or its ancestors.
func (c *check) matches(endpoint string, i int) bool {
	if !strings.HasPrefix(endpoint, "ext:") {
		return c.in(c.group[i], endpoint)
	}
	hit, ok := c.extHits[endpoint]
	if !ok { // one pass over the model; parents come before children
		s, _ := Parse(endpoint)
		hit = make([]bool, c.g.N)
		for a := 0; a < c.g.N; a++ {
			hit[a] = c.g.Ext[a] && (c.g.Parent[a] >= 0 && hit[c.g.Parent[a]] || s.selects(c.g.Nodes[a].(*jsonv.Object)))
		}
		c.extHits[endpoint] = hit
	}
	return hit[i]
}

func (c *check) list(field string) []string {
	var out []string
	switch v := c.rule.Get(field).(type) {
	case string:
		out = []string{v}
	case []any:
		for _, o := range v {
			if s, ok := o.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

func (c *check) layer(order []string, gid string) int {
	for i, o := range order {
		if c.in(gid, o) {
			return i
		}
	}
	return -1
}

func (c *check) any(endpoints []string, i int) bool {
	for _, s := range endpoints {
		if c.matches(s, i) {
			return true
		}
	}
	return false
}

// edges checks layers, forbid, allow-only and independent: one violation per pair of innermost elements.
func (c *check) edges(out *[]*Violation) {
	kind, _ := c.rule.Get("kind").(string)
	byPair := map[uint64]*Violation{}
	var order []uint64
	for e := 0; e < len(c.g.Edges); e++ {
		pair, ok := c.violatingPair(e, kind)
		if !ok {
			continue
		}
		v, seen := byPair[pair]
		if !seen {
			v = &Violation{View: c.viewID, Rule: ruleID(c.rule), Kind: kind, Severity: severity(c.rule),
				From: c.g.Edges[e][0], To: c.g.Edges[e][1], Exact: c.g.Exact(c.g.Edges[e][0])}
			byPair[pair] = v
			order = append(order, pair)
		}
		v.Refs = append(v.Refs, c.ref(e))
	}
	var vs []*Violation
	for _, key := range order {
		vs = append(vs, byPair[key])
	}
	*out = append(*out, c.fold(vs)...)
}

// violatingPair is the (from, to) key of an edge the rule breaks, ok when it does.
func (c *check) violatingPair(e int, kind string) (uint64, bool) {
	if !c.applies(e) {
		return 0, false
	}
	f, t := c.g.Edges[e][0], c.g.Edges[e][1]
	gf, gt := c.group[f], c.group[t]
	if gf != "" && gf == gt {
		return 0, false // inside one group
	}
	if !c.badEdge(kind, f, t, gf, gt) {
		return 0, false
	}
	return uint64(f)<<32 | uint64(t), true
}

func (c *check) ref(e int) *Ref {
	return &Ref{Edge: e, From: c.g.Edges[e][0], To: c.g.Edges[e][1], Kind: c.g.EdgeKind(e), Count: c.g.Edges[e][3], Lines: c.g.Lines[e]}
}

func ruleID(rule *jsonv.Object) string {
	id, _ := rule.Get("id").(string)
	return id
}

func severity(rule *jsonv.Object) string {
	if s, ok := rule.Get("severity").(string); ok {
		return s
	}
	return "error"
}

func (c *check) badEdge(kind string, f, t int, gf, gt string) bool {
	switch kind {
	case "layers":
		return c.badLayers(gf, gt)
	case "forbid":
		return c.any(c.list("from"), f) && c.any(c.list("to"), t)
	case "allow-only":
		return c.any(c.list("from"), f) && !c.any(c.list("to"), t)
	default: // independent
		return c.badIndependent(gf, gt)
	}
}

func (c *check) badLayers(gf, gt string) bool {
	order := c.list("order")
	lf, lt := c.layer(order, gf), c.layer(order, gt)
	strict := c.rule.Get("strict") == true
	return lf >= 0 && lt >= 0 && (lf > lt || strict && lt > lf+1)
}

func (c *check) badIndependent(gf, gt string) bool {
	groups := c.list("groups")
	a, b := -1, -1
	for i, g := range groups {
		if a < 0 && c.in(gf, g) {
			a = i
		}
		if b < 0 && c.in(gt, g) {
			b = i
		}
	}
	return a >= 0 && b >= 0 && a != b
}

// fold merges a reference to a type and one to its member from the same element into one violation.
func (c *check) fold(vs []*Violation) []*Violation {
	bySource := map[int][]*Violation{}
	var order []int
	for _, v := range vs {
		if _, ok := bySource[v.From]; !ok {
			order = append(order, v.From)
		}
		bySource[v.From] = append(bySource[v.From], v)
	}
	var out []*Violation
	for _, from := range order {
		for _, v := range bySource[from] {
			into := foldInto(v, bySource[from], c.g)
			for next := into; next != nil; next = foldInto(next, bySource[from], c.g) {
				into = next // into itself may merge into a violation further down
			}
			if into != nil {
				into.Refs = append(into.Refs, v.Refs...)
			} else {
				out = append(out, v)
			}
		}
	}
	for _, v := range out {
		sort.SliceStable(v.Refs, func(i, j int) bool {
			return refRank(v.Refs[i], v.To) < refRank(v.Refs[j], v.To)
		})
	}
	return out
}

func refRank(r *Ref, to int) int {
	if r.To == to {
		return 0
	}
	return 1
}

func foldInto(v *Violation, same []*Violation, g *Graph) *Violation {
	var into *Violation
	for _, w := range same {
		if w != v && g.IsAncestor(v.To, w.To) && (into == nil || g.Q[w.To] < g.Q[into.To]) {
			into = w
		}
	}
	return into
}

// unit is the package, file or type an element belongs to at the rule's level; -1 if none.
func (c *check) unit(i int, level string) int {
	if t, ok := c.g.receiver[i]; ok && level == "type" {
		return t
	}
	for a := i; a >= 0; a = c.g.Parent[a] {
		k := c.g.Kind[a]
		if level == "package" && k == "package" || level == "file" && k == "file" || level == "type" && TypeKinds[k] {
			return a
		}
	}
	return -1
}

// ungrouped checks no-ungrouped: each topmost element in scope that has checked code below it and
// nothing grouped at or below it. Members go with their type and are not reported on their own.
func (c *check) ungrouped(out *[]*Violation) {
	scope := ""
	if s, ok := c.rule.Get("scope").(string); ok {
		scope = s
	}
	inScope := c.scopeOf(scope)
	grouped, code := c.flags(inScope)
	for i := 0; i < c.g.N; i++ {
		if c.reportable(i, inScope, code, grouped) {
			*out = append(*out, &Violation{View: c.viewID, Rule: ruleID(c.rule), Kind: "no-ungrouped",
				Severity: severity(c.rule), From: i, To: -1, Exact: true, tests: c.tests})
		}
	}
}

func (c *check) scopeOf(scope string) []bool {
	n := c.g.N
	inScope := make([]bool, n)
	var sel *Selector
	if scope != "" {
		s, _ := Parse(scope)
		sel = &s
	}
	for i := 0; i < n; i++ {
		p := c.g.Parent[i]
		inScope[i] = sel == nil && !c.g.Ext[i] || p >= 0 && inScope[p] || sel != nil && sel.selects(c.g.Nodes[i].(*jsonv.Object))
	}
	return inScope
}

// flags is the backward pass: what is grouped, and what has checked code, at or below each node.
func (c *check) flags(inScope []bool) ([]bool, []bool) {
	n := c.g.N
	grouped := make([]bool, n)
	code := make([]bool, n)
	for i := n - 1; i >= 0; i-- { // children come after their parents
		grouped[i], code[i] = c.flagNode(i, grouped, code)
	}
	return grouped, code
}

func (c *check) flagNode(i int, grouped, code []bool) (bool, bool) {
	member := MemberKinds[c.g.Kind[i]]
	if !member && c.group[i] != "" {
		grouped[i] = true
	}
	if c.hasCheckedCode(i, member) {
		code[i] = true
	}
	if p := c.g.Parent[i]; p >= 0 {
		grouped[p] = grouped[p] || grouped[i]
		code[p] = code[p] || code[i]
	}
	return grouped[i], code[i]
}

// hasCheckedCode tells whether the node itself is checked code: a file or external type, not in tests unless the rule says so.
func (c *check) hasCheckedCode(i int, member bool) bool {
	if member || !c.tests && c.g.Test[i] {
		return false
	}
	return c.g.Kind[i] == "file" || c.g.Kind[i] == "ext-type"
}

func (c *check) reportable(i int, inScope, code, grouped []bool) bool {
	if MemberKinds[c.g.Kind[i]] || !inScope[i] || !code[i] || grouped[i] {
		return false
	}
	if p := c.g.Parent[i]; p >= 0 && inScope[p] && !grouped[p] {
		return false // reported with its parent
	}
	return true
}
