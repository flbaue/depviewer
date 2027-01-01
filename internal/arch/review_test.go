package arch

import (
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// turned turns the named entry, and returns the result with the names of the entries that turned with it.
func turned(t *testing.T, r *Review, draft *jsonv.Object, name string, back bool) (*jsonv.Object, string) {
	t.Helper()
	for i, x := range r.Changes {
		if x.Kind+" "+x.Name != name {
			continue
		}
		out, others, err := r.Turn(draft, i, back)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := FromJSON("f", "", out); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		var names []string
		for _, j := range others {
			names = append(names, r.Changes[j].Kind+" "+r.Changes[j].Name)
		}
		return out, strings.Join(names, ", ")
	}
	t.Fatalf("no %s in %s", name, listed(r.Changes))
	return nil, ""
}

const (
	groupN = groupC + `, {"id": "n", "name": "N"}`
	ruleN  = ruleS + `, {"id": "n-r", "kind": "forbid", "from": "n", "to": "a"}`
)

// TestReviewPutsBack: one entry goes back, with those without which the file is invalid, and can come again (FR-158).
func TestReviewPutsBack(t *testing.T) {
	base := based(t)
	added := based(t, groupC, groupN, ruleS, ruleN, `"P:m:y": "b"`, `"P:m:y": "n"`)
	r := NewReview(base, added)
	out, others := turned(t, r, added, "rule n-r", true)
	if others != "" {
		t.Errorf("the rule alone: %s", others)
	}
	sameValue(t, "without the rule", out, based(t, groupC, groupN, `"P:m:y": "b"`, `"P:m:y": "n"`))
	out, others = turned(t, r, added, "group N", true)
	if others != "rule n-r" {
		t.Errorf("the group needs %q", others)
	}
	sameValue(t, "without both", out, base)
	out, others = turned(t, r, out, "rule n-r", false)
	if others != "group N" {
		t.Errorf("the rule needs %q", others)
	}
	sameValue(t, "both again", out, added)

	less := based(t, ", "+groupC, "", ", "+ruleS, `, {"id": "q", "kind": "forbid", "from": "b", "to": "ext:x"}`)
	with := based(t, ruleS, `{"id": "s", "kind": "forbid", "from": "c", "to": "ext:x"}`)
	r = NewReview(with, less)
	if out, others = turned(t, r, less, "rule s", true); others != "group C" || !strings.Contains(jsonv.Write(out), `"name":"C"`) {
		t.Errorf("the deleted rule needs %q: %s", others, jsonv.Write(out))
	}
	if _, others = turned(t, r, less, "group C", true); others != "" {
		t.Errorf("the deleted group needs %q", others)
	}
}

// TestReviewKeepsTheDraft: what the user changed besides the entry stays, also in the entry's view (FR-158).
func TestReviewKeepsTheDraft(t *testing.T) {
	r := NewReview(based(t), based(t, groupC, groupN, `"name": "B"`, `"name": "B2"`))
	draft := based(t, groupC, groupN, `"name": "B"`, `"name": "B2"`, `"name": "A"`, `"name": "Mine"`, `"x-root": 1`, `"x-root": 2`)
	out, _ := turned(t, r, draft, "group B2", true)
	sameValue(t, "B back", out, based(t, groupC, groupN, `"name": "A"`, `"name": "Mine"`, `"x-root": 1`, `"x-root": 2`))
	edited := based(t, groupC, groupN, `"name": "B"`, `"name": "B3"`)
	out, _ = turned(t, r, edited, "group B2", true)
	sameValue(t, "an edited entry goes back", out, based(t, groupC, groupN))
	out, _ = turned(t, r, edited, "group B2", false)
	sameValue(t, "an edited entry as the file has it", out, based(t, groupC, groupN, `"name": "B"`, `"name": "B2"`))

	mine := based(t, groupC, groupN, `"name": "B"`, `"name": "B2"`, ruleS, `{"id": "mine", "kind": "forbid", "from": "n", "to": "a"}`)
	for i, x := range r.Changes {
		if x.Name == "N" {
			if _, _, err := r.Turn(mine, i, true); err == nil || !strings.Contains(err.Error(), "the rule mine names the group n") {
				t.Errorf("a rule of the user: %v", err)
			}
		}
	}
}

// TestReviewStates: how the draft has each entry (FR-158).
func TestReviewStates(t *testing.T) {
	file := based(t, groupC, groupN, `"name": "B"`, `"name": "B2"`, viewW, `, {"id": "z", "name": "Z", "groups": [`+groupA+`]}`, `["gen/**"]`, `["other/**"]`)
	r := NewReview(based(t), file)
	if got := listed(r.Changes); strings.Count(got, "\n") != 4 {
		t.Fatal(got)
	}
	states := func(draft *jsonv.Object) map[string]State {
		out := map[string]State{}
		for i, s := range r.States(draft) {
			if s != AsFile {
				out[r.Changes[i].Name] = s
			}
		}
		return out
	}
	for _, x := range []struct {
		what  string
		draft *jsonv.Object
		want  map[string]State
	}{
		{"the file", file, map[string]State{}},
		{"base", based(t), map[string]State{"N": Back, "B2": Back, "W": Back, "Z": Back, "exclude": Back}},
		{"an edited group, and one in the new view", based(t, groupC, groupN, `"name": "B"`, `"name": "B3"`, viewW, `, {"id": "z", "name": "Z", "groups": [`+groupC+`]}`, `["gen/**"]`, `["other/**"]`),
			map[string]State{"B2": Edited, "Z": Edited}},
	} {
		if got := states(x.draft); !reflect.DeepEqual(got, x.want) {
			t.Errorf("%s: %v, want %v", x.what, got, x.want)
		}
	}
	for i, k := range r.Keys {
		for j := range i {
			if r.Keys[j] == k {
				t.Errorf("%s and %s have one key", r.Changes[i].Name, r.Changes[j].Name)
			}
		}
	}
}

// TestReviewFields: the values that differ, with the default of an option that one version leaves out (FR-158).
func TestReviewFields(t *testing.T) {
	r := NewReview(based(t), based(t, ruleR, `{"id": "r", "kind": "forbid", "from": "a", "to": "b", "tests": true}`, `"P:m:y": "b"`, `"P:m:y": "c"`, `["gen/**"]`, `[]`, `"x-root": 1, `, ``))
	var got []string
	for _, x := range r.Changes {
		for _, f := range x.Fields {
			got = append(got, x.Name+" "+f.Name+" "+jsonv.Write(f.Before)+" > "+jsonv.Write(f.Now))
		}
	}
	want := []string{`exclude exclude ["gen/**"] > []`, `x-root x-root 1 > null`, `C assign {"P:m:y":"b"} > {"P:m:y":"c"}`, `r tests false > true`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s", strings.Join(got, "\n"))
	}
}

// TestReviewNames: what identifies an entry, and a rule in one line (FR-158).
func TestReviewNames(t *testing.T) {
	r := NewReview(based(t), based(t, ruleR, `{"id": "r", "kind": "forbid", "from": "a", "to": "b", "tests": true}`, `"P:m:y": "b"`, `"P:m:y": "c"`, `["gen/**"]`, `[]`, `"x-root": 1, `, ``))
	if x := r.Changes[3]; x.EntryID() != "r" || r.ViewID(x) != "v" || r.ViewID(r.Changes[0]) != nil || r.Changes[0].EntryID() != nil {
		t.Errorf("%v %v", x.EntryID(), r.ViewID(x))
	}
	if kind, text, ok := r.Changes[3].RuleText(); kind != "forbid" || text != "a -> b" || !ok {
		t.Errorf("%s %s", kind, text)
	}
}

// TestReviewWithoutBase: each view of a new file is one entry (FR-158).
func TestReviewWithoutBase(t *testing.T) {
	whole := NewReview(nil, based(t))
	if x := whole.Changes[len(whole.Changes)-1]; x.Kind != "view" || x.What != "added" || x.Label() != "W" {
		t.Errorf("without a file before: %s", listed(whole.Changes))
	}
}
