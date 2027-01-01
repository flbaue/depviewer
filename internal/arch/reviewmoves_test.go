package arch

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// fileWith is an architecture file with one view: its groups as id, id:parent or id=name, the assignments as element=group,
// and the rules as from>to.
func fileWith(t *testing.T, groups, assign, rules string) *jsonv.Object {
	t.Helper()
	view := jsonv.NewObject().Set("id", "v").Set("name", "V")
	gs, as, rs := []any{}, jsonv.NewObject(), []any{}
	for _, g := range strings.Fields(groups) {
		id, parent, _ := strings.Cut(g, ":")
		id, name, named := strings.Cut(id, "=")
		if !named {
			name = strings.ToUpper(id)
		}
		o := jsonv.NewObject().Set("id", id).Set("name", name)
		if parent != "" {
			o.Set("parent", parent)
		}
		gs = append(gs, o)
	}
	for _, a := range strings.Fields(assign) {
		k, g, _ := strings.Cut(a, "=")
		as.Set("P:m:"+k, g)
	}
	for _, r := range strings.Fields(rules) {
		from, to, _ := strings.Cut(r, ">")
		rs = append(rs, jsonv.NewObject().Set("id", "r-"+from).Set("kind", "forbid").Set("from", from).Set("to", to))
	}
	root := jsonv.NewObject().Set("version", 1.0).Set("views", []any{view.Set("groups", gs).Set("assign", as).Set("rules", rs)})
	if _, err := FromJSON("f", "", root); err != nil {
		t.Fatal(err)
	}
	return root
}

func stateList(r *Review, draft *jsonv.Object) string {
	var out []string
	for i, s := range r.States(draft) {
		out = append(out, r.Changes[i].Name+[...]string{" file", " back", " edited"}[s])
	}
	return strings.Join(out, ", ")
}

// TestReviewMoves: an assignment that went from one group to another belongs to the group it went to, in the draft too (FR-153, FR-158).
func TestReviewMoves(t *testing.T) {
	base, file := fileWith(t, "a b c", "x=a", ""), fileWith(t, "a=A2 b c", "x=b", "")
	r := NewReview(base, file)
	for _, c := range []struct {
		what, want string
		draft      *jsonv.Object
	}{
		{"the file", "A2 file, B file", file},
		{"base", "A2 back, B back", base},
		{"moved to a third group", "A2 file, B edited", fileWith(t, "a=A2 b c", "x=c", "")},
		{"another element in the group", "A2 file, B edited", fileWith(t, "a=A2 b c", "x=b y=b", "")},
	} {
		if got := stateList(r, c.draft); got != c.want {
			t.Errorf("%s: %s, want %s", c.what, got, c.want)
		}
	}
	out, _ := turned(t, r, file, "group B", true)
	if got := stateList(r, out); got != "A2 file, B back" {
		t.Errorf("B back: %s", got)
	}
	out, _ = turned(t, r, out, "group A2", true)
	sameValue(t, "both back", out, base)
}

// TestReviewGroupsInGroups: a group goes back with the group it is in, and an assignment with its group (FR-158).
func TestReviewGroupsInGroups(t *testing.T) {
	for _, c := range []struct {
		what       string
		base, file *jsonv.Object
		turn, with string
		want       *jsonv.Object
	}{
		{"deleted with its subgroups", fileWith(t, "core s:core d:core", "", ""), fileWith(t, "", "", ""), "group S", "group CORE", fileWith(t, "core s:core", "", "")},
		{"moved into a new group", fileWith(t, "b c:b", "", ""), fileWith(t, "b n c:n", "", ""), "group N", "group C", fileWith(t, "b c:b", "", "")},
		{"an element of a deleted group", fileWith(t, "a b", "x=a", ""), fileWith(t, "b", "x=b", ""), "group B", "group A", fileWith(t, "a b", "x=a", "")},
	} {
		out, others := turned(t, NewReview(c.base, c.file), c.file, c.turn, true)
		if others != c.with {
			t.Errorf("%s: it needs %q, want %q", c.what, others, c.with)
		}
		sameValue(t, c.what, out, c.want)
	}

	// What only the draft has goes to the top, as when its group is deleted.
	base, file := fileWith(t, "a", "", ""), fileWith(t, "a n", "", "")
	out, others := turned(t, NewReview(base, file), fileWith(t, "a n mine:n", "", ""), "group N", true)
	if others != "" {
		t.Errorf("a group of the user: %q", others)
	}
	sameValue(t, "a group of the user", out, fileWith(t, "a mine", "", ""))

	// Its own edit stays too.
	base, file = fileWith(t, "b c:b", "", ""), fileWith(t, "b n c:n", "", "")
	out, others = turned(t, NewReview(base, file), fileWith(t, "b n c=Mine:n", "", ""), "group N", true)
	if others != "" {
		t.Errorf("an edited group: %q", others)
	}
	sameValue(t, "an edited group", out, fileWith(t, "b c=Mine", "", ""))
}

// randomFile has some of the groups a to e, each in one before it, with elements and rules.
func randomFile(t *testing.T, rnd *rand.Rand) *jsonv.Object {
	var ids []string
	groups := ""
	for _, id := range strings.Split("abcde", "") {
		if rnd.Intn(3) == 0 {
			continue
		}
		groups += " " + id + []string{"", "", "", "=" + strings.ToUpper(id) + "2"}[rnd.Intn(4)]
		if len(ids) > 0 && rnd.Intn(2) == 0 {
			groups += ":" + ids[rnd.Intn(len(ids))]
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return fileWith(t, "", "", "")
	}
	assign, rules := "", ""
	for i, from := range ids {
		if rnd.Intn(4) > 0 {
			assign += fmt.Sprintf(" x%d=%s", i, ids[rnd.Intn(len(ids))])
		}
		if to := ids[rnd.Intn(len(ids))]; from != to && rnd.Intn(2) == 0 {
			rules += " " + from + ">" + to
		}
	}
	return fileWith(t, groups, assign, rules)
}

// TestReviewEveryEntry: whatever the order, putting every entry back gives base, and taking every one gives the file (FR-158).
func TestReviewEveryEntry(t *testing.T) {
	rnd := rand.New(rand.NewSource(7))
	for n := range 300 {
		base, file := randomFile(t, rnd), randomFile(t, rnd)
		r := NewReview(base, file)
		text := fmt.Sprintf("%d: base %s\nfile %s\n", n, jsonv.Write(base), jsonv.Write(file))
		for _, way := range []struct {
			from, to *jsonv.Object
			back     bool
			done     string
		}{{file, base, true, " back"}, {base, file, false, " file"}} {
			if got := stateList(r, way.to); strings.Count(got, way.done) != len(r.Changes) {
				t.Fatalf("%sstates: %s, want all%s", text, got, way.done)
			}
			draft := way.from
			for _, i := range rnd.Perm(len(r.Changes)) {
				out, others, err := r.Turn(draft, i, way.back)
				if err != nil {
					t.Fatalf("%s%s: %v", text, r.Changes[i].ID, err)
				}
				draft = out
				states := r.States(draft)
				for _, j := range append(others, i) {
					if states[j] == Edited {
						t.Fatalf("%sentry %s with %d others: %s\n%s", text, r.Changes[i].ID, len(others), stateList(r, draft), jsonv.Write(draft))
					}
				}
				if states[i] == Back != way.back {
					t.Fatalf("%s%s: %s", text, r.Changes[i].ID, stateList(r, draft))
				}
			}
		}
	}
}
