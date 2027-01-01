package cli

import (
	"crypto/sha256"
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
// when it is as this session knows it. Else the page gets the changes, and its answers are a step of the draft.

// draftState is one state of the draft, and the architecture file that was known then.
type draftState struct {
	*checkRun
	file knownFile
}

// knownFile is the architecture file as it was opened or saved, or with the changes the user has answered.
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
	if now.root == nil {
		if r.file.root != nil && s.How != "anew" {
			answer.Set("gone", r.rules)
			return nil
		}
	} else if now.text != r.file.text {
		if c := a.compare(now); len(c.Changes) > 0 {
			answer.Set("changes", changeList(now, c))
			return nil
		}
	}
	return a.write(now, answer)
}

// changes lists what changed in the file since it was opened or saved, without a save.
func (a *editApp) changes(_ edit.Step, answer *jsonv.Object) error {
	r := a.run()
	if r.arch == nil {
		return edit.ErrUnknown
	}
	now, err := onDisk(r.rules)
	switch {
	case err != nil:
		answer.Set("problem", err.Error())
	case now.root == nil:
		answer.Set("gone", r.rules)
	default:
		if c := a.compare(now); len(c.Changes) > 0 {
			answer.Set("changes", changeList(now, c))
		} else {
			answer.Set("problem", "the file has no change to decide any more")
		}
	}
	return nil
}

// write puts the draft in the file, unless that has its values already. The state is then the one undo leads back to.
// Steps that were undone stay, so redo still leads forth.
func (a *editApp) write(now knownFile, answer *jsonv.Object) error {
	r := a.run()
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
		steps = append(steps, &draftState{s.checkRun, now})
	}
	a.steps, a.pos = steps, 0
	a.at++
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

// take is the step with the user's answers: which changes of the file the draft takes. All count as known then.
func (a *editApp) take(s edit.Step, answer *jsonv.Object) error {
	r := a.run()
	if r.arch == nil {
		return edit.ErrUnknown
	}
	now, err := onDisk(r.rules)
	switch {
	case err != nil:
		answer.Set("problem", err.Error())
		return nil
	case now.root == nil:
		answer.Set("gone", r.rules)
		return nil
	}
	c := a.compare(now)
	if len(c.Changes) == 0 {
		answer.Set("problem", "the file has no change to decide any more, so nothing was taken")
		return nil
	}
	list := changeList(now, c)
	id, takes, err := answersOf(s.Body)
	if err == nil && id != list.Get("id") {
		answer.Set("changes", list).Set("problem", "the file or the draft changed meanwhile, so nothing was taken. This is the new list")
		return nil
	}
	if err == nil {
		err = a.merge(c, takes, now)
	}
	if err != nil {
		answer.Set("changes", list) // to answer it again
		return refuse(err)
	}
	return nil
}

func (a *editApp) merge(c *arch.Comparison, takes []bool, now knownFile) error {
	if len(takes) != len(c.Changes) {
		return errors.New("each change needs an answer")
	}
	return a.add(c.Merge(takes), now)
}

func refuse(err error) error {
	var refused *edit.Refused
	if errors.As(err, &refused) {
		return err
	}
	return &edit.Refused{Err: err}
}

func (a *editApp) compare(now knownFile) *arch.Comparison {
	r := a.run()
	return arch.Compare(r.file.root, r.arch.Root, now.root)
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

// answersOf reads the answers of the page: { "id": of the list, "take": [true or false per change] }.
func answersOf(body string) (string, []bool, error) {
	v, err := jsonv.Parse(body)
	if err != nil {
		return "", nil, err
	}
	o, ok := v.(*jsonv.Object)
	if !ok {
		return "", nil, errors.New("expected a JSON object with answers")
	}
	id, _ := o.Get("id").(string)
	list, _ := o.Get("take").([]any)
	takes := make([]bool, len(list))
	for i, x := range list {
		if takes[i], ok = x.(bool); !ok {
			return "", nil, errors.New("an answer must be true or false")
		}
	}
	return id, takes, nil
}

// changeList is the changes for the page. Its id stands for these changes of this file.
func changeList(now knownFile, c *arch.Comparison) *jsonv.Object {
	list := make([]any, len(c.Changes))
	for i, x := range c.Changes {
		fields := make([]any, len(x.Details))
		for j, d := range x.Details {
			fields[j] = jsonv.NewObject().Set("what", d.What).Set("was", d.Was).Set("file", d.File).Set("draft", d.Draft)
		}
		list[i] = jsonv.NewObject().Set("id", x.ID).Set("kind", x.Kind).Set("name", x.Name).Set("view", x.View).Set("what", x.What).Set("both", x.Both).Set("details", fields).
			Set("values", fmt.Sprintf("%x", sha256.Sum256([]byte(x.Values))))
	}
	id := sha256.Sum256([]byte(now.text + "\x00" + jsonv.Write(list)))
	return jsonv.NewObject().Set("id", fmt.Sprintf("%x", id)).Set("list", list)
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
