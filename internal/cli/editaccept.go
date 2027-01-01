package cli

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"maps"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Accepting the current violations in depviewer edit
// (spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md). The first request answers what the
// baseline would get and lose. Only the second one, which names that answer, writes the file, as check --update-baseline
// does. It is no step of the draft: undo does not take it back.

// acceptance is what a new baseline would change in the file as it is now.
type acceptance struct {
	run     *checkRun // of the saved state, with the baseline of the disk
	entries []string  // of the new baseline
	text    string    // the new file
	id      string    // names these numbers in the second request
	skipped bool      // did the scan skip code?
	answer  *jsonv.Object
}

// accept answers with the numbers, or writes the file. When that cannot be, the answer has the problem.
func (a *editApp) accept(s edit.Step, answer *jsonv.Object) error {
	id, sure, err := confirmed(s)
	if err != nil {
		return err
	}
	c, err := a.acceptance()
	switch {
	case err != nil:
		answer.Set("problem", err.Error())
	case s.How == "":
		answer.Set("accept", c.answer)
	case id != c.id:
		answer.Set("accept", c.answer).Set("problem", "the baseline or the rules changed meanwhile, so nothing was written. These are the new numbers")
	case c.skipped && !sure:
		answer.Set("accept", c.answer).Set("problem", "the scan skipped code, so confirm that first")
	default:
		a.writeBaseline(c, answer)
	}
	return nil
}

// confirmed reads which numbers the second request confirms, and whether also the code that the scan skipped.
func confirmed(s edit.Step) (id string, skipped bool, err error) {
	switch s.How {
	case "":
		return "", false, nil
	case "write":
		v, err := jsonv.Parse(s.Body)
		o, ok := v.(*jsonv.Object)
		if err != nil || !ok {
			return "", false, refuse(errors.New("expected a JSON object with an id"))
		}
		id, _ = o.Get("id").(string)
		skipped, _ = o.Get("skipped").(bool)
		return id, skipped, nil
	}
	return "", false, edit.ErrUnknown
}

// acceptance works out the new baseline. It fails when it would not fit the architecture file as check reads it.
func (a *editApp) acceptance() (*acceptance, error) {
	if err := a.mayAccept(); err != nil {
		return nil, err
	}
	run := *a.run().checkRun
	run.baselineIn, run.noBaseline = nil, false
	if err := run.readBaseline(); err != nil {
		return nil, fmt.Errorf("the baseline cannot be used as it is now. %w", err)
	}
	all := run.check(a.model, io.Discard).all
	run.markAccepted(all)
	var added, still []*arch.Violation
	for _, v := range all {
		if v.Baselined {
			still = append(still, v)
		} else {
			added = append(added, v)
		}
	}
	var dropped []*arch.Place
	for _, f := range run.resolved(all) {
		dropped = append(dropped, arch.PlaceOf(f))
	}
	gaps := arch.GapsOf(a.model.root, a.model.graph)
	entries, others := run.newEntries(all)
	c := &acceptance{run: &run, entries: entries, text: baselineText(entries), skipped: gaps.Unknown || len(gaps.Skipped) > 0}
	c.answer = jsonv.NewObject().Set("file", run.baseline).Set("new", run.noBaseline).Set("added", placeList(arch.Places(added, a.model.graph))).
		Set("dropped", placeList(dropped)).Set("still", placeList(arch.Places(still, a.model.graph))).Set("others", float64(others)).
		Set("skipped", gaps.JSON().(*jsonv.Object).Get("skipped"))
	c.id = fmt.Sprintf("%x", sha256.Sum256([]byte(c.text+"\x00"+jsonv.Write(c.answer))))
	c.answer.Set("id", c.id)
	return c, nil
}

// mayAccept says why the baseline cannot be written now: it has to fit the saved rules and the code they check.
func (a *editApp) mayAccept() error {
	r := a.run()
	switch {
	case !r.given["baseline"]:
		return errors.New("start depviewer edit with --baseline <file> to accept violations")
	case r.arch == nil || a.pos > 0:
		return errors.New("save first. The baseline must fit the saved rules")
	case a.scannedOther():
		return errors.New("the exclude list is not the one of the scan. End depviewer edit and start it again first")
	}
	now, err := onDisk(r.rules)
	switch {
	case err != nil:
		return fmt.Errorf("nothing was accepted, because the architecture file cannot be used as it is now. %w", errors.Unwrap(err))
	case now.root == nil:
		return errors.New("the architecture file is gone. Save first")
	case !arch.Same(arch.Unresolved(now.root), arch.Unresolved(r.arch.Root)):
		return errors.New("the architecture file changed. Save first, which shows what changed in it")
	}
	return nil
}

// writeBaseline writes the file. Every state of the draft then has this baseline.
func (a *editApp) writeBaseline(c *acceptance, answer *jsonv.Object) {
	err := mayReplace(c.run.baseline)
	if err == nil {
		err = replaceFile(c.run.baseline, []byte(c.text))
	}
	if err != nil {
		answer.Set("problem", err.Error()).Set("unwritten", true)
		return
	}
	// The entries are known, so the file is not read back: that could fail although it was written.
	c.run.baselineIn, c.run.inBaseline, c.run.noBaseline = c.entries, map[string]bool{}, false
	for _, f := range c.entries {
		c.run.inBaseline[f] = true
	}
	a.useBaseline(c.run)
	a.at++
	answer.Set("wrote", c.answer)
}

// useBaseline gives every state of the draft the baseline of this run.
func (a *editApp) useBaseline(from *checkRun) {
	steps := make([]*draftState, len(a.steps))
	for i, s := range a.steps {
		r := *s.checkRun
		r.baselineIn, r.inBaseline, r.noBaseline = from.baselineIn, from.inBaseline, from.noBaseline
		steps[i] = &draftState{&r, s.file}
	}
	a.steps, a.shown = steps, nil
}

// refreshBaseline takes over a baseline that changed outside the app, such as with Git. One that cannot be read keeps
// the numbers of before, and the page says why.
func (a *editApp) refreshBaseline() {
	was, now := a.run(), *a.run().checkRun
	if !was.given["baseline"] {
		return
	}
	now.baselineIn, now.noBaseline = nil, false
	err := now.readBaseline()
	if a.unread = ""; err != nil {
		a.unread = err.Error()
	} else if now.noBaseline != was.noBaseline || !maps.Equal(now.inBaseline, was.inBaseline) {
		a.useBaseline(&now)
	}
}

// baselineNow is what the page says about the baseline: how many violations it accepts, how many it does not and how many
// of those fail the check, and how many of its entries no violation has.
func (a *editApp) baselineNow() *jsonv.Object {
	r, all := a.run(), a.show().all
	s := arch.Summarize(all, 0, 0)
	o := jsonv.NewObject().Set("file", r.baseline).Set("new", r.noBaseline).Set("accepted", float64(s.Baselined)).
		Set("open", float64(s.Error+s.Warning)).Set("errors", float64(s.Error)).Set("gone", float64(len(r.resolved(all))))
	if a.unread != "" {
		o.Set("problem", a.unread)
	}
	return o
}

func placeList(places []*arch.Place) []any {
	list := make([]any, len(places))
	for i, p := range places {
		o := jsonv.NewObject().Set("view", p.View).Set("rule", p.Rule).Set("what", p.What).Set("at", p.At).Set("count", float64(p.Count))
		if p.Edge != nil {
			o.Set("edge", p.Edge)
		} else if p.Key != "" {
			o.Set("key", p.Key)
		}
		list[i] = o
	}
	return list
}
