package arch

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// The reports of the former Java core for rulesArchJSON on miniModel, which internal/cli/testdata/check
// holds as model.json and rules.json (spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md).
func javaReport(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../cli/testdata/check/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestReports(t *testing.T) {
	_, g, res, vs := rulesFixture(t)
	groups := map[string][]string{"layers": res.Group}
	text := javaReport(t, "report.txt")
	if got := Text(vs, g, groups); got != text[:strings.Index(text, "gap  ")] {
		t.Errorf("text report:\n%s", got)
	}
	m := parseModelObject(t, miniModel)
	gaps := &Gaps{Limits: []Limit{{"kotlin", kotlinByName}}, VersionsUnknown: true}
	if got := jsonv.Write(JSONReport(m, vs, g, groups, []string{}, 0, gaps)) + "\n"; got != javaReport(t, "report.json") {
		t.Errorf("JSON report:\n%s", got)
	}
	// Baselined violations and resolved fingerprints.
	for _, v := range vs {
		v.Baselined = v.Rule == "layering"
	}
	text = javaReport(t, "report-baselined.txt")
	if got := Text(vs, g, groups); got != text[:strings.Index(text, "resolved  ")] {
		t.Errorf("baselined text report:\n%s", got)
	}
	got := jsonv.Write(JSONReport(m, vs, g, groups, []string{"layers|layering|gone"}, 0, gaps)) + "\n"
	if got != javaReport(t, "report-baselined.json") {
		t.Errorf("baselined JSON report:\n%s", got)
	}
}

func TestEmptyJSONReport(t *testing.T) {
	want := `{"format":1,"model":{"title":null,"generated":null,"analysis":null},"summary":{"error":0,"warning":0,"baselined":0,"resolved":3,"overlaps":2},"gaps":null,"violations":[],"resolved":["a","b","c"]}`
	if got := jsonv.Write(JSONReport(nil, nil, nil, nil, []string{"a", "b", "c"}, 2, nil)); got != want {
		t.Errorf("empty report: %s", got)
	}
}

func TestSummarize(t *testing.T) {
	vs := []*Violation{{Severity: "error"}, {Severity: "warning"}, {Severity: "warning"}, {Severity: "error", Baselined: true},
		{Severity: "warning", Baselined: true}, {Severity: "error"}, {Severity: "error"}}
	if got := Summarize(vs, 4, 5); got != (Summary{Error: 3, Warning: 2, Baselined: 2, Resolved: 4, Overlaps: 5}) {
		t.Errorf("summary: %+v", got)
	}
}

func TestViolationLinesAndCount(t *testing.T) {
	v := &Violation{Refs: []*Ref{{Lines: []int{9, 3}, Count: 2}, {Lines: []int{3, 1}, Count: 3}, {Count: 1}}}
	if got := v.Lines(); !reflect.DeepEqual(got, []int{1, 3, 9}) {
		t.Errorf("lines: %v", got)
	}
	if v.Count() != 6 {
		t.Errorf("count: %d", v.Count())
	}
	if got := (&Violation{}).Lines(); got == nil || len(got) != 0 {
		t.Errorf("no lines: %#v", got)
	}
	if minLine(nil) != 0 || minLine([]int{7, 2, 5}) != 2 || minLine([]int{4}) != 4 {
		t.Error("minLine")
	}
	if joinLines([]int{12, 3, 7}) != "3,7,12" || joinLines(nil) != "" {
		t.Error("joinLines")
	}
}

// TestSorted: by file (none last), line, view, rule and fingerprint.
func TestSorted(t *testing.T) {
	g := NewGraph(parseModelObject(t, miniModel))
	order := 24 // Order.total(), in Order.java at line 25
	ref := func(from int, lines ...int) []*Ref { return []*Ref{{From: from, To: 31, Lines: lines, Count: 1}} }
	vs := []*Violation{
		{View: "a", Rule: "r", From: 36, To: 31, Fingerprint: "1"},                          // external source: no file
		{View: "a", Rule: "r", From: order, To: 31, Refs: ref(order, 30), Fingerprint: "2"}, // Order.java:30
		{View: "a", Rule: "r", From: order, To: 31, Refs: ref(order, 25), Fingerprint: "4"}, // Order.java:25
		{View: "a", Rule: "r", From: order, To: 31, Refs: ref(order, 25), Fingerprint: "3"},
		{View: "a", Rule: "q", From: order, To: 31, Refs: ref(order, 25), Fingerprint: "9"},
		{View: "0", Rule: "z", From: order, To: 31, Refs: ref(order, 25), Fingerprint: "9"},
		{View: "a", Rule: "r", From: 9, To: -1, Fingerprint: "5"},                        // Main.java, file line 1
		{View: "a", Rule: "r", From: 3, To: -1, Fingerprint: "6"},                        // package app: Main.java, its line 0
		{View: "a", Rule: "r", From: 30, To: 31, Refs: ref(30, 1), Fingerprint: "7"},     // OrderService.java
		{View: "a", Rule: "r", Members: []int{}, Refs: nil, Fingerprint: "8"},            // a cycle without references
		{View: "a", Rule: "r", Members: []int{4, 8}, Refs: ref(30, 2), Fingerprint: "0"}, // OrderService.java:2
		{View: "b", Rule: "r", From: 36, To: 31, Fingerprint: "1"},
	}
	var got []string
	for _, v := range Sorted(vs, g) {
		got = append(got, v.View+v.Rule+v.Fingerprint)
	}
	want := []string{"ar6", "ar5", "0z9", "aq9", "ar3", "ar4", "ar2", "ar7", "ar0", "ar1", "ar8", "br1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sorted: %v, want %v", got, want)
	}
}

func TestFirstRef(t *testing.T) {
	g := NewGraph(parseModelObject(t, miniModel))
	noFile := &Ref{From: 36, Lines: []int{1}}
	late := &Ref{From: 24, Lines: []int{40, 30}}
	early := &Ref{From: 24, Lines: []int{20}}
	other := &Ref{From: 30, Lines: []int{1}}
	v := &Violation{Members: []int{4}, Refs: []*Ref{noFile, late, other, early}}
	if r := firstRef(v, g); r != early {
		t.Errorf("first ref: %+v", r)
	}
	if !refBefore(late, noFile, g) || refBefore(noFile, late, g) || refBefore(other, late, g) || refBefore(late, late, g) {
		t.Error("refBefore")
	}
	if reportLine(v, g) != 20 || reportPath(v, g) != "src/main/java/com/example/domain/Order.java" {
		t.Errorf("cycle reported at %s:%d", reportPath(v, g), reportLine(v, g))
	}
}

func TestFirstPath(t *testing.T) {
	g := NewGraph(parseModelObject(t, miniModel))
	cases := map[int]string{
		0:  "src/main/java/com/example/app/Main.java",     // the module: the first file below it
		4:  "src/main/java/com/example/domain/Order.java", // domain: Order, Status and OrderTest
		7:  "src/main/kotlin/com/example/notify/Notifications.kt",
		24: "src/main/java/com/example/domain/Order.java",         // a member: its own file
		33: "src/main/kotlin/com/example/notify/Notifications.kt", // a top-level Kotlin function
		34: "",                                                    // externals have none
	}
	for i, want := range cases {
		if got := FirstPath(g, i); got != want {
			t.Errorf("FirstPath(%d) = %q, want %q", i, got, want)
		}
	}
}

// TestTextReportKinds: the headers of an ungrouped type, member and package, an external target
// and a cycle reference without a file.
func TestTextReportKinds(t *testing.T) {
	g := NewGraph(parseModelObject(t, miniModel))
	group := make([]string, g.N)
	group[24] = "dom"
	vs := []*Violation{
		{View: "v", Rule: "u", Severity: "error", From: 17, To: -1, Fingerprint: "a"},
		{View: "v", Rule: "u", Severity: "warning", From: 22, To: -1, Fingerprint: "b", Baselined: true},
		{View: "v", Rule: "u", Severity: "error", From: 5, To: -1, Fingerprint: "c"},
		{View: "v", Rule: "x", Severity: "error", From: 24, To: 36, Fingerprint: "d",
			Refs: []*Ref{{From: 24, To: 36, Kind: "uses", Lines: []int{3, 2}, Count: 1}, {From: 23, To: 37, Kind: "new"}}},
		{View: "v", Rule: "x", Severity: "error", From: 30, To: 24, Fingerprint: "e"},
		{View: "v", Rule: "c", Severity: "error", Members: []int{6, 8}, Fingerprint: "f",
			Refs: []*Ref{{From: 36, To: 24, Kind: "uses", Lines: []int{4}}, {From: 30, To: 24, Kind: "call", Lines: []int{8, 7}},
				{From: 27, To: 30, Kind: "call"}}},
	}
	want := `src/main/java/com/example/domain/Order.java:2,3  error  x  dom -> (external)
    com.example.domain.Order.total() -> java.util.List (uses)
    com.example.domain.Order.Order(String) -> java.util.ArrayList (new)
src/main/java/com/example/domain/Order.java:5  error  u  type com.example.domain.Order is in no group
src/main/java/com/example/domain/Status.java:4  warning  u  enumconst com.example.domain.Status.NEW is in no group  baselined
src/main/java/com/example/infra/InMemoryOrderRepository.java  error  c  cycle com.example.infra, com.example.service
    java.util.List -> com.example.domain.Order.total() (uses)
    com.example.infra.InMemoryOrderRepository -> com.example.service.PriceCalculator (call)  src/main/java/com/example/infra/InMemoryOrderRepository.java
    com.example.service.PriceCalculator -> com.example.domain.Order.total() (call)  src/main/java/com/example/service/OrderService.java:7,8
src/main/java/com/example/service/OrderService.java  error  x  (ungrouped) -> dom
-  error  u  package com.example.domain.event is in no group
`
	if got := Text(vs, g, map[string][]string{"v": group}); got != want {
		t.Errorf("text report:\n%s\nwant\n%s", got, want)
	}
	if groupLabel(24, g, nil) != "(ungrouped)" || groupLabel(36, g, nil) != "(external)" || groupLabel(24, g, group) != "dom" {
		t.Error("groupLabel")
	}
}

// TestTextReportLines: a file's name can have a line break in it, and its violation still has its own lines only.
func TestTextReportLines(t *testing.T) {
	g := NewGraph(parseModelObject(t, strings.NewReplacer("Order.java", `Order\n::error::x\r.java`, `Order.total()`, `Order.to\ntal()`).Replace(miniModel)))
	vs := []*Violation{{View: "v", Rule: "c", Severity: "error", Members: []int{16, 24}, Fingerprint: "f", Refs: []*Ref{{From: 24, To: 16, Kind: "uses"}}}}
	got := Text(vs, g, map[string][]string{})
	if strings.Count(got, "\n") != 2 || strings.Contains(got, "\r") || !strings.Contains(got, "Order ::error::x .java") {
		t.Errorf("%q", got)
	}
}

func TestOverlapMessage(t *testing.T) {
	direct := Overlap{Key: "P:m:a", Groups: []string{"x", "y", "z"}}
	if got := direct.Message("v"); got != "warning  overlap  P:m:a  selected by x and y and z, goes to x (view v)" {
		t.Errorf("direct: %s", got)
	}
	broken := Overlap{Key: "F:m:a\n.B", Groups: []string{"x", "y"}}
	if got := broken.Message("v"); strings.Contains(got, "\n") {
		t.Errorf("line break: %q", got)
	}
	via := Overlap{Key: "T:m:a.B", Groups: []string{"x", "y"}, Via: "F:m:a/B.java"}
	if got := via.Message("v"); got != "warning  overlap  T:m:a.B  selected by x and by y through F:m:a/B.java, goes to x (view v)" {
		t.Errorf("via: %s", got)
	}
}

func TestModelProblem(t *testing.T) {
	cases := map[string]string{
		`{"nodes":[{"n":"m","k":"module"},{"n":"p","k":"package","p":0}],"edges":[[1,0,0],[0,1,2,3],[0,1,2,3,[4,5]],[0,0,0,1,"x"]]}`: "",
		`{"nodes":[{"n":"m","k":"module"},{"n":"f","k":"file","p":0,"path":""}],"edges":[]}`:                                         `node 1 is a file with a "path" that is not a non-empty string`,
		`{"nodes":[{"n":"m","k":"module"},{"n":"f","k":"file","p":0,"path":5}],"edges":[]}`:                                          `node 1 is a file with a "path" that is not a non-empty string`,
		`{"nodes":[{"n":"m","k":"module"},{"n":"f","k":"file","p":0,"path":"a"},{"n":"c","k":"class","p":1,"path":5}],"edges":[]}`:   "",
		`{"nodes":[{"n":"m","k":"module"},{"n":"c","k":"class","p":0,"q":5}],"edges":[]}`:                                            `node 1 has a "q" that is not a string`,
		`{"nodes":[{"n":"m","k":"module","q":"m"}],"edges":[],"edgeKinds":["uses",1]}`:                                               `"edgeKinds" must be an array of strings`,
		`{"nodes":[{"n":"m","k":"module"}],"edges":[],"edgeKinds":["uses","call","uses"]}`:                                           `"edgeKinds" names "uses" twice`,
		`{"nodes":[{"n":"m","k":"module"}],"edges":[],"edgeKinds":5}`:                                                                "",
		`[]`:                                             "expected a JSON object",
		`{"nodes":{},"edges":[]}`:                        `"nodes" and "edges" must be arrays`,
		`{"nodes":[]}`:                                   `"nodes" and "edges" must be arrays`,
		`{"nodes":[1],"edges":[]}`:                       "node 0 is not an object",
		`{"nodes":[{"k":"module"}],"edges":[]}`:          `node 0 needs "n" and "k"`,
		`{"nodes":[{"n":"m","k":1}],"edges":[]}`:         `node 0 needs "n" and "k"`,
		`{"nodes":[{"n":"m","k":"m","p":0}],"edges":[]}`: "node 0 has no earlier parent 0",
		`{"nodes":[{"n":"m","k":"m"},{"n":"m","k":"m","p":-1}],"edges":[]}`:  "node 1 has no earlier parent -1",
		`{"nodes":[{"n":"m","k":"m"},{"n":"m","k":"m","p":0.5}],"edges":[]}`: "node 1 has no earlier parent 0.5",
		`{"nodes":[{"n":"m","k":"m"},{"n":"m","k":"m","p":"0"}],"edges":[]}`: `node 1 has no earlier parent 0`,
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0]]}`:                      "edge 0 is not [from, to, kind, ...]",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0,0],{}]}`:                 "edge 1 is not [from, to, kind, ...]",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0,-1]]}`:                   "edge 0 has a bad number",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0,0,1.5]]}`:                "edge 0 has a bad number",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0,"0"]]}`:                  "edge 0 has a bad number",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,1,0]]}`:                    "edge 0 names a node that does not exist",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[1,0,0]]}`:                    "edge 0 names a node that does not exist",
		`{"nodes":[{"n":"m","k":"m"}],"edges":[[0,0,0,1,[1,"2"]]]}`:          "edge 0 has a bad line",
	}
	for model, want := range cases {
		v, err := jsonv.Parse(model)
		if err != nil {
			t.Fatal(err)
		}
		if got := ModelProblem(v); got != want {
			t.Errorf("%s: %q, want %q", model, got, want)
		}
	}
}
