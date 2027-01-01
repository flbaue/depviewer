package cli

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// newSaving is a draft of a file on the disk with these rules, "" for none.
func newSaving(t *testing.T, rules string) (*drafting, string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "architecture.json")
	if rules != "" {
		writeFile(t, file, rules, 0o644)
	}
	d := newDrafting(t, rules)
	d.steps[0].rules = file
	return d, file
}

func equalJSON(t *testing.T, what, got, want string) {
	t.Helper()
	g, err := jsonv.Parse(got)
	must(t, err)
	w, err := jsonv.Parse(want)
	must(t, err)
	if !arch.Same(g.(*jsonv.Object), w.(*jsonv.Object)) {
		t.Errorf("%s: %s, want %s", what, got, want)
	}
}

// changes is the list of the latest answer: its entries as "what name", and its number.
func (d *drafting) changes() ([]string, string) {
	d.t.Helper()
	c, ok := d.last.Get("review").(*jsonv.Object)
	if !ok {
		d.t.Fatalf("no list in %s", jsonv.Write(d.last))
	}
	var names []string
	for _, x := range c.Get("entries").([]any) {
		o := x.(*jsonv.Object)
		names = append(names, fmt.Sprintf("%v %v", o.Get("what"), o.Get("name")))
	}
	return names, c.Get("id").(string)
}

// answers gives each entry of the list its answer, as a step each: "take", "leave", "keep" or "back".
func (d *drafting) answers(hows ...string) {
	d.t.Helper()
	_, id := d.changes()
	for i, how := range hows {
		d.take(how, d.about(id, i, false))
	}
}

func (d *drafting) about(id string, entry int, sure bool) string {
	return fmt.Sprintf(`{"id": %q, "entry": %d, "sure": %v}`, id, entry, sure)
}

// stand is how the entries stand, of the list "changes" or "outside".
func (d *drafting) stand(list string) string {
	d.t.Helper()
	o, ok := d.mode().Get(list).(*jsonv.Object)
	if !ok {
		return "no list"
	}
	return fmt.Sprintf("%v of %v", o.Get("open"), strings.Trim(fmt.Sprint(o.Get("states")), "[]"))
}

func (d *drafting) stands(list, want string) {
	d.t.Helper()
	if got := d.stand(list); got != want {
		d.t.Errorf("%s: %s, want %s", list, got, want)
	}
}

func (d *drafting) lacks(keys ...string) {
	d.t.Helper()
	for _, k := range keys {
		if d.last.Has(k) {
			d.t.Errorf("the answer has %s: %s", k, jsonv.Write(d.last))
		}
	}
}

// TestSave: only a save writes the file, and the saved state is the one undo and discard lead back to (FR-153, FR-151).
func TestSave(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", matching)
	d.take("draft", assigned)
	if read(t, file) != draftRules {
		t.Error("a change wrote the file")
	}
	d.take("save", "")
	d.says(3, false, false, false)
	d.effect(0, 0)
	if d.last.Get("saved") != file {
		t.Errorf("saved: %v", d.last.Get("saved"))
	}
	d.lacks("review", "problem", "gone")
	text := read(t, file)
	equalJSON(t, "the file", text, assigned)
	if !strings.HasPrefix(text, "{\n  \"version\": 1,\n") || !strings.HasSuffix(text, "}\n") {
		t.Errorf("the format is %s", text)
	}
	d.take("draft", draftRules)
	d.take("discard", "")
	if !strings.Contains(d.views(), `"P:m:b":"two"`) {
		t.Errorf("discard does not lead to the saved state: %s", d.views())
	}
	d.take("draft", matching)
	d.take("save", "") // the file is as this process left it
	equalJSON(t, "the second save", read(t, file), matching)
}

// TestSaveNothingNew: a file with the same values keeps its bytes, also after it was formatted anew outside (FR-153).
func TestSaveNothingNew(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("save", "")
	if read(t, file) != draftRules || d.last.Get("saved") != file {
		t.Errorf("%s", read(t, file))
	}
	other := strings.ReplaceAll(draftRules, ", ", " , ")
	writeFile(t, file, other, 0o644)
	d.take("save", "")
	if read(t, file) != other {
		t.Error("a save without a change wrote the file")
	}
	d.take("draft", assigned)
	d.take("save", "")
	equalJSON(t, "after a change", read(t, file), assigned)
}

// TestSaveFirst: a start and a save make the file. Without an architecture there is nothing to save (FR-153).
func TestSaveFirst(t *testing.T) {
	d, file := newSaving(t, "")
	var refused *edit.Refused
	if err := d.try(edit.Step{What: "save"}); !errors.As(err, &refused) {
		t.Errorf("without an architecture: %v", err)
	}
	must(t, d.try(edit.Step{What: "start", How: "empty"}))
	d.take("save", "")
	d.says(2, false, false, false)
	equalJSON(t, "the file", read(t, file), `{"version": 1, "exclude": ["**/gen"], "current": "architecture", "views": [{"id": "architecture", "name": "Architecture", "groups": [], "assign": {}}]}`)
}

// TestSaveListsChanges: when the file changed outside, a save leaves it as it is until every change has its answer.
// Each answer is a step of the draft, and the next save writes both sides (FR-153).
func TestSaveListsChanges(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", with(`"name": "Two"}`, `"name": "Two"}, {"id": "new", "name": "New"}`))
	outside := strings.Replace(with(`"to": "two"}`, `"to": "two"}, {"id": "n", "kind": "no-ungrouped"}`), `"version": 1`, `"version": 1, "exclude": ["out/**"]`, 1)
	writeFile(t, file, outside, 0o644)
	d.take("save", "")
	d.says(1, true, false, true)
	d.lacks("saved", "gone", "problem")
	names, id := d.changes()
	if strings.Join(names, ", ") != "added exclude, added n" {
		t.Errorf("the changes are %v", names)
	}
	d.stands("outside", "2 of open open")
	for _, body := range []string{d.about(id, 2, false), d.about(id, -1, false), "{", "[]"} {
		var refused *edit.Refused
		if err := d.try(edit.Step{What: "take", Body: body}); !errors.As(err, &refused) {
			t.Errorf("%s: %v", body, err)
		}
	}
	d.take("take", d.about(id, 0, false))
	d.says(2, true, false, true)
	d.stands("outside", "1 of taken open")
	d.take("save", "")
	d.lacks("saved")
	d.take("take", d.about(id, 1, false))
	d.take("undo", "")
	d.stands("outside", "1 of taken open") // only the second answer goes
	d.take("redo", "")
	if read(t, file) != outside {
		t.Error("the answers wrote the file")
	}
	d.take("save", "")
	equalJSON(t, "both", read(t, file), strings.Replace(outside, `"name": "Two"}`, `"name": "Two"}, {"id": "new", "name": "New"}`, 1))
	d.stands("outside", "no list")
}

// TestSaveLeavesOut: a change that is left out leaves the draft as it is, and the next save undoes it in the file.
// After an undo it is open again (FR-153).
func TestSaveLeavesOut(t *testing.T) {
	d, file := newSaving(t, draftRules)
	outside := with(`"name": "One"`, `"name": "Theirs"`)
	writeFile(t, file, outside, 0o644)
	d.take("save", "")
	d.answers("leave")
	d.says(1, true, false, true)
	d.stands("outside", "0 of left")
	d.take("undo", "")
	d.take("save", "")
	if names, _ := d.changes(); len(names) != 1 || read(t, file) != outside {
		t.Errorf("after an undo: %v", names)
	}
	d.take("redo", "")
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), draftRules)
}

// TestSaveBoth: where both changed an entry, the page gets the three versions, and either one can win (FR-153).
func TestSaveBoth(t *testing.T) {
	d, file := newSaving(t, draftRules)
	writeFile(t, file, with(`"name": "One"`, `"name": "Theirs"`), 0o644)
	d.take("draft", with(`"name": "One"`, `"name": "Mine"`))
	d.take("save", "")
	d.stands("outside", "1 of both")
	if got := jsonv.Write(d.mode().Get("outside").(*jsonv.Object).Get("both")); got != `{"0":[{"what":"name","was":"One","file":"Theirs","draft":"Mine"}]}` {
		t.Errorf("the versions: %s", got)
	}
	d.answers("leave")
	d.stands("outside", "0 of mine")
	d.take("undo", "")
	_, id := d.list("file")
	d.take("take", d.about(id, 0, false))
	d.stands("outside", "0 of taken")
	if !strings.Contains(d.views(), "Theirs") || strings.Contains(d.views(), "Mine") {
		t.Errorf("the file's: %s", d.views())
	}
}

// TestSaveMovedElsewhere: an element that went from one group to another outside is a change to decide, whatever else the draft
// has (FR-153).
func TestSaveMovedElsewhere(t *testing.T) {
	two := with(`"name": "Two"}`, `"name": "Two"}, {"id": "three", "name": "Three"}`)
	in := func(group string) string {
		return strings.Replace(two, `"assign": {`, `"assign": {"P:m:b": "`+group+`"`, 1)
	}
	d, file := newSaving(t, in("one"))
	writeFile(t, file, in("two"), 0o644)
	d.take("draft", strings.Replace(in("one"), `"name": "Three"`, `"name": "Mine"`, 1))
	d.take("save", "")
	d.lacks("saved")
	d.stands("outside", "1 of open")
	equalJSON(t, "the file", read(t, file), in("two"))
	d.take("draft", in("three"))
	d.take("save", "")
	d.lacks("saved")
	d.stands("outside", "1 of both")
}

// TestSaveOneConflict: an answer to one change leaves the conflict of another one open (FR-153).
func TestSaveOneConflict(t *testing.T) {
	three := with(`"name": "Two"}`, `"name": "Two"}, {"id": "three", "name": "Three"}`)
	in := func(text, group string) string {
		return strings.Replace(text, `"assign": {`, `"assign": {"P:m:b": "`+group+`"`, 1)
	}
	d, file := newSaving(t, in(three, "one"))
	writeFile(t, file, in(strings.Replace(three, `"Three"`, `"Theirs"`, 1), "two"), 0o644)
	d.take("draft", in(three, "three"))
	d.take("save", "")
	if names, _ := d.changes(); strings.Join(names, ", ") != "changed Two, changed Theirs" {
		t.Fatalf("%v", names)
	}
	d.stands("outside", "2 of both open")
	if got := strings.Join(d.mode().Get("outside").(*jsonv.Object).Get("both").(*jsonv.Object).Keys(), ","); got != "0" {
		t.Errorf("both changed %s", got)
	}
	_, id := d.changes()
	d.take("take", d.about(id, 1, false))
	d.stands("outside", "1 of both taken")
	d.take("save", "")
	d.lacks("saved")
	d.take("leave", d.about(id, 0, false))
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), in(strings.Replace(three, `"Three"`, `"Theirs"`, 1), "three"))
}

// list asks for a list, "" for the changes since the commit or "file" for those outside.
func (d *drafting) list(how string) ([]string, string) {
	d.t.Helper()
	must(d.t, d.try(edit.Step{What: "review", How: how}))
	return d.changes()
}

// TestSaveChangesAgain: answers count only for the version of the change they were given to (FR-153).
func TestSaveChangesAgain(t *testing.T) {
	d, file := newSaving(t, draftRules)
	writeFile(t, file, with(`"name": "One"`, `"name": "Theirs"`), 0o644)
	d.take("save", "")
	_, old := d.changes()
	d.take("draft", with(`"name": "Two"`, `"name": "Mine"`)) // another entry, so the list stays
	last := with(`"name": "One"`, `"name": "Again"`)
	writeFile(t, file, last, 0o644)
	d.take("take", d.about(old, 0, false))
	d.says(1, true, false, true)
	if d.last.Get("problem") == nil {
		t.Error("the answer does not say that the list is new")
	}
	d.answers("leave")
	again := with(`"name": "One"`, `"name": "Once more"`)
	writeFile(t, file, again, 0o644) // and once more before the save
	d.take("save", "")
	if names, _ := d.changes(); len(names) != 1 || read(t, file) != again {
		t.Errorf("a change after the answers: %v", names)
	}
	d.stands("outside", "1 of open")
	d.answers("take")
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), strings.Replace(again, `"name": "Two"`, `"name": "Mine"`, 1))
}

// TestSaveNothingToTake: when the file changed back there is no list and no step (FR-153).
func TestSaveNothingToTake(t *testing.T) {
	d, file := newSaving(t, draftRules)
	writeFile(t, file, with(`"name": "One"`, `"name": "Theirs"`), 0o644)
	d.take("save", "")
	_, id := d.changes()
	writeFile(t, file, draftRules, 0o644)
	d.take("take", d.about(id, 0, false))
	d.says(0, false, false, false)
	if d.last.Get("review") != nil || d.last.Get("problem") == nil {
		t.Errorf("%s", jsonv.Write(d.last))
	}
	d.stands("outside", "no list")
}

// TestSaveKeepsRedo: a save after an undo keeps the steps ahead, which then build on the saved file (FR-153, FR-151).
func TestSaveKeepsRedo(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", matching)
	d.take("draft", assigned)
	d.take("undo", "")
	d.take("save", "")
	d.says(4, false, true, false)
	d.take("redo", "")
	d.take("save", "")
	d.lacks("review")
	equalJSON(t, "the file", read(t, file), assigned)
}

// TestSaveReadOnly: a file that is read-only stays, also in a folder that is not (FR-153).
func TestSaveReadOnly(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", assigned)
	must(t, os.Chmod(file, 0o444))
	d.take("save", "")
	d.lacks("saved")
	if p, _ := d.last.Get("problem").(string); !strings.Contains(p, "read-only") || read(t, file) != draftRules {
		t.Errorf("%q", p)
	}
}

// TestSaveTakesWhatIsNeeded: a rule is taken only with the group it names, which the answer says first (FR-153).
func TestSaveTakesWhatIsNeeded(t *testing.T) {
	d, file := newSaving(t, draftRules)
	outside := with(`"name": "Two"}`, `"name": "Two"}, {"id": "n", "name": "N"}`)
	outside = strings.Replace(outside, `"to": "two"}`, `"to": "two"}, {"id": "q", "kind": "forbid", "from": "one", "to": "n"}`, 1)
	writeFile(t, file, outside, 0o644)
	d.take("save", "")
	_, id := d.changes()
	d.take("take", d.about(id, 1, false))
	d.says(0, false, false, false)
	if got := jsonv.Write(d.last.Get("needs")); got != "[0]" {
		t.Errorf("the rule needs %s", got)
	}
	d.take("take", d.about(id, 1, true))
	d.says(1, true, false, true)
	d.lacks("needs")
	d.stands("outside", "0 of taken taken")
}

// TestSaveUnreadable: a file that is no architecture file any more is never replaced (FR-153).
func TestSaveUnreadable(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", assigned)
	for _, text := range []string{"{", `{"views": 1}`, "\xff"} {
		writeFile(t, file, text, 0o644)
		for _, what := range []string{"save", "take"} {
			_ = d.try(edit.Step{What: what, Body: "{}"})
			d.says(1, true, false, true)
			d.lacks("saved", "review")
			if p, _ := d.last.Get("problem").(string); !strings.Contains(p, file) || read(t, file) != text {
				t.Errorf("%s of %q: %q", what, text, p)
			}
		}
	}
	must(t, os.Remove(file))
	must(t, os.Mkdir(file, 0o755))
	d.take("save", "")
	d.lacks("saved", "gone")
	must(t, os.Remove(file))
	must(t, os.Symlink("nowhere", file)) // a link that leads nowhere stays
	must(t, d.try(edit.Step{What: "save", How: "anew"}))
	d.lacks("saved", "gone")
}

// TestSaveGone: a file that was deleted outside is written anew only after the user said so (FR-153).
func TestSaveGone(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", assigned)
	must(t, os.Remove(file))
	d.take("save", "")
	if d.last.Get("gone") != file {
		t.Errorf("gone: %v", d.last.Get("gone"))
	}
	d.lacks("saved", "problem")
	if _, err := os.Stat(file); err == nil {
		t.Error("the file was written without an answer")
	}
	must(t, d.try(edit.Step{What: "save", How: "anew"}))
	equalJSON(t, "the file", read(t, file), assigned)
	writeFile(t, file, draftRules, 0o644)
	must(t, d.try(edit.Step{What: "save", How: "anew"})) // it is there again, with other content
	if names, _ := d.changes(); len(names) != 1 || read(t, file) != draftRules {
		t.Errorf("a file that came back: %v", names)
	}
}

// TestSaveFails: when the file cannot be written, the app says so and keeps the draft (FR-153).
func TestSaveFails(t *testing.T) {
	d, file := newSaving(t, draftRules)
	d.take("draft", assigned)
	t.Cleanup(func() { tempName = rand.Text })
	tempName = func() string { return "x" }
	block := file + ".x.tmp"
	must(t, os.MkdirAll(filepath.Join(block, "x"), 0o755)) // also root cannot write a file there
	d.take("save", "")
	d.says(1, true, false, true)
	d.lacks("saved", "review", "gone")
	if p, _ := d.last.Get("problem").(string); !strings.Contains(p, "cannot write "+file) || read(t, file) != draftRules || !strings.Contains(d.views(), `"P:m:b":"two"`) {
		t.Errorf("%q", p)
	}
	must(t, os.RemoveAll(block))
	d.take("save", "")
	equalJSON(t, "the file", read(t, file), assigned)
}

// TestSaveExclude: with an exclude list other than the scan had, the page says that the violations are old (FR-153).
func TestSaveExclude(t *testing.T) {
	d, file := newSaving(t, draftRules)
	for list, want := range map[string]any{`["**/gen"]`: nil, `["**/gen", "out/**"]`: true} {
		writeFile(t, file, with(`"version": 1`, `"version": 1, "exclude": `+list), 0o644)
		d.take("save", "")
		d.answers("take")
		if got := d.mode().Get("rescan"); got != want {
			t.Errorf("exclude %s: rescan is %v", list, got)
		}
		d.take("undo", "")
		if d.mode().Has("rescan") {
			t.Error("rescan stays after an undo")
		}
	}
}

// TestSaveOverHTTP: a save over the server, and check then reports what the app showed (FR-153).
func TestSaveOverHTTP(t *testing.T) {
	e, p, file := editProject(t)
	writeFile(t, file, editRules, 0o644)
	_, errOut := editWith(t, func(ed *editing) {
		ed.step("/draft?at=0", strings.Replace(editRules, "package:a", "package:b", 1), 200)
		if got := ed.step("/save?at=1", "", 200); !strings.Contains(got, `"saved":`) {
			t.Errorf("the answer is %s", got)
		}
		must(t, os.Remove(file))
		ed.step("/save?at=2", "", 200)
		ed.step("/save/anew?at=2", "", 200)
		ed.step("/save/other?at=3", "", 404)
		ed.step("/save?at=0", "", 409)
	}, "--no-browser", p)
	if !strings.Contains(read(t, file), "package:b") {
		t.Errorf("%s %s", errOut, read(t, file))
	}
	_ = e
}
