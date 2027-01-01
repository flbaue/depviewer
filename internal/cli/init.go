package cli

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// initOptions are the command line of depviewer init
// (spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md).
type initOptions struct {
	dir         string
	force, help bool
	scan        options
}

// runInit drafts an architecture file: exit 0 when it was written, 1 when the scan failed or the file
// cannot be written, 2 on invalid arguments and for an existing file that may not be replaced.
func runInit(args []string, stdout, stderr io.Writer) int {
	o, err := parseInit(args)
	if err == nil && o.help {
		_, _ = io.WriteString(stdout, help(initHelp))
		return 0
	}
	if err == nil {
		err = o.run(stdout, stderr)
	}
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintln(stderr, "depviewer init: "+jsonv.OneLine(err.Error()))
	var inv *invalid
	if errors.As(err, &inv) {
		return 2
	}
	return 1
}

func parseInit(args []string) (*initOptions, error) {
	o := &initOptions{}
	var dirs []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--cp", "-cp", "--classpath", "--exclude":
			if _, err := o.scan.option(args, i); err != nil {
				return nil, err
			}
			i++
		case "-h", "--help":
			o.help = true
			return o, nil
		default:
			if o.flag(a) {
				continue
			}
			if strings.HasPrefix(a, "-") {
				return nil, unknownOption(a)
			}
			dirs = append(dirs, a)
		}
	}
	return o, o.folder(dirs)
}

// flag sets an option without a value and tells whether a was one.
func (o *initOptions) flag(a string) bool {
	switch a {
	case "--force":
		o.force = true
	case "--no-tests":
		o.scan.noTests = true
	default:
		return o.scan.flag(a)
	}
	return true
}

func (o *initOptions) folder(dirs []string) error {
	if len(dirs) > 1 {
		return bad(fmt.Sprintf("init takes one project folder, not %d", len(dirs)))
	}
	o.dir = "."
	if len(dirs) == 1 {
		o.dir = dirs[0]
	}
	if !isDir(o.dir) {
		return bad("not a directory: " + o.dir)
	}
	return nil
}

func (o *initOptions) run(stdout, stderr io.Writer) error {
	file := filepath.Join(o.dir, "architecture.json")
	if err := o.mayWrite(file); err != nil {
		return err // before the scan, which would be for nothing
	}
	excludes, err := keptExcludes(file)
	if err != nil {
		return err
	}
	tmp, err := scanTemp(&o.scan, []string{o.dir}, "", stderr)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp) }()
	m, err := loadModel(true, tmp, options{}, nil, "", stderr)
	if err != nil {
		return err
	}
	for _, x := range o.scan.exclude { // check scans without the options given here
		if !slices.Contains(excludes, x) {
			excludes = append(excludes, x)
		}
	}
	draft := arch.NewDraft(m.graph, excludes)
	if draft == nil {
		return fail("the scan found no code outside tests to draft from")
	}
	if err := o.mayWrite(file); err != nil {
		return err // written during the scan
	}
	if err := replaceFile(file, []byte(draft.Text())); err != nil {
		return err
	}
	_, err = io.WriteString(stdout, draftSummary(file, draft))
	return err
}

// mayWrite refuses an existing file unless --force is given, and always a link that leads nowhere.
func (o *initOptions) mayWrite(file string) error {
	if _, err := os.Lstat(file); err != nil {
		return nil
	}
	if !o.force {
		return bad(file + " exists (--force overwrites it)")
	}
	if _, err := os.Stat(file); err != nil {
		return deadLink(file, err)
	}
	return nil
}

func deadLink(file string, err error) error {
	return bad(file + " is a link to a file that cannot be read (" + reason(err) + ")")
}

// keptExcludes is the exclude list of the file --force replaces, which must not get lost.
func keptExcludes(file string) ([]string, error) {
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		return nil, nil // no file, or a folder that cannot be replaced anyway
	}
	l, err := arch.ReadExcludes(file)
	if err != nil {
		return nil, bad(err.Error() + " (its exclude list cannot be kept; correct or delete the file)")
	}
	return l, nil
}

// replaceFile writes a file whole or not at all: beside it first, then in its place. A link stays, and
// so does the mode of an existing file.
func replaceFile(file string, data []byte) error {
	target := file
	if t, err := filepath.EvalSymlinks(file); err == nil {
		target = t
	}
	tmp := target + "." + tempName() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644) // never follows a link somebody put there
	if err == nil {
		if err = fillAndMove(f, target, data); err != nil {
			_ = os.Remove(tmp)
		}
	}
	if err != nil {
		return fail("cannot write " + file + ": " + reason(err))
	}
	return nil
}

// tempName is the part of a temporary file's name that nobody can guess. It is a variable for the tests.
var tempName = rand.Text

// fillAndMove writes the new file f, gives it the mode of target and puts it in target's place.
func fillAndMove(f *os.File, target string, data []byte) error {
	_, err := f.Write(data)
	if info, e := os.Stat(target); err == nil && e == nil {
		err = f.Chmod(info.Mode().Perm()) // not by name, where a link could be by now
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), target)
}

// reason is the error without the names of the files, which the message names itself.
func reason(err error) string {
	var pe *fs.PathError
	var le *os.LinkError
	switch {
	case errors.As(err, &pe):
		err = pe.Err
	case errors.As(err, &le):
		err = le.Err
	}
	return err.Error()
}

// draftSummary says what the draft holds and what to do next.
func draftSummary(file string, d *arch.Draft) string {
	groups := "1 group"
	if d.Groups != 1 {
		groups = fmt.Sprintf("%d groups", d.Groups)
	}
	per := d.Per
	if d.Below != "" {
		per += " below " + d.Below
	}
	var b strings.Builder
	logf(&b, "wrote %s: %s, one per %s, and the rules layers and no-cycles", file, groups, per)
	if d.Ungrouped != "" {
		logf(&b, "note: the files directly in %s are in no group", d.Ungrouped)
	}
	for _, c := range d.Cycles {
		logf(&b, "note: %s depend on each other and share a layer", strings.Join(c, ", "))
	}
	b.WriteString("next: name the groups, correct their order, then run depviewer check\n")
	return b.String()
}
