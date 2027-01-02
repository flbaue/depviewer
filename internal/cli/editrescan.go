package cli

import (
	"errors"
	"io"
	"path/filepath"
	"slices"
	"time"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Scanning again in depviewer edit (spec/wiki/functional-requirements/FR-155-rescan-in-edit-mode.md). The scan runs beside
// the steps of the draft. Its model counts only once the page asks for it with a step of its own, so that no answer
// speaks of another model than the page shows.

// rescan is a scan that runs, or whose model no page has shown yet.
type rescan struct {
	done     chan struct{} // closed when model and err are set
	model    *checkModel
	err      error
	excludes []string // the globs it leaves out
}

// scanAgain scans the folders with the options of the first scan and the exclude list of this state.
func scanAgain(r *checkRun, log io.Writer) (*checkModel, error) {
	o := r.scan
	if r.arch != nil {
		o.arch = &archExcludes{r.arch.Excludes(), filepath.Dir(absolute(r.rules))}
	}
	return loadModel(false, "", o, r.inputs, "", log)
}

// rescanned starts a scan unless one runs, or only waits for it, and answers how it went: running, done or its problem.
func (a *editApp) rescanned(how string) (string, error) {
	if how != "" && how != "wait" {
		return "", edit.ErrUnknown
	}
	r := a.runningScan(how == "")
	answer := jsonv.NewObject()
	if r == nil {
		return jsonv.Write(answer.Set("done", true)), nil // another tab has shown it
	}
	select {
	case <-time.After(a.patience):
		answer.Set("running", true)
	case <-r.done:
		if r.err != nil {
			answer.Set("problem", r.err.Error())
		} else {
			answer.Set("done", true)
		}
	}
	return jsonv.Write(answer), nil
}

// runningScan is the scan that runs, a new one with start, or else the one that no page has shown yet.
func (a *editApp) runningScan(start bool) *rescan {
	a.mu.Lock()
	defer a.mu.Unlock()
	if start && (a.rescan == nil || a.rescan.ended()) {
		r, run := &rescan{done: make(chan struct{})}, a.run().checkRun
		r.excludes = excludesOf(run)
		a.rescan = r
		go func() {
			defer close(r.done)
			r.model, r.err = a.scan(run, a.log)
		}()
	}
	return a.rescan
}

func (r *rescan) ended() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}

// waiting tells whether a page that loads now has a scan to wait for or to show.
func (a *editApp) waiting() bool {
	return a.rescan != nil && (!a.rescan.ended() || a.rescan.err == nil)
}

// showScan is the step that makes the model of the finished scan count. The draft and its undo steps stay.
func (a *editApp) showScan(_ edit.Step, answer *jsonv.Object) error {
	r := a.rescan
	if r == nil || !r.ended() || r.err != nil {
		return &edit.Refused{Err: errors.New("there is no finished scan to show")}
	}
	before, was := a.show().notAccepted(), a.model.graph
	a.rescan, a.model, a.excludes, a.shown = nil, r.model, r.excludes, nil
	if a.steps[0].arch == nil { // undo leads back to the starts
		a.propose()
	}
	a.scans++
	a.at++
	now := a.show().notAccepted()
	a.refreshBase()
	gaps := arch.GapsOf(a.model.root, a.model.graph)
	found := jsonv.NewObject().Set("appeared", placeList(arch.Places(beyond(now, before), a.model.graph))).
		Set("gone", placeList(withoutPlace(arch.Places(beyond(before, now), was)))).
		Set("skipped", gaps.JSON().(*jsonv.Object).Get("skipped"))
	if what, why := a.changedOutside(); what != "" {
		found.Set("outside", what).Set("file", a.run().rules)
		if why != nil {
			found.Set("why", why.Error())
		}
		if s := a.states(true); what == "changed" && s != nil {
			found.Set("changes", s.Get("open"))
		}
	}
	answer.Set("rescanned", found)
	return nil
}

// notAccepted is the violations of a state that the baseline does not accept.
func (s *shownDraft) notAccepted() []*arch.Violation {
	var out []*arch.Violation
	for _, v := range s.all {
		if !v.Baselined {
			out = append(out, v)
		}
	}
	return out
}

// withoutPlace drops what leads to the tree: the indexes are those of a model the page no longer has.
func withoutPlace(places []*arch.Place) []*arch.Place {
	for _, p := range places {
		p.Edge, p.Key = nil, ""
	}
	return places
}

// changedOutside tells whether the architecture file is another one than the draft knows: changed, gone or broken, with
// the reason, or "".
func (a *editApp) changedOutside() (string, error) {
	r := a.run()
	a.outside = nil
	now, err := onDisk(r.rules)
	switch {
	case err != nil:
		return "broken", errors.Unwrap(err)
	case now.root == nil && r.file.root != nil:
		return "gone", nil
	case now.root == nil:
		return "", nil
	case r.arch == nil: // it is there now, and there is no draft yet
		return "changed", nil
	}
	if undecided, _ := a.undecided(); undecided {
		return "changed", nil
	}
	return "", nil
}

// scannedOther tells whether the scan left out other code than the draft says.
func (a *editApp) scannedOther() bool { return !slices.Equal(excludesOf(a.run().checkRun), a.excludes) }
