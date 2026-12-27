package arch

import (
	"fmt"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

const compareBase = `{"version": 1, "exclude": ["gen/**"], "x-root": 1, "current": "v", "views": [{"id": "v", "name": "V", "x-view": 1,
	"groups": [{"id": "a", "name": "A", "match": ["package:a"]}, {"id": "b", "name": "B", "parent": "a"}, {"id": "c", "name": "C"}],
	"assign": {"P:m:x": "a", "P:m:y": "b"},
	"rules": [{"id": "r", "kind": "forbid", "from": "a", "to": "b"}, {"id": "s", "kind": "no-cycles", "level": "file"}]}, {"id": "w", "name": "W"}]}`

func object(t *testing.T, text string) *jsonv.Object {
	t.Helper()
	v, err := jsonv.Parse(text)
	if err != nil {
		t.Fatalf("%v in %s", err, text)
	}
	return v.(*jsonv.Object)
}

// based is compareBase after replacements, given as pairs.
func based(t *testing.T, pairs ...string) *jsonv.Object {
	t.Helper()
	s := compareBase
	for i := 0; i < len(pairs); i += 2 {
		if !strings.Contains(s, pairs[i]) {
			t.Fatalf("no %s", pairs[i])
		}
		s = strings.Replace(s, pairs[i], pairs[i+1], 1)
	}
	return object(t, s)
}

// listed is one line per change: what happened to what, and the fields.
func listed(cs []*Change) string {
	var lines []string
	for _, c := range cs {
		l := c.What + " " + c.Kind + " " + c.Name
		if c.Both {
			l += " (both)"
		}
		for _, d := range c.Details {
			l += fmt.Sprintf("; %s: %v > %v", d.What, d.Was, d.File)
			if c.Both {
				l += fmt.Sprintf(" | %v", d.Draft)
			}
		}
		lines = append(lines, strings.ReplaceAll(l, "\n", ","))
	}
	return strings.Join(lines, "\n")
}

func picks(n int, take bool) []bool {
	l := make([]bool, n)
	for i := range l {
		l[i] = take
	}
	return l
}

func sameValue(t *testing.T, what string, got, want *jsonv.Object) {
	t.Helper()
	if valueKey(got) != valueKey(want) {
		t.Errorf("%s:\n%s, want\n%s", what, jsonv.Write(got), jsonv.Write(want))
	}
}

const (
	groupA = `{"id": "a", "name": "A", "match": ["package:a"]}`
	groupB = `{"id": "b", "name": "B", "parent": "a"}`
	groupC = `{"id": "c", "name": "C"}`
	ruleR  = `{"id": "r", "kind": "forbid", "from": "a", "to": "b"}`
	ruleS  = `{"id": "s", "kind": "no-cycles", "level": "file"}`
	viewW  = `, {"id": "w", "name": "W"}`
)

// TestCompareLists: one entry per view, group, rule and other field, with what changed in it. Taking all of them
// gives the file, rejecting all of them the draft (FR-153).
func TestCompareLists(t *testing.T) {
	for _, c := range []struct {
		change []string
		want   string
	}{
		{nil, ""},
		{[]string{`["gen/**"]`, `["gen/**", "out/**"]`}, "changed field exclude; value: gen/** > gen/**,out/**"},
		{[]string{`"x-root": 1, `, ``}, "deleted field x-root; value: 1 > <nil>"},
		{[]string{`"x-root": 1`, `"x-root": null`}, "changed field x-root; value: 1 > null"},
		{[]string{`"version": 1`, `"version": 1, "x-new": {"k": true}`}, `added field x-new; value: <nil> > {"k":true}`},
		{[]string{`"name": "V", "x-view": 1`, `"name": "U"`}, "changed view U; name: V > U; x-view: 1 > <nil>"},
		{[]string{viewW, ``}, "deleted view W; name: W > <nil>"},
		{[]string{viewW, viewW + `, {"id": "n", "name": "N", "groups": [{"id": "g", "name": "G"}, {"id": "h"}], "rules": [{"id": "q", "kind": "no-cycles", "level": "type"}]}`},
			"added view N; name: <nil> > N; groups: <nil> > G,h; rules: <nil> > q"},
		{[]string{`"match": ["package:a"]`, `"match": ["package:a", "!type:X"]`}, "changed group A; patterns: package:a > package:a,!type:X"},
		{[]string{`"parent": "a"`, `"parent": "c", "color": "#fff"`}, "changed group B; parent: A > C; colour: <nil> > #fff"},
		{[]string{groupC, groupC + `, {"id": "d", "name": "D"}`, `"P:m:x": "a"`, `"P:m:x": "d"`}, "added group D; name: <nil> > D; assignment P:m:x: A > D"},
		{[]string{`"P:m:y": "b"`, `"P:m:y": "c"`}, "changed group C; assignment P:m:y: B > C"},
		{[]string{`, "P:m:y": "b"`, ``}, "changed group B; assignment P:m:y: B > <nil>"},
		{[]string{`"P:m:y": "b"`, `"P:m:y": ""`}, "changed group B; assignment P:m:y: B > not in a group"},
		{[]string{`"P:m:y": "b"`, `"P:m:y": "b", "P:m:z": ""`}, "changed view V; assignment P:m:z: <nil> > not in a group"},
		{[]string{ruleR, `{"id": "r", "kind": "forbid", "from": ["a", "c"], "to": "ext:java.**", "severity": "warning"}`},
			"changed rule r; from: A > A,C; to: B > ext:java.**; severity: <nil> > warning"},
		{[]string{ruleR + ", ", ""}, "deleted rule r; kind: forbid > <nil>; from: A > <nil>; to: B > <nil>"},
		{[]string{ruleS, ruleS + `, {"id": "n", "kind": "layers", "order": ["b", "a"]}`}, "added rule n; kind: <nil> > layers; order: <nil> > B,A"},
		{[]string{groupA + ", " + groupB, groupB + ", " + groupA}, "changed view V; order of the groups: A,B,C > B,A,C"},
		{[]string{ruleR + ", " + ruleS, ruleS + ", " + ruleR}, "changed view V; order of the rules: r,s > s,r"},
		{[]string{groupA, `{"id": "n", "name": "N"}, ` + groupA, groupC, groupC + `, {"id": "o", "name": "O"}`}, "added group N; name: <nil> > N\nadded group O; name: <nil> > O"},
		{[]string{", " + groupC, "", `"parent": "a"`, `"parent": "a", "name": "BB"`}, "changed group BB; name: B > BB\ndeleted group C; name: C > <nil>"},
	} {
		base, theirs := based(t), based(t, c.change...)
		cs := Compare(base, base, theirs)
		if got := listed(cs.Changes); got != c.want {
			t.Errorf("%v:\n%s, want\n%s", c.change, got, c.want)
		}
		n := len(cs.Changes)
		sameValue(t, c.want+" taken", Compare(base, base, theirs).Merge(picks(n, true)), theirs)
		sameValue(t, c.want+" rejected", Compare(base, base, theirs).Merge(picks(n, false)), base)
		if got := Compare(base, theirs, theirs).Changes; len(got) != 0 {
			t.Errorf("the draft has %s already: %s", c.want, listed(got))
		}
		if got := Compare(base, theirs, base).Changes; len(got) != 0 {
			t.Errorf("only the draft has %s: %s", c.want, listed(got))
		}
	}
}

// TestCompareOrderOfViews: the order of the views is an entry too (FR-153).
func TestCompareOrderOfViews(t *testing.T) {
	base, theirs := object(t, `{"views": [{"id": "v"}, {"id": "w", "name": "W"}]}`), object(t, `{"views": [{"id": "w", "name": "W"}, {"id": "v"}]}`)
	c := Compare(base, base, theirs)
	if got := listed(c.Changes); got != "changed field order of the views; value: v,W > W,v" {
		t.Error(got)
	}
	sameValue(t, "taken", c.Merge([]bool{true}), theirs)
}

// TestCompareKeepsBoth: the changes of both sides end up in the result when they are in different entries (FR-153).
func TestCompareKeepsBoth(t *testing.T) {
	mine := based(t, groupC, groupC+`, {"id": "mine", "name": "Mine"}`, `"P:m:y": "b"`, `"P:m:y": "mine"`, `"name": "W"`, `"name": "My W"`)
	theirs := based(t, ruleS, ruleS+`, {"id": "n", "kind": "no-ungrouped"}`, groupC, groupC+`, {"id": "new", "name": "New"}`, `["gen/**"]`, `["out/**"]`)
	c := Compare(based(t), mine, theirs)
	if got := listed(c.Changes); strings.Contains(got, "both") || len(c.Changes) != 3 {
		t.Fatal(got)
	}
	want := based(t, groupC, groupC+`, {"id": "new", "name": "New"}, {"id": "mine", "name": "Mine"}`, `"P:m:y": "b"`, `"P:m:y": "mine"`, `"name": "W"`, `"name": "My W"`,
		ruleS, ruleS+`, {"id": "n", "kind": "no-ungrouped"}`, `["gen/**"]`, `["out/**"]`)
	sameValue(t, "both", c.Merge(picks(3, true)), want)
}

// TestCompareBoth: where both changed an entry, it has both versions, and the one the user picks counts as a whole (FR-153).
func TestCompareBoth(t *testing.T) {
	for _, c := range []struct {
		mine, theirs, taken []string // taken: the result with the file's version
		want                string
	}{
		{[]string{`["gen/**"]`, `["mine/**"]`}, []string{`["gen/**"]`, `["theirs/**"]`}, nil, "changed field exclude (both); value: gen/** > theirs/** | mine/**"},
		{[]string{`"name": "A"`, `"name": "Mine"`}, []string{`"match": ["package:a"]`, `"match": ["package:t"]`}, nil,
			"changed group A (both); name: A > A | Mine; patterns: package:a > package:t | package:a"},
		{[]string{`"P:m:x": "a"`, `"P:m:x": "a", "P:m:z": "a"`}, []string{`"name": "A"`, `"name": "T"`}, nil,
			"changed group T (both); name: A > T | A; assignment P:m:z: <nil> > <nil> | A"},
		{[]string{", " + groupC, ""}, []string{groupC, `{"id": "c", "name": "T"}`}, nil, "changed group T (both); name: C > T | <nil>"},
		{[]string{groupC, `{"id": "c", "name": "Mine"}`}, []string{", " + groupC, ""}, nil, "deleted group C (both); name: C > <nil> | Mine"},
		{[]string{`"P:m:y": "b"`, `"P:m:y": "c"`}, []string{`"P:m:y": "b"`, `"P:m:y": "a"`}, nil, "changed group A (both); assignment P:m:y: B > A | C"},
		{[]string{`"name": "V"`, `"name": "Mine"`}, []string{groupA + ", " + groupB, groupB + ", " + groupA}, nil,
			"changed view V (both); name: V > V | Mine; order of the groups: A,B,C > B,A,C | A,B,C"},
		{[]string{groupC, `{"id": "c", "name": "Mine"}`}, []string{`{"id": "v", "name": "V"`, `{"id": "u", "name": "U"`}, nil, "added view U"},
		{[]string{`"level": "file"`, `"level": "type"`}, []string{ruleS, `{"id": "s", "kind": "no-ungrouped"}`}, nil,
			"changed rule s (both); kind: no-cycles > no-ungrouped | no-cycles; level: file > <nil> | type"},
	} {
		mine, theirs := based(t, c.mine...), based(t, c.theirs...)
		cs := Compare(based(t), mine, theirs)
		got := listed(cs.Changes)
		if !strings.HasPrefix(got, c.want) {
			t.Errorf("%s, want\n%s", got, c.want)
		}
		n := len(cs.Changes)
		sameValue(t, c.want+" mine", cs.Merge(picks(n, false)), mine)
		sameValue(t, c.want+" theirs", Compare(based(t), mine, theirs).Merge(picks(n, true)), theirs)
	}
}

// TestCompareWithoutTheGroup: when a group goes, nothing in the result still stands in it (FR-153).
func TestCompareWithoutTheGroup(t *testing.T) {
	base := based(t, ruleR+", ", "")
	theirs := based(t, ruleR+", ", "", groupA+", ", "", `"parent": "a"`, `"parent": "c"`, `"P:m:x": "a"`, `"P:m:x": "c"`)
	c := Compare(base, base, theirs)
	if got := listed(c.Changes); !strings.HasSuffix(got, "deleted group A; name: A > <nil>; patterns: package:a > <nil>") || len(c.Changes) != 3 {
		t.Fatal(got)
	}
	sameValue(t, "only the deletion", c.Merge([]bool{false, false, true}), based(t, ruleR+", ", "", groupA+", ", "", `, "parent": "a"`, "", `"P:m:x": "a", `, ""))
	dangling := based(t, `"P:m:x": "a"`, `"P:m:x": "gone"`, `"parent": "a"`, `"parent": "gone"`) // written by hand
	sameValue(t, "what led nowhere before", Compare(dangling, dangling, based(t, `"P:m:x": "a"`, `"P:m:x": "gone"`, `"parent": "a"`, `"parent": "gone"`, ruleS, `{"id": "s", "kind": "no-ungrouped"}`)).Merge([]bool{true}),
		based(t, `"P:m:x": "a"`, `"P:m:x": "gone"`, `"parent": "a"`, `"parent": "gone"`, ruleS, `{"id": "s", "kind": "no-ungrouped"}`))
}

// TestCompareKeptDeletion: a group the draft deleted stays away, also for an element the file still has in it (FR-153).
func TestCompareKeptDeletion(t *testing.T) {
	mine := based(t, ruleR+", ", "", groupB+", ", "", `"P:m:y": "b"`, `"P:m:y": "c"`)
	c := Compare(based(t), mine, based(t, `"name": "B"`, `"name": "T"`, groupC, `{"id": "c", "name": "T"}`))
	if len(c.Changes) != 2 {
		t.Fatal(listed(c.Changes))
	}
	sameValue(t, "without B", c.Merge([]bool{false, true}), based(t, ruleR+", ", "", groupB+", ", "", `, "P:m:y": "b"`, "", groupC, `{"id": "c", "name": "T"}`))
}

// TestCompareSameName: entries that look the same have ids of their own, and their names say which is which (FR-153).
func TestCompareSameName(t *testing.T) {
	view := func(id, color string) string {
		return `{"id": "` + id + `", "name": "V", "groups": [{"name": "without an id"}, {"id": "p", "name": "P"}, {"id": "q", "name": "Q"}, {"id": "1", "name": "api", "parent": "p"` + color + `}, {"id": "2", "name": "api", "parent": "q"` + color + `}, {"id": "3", "name": "api"` + color + `}]}`
	}
	file := func(color string) *jsonv.Object {
		return object(t, `{"views": [`+view("v", color)+`, `+view("w", color)+`]}`)
	}
	ids, names := map[string]bool{}, map[string]bool{}
	for _, c := range Compare(file(""), file(""), file(`, "color": "#f00"`)).Changes {
		ids[c.ID], names[c.View+": "+c.Name] = true, true
	}
	if len(ids) != 6 || len(names) != 6 || !names["V (id v): api (in P, id 1)"] || !names["V (id w): api (id 3)"] {
		t.Errorf("%v %v", ids, names)
	}
}

// TestCompareShowsValues: a list of objects is not cut to their names where that hides what changed (FR-153).
func TestCompareShowsValues(t *testing.T) {
	file := func(meta string) *jsonv.Object { return object(t, `{"metadata": `+meta+`}`) }
	for _, x := range [][3]string{
		{`[{"enabled": false}]`, `[{"enabled": true}]`, `changed field metadata; value: {"enabled":false} > {"enabled":true}`},
		{`[{"id": "a", "n": 1}, {"id": "b"}]`, `[{"id": "a", "n": 2}, {"id": "c"}]`, `changed field metadata; value: {"id":"a","n":1},{"id":"b"} > {"id":"a","n":2},{"id":"c"}`},
		{`[1]`, `["1"]`, `changed field metadata; value: [1] > ["1"]`},
	} {
		if got := listed(Compare(file(x[0]), file(x[0]), file(x[1])).Changes); got != x[2] {
			t.Errorf("%s, want %s", got, x[2])
		}
	}
	if got := listed(Compare(nil, jsonv.NewObject(), object(t, `{"rules": [{"id": "a", "n": 1}]}`)).Changes); !strings.Contains(got, `"n":1`) {
		t.Errorf("a field of the file with the name of a list of a view: %s", got)
	}
	view := func(color, name string) *jsonv.Object {
		return object(t, `{"views": [{"id": "v", "groups": [{"id": "g", "name": "G", "color": "`+color+`"}, {"id": "h", "name": "`+name+`"}]}]}`)
	}
	if got := listed(Compare(nil, view("#111", "H"), view("#222", "I")).Changes); !strings.Contains(got, "#111") || !strings.Contains(got, "#222") {
		t.Errorf("a view both added: %s", got)
	}
}

// TestCompareValues: entries with the same text have other Values when the file has, also where the text hides it (FR-153).
func TestCompareValues(t *testing.T) {
	added := func(color string) string {
		c := Compare(nil, jsonv.NewObject(), object(t, `{"views": [{"id": "v", "groups": [{"id": "g", "name": "G", "color": "`+color+`"}]}]}`)).Changes
		return listed(c) + c[0].Values
	}
	if added("#111") == added("#222") {
		t.Error("the values of an added view")
	}
	rule := func(from string) string {
		file := func(rule string) *jsonv.Object {
			return object(t, `{"views": [{"id": "v", "groups": [{"id": "1", "name": "api"}, {"id": "2", "name": "api"}, {"id": "3", "name": "db"}], "rules": [`+rule+`]}]}`)
		}
		b := file(`{"id": "r", "from": ["3"]}`)
		c := Compare(b, b, file(`{"id": "r", "from": ["`+from+`"]}`)).Changes
		return listed(c) + c[0].Values
	}
	if rule("1") == rule("2") {
		t.Error("the values of a rule")
	}
}

// TestCompareSameText: names say which group or view is meant, else ids do, so no two versions read the same (FR-153).
func TestCompareSameText(t *testing.T) {
	rule := func(groups string) string {
		return `{"id": "v", "groups": [{"id": "1", "name": "api"}, {"id": "2", "name": "api"}, {"id": "3", "name": "db"}], "rules": [{"id": "r", "groups": [` + groups + `]}]}`
	}
	placed := func(id string) string {
		return `{"id": "v", "groups": [{"id": "1", "name": "api"}, {"id": "2", "name": "api"}], "assign": {"P:m:x": "` + id + `"}}`
	}
	order := func(groups string) string { return `{"id": "v", "groups": [` + groups + `]}` }
	one, two, last := `{"id": "1", "name": "V"}`, `{"id": "2", "name": "V"}`, `{"id": "3", "name": "W"}`
	for name, x := range map[string][4]string{
		"a rule both changed": {rule(`"3"`), rule(`"3", "1"`), rule(`"1", "3"`), `changed rule r (both); groups: db > api (id 1),db | db,api (id 1)`},
		"an assignment":       {placed("1"), placed("1"), placed("2"), `changed group api (id 2); assignment P:m:x: api (id 1) > api (id 2)`},
		"order of groups":     {order(one + "," + two), order(one + "," + two), order(two + "," + one), `changed view v; order of the groups: V (id 1),V (id 2) > V (id 2),V (id 1)`},
		"order of views":      {one + "," + two, one + "," + two, two + "," + one, `changed field order of the views; value: V (id 1),V (id 2) > V (id 2),V (id 1)`},
		"names that moved":    {order(one + "," + last), order(one + "," + last), order(`{"id": "3", "name": "V"}, {"id": "1", "name": "W"}`), `order of the groups: 1,3 > 3,1`},
		"two new groups": {`{"id": "v", "assign": {"P:m:x": ""}}`, `{"id": "v", "groups": [{"id": "1", "name": "api"}], "assign": {"P:m:x": "1"}}`,
			`{"id": "v", "groups": [{"id": "2", "name": "api"}], "assign": {"P:m:x": "2"}}`, `assignment P:m:x: not in a group > 2 | 1`},
		"a group made anew": {`{"id": "v", "groups": [{"id": "1", "name": "api"}], "assign": {"P:m:x": "1"}}`, `{"id": "v", "groups": [{"id": "1", "name": "api"}], "assign": {"P:m:x": "1"}}`,
			`{"id": "v", "groups": [{"id": "2", "name": "api"}], "assign": {"P:m:x": "2"}}`, `assignment P:m:x: 1 > 2`},
	} {
		file := func(views string) *jsonv.Object { return object(t, `{"views": [`+views+`]}`) }
		if got := listed(Compare(file(x[0]), file(x[1]), file(x[2])).Changes); !strings.Contains(got, x[3]) {
			t.Errorf("%s: %s, want %s", name, got, x[3])
		}
	}
	views := func(order ...string) string {
		file := func(views []string) *jsonv.Object { return object(t, `{"views": [`+strings.Join(views, ",")+`]}`) }
		b := file([]string{one, two, last})
		return Compare(b, b, file(order)).Changes[0].Values
	}
	if views(last, one, two) == views(last, two, one) {
		t.Error("the values of the order of the views")
	}
}

// TestCompareMixedPicks: an element both sides moved goes where the picked entry has it (FR-153).
func TestCompareMixedPicks(t *testing.T) {
	mine := based(t, `"P:m:y": "b"`, `"P:m:y": "c"`)
	theirs := based(t, `"P:m:y": "b"`, `"P:m:y": "a"`, groupC, `{"id": "c", "name": "T"}`)
	for _, x := range []struct {
		take []bool
		want *jsonv.Object
	}{
		{[]bool{true, true}, theirs},
		{[]bool{true, false}, based(t, `"P:m:y": "b"`, `"P:m:y": "a"`)},
		{[]bool{false, true}, based(t, `"P:m:y": "b"`, `"P:m:y": "c"`, groupC, `{"id": "c", "name": "T"}`)},
		{[]bool{false, false}, mine},
	} {
		c := Compare(based(t), mine, theirs)
		if len(c.Changes) != 2 {
			t.Fatal(listed(c.Changes))
		}
		sameValue(t, fmt.Sprint(x.take), c.Merge(x.take), x.want)
	}
}

// TestCompareOddFiles: what a valid file may still have: groups without or with the same id, a view without one,
// and lists that are none. Fields the core resolves do not count (FR-153).
func TestCompareOddFiles(t *testing.T) {
	for base, theirs := range map[string]string{
		`{}`: `{"views": [{"name": "V", "groups": [{"name": "G"}, {"name": "H"}, 7]}]}`,
		`{"views": [{"groups": [{"name": "G"}, {"id": "x"}, {"id": "x"}, 7]}]}`: `{"views": [{"groups": [{"name": "G"}, {"id": "x", "name": "1"}, {"id": "x", "name": "2"}, 8]}]}`,
		`{"views": [{"id": "v", "groups": 1, "assign": 2}]}`:                    `{"views": [{"id": "v", "groups": [], "assign": {"P:m:x": "g"}}]}`,
		`{"views": [{"id": "v", "assign": {"P:m:x": 1}}]}`:                      `{"views": [{"id": "v", "assign": {"P:m:x": 2}}]}`,
	} {
		b, th := object(t, base), object(t, theirs)
		c := Compare(b, b, th)
		if len(c.Changes) == 0 {
			t.Errorf("%s: no change", theirs)
		}
		sameValue(t, theirs, c.Merge(picks(len(c.Changes), true)), th)
	}
	with := object(t, `{"views": [{"id": "v", "matched": {}, "violations": [], "excluded": {}}]}`)
	if c := Compare(with, with, object(t, `{"views": [{"id": "v", "groups": [], "assign": {}, "rules": []}]}`)).Changes; len(c) != 0 {
		t.Errorf("resolved fields: %s", listed(c))
	}
	if c := Compare(nil, object(t, `{"version": 1}`), object(t, `{"version": 1, "views": []}`)).Changes; len(c) != 0 {
		t.Errorf("without a file before: %s", listed(c))
	}
	a, b := `{"views": [{"id": "v", "name": "V", "groups": [{"id": "g", "name": "G"}]}]}`, `{"views": [{"id": "v", "name": "V", "groups": [{"id": "h", "name": "G"}]}]}`
	if got := listed(Compare(nil, object(t, a), object(t, b)).Changes); got != `added view V (both); name: <nil> > V | V; groups: <nil> > [{"id":"h","name":"G"}] | [{"id":"g","name":"G"}]` {
		t.Errorf("versions that look the same: %s", got)
	}
}

// TestFileText: the file has the values of the draft without what the core resolved, in readable text (FR-153).
func TestFileText(t *testing.T) {
	root := object(t, `{"x": "a<b> & \\u003c \" \u2028", "views": [{"id": "v", "matched": {"a": "b"}, "violations": [], "excluded": {}, "x-view": 1.5}], "matched": 1}`)
	want := "{\n  \"x\": \"a<b> & \\\\u003c \\\" \\u2028\",\n  \"views\": [\n    {\n      \"id\": \"v\",\n      \"x-view\": 1.5\n    }\n  ],\n  \"matched\": 1\n}\n"
	got := FileText(root)
	if got != want {
		t.Errorf("%s, want %s", got, want)
	}
	sameValue(t, "read again", object(t, got), object(t, `{"x": "a<b> & \\u003c \" \u2028", "views": [{"id": "v", "x-view": 1.5}], "matched": 1}`))
	if !root.Get("views").([]any)[0].(*jsonv.Object).Has("matched") {
		t.Error("the draft changed")
	}
}
