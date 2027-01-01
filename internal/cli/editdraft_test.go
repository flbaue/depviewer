package cli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// draftModel has the packages a and b. A type in a uses one in b.
const draftModel = `{"nodes": [{"n": "m", "k": "module"},
	{"n": "a", "k": "package", "p": 0}, {"n": "A.java", "k": "file", "p": 1, "path": "a/A.java"}, {"n": "A", "k": "class", "p": 2, "q": "a.A"},
	{"n": "b", "k": "package", "p": 0}, {"n": "B.java", "k": "file", "p": 4, "path": "b/B.java"}, {"n": "B", "k": "class", "p": 5, "q": "b.B"}],
	"edgeKinds": ["uses"], "edges": [[3, 6, 0, 1, [1]]]}`

const draftRules = `{"version": 1, "x-root": [1], "current": "v", "views": [{"id": "v", "name": "V", "x-view": true,
	"groups": [{"id": "one", "name": "One", "x-group": "g", "match": ["package:a"]}, {"id": "two", "name": "Two"}], "assign": {},
	"rules": [{"id": "r", "kind": "forbid", "from": "one", "to": "two"}]}]}`

// drafting is an app on draftModel without a server.
type drafting struct {
	t *testing.T
	*editApp
	last *jsonv.Object // the latest answer
}

// newDrafting opens rules, or a project without an architecture file for "". baseline lists fingerprints.
func newDrafting(t *testing.T, rules string, baseline ...string) *drafting {
	t.Helper()
	v, err := jsonv.Parse(draftModel)
	must(t, err)
	root := v.(*jsonv.Object)
	nodes, _ := root.Get("nodes").([]any)
	r := &checkRun{checkOptions: &checkOptions{rules: "a.json"}, inBaseline: map[string]bool{}, checked: map[*jsonv.Object]bool{}, patterned: map[*jsonv.Object]bool{}}
	r.scan.exclude = []string{"**/gen"}
	for _, f := range baseline {
		r.inBaseline[f] = true
	}
	if rules != "" {
		parsed, err := jsonv.Parse(rules)
		must(t, err)
		r.arch, err = arch.FromJSON("a.json", rules, parsed)
		must(t, err)
		must(t, r.pickViews())
	}
	d := &drafting{t: t, editApp: newEditApp(r, &checkModel{text: draftModel, root: root, nodes: nodes, graph: arch.NewGraph(root)}, "", sinceOptions{})}
	d.since(func(string) (*baseFile, error) { return nil, errors.New("no Git") })
	return d
}

// since makes this the base of the changes.
func (d *drafting) since(read func(string) (*baseFile, error)) {
	d.readBase, d.base = read, nil
	d.refreshBase()
}

// try takes a step on the current state and returns its error.
func (d *drafting) try(s edit.Step) error {
	d.t.Helper()
	s.At = d.at
	state, err := d.do(s)
	d.last = nil
	if state != "" {
		v, e := jsonv.Parse(state)
		must(d.t, e)
		d.last = v.(*jsonv.Object)
	}
	return err
}

func (d *drafting) take(what, body string) {
	d.t.Helper()
	if err := d.try(edit.Step{What: what, Body: body}); err != nil {
		d.t.Fatalf("%s: %v", what, err)
	}
}

func (d *drafting) mode() *jsonv.Object { return d.last.Get("edit").(*jsonv.Object) }

// says compares at, undo, redo and unsaved of the latest answer.
func (d *drafting) says(at float64, undo, redo, unsaved bool) {
	d.t.Helper()
	m := d.mode()
	got := []any{m.Get("at"), m.Get("undo"), m.Get("redo"), m.Get("unsaved")}
	if want := []any{at, undo, redo, unsaved}; !reflect.DeepEqual(got, want) {
		d.t.Errorf("at, undo, redo, unsaved: %v, want %v", got, want)
	}
}

// effect compares how many violations the latest step added and removed.
func (d *drafting) effect(added, removed float64) {
	d.t.Helper()
	if a, r := d.last.Get("added"), d.last.Get("removed"); a != added || r != removed {
		d.t.Errorf("added %v, removed %v, want %v and %v", a, r, added, removed)
	}
}

func (d *drafting) views() string { return jsonv.Write(d.last.Get("views")) }

// with is draftRules after a replacement.
func with(old, new string) string { return strings.Replace(draftRules, old, new, 1) }

var (
	assigned = with(`"assign": {}`, `"assign": {"P:m:b": "two"}`)
	matching = with(`"name": "Two"`, `"name": "Two", "match": ["package:b"]`)
)

// TestDraftResolvesAndChecks: after a change the core places what the patterns select and checks the rules (FR-151).
func TestDraftResolvesAndChecks(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", matching)
	d.says(1, true, false, true)
	d.effect(1, 0)
	if v := d.views(); !strings.Contains(v, `"matched":{"P:m:a":"one","P:m:b":"two"}`) || !strings.Contains(v, `"edges":[[3,6]]`) {
		t.Errorf("the views are %s", v)
	}
	d.take("draft", assigned)
	d.effect(0, 0) // the same violation, now by an assignment
	d.take("draft", draftRules)
	d.effect(0, 1)
}

// TestDraftUndo: three changes and three undos give the opened state, and a redo brings the first back (FR-151).
func TestDraftUndo(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("undo", "")
	d.says(0, false, false, false)
	opened := d.views()
	d.take("draft", assigned)
	first := d.views()
	d.take("draft", matching)
	d.take("draft", with(`"name": "V"`, `"name": "W"`))
	d.take("undo", "")
	d.effect(1, 0)
	d.take("undo", "")
	d.take("undo", "")
	d.says(6, false, true, false)
	if d.views() != opened {
		t.Errorf("after three undos: %s", d.views())
	}
	d.take("redo", "")
	d.says(7, true, true, true)
	if d.views() != first {
		t.Errorf("after a redo: %s", d.views())
	}
	d.take("draft", matching) // a change after an undo ends the redo steps
	d.says(8, true, false, true)
	d.take("redo", "")
	d.says(8, true, false, true)
}

// TestDraftDiscard: discard returns to the opened state at once, and redo leads back (FR-151).
func TestDraftDiscard(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", assigned)
	d.take("draft", matching)
	d.take("discard", "")
	d.says(3, false, true, false)
	d.effect(0, 1)
	d.take("discard", "")
	d.says(3, false, true, false)
	d.take("redo", "")
	d.says(4, true, true, true)
}

// TestDraftSame: a draft that is as before is no step (FR-151).
func TestDraftSame(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", draftRules)
	d.says(0, false, false, false)
}

// TestDraftStale: a page that shows an older state changes nothing and gets the present one (FR-151).
func TestDraftStale(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", assigned)
	for _, what := range []string{"draft", "undo", "redo", "discard", "start"} {
		for _, at := range []int{0, 2, -1} {
			state, err := d.do(edit.Step{What: what, How: "empty", At: at, Body: matching})
			if !errors.Is(err, edit.ErrStale) || !strings.Contains(state, `"at":1`) || !strings.Contains(state, `"problem":"the draft changed in another tab`) || !strings.Contains(state, `"P:m:b":"two"`) {
				t.Errorf("%s at %d: %v %s", what, at, err, state)
			}
		}
	}
	if d.at != 1 || len(d.steps) != 2 {
		t.Errorf("at %d with %d steps", d.at, len(d.steps))
	}
}

// TestDraftRefuses: what check would reject as a file never reaches the draft (FR-151).
func TestDraftRefuses(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", assigned)
	for body, want := range map[string]string{
		"{":                                 "",
		"[]":                                `"views"`,
		"{}":                                `"views"`,
		`{"views": 1}`:                      `"views"`,
		`{"views": [1]}`:                    "every view must be an object",
		with(`"package:a"`, `"packages:a"`): "packages:a",
		with(`, {"id": "two", "name": "Two"}`, ""):   `unknown group "two"`,
		with(`"kind": "forbid"`, `"kind": "other"`):  "other",
		with(`"views": [`, `"views": [{"id": "v"},`): "used twice",
	} {
		err := d.try(edit.Step{What: "draft", Body: body})
		var refused *edit.Refused
		if !errors.As(err, &refused) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", body, err, want)
			continue
		}
		d.says(1, true, false, true)
		if p, _ := d.last.Get("problem").(string); p != err.Error() || !strings.Contains(d.views(), `"P:m:b":"two"`) {
			t.Errorf("%s: %q %s", body, p, d.views())
		}
	}
}

// TestDraftKeepsTheFilesFields: only the views come from the page. Everything else is the file's, and unknown
// fields of a view, a group and a rule stay (FR-151).
func TestDraftKeepsTheFilesFields(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", strings.Replace(assigned, `"version": 1, "x-root": [1], "current": "v"`, `"version": 9, "x-other": 1, "current": "w"`, 1))
	got := jsonv.Write(d.steps[d.pos].arch.Root)
	want, err := jsonv.Parse(assigned)
	must(t, err)
	if got != jsonv.Write(want) {
		t.Errorf("the draft is %s", got)
	}
	d.take("draft", `{"views": [{"id": "w", "groups": [], "assign": {}}]}`)
	if r := d.steps[d.pos].arch.Root; r.Has("current") || !r.Has("x-root") {
		t.Errorf("without its view, current stays: %s", jsonv.Write(r))
	}
}

// TestDraftStart: a start is a step, so undo leads back to the two starts (FR-151).
func TestDraftStart(t *testing.T) {
	for how, want := range map[string]string{"draft": `"id":"no-cycles"`, "empty": `"groups":[]`} {
		d := newDrafting(t, "")
		must(t, d.try(edit.Step{What: "start", How: how}))
		d.says(1, true, false, true)
		if v := d.views(); !strings.Contains(v, want) || !strings.Contains(v, `"exclude":["**/gen"]`) || d.mode().Has("start") {
			t.Errorf("%s: %s", how, v)
		}
		if err := d.try(edit.Step{What: "start", How: how}); !errors.Is(err, edit.ErrStarted) {
			t.Errorf("%s: a second start: %v", how, err)
		}
		d.take("undo", "")
		d.says(2, false, true, false)
		if !d.mode().Has("start") || d.last.Get("views") != nil {
			t.Errorf("%s: after an undo: %s", how, jsonv.Write(d.last))
		}
		d.take("redo", "")
		if v := d.views(); !strings.Contains(v, want) {
			t.Errorf("%s: after a redo: %s", how, v)
		}
	}
}

// TestDraftUnknownStart: any other start is an error and no step (FR-151).
func TestDraftUnknownStart(t *testing.T) {
	d := newDrafting(t, "")
	if err := d.try(edit.Step{What: "start", How: "other"}); !errors.Is(err, edit.ErrUnknown) || d.at != 0 {
		t.Errorf("an unknown start: %v", err)
	}
}

// TestDraftStartsWithAGroup: without a start, the first change makes the architecture. It takes the globs of
// --exclude and all fields of an imported file (FR-151).
func TestDraftStartsWithAGroup(t *testing.T) {
	d := newDrafting(t, "")
	d.take("draft", `{"views": [{"id": "w", "name": "View 1", "groups": [], "assign": {}}]}`)
	if got, want := jsonv.Write(d.steps[1].arch.Root), `{"version":1,"exclude":["**/gen"],"views":[{"id":"w","name":"View 1","groups":[],"assign":{}}],"current":"w"}`; got != want {
		t.Errorf("the draft is %s, want %s", got, want)
	}
	d.take("undo", "")
	d.take("draft", strings.Replace(draftRules, `"x-root": [1]`, `"x-root": [1], "exclude": ["mine"]`, 1))
	if got := jsonv.Write(d.steps[1].arch.Root); !strings.Contains(got, `"x-root":[1]`) || !strings.Contains(got, `"exclude":["mine"]`) || !strings.Contains(got, `"current":"v"`) {
		t.Errorf("after an import: %s", got)
	}
}

// TestDraftBaseline: what the baseline accepts stays accepted after a step, and does not count as added (FR-151, FR-143).
func TestDraftBaseline(t *testing.T) {
	d := newDrafting(t, draftRules)
	d.take("draft", assigned)
	r := d.steps[1]
	fp := r.check(d.model, os.Stderr).all[0].Fingerprint
	d = newDrafting(t, draftRules, fp)
	d.take("draft", assigned)
	d.effect(0, 0)
	if !strings.Contains(d.views(), `"baselined":true`) {
		t.Errorf("the violation is not accepted: %s", d.views())
	}
}

// TestDraftIsWhatCheckReports: the draft as a file gives in check the violations the app showed, a reload shows the
// draft, and neither a file nor a second scan comes of it (FR-151).
func TestDraftIsWhatCheckReports(t *testing.T) {
	_, p, file := editProject(t)
	writeFile(t, file, editRules, 0o644)
	draft := strings.Replace(editRules, "package:a", "package:b", 1)
	code, errOut := editWith(t, func(ed *editing) {
		must(t, os.RemoveAll(filepath.Join(p, "src"))) // a scan would now fail
		if got := ed.step("/draft?at=0", draft, 200); !strings.Contains(got, `"violations":[{`) || !strings.Contains(got, `"added":1`) {
			t.Errorf("the answer is %s", got)
		}
		if html := ed.page(); !strings.Contains(html, `package:b`) || !strings.Contains(html, `const E = {"at":1,"undo":true,"redo":false,"unsaved":true,`) {
			t.Errorf("a reload shows %s", html)
		}
		ed.step("/draft?at=0", editRules, 409)
		ed.step("/draft?at=1", "{", 422)
		ed.step("/undo?at=1", "", 200)
	}, "--no-browser", p)
	if code != 0 || read(t, file) != editRules {
		t.Errorf("%d %s", code, errOut)
	}
}
