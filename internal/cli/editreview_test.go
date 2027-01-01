package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// newReviewing is a draft of a file in a repository: base is committed, and rules is what an agent made of it.
func newReviewing(t *testing.T, base, rules string) (*drafting, *repo, string) {
	t.Helper()
	r := newRepo(t)
	r.commit(base)
	r.rules(rules)
	d, file := newDrafting(t, rules), filepath.Join(r.dir, "architecture.json")
	d.steps[0].rules = file
	d.since((&sinceOptions{}).base)
	return d, r, file
}

// entry is the number of an entry of the latest list, by its "what name".
func (d *drafting) entry(name string) (string, int) {
	d.t.Helper()
	names, id := d.changes()
	for i, n := range names {
		if n == name {
			return id, i
		}
	}
	d.t.Fatalf("no %s in %v", name, names)
	return "", 0
}

func (d *drafting) decide(how, name string, sure bool) {
	d.t.Helper()
	d.list("")
	id, i := d.entry(name)
	d.take(how, d.about(id, i, sure))
}

// TestReviewInEditMode: an agent's pattern and rule are two entries with their numbers and the reason. The rule goes
// back, and a save leaves the pattern in the file (FR-158).
func TestReviewInEditMode(t *testing.T) {
	d, _, file := newReviewing(t, draftRules, agentRules)
	names, id := d.list("")
	d.says(0, false, false, false)
	if strings.Join(names, ", ") != "changed Two, added new" {
		t.Fatalf("%v", names)
	}
	d.stands("changes", "2 of open open")
	var numbers []string
	for _, x := range d.last.Get("review").(*jsonv.Object).Get("entries").([]any) {
		o := x.(*jsonv.Object)
		numbers = append(numbers, jsonv.Write([]any{o.Get("added"), o.Get("removed"), o.Get("with"), o.Get("reason")}))
	}
	if got := strings.Join(numbers, " "); got != `[2,0,[],""] [1,0,[],"One stays alone."]` {
		t.Errorf("numbers: %s", got)
	}
	d.take("keep", d.about(id, 0, false))
	d.says(0, false, false, false) // no step
	d.stands("changes", "1 of kept open")
	d.take("back", d.about(id, 1, false))
	d.says(1, true, false, true)
	d.effect(0, 1)
	d.stands("changes", "0 of kept back")
	if got := jsonv.Write(d.mode().Get("changes").(*jsonv.Object).Get("left")); got != "[1,0]" {
		t.Errorf("the draft has %s of the added violations", got)
	}
	d.take("keep", d.about(id, 1, false)) // brings it again
	d.stands("changes", "0 of kept kept")
	d.take("undo", "")
	d.stands("changes", "0 of kept back")
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), matching)
	if names, _ = d.list(""); strings.Join(names, ", ") != "changed Two" {
		t.Errorf("after the save: %v", names)
	}
	d.stands("changes", "0 of kept")
}

// TestReviewGroupAndRule: a group goes back only with the rule that names it, which the answer says first, and the rule
// comes again only with the group (FR-158).
func TestReviewGroupAndRule(t *testing.T) {
	agent := strings.Replace(with(`"name": "Two"}`, `"name": "Two"}, {"id": "n", "name": "N"}`), `"to": "two"}`, `"to": "two"}, {"id": "q", "kind": "forbid", "from": "one", "to": "n"}`, 1)
	d, _, _ := newReviewing(t, draftRules, agent)
	d.decide("back", "added q", false)
	d.lacks("needs")
	d.stands("changes", "1 of open back")
	d.take("undo", "")
	d.decide("back", "added N", false)
	if got := jsonv.Write(d.last.Get("needs")); got != "[1]" {
		t.Fatalf("the group needs %s", got)
	}
	d.stands("changes", "2 of open open")
	d.decide("back", "added N", true)
	d.stands("changes", "0 of back back")
	d.decide("keep", "added q", false)
	if got := jsonv.Write(d.last.Get("needs")); got != "[0]" {
		t.Fatalf("the rule needs %s", got)
	}
	d.decide("keep", "added q", true)
	d.stands("changes", "0 of kept kept")

	d, _, _ = newReviewing(t, agent, draftRules)
	d.decide("back", "deleted q", false)
	if got := jsonv.Write(d.last.Get("needs")); got != "[0]" {
		t.Fatalf("the deleted rule needs %s", got)
	}
	d.decide("back", "deleted q", true)
	equalJSON(t, "both again", jsonv.Write(arch.Unresolved(d.run().arch.Root)), agent)
}

// TestReviewEdited: the user's own changes are edits of an entry or stay out of the list, and need no answer after a
// save. Keep the other n marks the open ones alone (FR-158).
func TestReviewEdited(t *testing.T) {
	d, _, file := newReviewing(t, draftRules, agentRules)
	d.take("draft", strings.Replace(strings.Replace(agentRules, "One stays alone.", "Mine.", 1), `"name": "One"`, `"name": "Own"`, 1))
	d.stands("changes", "1 of open edited")
	_, id := d.list("")
	must(t, d.try(edit.Step{What: "keep", How: "all", Body: `{"id": "` + id + `"}`}))
	d.stands("changes", "0 of kept edited")
	d.take("save", "")
	d.stands("changes", "0 of kept kept kept")
	if !strings.Contains(read(t, file), "Mine.") {
		t.Error("not saved")
	}
	var refused *edit.Refused
	if err := d.try(edit.Step{What: "keep", How: "x"}); !errors.Is(err, edit.ErrUnknown) {
		t.Errorf("keep/x: %v", err)
	}
	_, id = d.list("")
	for _, body := range []string{"[]", `{"id": "` + id + `"}`, `{"id": "` + id + `", "entry": "0"}`, `{"id": "` + id + `", "entry": 0.5}`,
		`{"id": "` + id + `", "entry": -1}`, `{"id": "` + id + `", "entry": 9}`} {
		if err := d.try(edit.Step{What: "back", Body: body}); !errors.As(err, &refused) {
			t.Errorf("no entry in %s: %v", body, err)
		}
	}
}

// TestReviewAfterACommit: the commit settles the changes, and an answer to the former list is not taken (FR-158).
func TestReviewAfterACommit(t *testing.T) {
	d, r, _ := newReviewing(t, draftRules, agentRules)
	_, old := d.list("")
	r.commit(agentRules)
	_, now := d.list("")
	if d.stands("changes", "0 of "); old == now {
		t.Error("the list has the same number")
	}
	d.take("back", d.about(old, 0, false))
	d.says(0, false, false, false)
	if d.last.Get("problem") == nil {
		t.Error("the answer does not say that the list is new")
	}
	if got := jsonv.Write(d.last.Get("review").(*jsonv.Object).Get("base")); got != `{"commit":"`+r.git("rev-parse", "--short", "HEAD")+`"}` {
		t.Errorf("base: %s", got)
	}
}

// TestReviewDecidedAfterACommit: a commit while the list is open settles the changes, also when the answer is the first
// step after it. Nothing of the commit goes back or is marked as kept (FR-158).
func TestReviewDecidedAfterACommit(t *testing.T) {
	for _, step := range []edit.Step{{What: "back"}, {What: "keep"}, {What: "keep", How: "all"}} {
		t.Run(step.What+step.How, func(t *testing.T) {
			d, r, _ := newReviewing(t, draftRules, agentRules)
			_, old := d.list("")
			r.commit(agentRules)
			step.Body = d.about(old, 0, false)
			must(t, d.try(step))
			d.says(0, false, false, false)
			d.stands("changes", "0 of ")
			if d.last.Get("problem") == nil {
				t.Error("the answer does not say that the list is new")
			}
			if names := d.last.Get("review").(*jsonv.Object).Get("entries").([]any); len(names) > 0 {
				t.Errorf("the new list has %d changes", len(names))
			}
		})
	}
}

// TestReviewSavedAfterACommit: a save keeps what the user brought in, not what is new in the list because the commit is
// another one (FR-158).
func TestReviewSavedAfterACommit(t *testing.T) {
	d, r, _ := newReviewing(t, draftRules, agentRules)
	r.commit(agentRules)
	d.list("")
	d.stands("changes", "0 of ")
	r.git("reset", "-q", "--soft", "HEAD~1")
	d.take("draft", strings.Replace(agentRules, `"name": "One"`, `"name": "Own"`, 1))
	d.take("save", "")
	d.stands("changes", "2 of kept open open")
}

// TestReviewWithoutGit: the file as it was opened is what the list compares with (FR-158).
func TestReviewWithoutGit(t *testing.T) {
	d, file := newSaving(t, draftRules)
	if names, _ := d.list(""); len(names) != 0 {
		t.Errorf("%v", names)
	}
	d.take("draft", matching)
	d.stands("changes", "0 of ")
	d.take("save", "")
	if names, _ := d.list(""); strings.Join(names, ", ") != "changed Two" {
		t.Errorf("after a save: %v", names)
	}
	d.stands("changes", "0 of kept") // the user made it
	if got := jsonv.Write(d.last.Get("review").(*jsonv.Object).Get("base")); got != `{"opened":true}` {
		t.Errorf("base: %s", got)
	}
	d.decide("back", "changed Two", false)
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), draftRules)

	d, _ = newSaving(t, "")
	if err := d.try(edit.Step{What: "review"}); !errors.Is(err, edit.ErrUnknown) {
		t.Errorf("without an architecture: %v", err)
	}
	must(t, d.try(edit.Step{What: "start", How: "empty"}))
	d.stands("changes", "no list")
	d.take("save", "")
	d.stands("changes", "0 of kept kept kept kept") // version, exclude, current and the view
}

// TestReviewUnusableCommit: when the committed file cannot be read, the list says so and not that there is no commit (FR-158).
func TestReviewUnusableCommit(t *testing.T) {
	d, r, _ := newReviewing(t, draftRules, agentRules)
	r.commit("{")
	r.rules(agentRules)
	d.list("")
	base := d.last.Get("review").(*jsonv.Object).Get("base").(*jsonv.Object)
	if problem, _ := base.Get("problem").(string); base.Get("opened") != true || !strings.HasPrefix(problem, "architecture.json in the commit ") || strings.Contains(problem, "--since-file") {
		t.Errorf("base: %s", jsonv.Write(base))
	}
}

// TestReviewNamesInThePage: a name that looks like a marker of the template stays a name (FR-153).
func TestReviewNamesInThePage(t *testing.T) {
	d, file := newSaving(t, draftRules)
	writeFile(t, file, with(`"name": "One"`, `"name": "/*DEPS_VIEWS*/null/*DEPS_DATA*/null"`), 0o644)
	d.take("draft", with(`"name": "One"`, `"name": "Mine"`))
	d.take("save", "")
	d.template = filepath.Join(t.TempDir(), "template.html")
	writeFile(t, d.template, editMarker+"\n/*DEPS_DATA*/null\n/*DEPS_VIEWS*/null", 0o644)
	html, err := d.page()
	must(t, err)
	first, _, _ := strings.Cut(html, "\n")
	if _, err := jsonv.Parse(first); err != nil || !strings.Contains(first, "/*DEPS_VIEWS*/null/*DEPS_DATA*/null") {
		t.Errorf("%v: %s", err, first)
	}
}

// TestReviewExclude: a changed list of globs has no numbers, and the scan has it only after a rescan (FR-158).
func TestReviewExclude(t *testing.T) {
	d, _, _ := newReviewing(t, draftRules, strings.Replace(draftRules, `"version": 1`, `"version": 1, "exclude": ["b/**"]`, 1))
	d.list("")
	x := d.last.Get("review").(*jsonv.Object).Get("entries").([]any)[0].(*jsonv.Object)
	if x.Has("added") || x.Get("why") != needsScan {
		t.Errorf("%s", jsonv.Write(x))
	}
	d.decide("back", "added exclude", false)
	d.stands("changes", "0 of back")
}

// TestEditSince: edit takes the options of changes, and refuses a base it cannot read before the scan (FR-158).
func TestEditSince(t *testing.T) {
	_, p, file := editProject(t)
	writeFile(t, file, editRules, 0o644)
	before := filepath.Join(p, "before.json")
	writeFile(t, before, strings.Replace(editRules, "package:a", "package:b", 1), 0o644)
	for _, x := range [][]string{{"--since", "HEAD"}, {"--since-file", "gone.json"}, {"--since"}, {"--since", "a", "--since-file", "b"}} {
		if code, out, _ := scanWith(append([]string{"edit", "--no-browser", p}, x...)...); code != 2 || out != "" {
			t.Errorf("%v: exit %d %s", x, code, out)
		}
	}
	editWith(t, func(ed *editing) {
		got := ed.step("/review?at=0", "", 200)
		if !strings.Contains(got, `"base":{"file":`) || !strings.Contains(got, `"what":"changed"`) {
			t.Errorf("the list: %s", got)
		}
	}, "--no-browser", "--since-file", before, p)
	_ = os.Remove(before)
}
