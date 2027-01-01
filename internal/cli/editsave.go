package cli

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Saving the draft of depviewer edit
// (spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md). A save writes the file only
// when it is as this session knows it, or when the user has answered each change of it (editreview.go).

// draftState is one state of the draft, and the architecture file that was known then.
type draftState struct {
	*checkRun
	file knownFile
	left map[string]bool // the changes of the file on disk that the user leaves out, by their keys
	next []any           // after the start with a draft until the first save: the groups that share a layer. Else nil
}

// knownFile is the architecture file as it was opened or saved,
type knownFile struct {
	text string
	root *jsonv.Object // nil without a file
}

// save writes the draft, or tells in the answer why not: gone, changes or problem. The draft stays either way.
func (a *editApp) save(s edit.Step, answer *jsonv.Object) error {
	r := a.run()
	switch {
	case s.How != "" && s.How != "anew":
		return edit.ErrUnknown
	case r.arch == nil:
		return &edit.Refused{Err: errors.New("there is no architecture to save yet")}
	}
	now, err := onDisk(r.rules)
	if err != nil {
		answer.Set("problem", err.Error())
		return nil
	}
	if now.root == nil && r.file.root != nil && s.How != "anew" {
		answer.Set("gone", r.rules)
		return nil
	}
	return a.saveDecided(now, answer)
}

// saveDecided writes the draft, or answers with the changes of the file that are still to decide.
func (a *editApp) saveDecided(now knownFile, answer *jsonv.Object) error {
	switch undecided, err := a.undecided(); {
	case err != nil:
		return err
	case undecided:
		return a.review(edit.Step{How: "file"}, answer)
	}
	return a.write(now, answer)
}

// undecided tells whether the file on disk has changes that the user has not answered.
func (a *editApp) undecided() (bool, error) {
	if err := a.refreshOutside(); err != nil {
		return false, &edit.Refused{Err: err}
	}
	s := a.states(true)
	return s != nil && s.Get("open") != 0.0, nil
}

// write puts the draft in the file, unless that has its values already. The state is then the one undo leads back to.
// Steps that were undone stay, so redo still leads forth.
func (a *editApp) write(now knownFile, answer *jsonv.Object) error {
	a.refreshBase()
	r, before := a.run(), a.list(false)
	root := arch.Unresolved(r.arch.Root)
	if now.root == nil || !arch.Same(now.root, root) {
		now = knownFile{arch.FileText(root), root}
		err := mayReplace(r.rules)
		if err == nil {
			err = replaceFile(r.rules, []byte(now.text))
		}
		if err != nil {
			answer.Set("problem", err.Error())
			return nil
		}
	}
	steps := make([]*draftState, 0, len(a.steps)-a.pos)
	for _, s := range a.steps[a.pos:] {
		steps = append(steps, &draftState{s.checkRun, now, nil, nil})
	}
	a.steps, a.pos = steps, 0
	a.at++
	a.saved(before)
	answer.Set("saved", r.rules)
	return nil
}

// mayReplace refuses a file the user may not write. replaceFile needs only the folder to be writable.
func mayReplace(file string) error {
	info, err := os.Stat(file)
	if err != nil {
		return nil // no file
	}
	if info.Mode().Perm()&0o222 == 0 { // root could write it anyway
		return fail("cannot write " + file + ": it is read-only")
	}
	f, err := os.OpenFile(file, os.O_WRONLY, 0)
	if err != nil {
		return fail("cannot write " + file + ": " + reason(err))
	}
	return f.Close()
}

func refuse(err error) error {
	var refused *edit.Refused
	if errors.As(err, &refused) {
		return err
	}
	return &edit.Refused{Err: err}
}

// onDisk reads the architecture file as it is now. Its root is nil when there is none.
func onDisk(file string) (knownFile, error) {
	there, err := fileExists("--rules", file)
	if err == nil && !there {
		return knownFile{}, nil
	}
	var ar *arch.Architecture
	if err == nil {
		ar, err = arch.Load(file)
	}
	if err != nil {
		return knownFile{}, fmt.Errorf("nothing was saved, because the architecture file cannot be used as it is now. %w", err)
	}
	return knownFile{ar.Text, ar.Root}, nil
}

// excludesOf are the globs a scan with this architecture leaves out, with those of --exclude.
func excludesOf(r *checkRun) []string {
	globs := slices.Clone(r.scan.exclude)
	if r.arch != nil {
		globs = append(globs, r.arch.Excludes()...)
	}
	slices.Sort(globs)
	return slices.Compact(globs)
}
