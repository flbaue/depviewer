package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const describeArch = `{"views": [{"id": "a", "groups": [{"id": "g"}], "rules": [{"id": "r", "kind": "no-cycles", "level": "file"}]},
  {"id": "b", "name": "B"}]}`

// TestDescribe: the architecture file as text (spec FR-082), from --rules or architecture.json in
// the project folder, all views or the one --view names.
func TestDescribe(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "architecture.json"), describeArch, 0o644)
	file := filepath.Join(dir, "architecture.json")
	both := file + ", view a\nGroups, with what puts code in them:\n  g\nRules:\n  r (no-cycles): no cycle between files\n\n" +
		file + ", view b (B)\nGroups: none\nRules: none\n"
	for _, c := range []struct {
		args []string
		out  string
	}{
		{[]string{"describe", "--rules", file}, both},
		{[]string{"describe", dir}, both}, // the same path: dir/architecture.json
		{[]string{"describe", "--rules", file, "--view", "b"}, file + ", view b (B)\nGroups: none\nRules: none\n"},
	} {
		code, out, errOut := scanWith(c.args...)
		if code != 0 || errOut != "" || out != c.out {
			t.Errorf("%v: %d %q %q\nwant %q", c.args, code, out, errOut, c.out)
		}
	}
	chdir(t, dir)
	if code, out, _ := scanWith("describe"); code != 0 || !strings.HasPrefix(out, "."+string(filepath.Separator)+"architecture.json, view a\n") {
		t.Errorf("the current folder: %d %q", code, out)
	}
}

// TestDescribeInvalid: invalid input exits 2 with its reason on stderr and nothing on stdout (FR-078).
func TestDescribeInvalid(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.json")
	writeFile(t, file, describeArch, 0o644)
	v2 := filepath.Join(dir, "v2.json")
	writeFile(t, v2, `{"version": 2}`, 0o644)
	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"describe", "--nope"}, "unknown option --nope"},
		{[]string{"describe", "--rules"}, "--rules needs a file"},
		{[]string{"describe", "--rules", file, "--view"}, "--view needs a view id"},
		{[]string{"describe", "--rules", file, "--view", "nope"}, `no view "nope" in ` + file},
		{[]string{"describe", "--rules", v2}, "version 2 is not supported"},
		{[]string{"describe", "--rules", filepath.Join(dir, "none.json")}, "none.json: cannot read (no such file or directory)"},
		{[]string{"describe", empty}, "no architecture.json in " + empty + " (pass --rules <file>)"},
		{[]string{"describe", "--rules", file, dir}, "describe takes either a project folder or --rules, not both"},
		{[]string{"describe", dir, empty}, "describe takes one project folder, not 2"},
	} {
		code, out, errOut := scanWith(c.args...)
		if code != 2 || out != "" || !strings.Contains(errOut, c.msg) {
			t.Errorf("%v: %d %q %q, want %q", c.args, code, out, errOut, c.msg)
		}
		if !strings.HasPrefix(errOut, "depviewer describe: ") {
			t.Errorf("%v: %q", c.args, errOut)
		}
	}
}

// TestDescribeHelp: describe --help names its options and exit codes and links the docs (FR-077).
func TestDescribeHelp(t *testing.T) {
	page := helpOf(t, "describe", "--help")
	for _, args := range [][]string{{"describe", "-h"}, {"describe", "--rules", "x.json", "--help"}, {"describe", "--help", "--nope"}} {
		if got := helpOf(t, args...); got != page {
			t.Errorf("%v prints another page than describe --help", args)
		}
	}
	mustName(t, page, "describe --help", "Usage: depviewer describe", "--rules", "--view", "Exit codes", "0 ", "2 ",
		"docs/usage.md", "docs/agents.md")
	mustName(t, helpOf(t, "--help"), "--help", "depviewer describe", "describe --help")
}
