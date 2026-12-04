package arch

import (
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// MemberKinds are the kinds that always move with their type.
var MemberKinds = map[string]bool{"ctor": true, "method": true, "field": true, "enumconst": true}

// Overlap is an element that two or more groups' patterns select. Groups[0] is the group it goes to.
type Overlap struct {
	Node     int
	Key, Via string // Via: the ancestor the other group comes from, "" when all select it directly
	Groups   []string
}

// Message is the warning check prints for the overlap in the view with the given id (spec FR-028).
func (o Overlap) Message(viewID string) string {
	others := strings.Join(o.Groups, " and ")
	if o.Via != "" {
		others = o.Groups[0] + " and by " + o.Groups[1] + " through " + o.Via
	}
	return "warning  overlap  " + o.Key + "  selected by " + others + ", goes to " + o.Groups[0] + " (view " + viewID + ")"
}

// Resolution is every node's group in one view ("" = ungrouped), and the overlaps found on the way.
type Resolution struct {
	Group    []string
	Direct   []string          // per node: the first group whose match selects it directly, "" if none
	Excluded map[string][]bool // per group id: the nodes its ! selectors keep out
	Overlaps []Overlap
}

// groups is one view's groups, indexed for Resolve.
type groups struct {
	ids      []string
	indexOf  map[string]int
	parent   map[string]string
	selected [][]bool
	excluded [][]bool
}

// Resolve decides each node's group (spec FR-028): its own assign entry, else the first group whose
// match selects it, else its nearest ancestor's group, skipping groups whose ! selectors exclude the
// node. Members have no key and are never selected, so they always take their type's group.
func Resolve(view *jsonv.Object, nodes []any) *Resolution {
	n := len(nodes)
	gs := collectGroups(view, nodes)
	r := &Resolution{Group: make([]string, n), Direct: make([]string, n), Excluded: map[string][]bool{}}
	for g, id := range gs.ids {
		r.Excluded[id] = gs.excluded[g]
	}
	c := &resolveCtx{r: r, gs: gs, nodes: nodes, assign: assignMap(view),
		parent: make([]int, n), module: make([]string, n), key: make([]string, n), byMatch: make([]bool, n)}
	for i := range nodes {
		c.indexNode(i)
	}
	for i := range nodes {
		c.decide(i)
	}
	return r
}

func collectGroups(view *jsonv.Object, nodes []any) *groups {
	n := len(nodes)
	gs := &groups{indexOf: map[string]int{}, parent: map[string]string{}}
	if l, ok := view.Get("groups").([]any); ok {
		for _, g := range l {
			gm, ok := g.(*jsonv.Object)
			if !ok {
				continue
			}
			id, ok := gm.Get("id").(string)
			if !ok {
				continue
			}
			if _, dup := gs.indexOf[id]; dup {
				continue
			}
			gs.indexOf[id] = len(gs.ids)
			gs.ids = append(gs.ids, id)
			if p, ok := gm.Get("parent").(string); ok {
				gs.parent[id] = p
			}
			ex := make([]bool, n)
			sel := selectNodes(selectorsOf(gm), nodes, ex)
			for i := range ex {
				ex[i] = ex[i] && !sel[i]
			}
			gs.selected = append(gs.selected, sel)
			gs.excluded = append(gs.excluded, ex)
		}
	}
	return gs
}

func assignMap(view *jsonv.Object) map[string]any {
	assign := map[string]any{}
	if a, ok := view.Get("assign").(*jsonv.Object); ok {
		for _, k := range a.Keys() {
			assign[k] = a.Get(k)
		}
	}
	return assign
}

// resolveCtx is the per-node state of one Resolve pass.
type resolveCtx struct {
	r       *Resolution
	gs      *groups
	nodes   []any
	assign  map[string]any
	parent  []int
	module  []string
	key     []string
	byMatch []bool
}

func (c *resolveCtx) indexNode(i int) {
	node, _ := c.nodes[i].(*jsonv.Object)
	p := -1
	if jsonv.IsNumber(node.Get("p")) {
		p = jsonv.Int(node.Get("p"))
	}
	c.parent[i] = p
	if p >= 0 {
		c.module[i] = c.module[p]
	} else {
		c.module[i] = nameOf(node)
	}
	c.key[i] = Key(node, c.module[i])
}

func (c *resolveCtx) decide(i int) {
	direct := c.directGroups(i)
	if len(direct) > 0 {
		c.r.Direct[i] = direct[0]
	}
	if c.assignBranch(i) {
		return
	}
	from, inherited := inherit(c.r, c.parent, i)
	if len(direct) == 0 {
		c.r.Group[i] = inherited
		if inherited != "" {
			c.byMatch[i] = c.byMatch[from]
		}
		return
	}
	c.matchBranch(i, direct, from, inherited)
}

func (c *resolveCtx) directGroups(i int) []string {
	var direct []string
	for g, id := range c.gs.ids {
		if c.gs.selected[g][i] {
			direct = append(direct, id)
		}
	}
	return direct
}

// assignBranch handles a node with its own assign entry; true when it was handled.
func (c *resolveCtx) assignBranch(i int) bool {
	key := c.key[i]
	if key == "" {
		return false
	}
	g, ok := c.assign[key]
	if !ok {
		return false
	}
	if s, isStr := g.(string); isStr {
		if _, known := c.gs.indexOf[s]; known {
			c.r.Group[i] = s
		}
	}
	return true
}

func (c *resolveCtx) matchBranch(i int, direct []string, from int, inherited string) {
	winner := direct[0]
	c.r.Group[i] = winner
	c.byMatch[i] = true
	if len(direct) > 1 {
		c.r.Overlaps = append(c.r.Overlaps, Overlap{Node: i, Key: c.key[i], Groups: direct})
		return
	}
	if inherited != "" && c.byMatch[from] && inherited != winner &&
		!nested(c.gs.parent, winner, inherited) && !nested(c.gs.parent, inherited, winner) {
		via := from
		for via >= 0 && c.key[via] == "" {
			via = c.parent[via]
		}
		if via < 0 {
			via = from
		}
		c.r.Overlaps = append(c.r.Overlaps, Overlap{Node: i, Key: c.key[i], Groups: []string{winner, inherited}, Via: c.key[via]})
	}
}

func selectorsOf(gm *jsonv.Object) []Selector {
	var match []Selector
	if ms, ok := gm.Get("match").([]any); ok {
		for _, s := range ms {
			if str, ok := s.(string); ok {
				if sel, err := Parse(str); err == nil {
					match = append(match, sel)
				}
			}
		}
	}
	return match
}

// inherit is the nearest ancestor whose group the node may inherit, and that group ("" if none).
func inherit(r *Resolution, parent []int, i int) (int, string) {
	from := parent[i]
	for from >= 0 && r.Group[from] != "" {
		if bits, ok := r.Excluded[r.Group[from]]; ok && bits[i] {
			from = parent[from]
			continue
		}
		break
	}
	if from >= 0 {
		return from, r.Group[from]
	}
	return -1, ""
}

// nested tells whether group id is nested, at any depth, in group ancestor. Guards against parent loops.
func nested(parentGroup map[string]string, id, ancestor string) bool {
	seen := map[string]bool{}
	g, ok := parentGroup[id]
	for ok && !seen[g] {
		if g == ancestor {
			return true
		}
		seen[g] = true
		g, ok = parentGroup[g]
	}
	return false
}

// Key is the persisted view key of a node, as the viewer builds it, plus T: for types; "" for members.
func Key(node *jsonv.Object, module string) string {
	k, _ := node.Get("k").(string)
	switch k {
	case "module":
		return "R:" + nameOf(node)
	case "package":
		return "P:" + module + ":" + name(node)
	case "file":
		return "F:" + module + ":" + pathOf(node)
	case "ext-root":
		return "X"
	case "ext-package":
		return "XP:" + name(node)
	case "ext-type":
		return "XT:" + name(node)
	}
	if TypeKinds[k] {
		return "T:" + module + ":" + name(node)
	}
	return ""
}

func pathOf(node *jsonv.Object) string {
	if p, ok := node.Get("path").(string); ok {
		return p
	}
	return jsonv.Show(node.Get("path"))
}
