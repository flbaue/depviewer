package arch

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// listedFiles marks the file nodes with one of the paths.
func listedFiles(g *Graph, paths ...string) []bool {
	l := make([]bool, g.N)
	for i := 0; i < g.N; i++ {
		for _, p := range paths {
			if g.Kind[i] == "file" && g.Path(i) == p {
				l[i] = true
			}
		}
	}
	return l
}

// TestTouches: a violation is kept when its source is in a listed file: the source element of a rule
// between groups, any reference of a cycle, an ungrouped element or a file below it (spec FR-050).
func TestTouches(t *testing.T) {
	_, g, _, vs := rulesFixture(t)
	kept := func(paths ...string) string {
		var out []string
		for _, v := range vs {
			if Touches(v, g, listedFiles(g, paths...)) {
				out = append(out, v.Rule+" "+jsonvShowFrom(g, v))
			}
		}
		sort.Strings(out)
		return strings.Join(out, ", ")
	}
	cases := []struct {
		paths []string
		want  string
	}{
		{[]string{"src/main/java/com/example/domain/Order.java"}, "layering com.example.domain.Order.total(), no-pkg-cycles -"},
		{[]string{"src/main/java/com/example/service/OrderService.java"}, "no-pkg-cycles -"},
		{[]string{"src/main/java/com/example/app/Main.java"}, "all-grouped com.example.app"},
		{[]string{"src/main/kotlin/com/example/notify/Notifications.kt", "src/main/java/com/example/app/Main.java"}, "all-grouped com.example.app, all-grouped com.example.notify"},
		{nil, ""},
		{[]string{"src/main/java/com/example/Nope.java"}, ""},
	}
	for _, c := range cases {
		if got := kept(c.paths...); got != c.want {
			t.Errorf("listed %v: kept %q, want %q", c.paths, got, c.want)
		}
	}
}

func jsonvShowFrom(g *Graph, v *Violation) string {
	if v.From < 0 {
		return "-"
	}
	return g.Name(v.From)
}

// TestTouchesMovesTheCycle: a cycle kept for a listed file is reported at its first reference in a
// listed file, in the text and in the order of the reports; without a listed reference as before.
func TestTouchesMovesTheCycle(t *testing.T) {
	_, g, _, vs := rulesFixture(t)
	var cycle *Violation
	for _, v := range vs {
		if v.Rule == "no-pkg-cycles" {
			cycle = v
		}
	}
	before := Text([]*Violation{cycle}, g, nil)
	if !strings.HasPrefix(before, "src/main/java/com/example/domain/Order.java:25  error  no-pkg-cycles") {
		t.Fatalf("the cycle before: %s", before)
	}
	Touches(cycle, g, listedFiles(g, "src/main/java/com/example/service/OrderService.java"))
	moved := Text([]*Violation{cycle}, g, nil)
	if !strings.HasPrefix(moved, "src/main/java/com/example/service/OrderService.java:12  error  no-pkg-cycles") {
		t.Errorf("the cycle for OrderService.java: %s", moved)
	}
	if strings.TrimPrefix(moved, moved[:strings.Index(moved, "\n")]) != strings.TrimPrefix(before, before[:strings.Index(before, "\n")]) {
		t.Errorf("the references changed:\n%s\nwant\n%s", moved, before)
	}
	Touches(cycle, g, listedFiles(g, "src/main/java/com/example/app/Main.java"))
	if got := Text([]*Violation{cycle}, g, nil); got != before {
		t.Errorf("a later call without a listed reference:\n%s", got)
	}
	sorted := Sorted(vs, g)
	Touches(cycle, g, listedFiles(g, "src/main/java/com/example/service/OrderService.java"))
	var order []string
	for _, v := range Sorted(vs, g) {
		order = append(order, v.Rule)
	}
	if want := []string{"all-grouped", "layering", "all-grouped", "no-pkg-cycles", "all-grouped"}; !reflect.DeepEqual(order, want) || len(sorted) != len(vs) {
		t.Errorf("order with the moved cycle: %v, want %v", order, want)
	}
}

// TestTouchesUngrouped: an ungrouped package is kept for a listed file below it only when the rule
// checks that file (test code only with "tests": true), and then reported at that file.
func TestTouchesUngrouped(t *testing.T) {
	_, g, _, vs := rulesFixture(t)
	var notify *Violation
	for _, v := range vs {
		if v.Rule == "all-grouped" && g.Name(v.From) == "com.example.notify" {
			notify = v
		}
	}
	test := "src/test/kotlin/com/example/notify/FormatTest.kt"
	if Touches(notify, g, listedFiles(g, test)) {
		t.Error("a test file kept the ungrouped package for a rule without tests")
	}
	notify.tests = true
	if !Touches(notify, g, listedFiles(g, test)) || reportPath(notify, g) != test {
		t.Errorf("with tests: not kept, or at %s", reportPath(notify, g))
	}
	if !Touches(notify, g, listedFiles(g, "src/main/kotlin/com/example/notify/Notifications.kt", test)) ||
		reportPath(notify, g) != "src/main/kotlin/com/example/notify/Notifications.kt" {
		t.Errorf("two listed files: at %s, want the first by path", reportPath(notify, g))
	}
}
