package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// What the changes of the architecture file are compared with
// (spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md): the file in the last
// commit, in the commit --since names, or --since-file.

// sinceOptions are --since and --since-file, which changes and edit share.
type sinceOptions struct {
	since, sinceFile       string
	hasSince, hasSinceFile bool
}

// option reads --since or --since-file at i. ok is false for another option.
func (o *sinceOptions) option(args []string, i int) (ok bool, err error) {
	a := args[i]
	if a != "--since" && a != "--since-file" {
		return false, nil
	}
	if i+1 >= len(args) {
		return true, bad(a + " needs " + map[string]string{"--since": "a commit", "--since-file": "a file"}[a])
	}
	if a == "--since" {
		o.since, o.hasSince = args[i+1], true
	} else {
		o.sinceFile, o.hasSinceFile = args[i+1], true
	}
	if o.hasSince && o.hasSinceFile {
		return true, bad("--since and --since-file exclude each other")
	}
	return true, nil
}

// baseFile is the architecture file the changes are compared with. root is nil when the commit does not have it.
type baseFile struct {
	root    *jsonv.Object
	text    string
	commit  string // the short name of the commit
	branch  string // the branch of --since, whose common commit with the work this is
	file    string // --since-file
	named   bool   // --since names the commit
	opened  bool   // there is no commit to compare with: the file as edit mode opened it
	problem string // why the file in the commit cannot be read, "" when there is no commit
}

// name is the base in a message.
func (b *baseFile) name() string { return b.commit + b.file }

// base reads what the options name. Without one it is the last commit, and the error then says what else can be given.
func (o *sinceOptions) base(rules string) (*baseFile, error) {
	if o.hasSinceFile {
		ar, err := arch.Load(o.sinceFile)
		if err != nil {
			return nil, bad(err.Error())
		}
		return &baseFile{root: ar.Root, text: ar.Text, file: o.sinceFile}, nil
	}
	rev := "HEAD"
	if o.hasSince {
		rev = o.since
	}
	b, err := commitBase(rules, rev)
	if b != nil && err != nil {
		b.problem = err.Error()
	}
	if err != nil && !o.hasSince {
		return b, bad(err.Error() + ". To compare with another file, pass --since-file <file>")
	}
	if b != nil {
		b.named = o.hasSince
	}
	return b, err
}

// commitBase reads the architecture file from a commit, or from where the work left a branch.
func commitBase(rules, rev string) (*baseFile, error) {
	if rev == "" || strings.HasPrefix(rev, "-") {
		return nil, bad(`"` + rev + `" is no commit`)
	}
	path := absolute(rules)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	g := gitIn(filepath.Dir(path))
	if _, err := g.run("rev-parse", "--git-dir"); err != nil {
		return nil, bad("cannot read a Git commit: " + err.Error())
	}
	commit, err := g.run("rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil {
		return nil, bad(`there is no commit "` + rev + `"`)
	}
	b := &baseFile{}
	if g.isBranch(rev) {
		if commit, err = g.run("merge-base", "HEAD", commit); err != nil {
			return nil, bad("the branch " + rev + " and the current commit have no commit in common")
		}
		b.branch = rev
	}
	if b.commit, err = g.run("rev-parse", "--short", commit); err != nil {
		return nil, bad("cannot read a Git commit: " + err.Error())
	}
	return b, b.read(g, commit, filepath.Base(path))
}

// isBranch tells whether rev names a local or a remote branch, and not a commit on it.
func (g gitIn) isBranch(rev string) bool {
	full, _ := g.run("rev-parse", "--verify", "--quiet", "--symbolic-full-name", rev)
	return rev != "HEAD" && (strings.HasPrefix(full, "refs/heads/") || strings.HasPrefix(full, "refs/remotes/"))
}

func (b *baseFile) read(g gitIn, commit, name string) error {
	entry, err := g.run("ls-tree", commit, "--", name)
	if err != nil {
		return bad("cannot read the commit " + b.commit + ": " + err.Error())
	}
	if entry == "" {
		return nil // the commit has no architecture file yet
	}
	id, _, _ := strings.Cut(entry, "\t") // mode, type and id, then the name
	fields := strings.Fields(id)
	out, err := g.output("cat-file", "blob", fields[len(fields)-1])
	if err != nil {
		return bad("cannot read " + name + " in the commit " + b.commit + ": " + err.Error())
	}
	ar, err := arch.FromText(name+" in the commit "+b.commit, string(out))
	if err != nil {
		return bad(err.Error())
	}
	b.root, b.text = ar.Root, ar.Text
	return nil
}

// gitIn runs Git in a folder. It reads objects only, and starts no program that the configuration of the repository
// names: no hook, no file system monitor, no filter, no pager, and no fetch of a missing object.
type gitIn string

var gitSettings = []string{"--no-pager", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=" + os.DevNull, "-c", "protocol.allow=never"}

func (g gitIn) output(args ...string) ([]byte, error) {
	git, err := exec.LookPath("git")
	if err != nil {
		return nil, errors.New("the program git is not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, git, append(append([]string{"-C", string(g)}, gitSettings...), args...)...)
	for _, v := range os.Environ() {
		name, _, _ := strings.Cut(v, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX": // of a hook that runs depviewer: another repository
		default:
			c.Env = append(c.Env, v)
		}
	}
	c.Env = append(c.Env, "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=none", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	var said bytes.Buffer
	c.Stderr = &said
	out, err := c.Output()
	if err != nil {
		if s := strings.TrimSpace(said.String()); s != "" {
			first, _, _ := strings.Cut(s, "\n")
			return nil, errors.New(strings.TrimPrefix(first, "fatal: "))
		}
		return nil, err
	}
	return out, nil
}

// run is the output without the line break at its end.
func (g gitIn) run(args ...string) (string, error) {
	out, err := g.output(args...)
	return strings.TrimRight(string(out), "\r\n"), err
}
