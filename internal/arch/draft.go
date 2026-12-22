package arch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Draft is a proposed architecture file
// (spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md).
type Draft struct {
	Root      *jsonv.Object
	Per       string     // what has a group each: "module" or "package"
	Groups    int        // how many there are
	Below     string     // the package all code shares, "" if none
	Ungrouped string     // the package or module whose own files are in no group, "" if none
	Cycles    [][]string // the groups that depend on each other and share a layer
}

// draftColors are the colours the viewer gives new groups.
var draftColors = []string{"#e07a2f", "#2a9d8f", "#8e5cd9", "#e05780", "#3a86ff", "#6a994e", "#c9a227", "#577590", "#d62828", "#4d908e"}

// draftUnit is a module or a package that gets a group: its nodes in the model, one per language or
// source. A file directly in the shared package is a unit without a group: it counts for the order only.
type draftUnit struct {
	label   string
	nodes   []int
	noGroup bool
}

// drafting is one run of NewDraft.
type drafting struct {
	*Draft
	g          *Graph
	live       []bool // the nodes with code that is no test code
	units      []draftUnit
	unitOf     []int           // per node its unit, -1 for none
	taken      map[string]bool // the group ids
	containers []int           // the modules and packages with code that is no test code: all a pattern here can select
}

// NewDraft proposes groups and rules for the model, nil when it has no code outside tests. exclude
// is the file's "exclude" list.
func NewDraft(g *Graph, exclude []string) *Draft {
	d := &drafting{Draft: &Draft{Per: "module"}, g: g, live: liveNodes(g)}
	d.units = d.children(-1)
	if len(d.units) == 0 {
		return nil
	}
	if len(d.units) == 1 {
		d.packages()
	}
	d.indexUnits()
	d.build(exclude)
	return d.Draft
}

// liveNodes marks the files that are no test code, and everything above them.
func liveNodes(g *Graph) []bool {
	live := make([]bool, g.N)
	for i := g.N - 1; i >= 0; i-- { // parents come before children
		if g.Kind[i] == "file" && !g.Test[i] {
			live[i] = true
		}
		if live[i] && g.Parent[i] >= 0 {
			live[g.Parent[i]] = true
		}
	}
	return live
}

// children are the modules (parent -1) or the packages directly below a node, those of one name together.
func (d *drafting) children(parents ...int) []draftUnit {
	kind := "package"
	if parents[0] < 0 {
		kind = "module"
	}
	var units []draftUnit
	at := map[string]int{}
	for i := 0; i < d.g.N; i++ {
		if !d.live[i] || d.g.Kind[i] != kind || !containsInt(parents, d.g.Parent[i]) {
			continue
		}
		label := nameOf(d.g.Nodes[i].(*jsonv.Object))
		u, ok := at[label]
		if !ok {
			u = len(units)
			at[label] = u
			units = append(units, draftUnit{label: label})
		}
		units[u].nodes = append(units[u].nodes, i)
	}
	return units
}

// packages replaces the only module by the packages one level below the longest prefix all code shares.
func (d *drafting) packages() {
	base := d.units[0]
	below := d.children(base.nodes...)
	for len(below) == 1 && len(d.files(base)) == 0 && len(d.children(below[0].nodes...)) > 0 {
		base = below[0]
		below = d.children(base.nodes...)
	}
	if len(below) == 0 {
		return // no package at all: the module stays the only group
	}
	d.Per, d.units = "package", below
	if d.g.Kind[base.nodes[0]] == "package" {
		d.Below = d.g.Q[base.nodes[0]]
	}
	if files := d.files(base); len(files) > 0 {
		d.Ungrouped = d.g.Q[base.nodes[0]]
		d.units = append(d.units, files...)
	}
}

// files are the files directly in the unit that are no test code, as units without a group.
func (d *drafting) files(u draftUnit) []draftUnit {
	var units []draftUnit
	for i := 0; i < d.g.N; i++ {
		if d.live[i] && d.g.Kind[i] == "file" && containsInt(u.nodes, d.g.Parent[i]) {
			units = append(units, draftUnit{label: d.g.Name(i), nodes: []int{i}, noGroup: true})
		}
	}
	return units
}

func (d *drafting) indexUnits() {
	own := map[int]int{}
	d.taken = map[string]bool{}
	for u, unit := range d.units {
		if !unit.noGroup {
			d.taken[unit.label] = true
			d.Groups++
		}
		for _, i := range unit.nodes {
			own[i] = u
		}
	}
	d.unitOf = make([]int, d.g.N)
	for i := range d.unitOf {
		if k := d.g.Kind[i]; d.live[i] && (k == "module" || k == "package") {
			d.containers = append(d.containers, i)
		}
		if u, ok := own[i]; ok {
			d.unitOf[i] = u
		} else if p := d.g.Parent[i]; p >= 0 {
			d.unitOf[i] = d.unitOf[p]
		} else {
			d.unitOf[i] = -1
		}
	}
}

// dependencies are the units' dependencies on each other, without those of test code.
func (d *drafting) dependencies() map[int]map[int][]int {
	adj := map[int]map[int][]int{}
	for u := range d.units {
		adj[u] = map[int][]int{}
	}
	for e, edge := range d.g.Edges {
		f, t := d.unitOf[edge[0]], d.unitOf[edge[1]]
		if f >= 0 && t >= 0 && f != t && !d.g.Test[edge[0]] && !d.g.Test[edge[1]] {
			addEdge(adj, f, t, e)
		}
	}
	return adj
}

// layers are the units from the one nothing depends on to the one that depends on nothing, as the viewer
// levelizes them; units in one cycle are one layer.
// Those without a group are left out at the end.
func (d *drafting) layers() [][]int {
	adj := d.dependencies()
	comps := scc(adj) // a component comes after those it depends on
	level := make([]int, len(d.units))
	for _, comp := range comps {
		top := levelOf(comp, adj, level)
		for _, u := range comp {
			level[u] = top
		}
	}
	comps = d.grouped(comps)
	sort.Slice(comps, func(i, j int) bool {
		a, b := comps[i][0], comps[j][0]
		if level[a] != level[b] {
			return level[a] > level[b]
		}
		return d.units[a].label < d.units[b].label
	})
	return comps
}

// grouped are the layers without the units that get no group, each sorted by name.
func (d *drafting) grouped(comps [][]int) [][]int {
	var layers [][]int
	for _, comp := range comps {
		var layer []int
		for _, u := range comp {
			if !d.units[u].noGroup {
				layer = append(layer, u)
			}
		}
		if len(layer) > 0 {
			sort.Slice(layer, func(i, j int) bool { return d.units[layer[i]].label < d.units[layer[j]].label })
			layers = append(layers, layer)
		}
	}
	return layers
}

// levelOf is one more than the highest level the component depends on, 0 if it depends on nothing.
func levelOf(comp []int, adj map[int]map[int][]int, level []int) int {
	top := 0
	for _, u := range comp {
		for to := range adj[u] {
			if !containsInt(comp, to) {
				top = max(top, level[to]+1)
			}
		}
	}
	return top
}

// build writes the file's root: one view with the groups in the order of their layers, and two rules.
func (d *drafting) build(exclude []string) {
	groups, order, assign := []any{}, []any{}, jsonv.NewObject()
	add := func(id, name string) *jsonv.Object {
		g := jsonv.NewObject().Set("id", id).Set("name", name).Set("color", draftColors[len(groups)%len(draftColors)])
		groups = append(groups, g)
		return g
	}
	for _, layer := range d.layers() {
		parent := ""
		if len(layer) > 1 {
			parent = d.addCycle(layer)
			add(parent, cycleName(d.Cycles[len(d.Cycles)-1]))
			order = append(order, parent)
		}
		for _, u := range layer {
			unit := d.units[u]
			g := add(unit.label, unit.label)
			if parent == "" {
				order = append(order, unit.label)
			} else {
				g.Set("parent", parent)
			}
			d.match(unit, u, g, assign)
		}
	}
	view := jsonv.NewObject().Set("id", "architecture").Set("name", "Architecture").Set("groups", groups).Set("assign", assign).
		Set("rules", []any{
			jsonv.NewObject().Set("id", "layers").Set("kind", "layers").Set("order", order),
			jsonv.NewObject().Set("id", "no-cycles").Set("kind", "no-cycles").Set("level", "package"),
		})
	d.Root = jsonv.NewObject().Set("version", float64(Version))
	if len(exclude) > 0 {
		globs := make([]any, len(exclude))
		for i, x := range exclude {
			globs[i] = x
		}
		d.Root.Set("exclude", globs)
	}
	d.Root.Set("current", "architecture").Set("views", []any{view})
}

// addCycle notes the units of a cycle and returns a new group id for them.
func (d *drafting) addCycle(layer []int) string {
	var labels []string
	for _, u := range layer {
		labels = append(labels, d.units[u].label)
	}
	d.Cycles = append(d.Cycles, labels)
	id := "cycle"
	for n := 2; d.taken[id]; n++ {
		id = "cycle-" + strconv.Itoa(n)
	}
	d.taken[id] = true
	return id
}

func cycleName(labels []string) string {
	if len(labels) > 3 {
		return fmt.Sprintf("Cycle of %d", len(labels))
	}
	return strings.Join(labels, ", ")
}

// match puts the unit in its group: by patterns when they select the unit and no other code, else by
// its keys in assign.
func (d *drafting) match(unit draftUnit, u int, group, assign *jsonv.Object) {
	var patterns []any
	var selectors []Selector
	seen := map[string]bool{}
	for _, i := range unit.nodes {
		text := d.pattern(i)
		s, err := Parse(text)
		if err != nil {
			selectors = nil
			break
		}
		if !seen[text] {
			seen[text] = true
			patterns, selectors = append(patterns, text), append(selectors, s)
		}
	}
	if len(selectors) > 0 && d.selectsOnly(selectors, unit, u) {
		group.Set("match", patterns)
		return
	}
	for _, i := range unit.nodes {
		assign.Set(d.g.Key[i], unit.label)
	}
}

// pattern selects a module by its name and a package with all below it. "@" starts a type kind in a
// selector, so a "*" stands for it (spec FR-027).
func (d *drafting) pattern(i int) string {
	name := strings.ReplaceAll(d.g.Q[i], "@", "*")
	switch {
	case d.g.Kind[i] == "module":
		return "module:" + name
	case d.g.Nodes[i].(*jsonv.Object).Get("sep") == "/":
		return "package:" + name + "/**"
	}
	return "package:" + name + ".**"
}

// selectsOnly tells whether the selectors select every node of the unit and no code of another one.
func (d *drafting) selectsOnly(selectors []Selector, unit draftUnit, u int) bool {
	found := 0
	for _, i := range d.containers {
		if !matchesAny(selectors, d.g.Nodes[i].(*jsonv.Object)) {
			continue
		}
		if d.unitOf[i] != u {
			return false
		}
		if containsInt(unit.nodes, i) {
			found++
		}
	}
	return found == len(unit.nodes)
}

func matchesAny(selectors []Selector, node *jsonv.Object) bool {
	for i := range selectors {
		if selectors[i].selects(node) {
			return true
		}
	}
	return false
}

// Text is the file's text, indented for a reader who edits it.
func (d *Draft) Text() string {
	var b bytes.Buffer
	_ = json.Indent(&b, []byte(jsonv.Write(d.Root)), "", "  ") // what jsonv writes is valid JSON
	return b.String() + "\n"
}

func containsInt(l []int, x int) bool {
	for _, y := range l {
		if x == y {
			return true
		}
	}
	return false
}
