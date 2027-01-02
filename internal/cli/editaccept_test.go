package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Accepting violations in edit mode (spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md).

// The fingerprint of the violation of assigned, one that is gone, and one of a view without rules.
const (
	nowBroken = "v|r|T:m:a.A|T:m:b.B"
	longGone  = "v|r|T:m:a.Old|T:m:b.B"
	elsewhere = "w|r|T:m:a.A|T:m:b.B"
)

// newAccepting is a saved draft with a violation, and its files: the architecture and the baseline with these lines.
func newAccepting(t *testing.T, skipped string, baseline ...string) (*drafting, string, string) {
	t.Helper()
	d, file := newSaving(t, assigned)
	base := filepath.Join(filepath.Dir(file), "baseline.json")
	list := make([]any, len(baseline))
	r := d.steps[0]
	for i, f := range baseline {
		list[i] = f
		r.inBaseline[f] = true
	}
	r.baselineIn = baseline
	writeFile(t, base, jsonv.Write(list), 0o644)
	r.baseline, r.newBaseline, r.given = base, true, map[string]bool{"baseline": true}
	v, err := jsonv.Parse("[" + skipped + "]")
	must(t, err)
	d.model.root.Set("format", 1.0).Set("skipped", v)
	return d, file, base
}

// offer is what the latest answer says about accepting, and how many violations and entries it lists.
func (d *drafting) offer() (o *jsonv.Object, added, dropped, still int) {
	d.t.Helper()
	o, ok := d.last.Get("accept").(*jsonv.Object)
	if !ok {
		d.t.Fatalf("no numbers in %s", jsonv.Write(d.last))
	}
	sum := func(key string) (n int) {
		for _, x := range o.Get(key).([]any) {
			n += int(jsonv.Int(x.(*jsonv.Object).Get("count")))
		}
		return n
	}
	return o, sum("added"), len(o.Get("dropped").([]any)), sum("still")
}

func (d *drafting) writes(skipped bool) {
	d.t.Helper()
	o, _, _, _ := d.offer()
	if err := d.try(edit.Step{What: "accept", How: "write", Body: fmt.Sprintf(`{"id": %q, "skipped": %v}`, o.Get("id"), skipped)}); err != nil {
		d.t.Fatal(err)
	}
}

func (d *drafting) problem(want string) {
	d.t.Helper()
	if got, _ := d.last.Get("problem").(string); want == "" && got != "" || !strings.Contains(got, want) {
		d.t.Errorf("the problem is %q, want %q", got, want)
	}
}

// TestAccept: the numbers write nothing. The second request writes the file, and every state of the draft then has it.
func TestAccept(t *testing.T) {
	d, _, base := newAccepting(t, "", longGone, elsewhere)
	before := read(t, base)
	d.take("accept", "")
	o, added, dropped, still := d.offer()
	if added != 1 || dropped != 1 || still != 0 || jsonv.Int(o.Get("others")) != 1 {
		t.Errorf("the numbers: %s", jsonv.Write(o))
	}
	hasAll(t, "what", jsonv.Write(o), `"rule":"r"`, `"what":"A.java → B.java"`, `"at":"a/A.java:1"`, `"edge":[3,6]`, `"what":"Old → B.java"`)
	d.says(0, false, false, false)
	if read(t, base) != before {
		t.Fatal("the numbers wrote the file")
	}
	d.writes(false)
	d.problem("")
	if got, want := read(t, base), "[\n  \""+nowBroken+"\",\n  \""+elsewhere+"\"\n]\n"; got != want {
		t.Errorf("the file is %s, want %s", got, want)
	}
	if d.last.Get("wrote") == nil || !strings.Contains(d.views(), `"baselined":true`) {
		t.Errorf("the answer is %s", jsonv.Write(d.last))
	}
	d.says(1, false, false, false)
}

// TestAcceptStays: undo does not take a baseline back, and a second time there is nothing to accept.
func TestAcceptStays(t *testing.T) {
	d, _, _ := newAccepting(t, "")
	d.take("accept", "")
	d.writes(false)
	d.take("draft", draftRules)
	d.take("undo", "")
	if !strings.Contains(d.views(), `"baselined":true`) {
		t.Error("undo leads to a state without the new baseline")
	}
	d.take("accept", "")
	if _, added, dropped, still := d.offer(); added != 0 || dropped != 0 || still != 1 {
		t.Errorf("a second time: %d %d %d", added, dropped, still)
	}
}

// TestAcceptKeepsRedo: a state that was undone before has the new baseline, too.
func TestAcceptKeepsRedo(t *testing.T) {
	d, _, _ := newAccepting(t, "")
	d.take("draft", strings.Replace(assigned, `"name": "V"`, `"name": "Other"`, 1))
	d.take("undo", "")
	d.take("accept", "")
	d.writes(false)
	d.take("redo", "")
	if !strings.Contains(d.views(), `"baselined":true`) || !strings.Contains(d.views(), `"name":"Other"`) {
		t.Errorf("redo leads to %s", d.views())
	}
}

// TestAcceptOnlySaved: with an unsaved change, another architecture file or another exclude list than the scan had, nothing is written.
func TestAcceptOnlySaved(t *testing.T) {
	for _, c := range []struct {
		name, want string
		change     func(d *drafting, file string)
	}{
		{"unsaved", "save first", func(d *drafting, _ string) { d.take("draft", draftRules) }},
		{"changed", "changed", func(d *drafting, file string) { writeFile(d.t, file, draftRules, 0o644) }},
		{"gone", "gone", func(d *drafting, file string) { must(d.t, os.Remove(file)) }},
		{"broken", "cannot be used", func(d *drafting, file string) { writeFile(d.t, file, "{", 0o644) }},
		{"rescan", "exclude", func(d *drafting, _ string) { d.excludes = nil }},
		{"no option", "--baseline", func(d *drafting, _ string) { delete(d.steps[0].given, "baseline") }},
	} {
		d, file, base := newAccepting(t, "")
		d.take("accept", "")
		o, _, _, _ := d.offer()
		c.change(d, file)
		d.take("accept", "")
		d.problem(c.want)
		d.lacks("accept", "wrote")
		if err := d.try(edit.Step{What: "accept", How: "write", Body: fmt.Sprintf(`{"id": %q}`, o.Get("id"))}); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		d.problem(c.want)
		if got := read(t, base); got != "[]" {
			t.Errorf("%s: wrote %s", c.name, got)
		}
	}
}

// TestAcceptSameValues: a file that was only formatted anew holds the saved rules.
func TestAcceptSameValues(t *testing.T) {
	d, file, _ := newAccepting(t, "")
	writeFile(t, file, strings.ReplaceAll(assigned, ", ", " , "), 0o644)
	d.take("accept", "")
	d.offer()
}

// TestAcceptChangedMeanwhile: when the baseline changed after the numbers, the answer has new ones and nothing is written.
func TestAcceptChangedMeanwhile(t *testing.T) {
	d, _, base := newAccepting(t, "")
	d.take("accept", "")
	other := `["` + longGone + `"]`
	writeFile(t, base, other, 0o644)
	d.writes(false)
	d.problem("changed meanwhile")
	if _, _, dropped, _ := d.offer(); dropped != 1 || read(t, base) != other {
		t.Errorf("%d dropped, the file is %s", dropped, read(t, base))
	}
	d.writes(false)
	d.problem("")
	writeFile(t, base, "{}", 0o644)
	d.take("accept", "")
	d.problem("a baseline is a JSON array")
}

// TestAcceptSkipped: code the scan skipped is named, and has to be confirmed.
func TestAcceptSkipped(t *testing.T) {
	d, _, base := newAccepting(t, skippedDart)
	d.take("accept", "")
	o, _, _, _ := d.offer()
	hasAll(t, "skipped", jsonv.Write(o.Get("skipped")), `"module":"app"`, `"language":"dart"`, "no supported Dart SDK found")
	d.writes(false)
	d.problem("skipped code")
	if read(t, base) != "[]" {
		t.Error("wrote without the confirmation")
	}
	d.writes(true)
	d.problem("")
	if !strings.Contains(read(t, base), nowBroken) {
		t.Errorf("the file is %s", read(t, base))
	}
}

// TestAcceptCannotWrite: a read-only file stays, and the app says why.
func TestAcceptCannotWrite(t *testing.T) {
	d, _, base := newAccepting(t, "")
	must(t, os.Chmod(base, 0o444))
	d.take("accept", "")
	d.writes(false)
	d.problem("read-only")
	if d.last.Get("unwritten") != true {
		t.Error("the answer does not say that the file was not written")
	}
	if read(t, base) != "[]" || strings.Contains(d.views(), "baselined") {
		t.Error("the file or the draft changed")
	}
	for _, s := range []edit.Step{{What: "accept", How: "other"}, {What: "accept", How: "write", Body: "{"}} {
		if d.try(s) == nil {
			t.Errorf("%v is no step", s)
		}
	}
}

// TestAcceptLink: a link stays a link, and one that leads nowhere is refused, as its file is not known.
func TestAcceptLink(t *testing.T) {
	d, _, base := newAccepting(t, "")
	target := filepath.Join(filepath.Dir(base), "shared.json")
	must(t, os.Rename(base, target))
	must(t, os.Symlink("shared.json", base))
	d.take("accept", "")
	must(t, os.Rename(target, target+".away"))
	d.writes(false)
	d.problem(base + " is a link to a file that cannot be read")
	must(t, os.Rename(target+".away", target))
	d.take("accept", "")
	d.writes(false)
	d.problem("")
	if link, err := os.Readlink(base); err != nil || link != "shared.json" || !strings.Contains(read(t, target), nowBroken) {
		t.Errorf("the link is %q, %v, the file %s", link, err, read(t, target))
	}
}

// TestAcceptWritten: once the file is replaced, the answer says so, whatever is in the file by then.
func TestAcceptWritten(t *testing.T) {
	d, _, _ := newAccepting(t, "")
	c, err := d.acceptance()
	must(t, err)
	c.text = "{"
	answer := jsonv.NewObject()
	d.writeBaseline(c, answer)
	if answer.Get("wrote") == nil || answer.Get("problem") != nil || !d.run().inBaseline[nowBroken] {
		t.Errorf("the answer is %s", jsonv.Write(answer))
	}
}

// TestAcceptIsUpdateBaseline: the file has the bytes check --update-baseline writes, also after a scan that skipped code,
// and the check then passes. A baseline that does not exist yet is made (FR-154).
func TestAcceptIsUpdateBaseline(t *testing.T) {
	for _, skip := range []bool{false, true} {
		e, p, file := editProject(t)
		writeFile(t, file, strings.Replace(editRules, "package:a", "package:b", 1), 0o644)
		more := []string{}
		if skip {
			t.Setenv("DEPVIEWER_GO", filepath.Join(e.dir, "nogo"))
			writeFile(t, filepath.Join(p, "tool", "go.mod"), "module example.com/tool\n", 0o644)
			writeFile(t, filepath.Join(p, "tool", "a.go"), "package tool\n", 0o644)
			more = append(more, "--allow-incomplete")
		}
		for _, had := range []string{"", `["other|r|x", "gone"]`} {
			app, cli := filepath.Join(e.dir, "app.json"), filepath.Join(e.dir, "cli.json")
			for _, f := range []string{app, cli} {
				_ = os.Remove(f)
				if had != "" {
					writeFile(t, f, had, 0o644)
				}
			}
			if code, _, errOut := scanWith(append([]string{"check", "--baseline", cli, "--update-baseline", p}, more...)...); code != 0 {
				t.Fatal(errOut)
			}
			acceptIn(t, app, p, skip)
			if got, want := read(t, app), read(t, cli); got != want || !strings.Contains(got, "|") {
				t.Errorf("skipped %v: %s, want %s", skip, got, want)
			}
			if code, out, _ := scanWith(append([]string{"check", "--baseline", app, p}, more...)...); code != 0 {
				t.Errorf("check exits %d: %s", code, out)
			}
		}
	}
}

// acceptIn opens the project with the baseline, and writes that after its numbers.
func acceptIn(t *testing.T, base, project string, skip bool) {
	t.Helper()
	_, missing := os.Stat(base)
	code, errOut := editWith(t, func(ed *editing) {
		v, err := jsonv.Parse(ed.step("/accept?at=0", "", 200))
		must(t, err)
		o, ok := v.(*jsonv.Object).Get("accept").(*jsonv.Object)
		if !ok {
			t.Errorf("no numbers: %s", jsonv.Write(v))
			return
		}
		if _, err := os.Stat(base); missing != nil && err == nil {
			t.Error("the numbers made the file")
		}
		ed.step("/accept/write?at=0", fmt.Sprintf(`{"id": %q, "skipped": %v}`, o.Get("id"), skip), 200)
	}, "--no-browser", "--baseline", base, project)
	if code != 0 {
		t.Fatal(errOut)
	}
}

// TestAcceptAfterRevert: a baseline changed outside the app, such as with Git, counts from the next step or reload on.
func TestAcceptAfterRevert(t *testing.T) {
	d, _, base := newAccepting(t, "")
	d.take("accept", "")
	d.writes(false)
	for _, gone := range []bool{false, true} {
		if gone {
			must(t, os.Remove(base))
		} else {
			writeFile(t, base, "[]", 0o644)
		}
		d.template = filepath.Join(filepath.Dir(base), "t.html")
		writeFile(t, d.template, "/*DEPS_DATA*/null /*DEPS_VIEWS*/null /*DEPS_EDIT*/null", 0o644)
		html, err := d.page()
		must(t, err)
		hasAll(t, "page", html, `"open":1`, `"accepted":0`, fmt.Sprintf(`"new":%v`, gone))
	}
	writeFile(t, base, `["`+nowBroken+`"]`, 0o644)
	d.take("draft", draftRules)
	d.take("undo", "")
	hasAll(t, "answer", jsonv.Write(d.last), `"open":0`, `"accepted":1`)
	d.effect(0, 0)
	writeFile(t, base, "{", 0o644)
	d.take("redo", "")
	hasAll(t, "a broken file", jsonv.Write(d.last), `"new":false`, `"gone":1`, `"problem":"`+base+`: invalid JSON`)
	writeFile(t, base, "[]", 0o644)
	d.take("undo", "")
	if got := jsonv.Write(d.last); strings.Contains(got, `"problem"`) || !strings.Contains(got, `"open":1`) {
		t.Errorf("the corrected file: %s", got)
	}
}

// TestAcceptResolvedFields: fields a file has from a resolved view are no change of it.
func TestAcceptResolvedFields(t *testing.T) {
	d, file, _ := newAccepting(t, "")
	writeFile(t, file, strings.Replace(assigned, `"name": "V"`, `"name": "V", "violations": []`, 1), 0o644)
	d.take("accept", "")
	d.offer()
}
