package arch

import (
	"net/url"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// SARIF is the report of check in SARIF 2.1.0, which code-review tools such as GitHub code scanning
// show as annotations (spec FR-049).
type SARIF struct {
	Views    []*jsonv.Object     // the views checked, whose rules the report lists
	Graph    *Graph              // the model
	Groups   map[string][]string // each checked view's Resolution.Group by view id
	Locate   func(i int) string  // the path of node i's file as a result names it, with "/"; nil: the model's path
	Version  string              // of depviewer
	Baseline bool                // a baseline was given: each result says whether it is in it
	Fallback string              // the architecture file, where a violation without a file is reported
	Gaps     *Gaps               // the gaps of the scan, notifications of the run (FR-145); nil: no model was read
	Failed   bool                // the gaps fail the check
}

const (
	sarifSchema = "https://json.schemastore.org/sarif-2.1.0.json"
	sarifURL    = "https://github.com/flbaue/depviewer"
	sarifMax    = 1024 // characters GitHub takes for a rule's short and full description
	sarifName   = 255  // characters GitHub takes for a rule's name
)

// Report is the SARIF report of the violations: one rule for each rule of the views, one result per
// violation, in the order of the other reports.
func (s *SARIF) Report(vs []*Violation) *jsonv.Object {
	rules := []any{}
	index := map[string]int{}
	for _, view := range s.Views {
		viewID := Show(view.Get("id"))
		rs, _ := view.Get("rules").([]any)
		for _, o := range rs {
			r, _ := o.(*jsonv.Object)
			index[sarifRuleID(viewID, ruleID(r))] = len(rules)
			rules = append(rules, sarifRule(viewID, r))
		}
	}
	results := []any{}
	for _, v := range Sorted(vs, s.Graph) {
		results = append(results, s.result(v, index[sarifRuleID(v.View, v.Rule)]))
	}
	driver := jsonv.NewObject().Set("name", "depviewer").Set("version", s.Version).Set("informationUri", sarifURL).Set("rules", rules)
	run := jsonv.NewObject().Set("tool", jsonv.NewObject().Set("driver", driver)).Set("results", results)
	if s.Gaps != nil {
		run.Set("invocations", []any{jsonv.NewObject().Set("executionSuccessful", !s.Failed).Set("toolExecutionNotifications", s.Gaps.notifications())})
	}
	return jsonv.NewObject().Set("$schema", sarifSchema).Set("version", "2.1.0").Set("runs", []any{run})
}

// sarifRuleID is the id of a rule in the report, <view>/<rule>. A "/" or "%" in either id is escaped
// as %2F or %25, so that the ids of two rules never collide: GitHub needs them unique.
func sarifRuleID(view, rule string) string {
	esc := strings.NewReplacer("%", "%25", "/", "%2F")
	return esc.Replace(view) + "/" + esc.Replace(rule)
}

// sarifRule describes a rule as describe does: what it asks for, then with its id, kind, options and description.
func sarifRule(viewID string, r *jsonv.Object) *jsonv.Object {
	kind, _ := r.Get("kind").(string)
	full := describeRule(r)
	help := full + "\n\nA rule of view " + viewID + " in the architecture file. depviewer describe prints the file's groups and rules."
	return jsonv.NewObject().Set("id", sarifRuleID(viewID, ruleID(r))).Set("name", cut(ruleID(r), sarifName)).
		Set("shortDescription", sarifText(ruleWords(r, kind))).
		Set("fullDescription", sarifText(full)).
		Set("help", jsonv.NewObject().Set("text", help)).
		Set("defaultConfiguration", jsonv.NewObject().Set("level", severity(r)))
}

func sarifText(s string) *jsonv.Object { return jsonv.NewObject().Set("text", cut(s, sarifMax)) }

// cut is s with at most n characters, the last one an ellipsis when it is cut.
func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func (s *SARIF) result(v *Violation, rule int) *jsonv.Object {
	g := s.Graph
	text := v.Rule + ": " + what(v, g, s.Groups[v.View])
	if v.Members == nil && v.To >= 0 {
		text += " (" + g.Name(v.From) + " -> " + g.Name(v.To) + ")"
	}
	level := v.Severity
	if v.Baselined {
		level = "note" // GitHub shows the 5,000 most severe results: new ones come first
	}
	o := jsonv.NewObject().Set("ruleId", sarifRuleID(v.View, v.Rule)).Set("ruleIndex", rule).Set("level", level).
		Set("message", jsonv.NewObject().Set("text", text))
	if loc := s.location(v); loc != nil {
		o.Set("locations", []any{loc})
	}
	if s.Baseline {
		if v.Baselined {
			o.Set("baselineState", "unchanged").Set("suppressions", []any{jsonv.NewObject().Set("kind", "external").
				Set("status", "accepted").Set("justification", "in the baseline")})
		} else {
			o.Set("baselineState", "new")
		}
	}
	return o.Set("fingerprints", jsonv.NewObject().Set("depviewer/v1", v.Fingerprint)).
		Set("properties", jsonv.NewObject().Set("exact", v.Exact).Set("severity", v.Severity))
}

// location is the file and line the other reports name. GitHub shows a result only with a location
// and a line: a violation without a file, such as an ungrouped external, is at the first line of the
// architecture file, and one without a line at the first line of its file. nil without a fallback.
func (s *SARIF) location(v *Violation) *jsonv.Object {
	p, line := s.Fallback, 1
	if i := reportNode(v, s.Graph); i >= 0 && s.Graph.Path(i) != "" {
		p, line = s.Graph.Path(i), max(reportLine(v, s.Graph), 1)
		if s.Locate != nil {
			p = s.Locate(i)
		}
	}
	if p == "" {
		return nil
	}
	uri := (&url.URL{Path: p}).EscapedPath() // a space is %20, a slash stays
	if first, _, _ := strings.Cut(uri, "/"); strings.Contains(first, ":") {
		uri = strings.ReplaceAll(first, ":", "%3A") + uri[len(first):] // else the folder reads as a URI scheme
	}
	return jsonv.NewObject().Set("physicalLocation", jsonv.NewObject().
		Set("artifactLocation", jsonv.NewObject().Set("uri", uri).Set("uriBaseId", "%SRCROOT%")).
		Set("region", jsonv.NewObject().Set("startLine", line)))
}
