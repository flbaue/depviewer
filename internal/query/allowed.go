package query

import (
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Allowed answers query allowed: the rules of the views that a dependency from a to b would break
// (spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md).
func (q *Query) Allowed(views []*jsonv.Object, a, b *Selection) []*arch.Breach {
	from, to := q.marks(a), q.marks(b)
	breaches := []*arch.Breach{}
	for _, v := range views {
		breaches = append(breaches, arch.Planned(v, q.G, arch.Resolve(v, q.G.Nodes), from, to, func(e int) bool { return q.keep[e] })...)
	}
	return breaches
}

// marks is the selection as one flag per node.
func (q *Query) marks(s *Selection) []bool {
	m := make([]bool, q.G.N)
	for i := range m {
		m[i] = s.has(i)
	}
	return m
}

// allowedText is the answer of allowed: allowed or not, then one line per rule it would break.
func (q *Query) allowedText(a *Answer) string {
	dep := a.Selectors[0] + " -> " + a.Selectors[1]
	if len(a.Breaches) == 0 {
		return "allowed: " + dep + " breaks no rule\n"
	}
	var sb strings.Builder
	sb.WriteString("not allowed: " + dep + "\n")
	for _, b := range a.Breaches {
		sb.WriteString("  " + b.Rule + " (" + strings.Join(breachTraits(b), ", ") + "): " + q.breachText(b) + "\n")
	}
	return sb.String()
}

// breachTraits are a rule's kind, its severity when it is a warning, the dependency kinds it looks
// at when it names them, and its view.
func breachTraits(b *arch.Breach) []string {
	traits := []string{b.Kind}
	if b.Severity != "error" {
		traits = append(traits, b.Severity)
	}
	if len(b.EdgeKinds) > 0 {
		traits = append(traits, "only "+strings.Join(b.EdgeKinds, ", "))
	}
	return append(traits, "view "+b.View)
}

func (q *Query) breachText(b *arch.Breach) string {
	if b.Members != nil {
		var names []string
		for _, m := range b.Members {
			names = append(names, q.G.Name(m))
		}
		return "closes a cycle of " + strings.Join(names, ", ")
	}
	var pairs []string
	for _, p := range b.Groups {
		pairs = append(pairs, p[0]+" -> "+p[1])
	}
	return strings.Join(pairs, ", ")
}

// allowedJSON adds the answer of allowed: allowed, and the rules it would break with their groups or
// the members of the cycle.
func (q *Query) allowedJSON(r *jsonv.Object, a *Answer) *jsonv.Object {
	rules := []any{}
	for _, b := range a.Breaches {
		o := jsonv.NewObject().Set("view", b.View).Set("rule", b.Rule).Set("kind", b.Kind).Set("severity", b.Severity)
		if b.EdgeKinds != nil {
			o.Set("edgeKinds", b.EdgeKinds)
		}
		if b.Members != nil {
			ms := []any{}
			for _, m := range b.Members {
				ms = append(ms, q.elementJSON(m, q.G.Test[m]))
			}
			o.Set("members", ms)
		} else {
			gs := []any{}
			for _, p := range b.Groups {
				gs = append(gs, jsonv.NewObject().Set("from", p[0]).Set("to", p[1]))
			}
			o.Set("groups", gs)
		}
		rules = append(rules, o)
	}
	return r.Set("allowed", len(a.Breaches) == 0).Set("rules", rules)
}
