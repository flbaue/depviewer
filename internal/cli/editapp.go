package cli

import (
	"io"
	"strings"
	"sync"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// editMarker is where the viewer learns that it runs in edit mode. A viewer file keeps null.
const editMarker = "/*DEPS_EDIT*/null"

// editApp is what depviewer edit serves: the scanned model and the architecture, nil until the user made a start.
type editApp struct {
	mu       sync.Mutex
	run      *checkRun
	model    *checkModel
	template string
	draft    *jsonv.Object // what init would write, nil when there is no code to draft from
}

func newEditApp(r *checkRun, m *checkModel, template string) *editApp {
	a := &editApp{run: r, model: m, template: template}
	if r.arch == nil {
		if d := arch.NewDraft(m.graph, r.scan.exclude); d != nil {
			a.draft = d.Root
		}
	}
	return a
}

// page is the viewer that check --out writes, in edit mode.
func (a *editApp) page() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	html, err := readTemplate(a.template)
	if err != nil {
		return "", fail("viewer template not found: " + a.template)
	}
	mode, views := jsonv.NewObject(), ""
	if a.run.arch == nil {
		mode.Set("start", jsonv.NewObject().Set("file", a.run.rules).Set("draft", a.draft != nil))
	} else {
		found := a.run.check(a.model, io.Discard)
		a.run.markAccepted(found.all)
		views = arch.Embed(a.run.arch.Root, a.model.nodes, found.byView, a.model.graph)
	}
	// Before the model is in the page, which could have the marker in a name.
	html = strings.Replace(html, editMarker, jsonv.Write(mode), 1)
	return fillTemplate(a.template, html, a.model.text, views, a.run.arch != nil)
}

// start takes the draft or an empty view as the architecture. It writes no file.
func (a *editApp) start(how string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if how != "empty" && (how != "draft" || a.draft == nil) {
		return edit.ErrUnknown
	}
	if a.run.arch != nil {
		return edit.ErrStarted
	}
	root := a.draft
	if how == "empty" {
		root = emptyArchitecture(a.run.scan.exclude)
	}
	ar, err := arch.FromJSON(a.run.rules, jsonv.Write(root), root)
	if err != nil {
		return err
	}
	r := &checkRun{checkOptions: a.run.checkOptions, arch: ar, inBaseline: a.run.inBaseline, baselineIn: a.run.baselineIn,
		checked: map[*jsonv.Object]bool{}, patterned: map[*jsonv.Object]bool{}}
	if err := r.pickViews(); err != nil {
		return err
	}
	a.run = r
	return nil
}

// emptyArchitecture has one view without groups, and the globs of --exclude, as a draft has them.
func emptyArchitecture(exclude []string) *jsonv.Object {
	root := jsonv.NewObject().Set("version", float64(arch.Version))
	if len(exclude) > 0 {
		globs := make([]any, len(exclude))
		for i, x := range exclude {
			globs[i] = x
		}
		root.Set("exclude", globs)
	}
	view := jsonv.NewObject().Set("id", "architecture").Set("name", "Architecture").Set("groups", []any{}).Set("assign", jsonv.NewObject())
	return root.Set("current", "architecture").Set("views", []any{view})
}
