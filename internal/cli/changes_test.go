package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// repo is a folder with an architecture file, a model and a Git repository.
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	r := &repo{t, t.TempDir()}
	r.git("init", "-q", "-b", "main")
	writeFile(t, filepath.Join(r.dir, "model.json"), draftModel, 0o644)
	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()
	c := exec.Command("git", append([]string{"-C", r.dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := c.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *repo) rules(text string) {
	r.t.Helper()
	writeFile(r.t, filepath.Join(r.dir, "architecture.json"), text, 0o644)
}

func (r *repo) commit(text string) {
	r.t.Helper()
	r.rules(text)
	r.git("add", "architecture.json")
	r.git("commit", "-q", "--allow-empty", "-m", "x")
}

// noSkipped is what every report on draftModel says: it has no list of skipped code.
const noSkipped = "gap  skipped  unknown: the model does not say it, like one from an earlier version of depviewer\n"

// changes runs the command on the model and returns what it printed, without noSkipped, and its exit code.
func (r *repo) changes(args ...string) (string, string, int) {
	var out, log bytes.Buffer
	code := runChanges(append([]string{"--model", filepath.Join(r.dir, "model.json"), "--rules", filepath.Join(r.dir, "architecture.json")}, args...), &out, &log)
	return strings.Replace(out.String(), noSkipped, "", 1), log.String(), code
}

func (r *repo) prints(want string, args ...string) {
	r.t.Helper()
	got, log, code := r.changes(args...)
	if want += "\n"; got != want || code != 0 || log != "" {
		r.t.Errorf("changes %v: exit %d %s\n%s, want\n%s", args, code, log, got, want)
	}
}

func (r *repo) refuses(want string, args ...string) {
	r.t.Helper()
	got, log, code := r.changes(args...)
	if got != "" || code != 2 || !strings.Contains(log, want) {
		r.t.Errorf("changes %v: exit %d %s%s, want %s", args, code, got, log, want)
	}
}

// agentRules is draftRules after an agent added a pattern and a rule.
var agentRules = strings.Replace(matching, `"rules": [`, `"rules": [{"id": "new", "kind": "forbid", "from": "one", "to": "two", "description": "One stays alone."}, `, 1)

const agentChanges = `changed  group  two  +%s  -0  Two (view v)
    match        added    package:b
added    rule   new  +1  -0  (view v)
    forbid       one -> two
    description  One stays alone.
changes: 2 since %s, violations: 2, before: 0`

// TestChanges: the entries since the last commit with their numbers, and the same ones after the commit with its
// predecessor (FR-158).
func TestChanges(t *testing.T) {
	r := newRepo(t)
	r.commit(draftRules)
	first := r.git("rev-parse", "--short", "HEAD")
	r.prints("changes: 0 since " + first + ", violations: 0, before: 0")
	r.rules(agentRules)
	want := strings.Replace(strings.Replace(agentChanges, "+%s", "+2", 1), "%s", first, 1)
	r.prints(want)
	r.commit(agentRules)
	r.prints("changes: 0 since " + r.git("rev-parse", "--short", "HEAD") + ", violations: 2, before: 2")
	r.prints(want, "--since", "HEAD~1")
	before := filepath.Join(r.dir, "before.json")
	writeFile(t, before, draftRules, 0o644)
	r.prints(strings.Replace(want, first, before, 1), "--since-file", before)
}

// TestChangesOfABranch: what the target branch changed after the work left it is no change of the work (FR-158).
func TestChangesOfABranch(t *testing.T) {
	r := newRepo(t)
	r.commit(draftRules)
	first := r.git("rev-parse", "--short", "HEAD")
	r.git("checkout", "-q", "-b", "work")
	r.commit(agentRules)
	r.git("checkout", "-q", "main")
	r.commit(strings.Replace(draftRules, `"name": "One"`, `"name": "Renamed"`, 1))
	r.git("checkout", "-q", "work")
	want := strings.Replace(strings.Replace(agentChanges, "+%s", "+2", 1), "%s", first+", where the work left main", 1)
	r.prints(want, "--since", "main")
	got, _, _ := r.changes("--since", r.git("rev-parse", "main"))
	if !strings.Contains(got, "changes: 3 since") {
		t.Errorf("the commit itself: %s", got)
	}
	r.git("checkout", "-q", "--orphan", "other")
	r.git("commit", "-q", "-m", "x")
	r.refuses("no commit in common", "--since", "main")
}

// TestChangesText: each kind of entry and of field (FR-158).
func TestChangesText(t *testing.T) {
	r := newRepo(t)
	r.commit(`{"version": 1, "exclude": ["a/**"], "views": [{"id": "v", "name": "V", "groups": [{"id": "one", "name": "One", "match": ["package:a"]}, {"id": "two", "name": "Two", "color": "#111111"}],
		"assign": {"P:m:a": "one"}, "rules": [{"id": "r", "kind": "layers", "order": ["one", "two"]}]}]}`)
	r.rules(`{"version": 1, "exclude": ["b/**"], "views": [{"id": "v", "name": "W", "groups": [{"id": "one", "name": "One", "match": ["package:a"]}, {"id": "three", "name": "Th\nree", "parent": "one"}],
		"assign": {"P:m:a": "three", "P:m:b": ""}, "rules": [{"id": "r", "kind": "layers", "order": ["three", "one"], "strict": true}]}, {"id": "w", "groups": [{"id": "x"}]}]}`)
	got, _, _ := r.changes()
	want := `changed  view   v        +0  -0  W
    name         V -> W
    assign       P:m:b: (none) -> (not in a group)
added    group  three    +0  -0  Th ree (view v), counted with group two, rule r
    parent       one
    assign       P:m:a: one -> three
deleted  group  two      +0  -0  Two (view v)
    color        #111111
changed  rule   r        +0  -0  (view v), counted with group two
    order        added    three
    order        removed  two
    strict       false -> true
added    view   w        +0  -0
    groups       x
changed  field  exclude  no numbers, its effect needs a new scan
    exclude      added    b/**
    exclude      removed  a/**
`
	if i := strings.Index(got, "changes: "); i < 0 || got[:i] != want {
		t.Errorf("%s\nwant\n%s", got, want)
	}
}

// TestChangesJSON: names what changed in which entry (FR-158).
func TestChangesJSON(t *testing.T) {
	r := newRepo(t)
	r.commit(agentRules)
	r.rules(strings.Replace(agentRules, `"from": "one", "to": "two", "description"`, `"from": "one", "to": "two", "severity": "warning", "description"`, 1))
	out, _, code := r.changes("--format", "json")
	v, err := jsonv.Parse(out)
	must(t, err)
	o := v.(*jsonv.Object)
	o.Remove("gaps")
	want := `{"format":1,"base":{"commit":"` + r.git("rev-parse", "--short", "HEAD") + `"},"summary":{"changes":1,"violations":2,"before":2},"changes":[{"kind":"rule","view":"v","id":"new","what":"changed",` +
		`"fields":[{"name":"severity","before":"error","now":"warning"}],"adds":0,"removes":0,"with":[]}]}`
	if got := jsonv.Write(o); got != want || code != 0 {
		t.Errorf("exit %d %s\nwant %s", code, got, want)
	}
}

// TestChangesBase: what cannot be compared is said, and the last commit may have no file yet (FR-158).
func TestChangesBase(t *testing.T) {
	r := newRepo(t)
	r.rules(draftRules)
	r.refuses(`there is no commit "HEAD". To compare with another file, pass --since-file <file>`)
	r.git("commit", "-q", "--allow-empty", "-m", "x")
	got, _, _ := r.changes()
	if !strings.HasPrefix(got, "added    view   v") {
		t.Errorf("without a file in the commit: %s", got)
	}
	for _, rev := range []string{"gone", "-x", "--all", ""} {
		r.refuses("no commit", "--since", rev)
	}
	r.commit("{")
	r.rules(draftRules)
	r.refuses("architecture.json in the commit")
	r.refuses("exclude each other", "--since", "HEAD", "--since-file", "x")
	r.refuses("needs a commit", "--since")
	r.refuses("must be text or json", "--format", "sarif")
	r.refuses("unknown option --fail-on", "--fail-on", "never")
	if _, _, errOut := scanWith("changes", "--model", "m.json"); !strings.Contains(errOut, "depviewer changes: changes --model needs --rules") {
		t.Errorf("a model without rules: %s", errOut)
	}
	alone := &repo{t, t.TempDir()}
	writeFile(t, filepath.Join(alone.dir, "model.json"), draftModel, 0o644)
	alone.rules(draftRules)
	alone.refuses("pass --since-file <file>")
	t.Setenv("PATH", "")
	r.refuses("the program git is not installed. To compare")
}

// TestChangesBelowTheRoot: a file in a folder of the repository is compared with the same file of the commit, and not with
// one of that name in the root (FR-158).
func TestChangesBelowTheRoot(t *testing.T) {
	r := newRepo(t)
	r.commit(draftRules)
	root := *r
	r.dir = filepath.Join(r.dir, "config")
	must(t, os.Mkdir(r.dir, 0o755))
	writeFile(t, filepath.Join(r.dir, "model.json"), draftModel, 0o644)
	r.commit(matching)
	r.rules(agentRules)
	root.rules("{}")
	if got, log, code := r.changes(); code != 0 || !strings.Contains(got, "changes: 1 since") || !strings.Contains(got, "added    rule   new") {
		t.Errorf("exit %d %s%s", code, got, log)
	}
}

// TestChangesRunNoProgram: reading the commit starts nothing that the configuration of the repository names, and uses
// the repository of the file also inside a hook of another one (FR-158).
func TestChangesRunNoProgram(t *testing.T) {
	r := newRepo(t)
	writeFile(t, filepath.Join(r.dir, ".gitattributes"), "*.json filter=evil diff=evil\n", 0o644)
	r.commit(draftRules)
	r.git("add", ".gitattributes")
	r.git("commit", "-q", "-m", "x")
	ran := filepath.Join(r.dir, "ran")
	program := filepath.Join(r.dir, "evil.sh")
	writeFile(t, program, "#!/bin/sh\ntouch '"+ran+"'\ncat\n", 0o755)
	for _, k := range []string{"core.fsmonitor", "core.pager", "core.sshCommand", "filter.evil.smudge", "filter.evil.clean", "diff.evil.textconv", "diff.evil.command", "diff.external", "core.editor", "gpg.program", "credential.helper"} {
		r.git("config", k, program)
	}
	r.git("config", "alias.cat-file", "!"+program)
	r.git("config", "alias.rev-parse", "!"+program)
	hooks := filepath.Join(r.dir, "hooks")
	must(t, os.Mkdir(hooks, 0o755))
	for _, h := range []string{"post-checkout", "post-index-change", "reference-transaction", "fsmonitor-watchman"} {
		writeFile(t, filepath.Join(hooks, h), "#!/bin/sh\ntouch '"+ran+"'\n", 0o755)
	}
	r.git("config", "core.hooksPath", hooks)
	_ = os.Remove(ran)
	r.rules(agentRules)
	other := t.TempDir()
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	if got, log, code := r.changes("--since", "main"); code != 0 || !strings.Contains(got, "changes: 2 since") {
		t.Errorf("exit %d %s%s", code, got, log)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("a program of the repository ran")
	}
}
