package arch

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// RuleKinds are the rule kinds a view can hold.
var RuleKinds = map[string]bool{
	"layers": true, "forbid": true, "allow-only": true, "independent": true, "no-cycles": true, "no-ungrouped": true,
}

// Levels are the levels a no-cycles rule can look at.
var Levels = map[string]bool{"package": true, "file": true, "type": true}

// Validate rejects a view whose rules cannot be checked; the message names the view and the rule.
func Validate(file string, view *jsonv.Object) error {
	rs := view.Get("rules")
	if rs == nil {
		return nil
	}
	where := file + ": view \"" + Show(view.Get("id")) + "\": "
	list, ok := rs.([]any)
	if !ok {
		return &Invalid{where + "\"rules\" must be an array"}
	}
	if len(list) > 0 {
		if err := needsID(where, view); err != nil {
			return err
		}
	}
	groups := groupIDs(view)
	ids := map[string]bool{}
	for n, o := range list {
		r, ok := o.(*jsonv.Object)
		if !ok {
			return &Invalid{where + "rule " + strconv.Itoa(n+1) + " must be an object"}
		}
		if err := validateRule(where, r, n+1, groups, ids); err != nil {
			return err
		}
	}
	return nil
}

func needsID(where string, view *jsonv.Object) error {
	id, ok := view.Get("id").(string)
	if !ok || id == "" || strings.Contains(id, "|") {
		return &Invalid{where + "a view with rules needs an id, which must not contain \"|\""}
	}
	return nil
}

func groupIDs(view *jsonv.Object) map[string]bool {
	groups := map[string]bool{}
	if gs, ok := view.Get("groups").([]any); ok {
		for _, g := range gs {
			if gm, ok := g.(*jsonv.Object); ok {
				if id, ok := gm.Get("id").(string); ok {
					groups[id] = true
				}
			}
		}
	}
	return groups
}

func validateRule(where string, r *jsonv.Object, n int, groups map[string]bool, ids map[string]bool) error {
	id, ok := r.Get("id").(string)
	if !ok || id == "" {
		return &Invalid{where + "rule " + strconv.Itoa(n) + ": \"id\" is required"}
	}
	at := where + "rule \"" + id + "\": "
	if strings.Contains(id, "|") {
		return &Invalid{at + "the id must not contain \"|\""}
	}
	if ids[id] {
		return &Invalid{at + "the id is used twice in this view"}
	}
	ids[id] = true
	kind, _ := r.Get("kind").(string)
	if !RuleKinds[kind] {
		return &Invalid{at + "unknown kind \"" + Show(r.Get("kind")) + "\" (layers, forbid, allow-only, independent, no-cycles or no-ungrouped)"}
	}
	if err := validateFields(at, r); err != nil {
		return err
	}
	return validateByKind(at, r, kind, groups)
}

func validateFields(at string, r *jsonv.Object) error {
	if sev := r.Get("severity"); sev != nil {
		s, ok := sev.(string)
		if !ok || s != "error" && s != "warning" {
			return &Invalid{at + "\"severity\" must be error or warning"}
		}
	}
	for _, b := range []string{"tests", "strict"} {
		if r.Has(b) {
			if _, ok := r.Get(b).(bool); !ok {
				return &Invalid{at + "\"" + b + "\" must be true or false"}
			}
		}
	}
	if r.Has("edgeKinds") {
		return validateEdgeKinds(at, r)
	}
	return nil
}

func validateEdgeKinds(at string, r *jsonv.Object) error {
	ek, ok := r.Get("edgeKinds").([]any)
	if !ok {
		return &Invalid{at + "\"edgeKinds\" must be an array"}
	}
	if len(ek) == 0 {
		return &Invalid{at + "\"edgeKinds\" needs at least 1 entry"}
	}
	for _, k := range ek {
		s, ok := k.(string)
		if !ok || !contains(model.EdgeKinds, s) {
			return &Invalid{at + "unknown dependency kind \"" + Show(k) + "\" in \"edgeKinds\" (" + strings.Join(model.EdgeKinds, ", ") + ")"}
		}
	}
	return nil
}

func validateByKind(at string, r *jsonv.Object, kind string, groups map[string]bool) error {
	switch kind {
	case "layers":
		return validateStrings(at, r, "order", 1, groups)
	case "forbid", "allow-only":
		for _, f := range []string{"from", "to"} {
			if err := validateEndpoints(at, r, f, groups); err != nil {
				return err
			}
		}
	case "independent":
		return validateStrings(at, r, "groups", 2, groups)
	case "no-cycles":
		return validateCycles(at, r, groups)
	default: // no-ungrouped
		return validateUngrouped(at, r)
	}
	return nil
}

func validateStrings(at string, r *jsonv.Object, field string, min int, groups map[string]bool) error {
	ss, err := stringsOf(r, field, at, min)
	if err != nil {
		return err
	}
	for _, s := range ss {
		if err := wantGroup(s, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateEndpoints(at string, r *jsonv.Object, field string, groups map[string]bool) error {
	ss, err := stringsOf(r, field, at, 1)
	if err != nil {
		return err
	}
	for _, s := range ss {
		if err := wantEndpoint(s, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateCycles(at string, r *jsonv.Object, groups map[string]bool) error {
	level, ok := r.Get("level").(string)
	if !ok || !Levels[level] {
		return &Invalid{at + "\"level\" must be package, file or type"}
	}
	if r.Has("within") {
		w, ok := r.Get("within").(string)
		if !ok {
			return &Invalid{at + "\"within\" must be a group id"}
		}
		if err := wantGroup(w, groups, at); err != nil {
			return err
		}
	}
	return nil
}

func validateUngrouped(at string, r *jsonv.Object) error {
	if !r.Has("scope") {
		return nil
	}
	sc, ok := r.Get("scope").(string)
	if !ok {
		return &Invalid{at + "\"scope\" must be a selector"}
	}
	if _, err := Parse(sc); err != nil {
		return &Invalid{at + err.Error()}
	}
	return nil
}

// stringsOf is a field that holds one string or an array of strings; at least min of them.
func stringsOf(r *jsonv.Object, field, at string, min int) ([]string, error) {
	v := r.Get(field)
	var out []string
	switch v := v.(type) {
	case string:
		out = []string{v}
	case []any:
		for _, o := range v {
			s, ok := o.(string)
			if !ok {
				return nil, &Invalid{at + "\"" + field + "\" must hold strings"}
			}
			out = append(out, s)
		}
	case nil:
	default:
		return nil, &Invalid{at + "\"" + field + "\" must be a string or an array of strings"}
	}
	if len(out) < min {
		s := "entry"
		if min > 1 {
			s = "entries"
		}
		return nil, &Invalid{at + "\"" + field + "\" needs at least " + strconv.Itoa(min) + " " + s}
	}
	return out, nil
}

func wantGroup(g string, groups map[string]bool, at string) error {
	if !groups[g] {
		return &Invalid{at + "unknown group \"" + g + "\""}
	}
	return nil
}

func wantEndpoint(s string, groups map[string]bool, at string) error {
	if strings.HasPrefix(s, "ext:") {
		if _, err := Parse(s); err != nil {
			return &Invalid{at + err.Error()}
		}
		return nil
	}
	return wantGroup(s, groups, at)
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- the model

// Graph is the parts of a model JSON that rules need, indexed by node.
type Graph struct {
	Nodes     []any
	N         int
	Parent    []int
	File      []int // nearest file ancestor-or-self, -1 for externals and containers
	Kind      []string
	Q         []string
	Key       []string // the node's key, members take their type's
	ID        []string // unambiguous, for fingerprints (own key, or the type's key + "#" + member)
	Test, Ext []bool
	Edges     [][4]int // {from, to, kind, count}
	Lines     [][]int
	EdgeKinds []string
	Module    []string
	exactOf   map[string]bool // "language module" -> exact, from the provenance
}

// NewGraph indexes a model JSON object.
func NewGraph(m *jsonv.Object) *Graph {
	nodes, _ := m.Get("nodes").([]any)
	g := &Graph{Nodes: nodes, N: len(nodes), Parent: make([]int, len(nodes)), File: make([]int, len(nodes)),
		Kind: make([]string, len(nodes)), Q: make([]string, len(nodes)), Key: make([]string, len(nodes)),
		ID: make([]string, len(nodes)), Test: make([]bool, len(nodes)), Ext: make([]bool, len(nodes)),
		Module: make([]string, len(nodes)), exactOf: map[string]bool{}}
	g.indexNodes()
	g.indexProvenance(m)
	g.indexEdgeKinds(m)
	g.indexEdges(m)
	return g
}

func (g *Graph) indexNodes() {
	for i, n := range g.Nodes {
		node, _ := n.(*jsonv.Object)
		p := -1
		if jsonv.IsNumber(node.Get("p")) {
			p = jsonv.Int(node.Get("p"))
		}
		g.Parent[i] = p
		g.Kind[i], _ = node.Get("k").(string)
		g.Q[i] = name(node)
		if p >= 0 {
			g.Module[i] = g.Module[p]
		} else {
			g.Module[i] = nameOf(node)
		}
		g.indexKeys(node, i, p)
		g.indexFile(i, p)
		t := node.Get("t")
		g.Test[i] = t == true || jsonv.IsNumber(t) && jsonv.Int(t) != 0 || p >= 0 && g.Test[p] && g.File[p] >= 0
		g.Ext[i] = strings.HasPrefix(g.Kind[i], "ext")
	}
}

func (g *Graph) indexKeys(node *jsonv.Object, i, p int) {
	k := Key(node, g.Module[i])
	if k != "" {
		g.Key[i] = k
		g.ID[i] = k
		return
	}
	if p >= 0 {
		g.Key[i] = g.Key[p]
		g.ID[i] = g.ID[p] + "#" + nameOf(node)
		return
	}
	g.ID[i] = "#" + nameOf(node)
}

func (g *Graph) indexFile(i, p int) {
	switch {
	case g.Kind[i] == "file":
		g.File[i] = i
	case p >= 0:
		g.File[i] = g.File[p]
	default:
		g.File[i] = -1
	}
}

func (g *Graph) indexProvenance(m *jsonv.Object) {
	al, ok := m.Get("analysis").([]any)
	if !ok {
		return
	}
	for _, o := range al {
		a, ok := o.(*jsonv.Object)
		if !ok {
			continue
		}
		mods, ok := a.Get("modules").([]any)
		if !ok {
			continue
		}
		for _, mod := range mods {
			g.exactOf[Show(a.Get("language"))+" "+Show(mod)] = a.Get("exact") != false
		}
	}
}

// indexEdgeKinds takes the model's dependency kinds, also from a model without provenance.
func (g *Graph) indexEdgeKinds(m *jsonv.Object) {
	if ek, ok := m.Get("edgeKinds").([]any); ok {
		for _, k := range ek {
			s, _ := k.(string)
			g.EdgeKinds = append(g.EdgeKinds, s)
		}
	} else {
		g.EdgeKinds = model.EdgeKinds
	}
}

func (g *Graph) indexEdges(m *jsonv.Object) {
	es, ok := m.Get("edges").([]any)
	if !ok {
		return
	}
	for _, e := range es {
		a, _ := e.([]any)
		count := 1
		if len(a) > 3 {
			count = jsonv.Int(a[3])
		}
		g.Edges = append(g.Edges, [4]int{jsonv.Int(a[0]), jsonv.Int(a[1]), jsonv.Int(a[2]), count})
		g.Lines = append(g.Lines, lineNumbers(a))
	}
}

func lineNumbers(a []any) []int {
	if len(a) <= 4 {
		return nil
	}
	ll, ok := a[4].([]any)
	if !ok {
		return nil
	}
	var ls []int
	for _, l := range ll {
		ls = append(ls, jsonv.Int(l))
	}
	return ls
}

// Name is how reports name an element: a file by its path, everything else by its qualified name.
func (g *Graph) Name(i int) string {
	if g.Kind[i] == "file" && g.Path(i) != "" {
		return g.Path(i)
	}
	return g.Q[i]
}

// Path is the path of the element's file, "" for externals and containers.
func (g *Graph) Path(i int) string {
	f := g.File[i]
	if f < 0 || !g.Nodes[f].(*jsonv.Object).Has("path") { // a file without a path is named by its name, as in the former Java core
		return ""
	}
	return pathOf(g.Nodes[f].(*jsonv.Object))
}

// Line is the element's line, 0 if it has none.
func (g *Graph) Line(i int) int {
	l := g.Nodes[i].(*jsonv.Object).Get("l")
	if jsonv.IsNumber(l) {
		return jsonv.Int(l)
	}
	return 0
}

// EdgeKind is the kind text of an edge.
func (g *Graph) EdgeKind(e int) string {
	k := g.Edges[e][2]
	if k >= 0 && k < len(g.EdgeKinds) {
		return g.EdgeKinds[k]
	}
	return "uses"
}

var tsFileExt = regexp.MustCompile(`\A[^\n\r\x{85}\x{2028}\x{2029}]*\.[cm]?[jt]sx?\z`)

// Exact tells whether the source's references are resolved exactly: from the provenance of its
// language and module (spec FR-011). Models without one: Kotlin is resolved by name until FR-052.
func (g *Graph) Exact(from int) bool {
	p := g.Path(from)
	if p == "" {
		return true
	}
	if known, ok := g.exactOf[language(p)+" "+g.Module[from]]; ok {
		return known
	}
	return !strings.HasSuffix(p, ".kt")
}

// language is the language of a source file, as the provenance names it.
func language(path string) string {
	switch {
	case strings.HasSuffix(path, ".java"):
		return "java"
	case strings.HasSuffix(path, ".kt"):
		return "kotlin"
	case strings.HasSuffix(path, ".dart"):
		return "dart"
	case tsFileExt.MatchString(path):
		return "typescript"
	}
	return ""
}

// IsAncestor tells whether a is an ancestor of i.
func (g *Graph) IsAncestor(a, i int) bool {
	for x := g.Parent[i]; x >= 0; x = g.Parent[x] {
		if x == a {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- violations

// Ref is one reference: an edge of the model, with its kind.
type Ref struct {
	Edge            int // the edge's index in the model
	From, To, Count int
	Kind            string
	Lines           []int
}

// Violation is one rule broken: the innermost elements of the model's edges, as Resolve groups them.
type Violation struct {
	View, Rule, Kind, Severity string
	From, To                   int // innermost elements, -1 where there is none: To for no-ungrouped, both for no-cycles
	Members                    []int
	Refs                       []*Ref
	Exact                      bool
	Baselined                  bool // its fingerprint is in the baseline (spec FR-039)
	Fingerprint                string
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
			if into := foldInto(v, bySource[from], c.g); into != nil {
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
	for a := i; a >= 0; a = c.g.Parent[a] {
		k := c.g.Kind[a]
		if level == "package" && k == "package" || level == "file" && k == "file" || level == "type" && TypeKinds[k] {
			return a
		}
	}
	return -1
}

// cycles checks no-cycles: one violation per strongly connected component of more than one unit.
func (c *check) cycles(out *[]*Violation) {
	level, _ := c.rule.Get("level").(string)
	adj := c.cycleAdj(level)
	for _, comp := range scc(adj) {
		if v := c.cycleViolation(comp, adj); v != nil {
			*out = append(*out, v)
		}
	}
}

// Cycles are the cycles a no-cycles rule at the level finds, test code included, over the edges keep
// lets through (spec FR-045).
func Cycles(g *Graph, level string, keep func(e int) bool) []*Violation {
	rule := jsonv.NewObject().Set("kind", "no-cycles").Set("level", level).Set("tests", true)
	c := newCheck("", rule, g, make([]string, g.N), nil)
	c.keep = keep
	var out []*Violation
	c.cycles(&out)
	return out
}

// cycleAdj is the unit-level adjacency of the rule's edges.
func (c *check) cycleAdj(level string) map[int]map[int][]int {
	within, _ := c.rule.Get("within").(string)
	adj := map[int]map[int][]int{}
	for e := 0; e < len(c.g.Edges); e++ {
		f, t, ok := c.cycleEdge(e, level, within)
		if !ok {
			continue
		}
		addEdge(adj, f, t, e)
		if _, ok := adj[t]; !ok {
			adj[t] = map[int][]int{} // the node exists even without outgoing edges
		}
	}
	return adj
}

func (c *check) cycleEdge(e int, level, within string) (int, int, bool) {
	if !c.applies(e) {
		return 0, 0, false
	}
	f, t := c.g.Edges[e][0], c.g.Edges[e][1]
	if c.g.Ext[f] || c.g.Ext[t] {
		return 0, 0, false
	}
	if within != "" && (!c.in(c.group[f], within) || !c.in(c.group[t], within)) {
		return 0, 0, false
	}
	return c.units(f, t, level)
}

// units are the two units of an edge at the rule's level, ok when they are distinct and not nested types.
func (c *check) units(f, t int, level string) (int, int, bool) {
	uf, ut := c.unit(f, level), c.unit(t, level)
	if uf < 0 || ut < 0 || uf == ut {
		return 0, 0, false
	}
	if level == "type" && (c.g.IsAncestor(uf, ut) || c.g.IsAncestor(ut, uf)) {
		return 0, 0, false // nested types
	}
	return uf, ut, true
}

func (c *check) cycleViolation(comp []int, adj map[int]map[int][]int) *Violation {
	if len(comp) < 2 {
		return nil
	}
	members := map[int]bool{}
	for _, u := range comp {
		members[u] = true
	}
	v := &Violation{View: c.viewID, Rule: ruleID(c.rule), Kind: "no-cycles", Severity: severity(c.rule),
		From: -1, To: -1, Members: append([]int{}, comp...), Exact: true}
	sort.SliceStable(v.Members, func(i, j int) bool { return c.lessUnit(v.Members[i], v.Members[j]) })
	for _, u := range v.Members {
		for _, to := range sortedKeys(adj[u]) {
			if members[to] {
				c.addCycleRefs(v, adj[u][to])
			}
		}
	}
	return v
}

func (c *check) lessUnit(a, b int) bool {
	if na, nb := c.g.Name(a), c.g.Name(b); na != nb {
		return na < nb
	}
	return c.g.ID[a] < c.g.ID[b]
}

func (c *check) addCycleRefs(v *Violation, edges []int) {
	for _, e := range edges {
		f := c.g.Edges[e][0]
		v.Refs = append(v.Refs, c.ref(e))
		if !c.g.Exact(f) {
			v.Exact = false
		}
	}
}

func addEdge(adj map[int]map[int][]int, from, to, e int) {
	m, ok := adj[from]
	if !ok {
		m = map[int][]int{}
		adj[from] = m
	}
	m[to] = append(m[to], e)
}

func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	return keys
}

// scc is Tarjan's algorithm without recursion, so deep graphs cannot overflow the stack.
func scc(adj map[int]map[int][]int) [][]int {
	t := &tarjan{adj: adj, index: map[int]int{}, low: map[int]int{}, on: map[int]bool{}, succ: map[int][]int{}}
	for _, start := range sortedKeys(adj) {
		if _, ok := t.index[start]; ok {
			continue
		}
		t.visit(start)
	}
	return t.comps
}

type workItem struct{ v, pos int }

type tarjan struct {
	adj   map[int]map[int][]int
	index map[int]int
	low   map[int]int
	on    map[int]bool
	stack []int
	succ  map[int][]int
	next  int
	comps [][]int
}

func (t *tarjan) visit(start int) {
	work := []workItem{{start, 0}}
	for len(work) > 0 {
		top := &work[len(work)-1]
		t.initNode(top.v, top.pos)
		var more bool
		work, more = t.follow(top, work)
		if more {
			continue
		}
		work = work[:len(work)-1]
		t.finish(top.v, work)
	}
}

// initNode indexes a node when the walk reaches it the first time.
func (t *tarjan) initNode(v int, pos int) {
	if pos == 0 {
		if _, ok := t.index[v]; !ok {
			t.index[v] = t.next
			t.low[v] = t.next
			t.next++
			t.stack = append(t.stack, v)
			t.on[v] = true
			t.succ[v] = sortedKeys(t.adj[v])
		}
	}
}

// follow walks one successor of the node on top of the stack; false when it is done with them.
func (t *tarjan) follow(top *workItem, work []workItem) ([]workItem, bool) {
	v := top.v
	s := t.succ[v]
	if top.pos >= len(s) {
		return work, false
	}
	w := s[top.pos]
	top.pos++
	if _, ok := t.index[w]; !ok {
		work = append(work, workItem{w, 0})
	} else if t.on[w] && t.index[w] < t.low[v] {
		t.low[v] = t.index[w]
	}
	return work, true
}

// finish pops a node whose subtree is done and extracts its component when it is a root.
func (t *tarjan) finish(v int, work []workItem) {
	if len(work) > 0 {
		u := work[len(work)-1].v
		if t.low[v] < t.low[u] {
			t.low[u] = t.low[v]
		}
	}
	if t.low[v] == t.index[v] {
		var comp []int
		for {
			w := t.stack[len(t.stack)-1]
			t.stack = t.stack[:len(t.stack)-1]
			t.on[w] = false
			comp = append(comp, w)
			if w == v {
				break
			}
		}
		t.comps = append(t.comps, comp)
	}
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
				Severity: severity(c.rule), From: i, To: -1, Exact: true})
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
