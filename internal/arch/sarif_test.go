package arch

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// sarifOf writes the SARIF report of the mini model's violations and parses it back.
func sarifOf(t *testing.T, s *SARIF, vs []*Violation) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(jsonv.Write(s.Report(vs))), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func sarifRun(t *testing.T, report map[string]any) map[string]any {
	t.Helper()
	runs, _ := report["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("runs: %v", report["runs"])
	}
	return runs[0].(map[string]any)
}

func sarifResults(t *testing.T, report map[string]any) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, r := range sarifRun(t, report)["results"].([]any) {
		out = append(out, r.(map[string]any))
	}
	return out
}

// at is a result's file and line: "uri:line", "uri" without a region, "" without a location.
func at(r map[string]any) string {
	ls, _ := r["locations"].([]any)
	if len(ls) == 0 {
		return ""
	}
	p := ls[0].(map[string]any)["physicalLocation"].(map[string]any)
	loc := p["artifactLocation"].(map[string]any)
	s := loc["uri"].(string)
	if loc["uriBaseId"] != "%SRCROOT%" {
		s += " (no %SRCROOT%)"
	}
	if reg, ok := p["region"].(map[string]any); ok {
		s += ":" + jsonv.Show(int(reg["startLine"].(float64)))
	}
	return s
}

// TestSARIF: one result per violation at its file and line, and a rule for each rule of the views
// checked, with the fields GitHub code scanning requires (spec FR-049).
func TestSARIF(t *testing.T) {
	a, g, res, vs := rulesFixture(t)
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "v9.8.7",
		Locate: func(i int) string { return "mod/" + g.Path(i) }}
	report := sarifOf(t, s, vs)
	if report["version"] != "2.1.0" || report["$schema"] != "https://json.schemastore.org/sarif-2.1.0.json" {
		t.Errorf("version and schema: %v %v", report["version"], report["$schema"])
	}
	rules := sarifRules(t, sarifRun(t, report)["tool"].(map[string]any)["driver"].(map[string]any))
	sarifResultsOf(t, sarifResults(t, report), rules, vs)
}

// sarifRules checks the driver and its rules and returns the rules.
func sarifRules(t *testing.T, driver map[string]any) []any {
	t.Helper()
	if driver["name"] != "depviewer" || driver["version"] != "v9.8.7" || driver["informationUri"] != "https://github.com/flbaue/depviewer" {
		t.Errorf("driver: %v", driver)
	}
	var ids []string
	for _, r := range driver["rules"].([]any) {
		rule := r.(map[string]any)
		ids = append(ids, rule["id"].(string))
		for _, f := range []string{"shortDescription", "fullDescription", "help"} {
			if text, _ := rule[f].(map[string]any)["text"].(string); text == "" {
				t.Errorf("rule %s: no %s", rule["id"], f)
			}
		}
		if rule["defaultConfiguration"].(map[string]any)["level"] != "error" {
			t.Errorf("rule %s: level %v", rule["id"], rule["defaultConfiguration"])
		}
	}
	if want := []string{"layers/layering", "layers/no-pkg-cycles", "layers/all-grouped"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("rule ids %v, want %v", ids, want)
	}
	rules := driver["rules"].([]any)
	if got := rules[0].(map[string]any)["fullDescription"].(map[string]any)["text"]; got != "layering (layers): svc > dom, no layer may depend on a layer above it" {
		t.Errorf("layering described as %q", got)
	}
	return rules
}

// sarifResultsOf checks the results of the mini model's violations.
func sarifResultsOf(t *testing.T, results []map[string]any, rules []any, vs []*Violation) {
	t.Helper()
	if len(results) != len(vs) {
		t.Fatalf("%d results for %d violations", len(results), len(vs))
	}
	var got []string
	for i, r := range results {
		id := r["ruleId"].(string)
		if rules[int(r["ruleIndex"].(float64))].(map[string]any)["id"] != id {
			t.Errorf("result %d: ruleIndex %v does not point at %s", i, r["ruleIndex"], id)
		}
		if r["level"] != "error" || r["baselineState"] != nil || r["suppressions"] != nil {
			t.Errorf("result %d: level %v, baselineState %v, suppressions %v", i, r["level"], r["baselineState"], r["suppressions"])
		}
		got = append(got, at(r)+"  "+id+"  "+r["message"].(map[string]any)["text"].(string))
	}
	want := []string{
		"mod/src/main/java/com/example/app/Main.java:1  layers/all-grouped  all-grouped: package com.example.app is in no group",
		"mod/src/main/java/com/example/domain/Order.java:25  layers/layering  layering: dom -> svc (com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double))",
		"mod/src/main/java/com/example/domain/Order.java:25  layers/no-pkg-cycles  no-pkg-cycles: cycle com.example.domain, com.example.service",
		"mod/src/main/java/com/example/infra/InMemoryOrderRepository.java:1  layers/all-grouped  all-grouped: package com.example.infra is in no group",
		"mod/src/main/kotlin/com/example/notify/Notifications.kt:1  layers/all-grouped  all-grouped: package com.example.notify is in no group",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("results:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	sarifLayering(t, results[1], vs)
}

// sarifLayering checks the fingerprint and exact of the layering result.
func sarifLayering(t *testing.T, r map[string]any, vs []*Violation) {
	t.Helper()
	for _, v := range vs {
		if v.Rule == "layering" && r["fingerprints"].(map[string]any)["depviewer/v1"] != v.Fingerprint {
			t.Errorf("fingerprint %v, want %s", r["fingerprints"], v.Fingerprint)
		}
	}
	if r["properties"].(map[string]any)["exact"] != true {
		t.Errorf("exact: %v", r["properties"])
	}
}

// TestSARIFBaseline: with a baseline, each result says whether it is new; a baselined one also
// carries a suppression.
func TestSARIFBaseline(t *testing.T) {
	a, g, res, vs := rulesFixture(t)
	for _, v := range vs {
		v.Baselined = v.Rule == "layering"
	}
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "dev", Baseline: true}
	for _, r := range sarifResults(t, sarifOf(t, s, vs)) {
		layering := r["ruleId"] == "layers/layering"
		state := map[bool]string{true: "unchanged", false: "new"}[layering]
		level := map[bool]string{true: "note", false: "error"}[layering]
		if r["baselineState"] != state || (r["suppressions"] != nil) != layering || r["level"] != level ||
			r["properties"].(map[string]any)["severity"] != "error" {
			t.Errorf("%v: baselineState %v, suppressions %v, level %v, properties %v", r["ruleId"], r["baselineState"],
				r["suppressions"], r["level"], r["properties"])
		}
		if layering && at(r) != "src/main/java/com/example/domain/Order.java:25" {
			t.Errorf("without Locate, the model's path: %s", at(r))
		}
	}
}

// TestSARIFNoLocation: a violation without a file is at the first line of the architecture file, and
// has no location without one; a warning rule gives warning results; an empty report still lists the
// rules.
func TestSARIFNoLocation(t *testing.T) {
	a, g, res, vs := rulesFixture(t)
	view := a.Views[0]
	for _, r := range view.Get("rules").([]any) {
		r.(*jsonv.Object).Set("severity", "warning")
	}
	for _, v := range vs {
		v.Severity = "warning"
	}
	cycle := &Violation{View: "layers", Rule: "no-pkg-cycles", Kind: "no-cycles", Severity: "warning", From: -1, To: -1,
		Members: []int{4, 8}, Fingerprint: "f"}
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "dev"}
	results := sarifResults(t, sarifOf(t, s, append(vs, cycle)))
	last := results[len(results)-1]
	if last["ruleId"] != "layers/no-pkg-cycles" || last["locations"] != nil || last["level"] != "warning" {
		t.Errorf("a cycle without references: %v", last)
	}
	s.Fallback = "arch dir/architecture.json"
	results = sarifResults(t, sarifOf(t, s, []*Violation{cycle}))
	if got := at(results[0]); got != "arch%20dir/architecture.json:1" {
		t.Errorf("a cycle without references, with the architecture file: %s", got)
	}
	empty := sarifRun(t, sarifOf(t, s, nil))
	if rs := empty["results"].([]any); len(rs) != 0 {
		t.Errorf("results without violations: %v", rs)
	}
	rules := empty["tool"].(map[string]any)["driver"].(map[string]any)["rules"].([]any)
	if len(rules) != 3 || rules[0].(map[string]any)["defaultConfiguration"].(map[string]any)["level"] != "warning" {
		t.Errorf("rules of an empty report: %v", rules)
	}
}

// TestSARIFLongDescription: GitHub takes at most 1024 characters for a rule's descriptions; a
// description of exactly 1024 stays as it is.
func TestSARIFLongDescription(t *testing.T) {
	a, g, res, _ := rulesFixture(t)
	rule := a.Views[0].Get("rules").([]any)[0].(*jsonv.Object)
	head := describeRule(rule) + ". "
	rule.Set("description", strings.Repeat("ä", sarifMax-len([]rune(head))))
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "dev"}
	r := sarifRun(t, sarifOf(t, s, nil))["tool"].(map[string]any)["driver"].(map[string]any)["rules"].([]any)[0].(map[string]any)
	if text := r["fullDescription"].(map[string]any)["text"].(string); text != describeRule(rule) || len([]rune(text)) != sarifMax {
		t.Errorf("a description of %d characters: %d, ends %q", sarifMax, len([]rune(text)), text[len(text)-8:])
	}
}

func TestSARIFTooLongDescription(t *testing.T) {
	a, g, res, _ := rulesFixture(t)
	rule := a.Views[0].Get("rules").([]any)[0].(*jsonv.Object)
	rule.Set("description", strings.Repeat("ä", 2000))
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "dev"}
	r := sarifRun(t, sarifOf(t, s, nil))["tool"].(map[string]any)["driver"].(map[string]any)["rules"].([]any)[0].(map[string]any)
	for _, f := range []string{"shortDescription", "fullDescription"} {
		if text := r[f].(map[string]any)["text"].(string); len([]rune(text)) > 1024 || !strings.HasPrefix(text, "svc > dom") && f == "shortDescription" {
			t.Errorf("%s: %d characters: %.40s", f, len([]rune(text)), text)
		}
	}
}

// TestSARIFRuleIDs: a "/" or "%" in a view's or a rule's id is escaped, so that view a/b with rule c
// and view a with rule b/c get two ids, and each result points at its own rule.
func TestSARIFRuleIDs(t *testing.T) {
	_, g, _, _ := rulesFixture(t)
	var views []*jsonv.Object
	for _, text := range []string{`{"id": "a/b", "rules": [{"id": "c", "kind": "no-ungrouped"}]}`,
		`{"id": "a", "rules": [{"id": "b/c", "kind": "no-ungrouped", "severity": "warning"}, {"id": "d%", "kind": "no-ungrouped"}]}`} {
		v, err := jsonv.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		views = append(views, v.(*jsonv.Object))
	}
	vs := []*Violation{{View: "a/b", Rule: "c", Severity: "error", From: 3, To: -1}, {View: "a", Rule: "b/c", Severity: "warning", From: 7, To: -1}}
	run := sarifRun(t, sarifOf(t, &SARIF{Views: views, Graph: g, Version: "dev"}, vs))
	var ids []string
	for _, r := range run["tool"].(map[string]any)["driver"].(map[string]any)["rules"].([]any) {
		ids = append(ids, r.(map[string]any)["id"].(string))
	}
	if want := []string{"a%2Fb/c", "a/b%2Fc", "a/d%25"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("rule ids %v, want %v", ids, want)
	}
	for _, r := range run["results"].([]any) {
		res := r.(map[string]any)
		if ids[int(res["ruleIndex"].(float64))] != res["ruleId"] {
			t.Errorf("result %v points at rule %v", res["ruleId"], ids[int(res["ruleIndex"].(float64))])
		}
	}
}

// TestSARIFPathAndName: a ":" in a path's first folder is escaped, as it would read as a URI scheme,
// and a rule's name has at most 255 characters, as GitHub takes.
func TestSARIFPathAndName(t *testing.T) {
	a, g, res, vs := rulesFixture(t)
	a.Views[0].Get("rules").([]any)[0].(*jsonv.Object).Set("id", strings.Repeat("r", 300))
	s := &SARIF{Views: a.Views, Graph: g, Groups: map[string][]string{"layers": res.Group}, Version: "dev",
		Locate: func(i int) string { return "c:legacy/x:y/" + g.Path(i) }}
	run := sarifRun(t, sarifOf(t, s, vs))
	if got := at(run["results"].([]any)[1].(map[string]any)); got != "c%3Alegacy/x:y/src/main/java/com/example/domain/Order.java:25" {
		t.Errorf("a colon in the first folder: %s", got)
	}
	name := run["tool"].(map[string]any)["driver"].(map[string]any)["rules"].([]any)[0].(map[string]any)["name"].(string)
	if n := len([]rune(name)); n != 255 || !strings.HasSuffix(name, "…") {
		t.Errorf("a name of 300 characters: %d, %q", n, name[len(name)-6:])
	}
}
