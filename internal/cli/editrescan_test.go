package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// movedModel is draftModel after B.java moved from package b to package c, where it also uses A.
const movedModel = `{"nodes": [{"n": "m", "k": "module"},
	{"n": "a", "k": "package", "p": 0}, {"n": "A.java", "k": "file", "p": 1, "path": "a/A.java"}, {"n": "A", "k": "class", "p": 2, "q": "a.A"},
	{"n": "c", "k": "package", "p": 0}, {"n": "B.java", "k": "file", "p": 4, "path": "c/B.java"}, {"n": "B", "k": "class", "p": 5, "q": "c.B"}],
	"edgeKinds": ["uses"], "edges": [[3, 6, 0, 1, [1]], [6, 3, 0, 1, [2]]]}`

var bothWays = `{"version": 1, "views": [{"id": "v", "name": "V", "groups": [{"id": "one", "name": "One", "match": ["package:a"]},
	{"id": "two", "name": "Two", "match": ["package:b"]}, {"id": "three", "name": "Three", "match": ["package:c"]}],
	"rules": [{"id": "r", "kind": "forbid", "from": "one", "to": "two"}, {"id": "s", "kind": "forbid", "from": "three", "to": "one"}]}]}`

func modelOf(t *testing.T, text string) *checkModel {
	t.Helper()
	v, err := jsonv.Parse(text)
	must(t, err)
	root := v.(*jsonv.Object)
	nodes, _ := root.Get("nodes").([]any)
	return &checkModel{text: text, root: root, nodes: nodes, graph: arch.NewGraph(root)}
}

// scans makes each rescan give this model or this error. It returns the globs the scans left out.
func (d *drafting) scans(text string, err error) *[]string {
	var globs []string
	d.scan = func(r *checkRun, _ io.Writer) (*checkModel, error) {
		globs = append([]string{}, excludesOf(r)...)
		if err != nil {
			return nil, err
		}
		return modelOf(d.t, text), nil
	}
	return &globs
}

func (d *drafting) rescan(how string) *jsonv.Object {
	d.t.Helper()
	state, err := d.do(edit.Step{What: "rescan", How: how, At: -1})
	must(d.t, err)
	v, err := jsonv.Parse(state)
	must(d.t, err)
	return v.(*jsonv.Object)
}

func (d *drafting) step(how string) {
	d.t.Helper()
	must(d.t, d.try(edit.Step{What: "rescan", How: how}))
}

func (d *drafting) whats(field string) string {
	d.t.Helper()
	x, ok := d.last.Get("rescanned").(*jsonv.Object)
	if !ok {
		d.t.Fatalf("no result in %s", jsonv.Write(d.last))
	}
	var out []string
	for _, p := range x.Get(field).([]any) {
		out = append(out, p.(*jsonv.Object).Get("what").(string))
	}
	return strings.Join(out, ", ")
}

// TestRescan: the new model comes with its own step, the draft and its undo steps stay, and the answer says which
// violations appeared and went away (FR-155).
func TestRescan(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", bothWays) // A breaks a rule now, and B after it moved
	d.scans(movedModel, nil)
	if got := d.rescan(""); got.Get("done") != true || d.at != 1 {
		t.Fatalf("at %d: %s", d.at, jsonv.Write(got))
	}
	if d.model.text != draftModel {
		t.Error("the model changed before the page asked for it")
	}
	d.step("show")
	d.says(2, true, false, true)
	d.effect(1, 1)
	if got := d.whats("appeared") + " | " + d.whats("gone"); got != "B.java → A.java | A.java → B.java" {
		t.Errorf("appeared | gone: %s", got)
	}
	if d.last.Get("model") == nil || d.mode().Has("scanning") || d.mode().Get("scan") != 1.0 {
		t.Errorf("%s", jsonv.Write(d.last))
	}
	d.take("undo", "") // in the new model, where the group two is empty
	d.says(3, false, true, false)
}

// TestRescanFails: the message of the scan comes back, and the model and the draft stay (FR-155).
func TestRescanFails(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.scans("", bad("no Java files\nfound"))
	if got := d.rescan(""); got.Get("problem") != "no Java files\nfound" || got.Has("done") || d.at != 0 || d.model.text != draftModel {
		t.Errorf("%s", jsonv.Write(got))
	}
	var refused *edit.Refused
	if err := d.try(edit.Step{What: "rescan", How: "show"}); !errors.As(err, &refused) {
		t.Errorf("there is no scan to show: %v", err)
	}
}

// TestRescanBesideTheDraft: steps are taken while the scan runs, a second request waits for the same scan, and a page
// that loads meanwhile learns of it (FR-155).
func TestRescanBesideTheDraft(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.patience = time.Millisecond
	goOn, scans := make(chan struct{}), 0
	d.scan = func(*checkRun, io.Writer) (*checkModel, error) {
		scans++
		<-goOn
		return modelOf(t, movedModel), nil
	}
	for _, how := range []string{"", "", "wait"} {
		if got := d.rescan(how); got.Get("running") != true {
			t.Errorf("rescan %q: %s", how, jsonv.Write(got))
		}
	}
	d.take("draft", matching)
	d.says(1, true, false, true)
	d.effect(1, 0)
	if d.mode().Get("scanning") != true || d.last.Has("model") {
		t.Errorf("%s", jsonv.Write(d.last))
	}
	close(goOn)
	d.patience = time.Minute
	if got := d.rescan("wait"); got.Get("done") != true || scans != 1 {
		t.Errorf("%d scans: %s", scans, jsonv.Write(got))
	}
	if d.step("show"); d.run().arch == nil || !strings.Contains(d.views(), `"match":["package:b"]`) {
		t.Errorf("the draft is gone: %s", d.views())
	}
	if got := d.rescan("wait"); got.Get("done") != true {
		t.Errorf("after another tab showed it: %s", jsonv.Write(got))
	}
}

// TestRescanExclude: the exclude list of the draft counts, so that the note on an old scan goes (FR-155).
func TestRescanExclude(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", draftRules) // the same draft
	must(t, d.change(rootOf(t, strings.Replace(draftRules, `"version": 1`, `"version": 1, "exclude": ["b/**"]`, 1))))
	globs := d.scans(movedModel, nil)
	if !d.scannedOther() {
		t.Fatal("the list is not another one")
	}
	d.rescan("")
	d.step("show")
	if strings.Join(*globs, " ") != "**/gen b/**" || d.mode().Has("rescan") {
		t.Errorf("%v %s", *globs, jsonv.Write(d.mode()))
	}
	if d.take("undo", ""); d.mode().Get("rescan") != true {
		t.Error("the former list is not the one of the scan")
	}
}

// TestRescanNamesTheFile: what happened to the architecture file meanwhile is named, and the draft stays (FR-155).
func TestRescanNamesTheFile(t *testing.T) {
	for _, x := range []struct{ text, want string }{{draftRules, ""}, {strings.ReplaceAll(draftRules, ", ", " , "), ""}, {assigned, "changed"}, {"", "gone"}, {"{", "broken"}} {
		d, file := newSaving(t, draftRules)
		if x.text == "" {
			must(t, os.Remove(file))
		} else {
			writeFile(t, file, x.text, 0o644)
		}
		d.scans(draftModel, nil)
		before := jsonv.Write(d.run().arch.Root)
		d.rescan("")
		d.step("show")
		o := d.last.Get("rescanned").(*jsonv.Object)
		if got, _ := o.Get("outside").(string); got != x.want || o.Has("why") != (x.want == "broken") {
			t.Errorf("%q: %s", x.want, jsonv.Write(o))
		}
		if o.Has("changes") != (x.want == "changed") || x.want == "changed" && o.Get("changes") != 1.0 {
			t.Errorf("%q: the number of changes: %s", x.want, jsonv.Write(o))
		}
		if jsonv.Write(d.run().arch.Root) != before {
			t.Errorf("%q: the draft changed", x.want)
		}
	}
	d, file := newSaving(t, "")
	writeFile(t, file, draftRules, 0o644)
	d.scans(draftModel, nil)
	d.rescan("")
	if d.step("show"); d.last.Get("rescanned").(*jsonv.Object).Get("outside") != "changed" {
		t.Errorf("a file that is there now: %s", jsonv.Write(d.last))
	}
}

// TestRescanOtherTab: a tab with the former model gets the new one with its next answer, also with a refusal (FR-155).
func TestRescanOtherTab(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.scans(movedModel, nil)
	d.rescan("")
	d.step("show")
	state, err := d.do(edit.Step{What: "undo", At: 0, Scan: 0})
	if !errors.Is(err, edit.ErrStale) || !strings.HasPrefix(state, `{"model":{"nodes"`) {
		t.Errorf("%v %.60s", err, state)
	}
	v, err := jsonv.Parse(state)
	must(t, err)
	if v.(*jsonv.Object).Get("edit") == nil {
		t.Error("no state")
	}
	if err := d.try(edit.Step{What: "undo", Scan: 1}); err != nil || d.last.Has("model") {
		t.Errorf("a tab with this model: %v", err)
	}
	if _, err := d.do(edit.Step{What: "rescan", How: "x"}); !errors.Is(err, edit.ErrUnknown) {
		t.Errorf("unknown: %v", err)
	}
}

// TestScanAgain: a rescan reads the folders with the options of the first scan (FR-155).
func TestScanAgain(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	r := &checkRun{checkOptions: &checkOptions{inputs: []string{dir}}}
	if _, err := scanAgain(r, io.Discard); err == nil || !strings.Contains(err.Error(), "not a directory: "+dir) {
		t.Errorf("%v", err)
	}
}

func rootOf(t *testing.T, text string) *jsonv.Object {
	t.Helper()
	v, err := jsonv.Parse(text)
	must(t, err)
	return v.(*jsonv.Object)
}
