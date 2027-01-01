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

// rescanWait is how long a request waits for the scan. The page then asks again, as a browser gives up after some minutes.
var rescanWait = 20 * time.Second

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
	case <-time.After(rescanWait):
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
func (a *editApp) showScan(answer *jsonv.Object) error {
	r := a.rescan
	if r == nil || !r.ended() || r.err != nil {
		return &edit.Refused{Err: errors.New("there is no finished scan to show")}
	}
	before, was := a.show(), a.model.graph
	a.rescan, a.model, a.excludes, a.shown = nil, r.model, r.excludes, nil
	a.scans++
	a.at++
	now := a.show()
	gaps := arch.GapsOf(a.model.root, a.model.graph)
	found := jsonv.NewObject().Set("appeared", placeList(arch.Places(beyond(now, before), a.model.graph))).
		Set("gone", placeList(withoutPlace(arch.Places(beyond(before, now), was)))).
		Set("skipped", gaps.JSON().(*jsonv.Object).Get("skipped"))
	if what, why := a.outside(); what != "" {
		found.Set("outside", what).Set("file", a.run().rules)
		if why != nil {
			found.Set("why", why.Error())
		}
	}
	answer.Set("rescanned", found)
	return nil
}

// beyond is the violations of a that b does not have, without those the baseline accepts.
func beyond(a, b *shownDraft) []*arch.Violation {
	left := map[string]int{}
	for f, n := range a.open {
		left[f] = n - b.open[f]
	}
	var out []*arch.Violation
	for _, v := range a.all {
		if !v.Baselined && left[v.Fingerprint] > 0 {
			left[v.Fingerprint]--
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

// outside tells whether the architecture file is another one than the draft knows: changed, gone or broken, with the
// reason, or "".
func (a *editApp) outside() (string, error) {
	r := a.run()
	now, err := onDisk(r.rules)
	switch {
	case err != nil:
		return "broken", errors.Unwrap(err)
	case now.root == nil && r.file.root == nil:
		return "", nil
	case now.root == nil:
		return "gone", nil
	case r.file.root == nil || !arch.Same(arch.Unresolved(now.root), arch.Unresolved(r.file.root)):
		return "changed", nil
	}
	return "", nil
}

// scannedOther tells whether the scan left out other code than the draft says.
func (a *editApp) scannedOther() bool { return !slices.Equal(excludesOf(a.run().checkRun), a.excludes) }
