package cli

import (
	"io"
	"sync"
	"time"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// editMarker is where the viewer learns that it runs in edit mode. A viewer file keeps null.
const editMarker = "/*DEPS_EDIT*/null"

// editApp is what depviewer edit serves: the scanned model and the draft with its undo steps. Only a save writes the file.
type editApp struct {
	mu       sync.Mutex
	model    *checkModel
	template string
	proposal *jsonv.Object // what init would write, nil when there is no code to draft from
	steps    []*draftState // the states of the draft, from the opened or saved one on. Without an architecture arch is nil
	pos      int           // the state that counts
	at       int           // its number in the session. Each step gives a new one, also an undo
	shown    *shownDraft   // of the state that counts, nil until it is needed
	excludes []string      // the globs the scan left out
	unread   string        // why the baseline cannot be read as it is now, or ""
	scans    int           // the number of the model, which each rescan that a page shows raises
	rescan   *rescan       // the scan that runs or that no page has shown yet
	scan     func(*checkRun, io.Writer) (*checkModel, error)
	log      io.Writer     // of a rescan
	patience time.Duration // how long a request waits for the scan. The page then asks again, as a browser gives up after some minutes
	reviewing
}

func newEditApp(r *checkRun, m *checkModel, template string, since sinceOptions) *editApp {
	first := &draftState{checkRun: r}
	if r.arch != nil {
		first.file = knownFile{r.arch.Text, r.arch.Root}
	}
	a := &editApp{model: m, template: template, steps: []*draftState{first}, excludes: excludesOf(r), scan: scanAgain, log: io.Discard, patience: 20 * time.Second,
		reviewing: reviewing{readBase: since.base, opened: first.file, kept: map[string]bool{}, lists: map[bool]*changeList{}}}
	a.refreshBase()
	if r.arch == nil {
		if d := arch.NewDraft(m.graph, r.scan.exclude); d != nil {
			a.proposal = d.Root
		}
	}
	return a
}

// page is the viewer that check --out writes, in edit mode, with the draft as it is.
func (a *editApp) page() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	html, err := readTemplate(a.template)
	if err != nil {
		return "", fail("viewer template not found: " + a.template)
	}
	a.refreshBaseline()
	a.refreshBase()
	return fillTemplate(a.template, html, a.model.text, a.show().views, a.run().arch != nil, jsonv.Write(a.mode()))
}

// mode is what the page knows about the draft: the number of its state, whether there is a step back and forth, and
// the starts while there is no architecture. rescan: the scan had other globs in exclude. baseline: only with --baseline.
// scan is the number of the model, and scanning says that a rescan runs or waits to be shown.
func (a *editApp) mode() *jsonv.Object {
	m := jsonv.NewObject().Set("at", float64(a.at)).Set("undo", a.pos > 0).Set("redo", a.pos < len(a.steps)-1).Set("unsaved", a.pos > 0)
	if a.scans > 0 {
		m.Set("scan", float64(a.scans))
	}
	if a.waiting() {
		m.Set("scanning", true)
	}
	r := a.run()
	if r.arch == nil {
		m.Set("start", jsonv.NewObject().Set("file", r.rules).Set("draft", a.proposal != nil))
	} else if a.scannedOther() {
		m.Set("rescan", true)
	}
	if r.given["baseline"] {
		m.Set("baseline", a.baselineNow())
	}
	if r.arch != nil {
		for i, name := range []string{"changes", "outside"} {
			if s := a.states(i == 1); s != nil {
				m.Set(name, s)
			}
		}
	}
	return m
}

// started is the architecture of one of the two starts.
func (a *editApp) started(how string) (*jsonv.Object, error) {
	switch {
	case how != "empty" && (how != "draft" || a.proposal == nil):
		return nil, edit.ErrUnknown
	case a.run().arch != nil:
		return nil, edit.ErrStarted
	case how == "empty":
		return emptyArchitecture(a.run().scan.exclude), nil
	}
	return a.proposal, nil
}

// emptyArchitecture has one view without groups, and the globs of --exclude, as a draft has them.
func emptyArchitecture(exclude []string) *jsonv.Object {
	root := newArchitecture(exclude)
	view := jsonv.NewObject().Set("id", "architecture").Set("name", "Architecture").Set("groups", []any{}).Set("assign", jsonv.NewObject())
	return root.Set("current", "architecture").Set("views", []any{view})
}

// newArchitecture is an architecture file without views.
func newArchitecture(exclude []string) *jsonv.Object {
	root := jsonv.NewObject().Set("version", float64(arch.Version))
	if len(exclude) > 0 {
		globs := make([]any, len(exclude))
		for i, x := range exclude {
			globs[i] = x
		}
		root.Set("exclude", globs)
	}
	return root
}
