package cli

import (
	"strings"
	"testing"
)

// withVersion runs f with Version set as a release build sets it.
func withVersion(t *testing.T, v string, f func()) {
	t.Helper()
	old := Version
	Version = v
	defer func() { Version = old }()
	f()
}

func helpOf(t *testing.T, args ...string) string {
	t.Helper()
	code, out, errOut := scanWith(args...)
	if code != 0 || errOut != "" {
		t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
	}
	return out
}

func mustName(t *testing.T, page, what string, names ...string) {
	t.Helper()
	for _, n := range names {
		if !strings.Contains(page, n) {
			t.Errorf("%s does not name %q:\n%s", what, n, page)
		}
	}
}

// TestCheckHelp: check --help names every option of check and exits 0 (FR-077).
func TestCheckHelp(t *testing.T) {
	for _, args := range [][]string{{"check", "--help"}, {"check", "-h"}, {"check", "--help", "--nope"}, {"--template", "x", "check", "--help"}} {
		page := helpOf(t, args...)
		mustName(t, page, "check --help", "--rules", "--view", "--model", "--format", "sarif", "--out", "--baseline",
			"--update-baseline", "--before", "--changed", "--fail-on", "--cp", "--no-tests", "--title", "Exit codes", "0 ", "1 ", "2 ")
		if page == helpOf(t, "--help") {
			t.Error("check --help prints the overview")
		}
	}
}

// TestQueryHelp: query --help and query <command> --help print one page with the commands, the
// options, the exit codes, * and ** and how a T: key becomes a selector (FR-077).
func TestQueryHelp(t *testing.T) {
	page := helpOf(t, "query", "--help")
	for _, args := range [][]string{{"query", "-h"}, {"query", "path", "--help"}, {"query", "dependents", "-h"}, {"query", "cycles", "--model", "m.json", "--help"}} {
		if got := helpOf(t, args...); got != page {
			t.Errorf("%v prints another page than query --help", args)
		}
	}
	mustName(t, page, "query --help", "dependents", "dependencies", "path", "cycles", "--model", "--level", "--format",
		"--no-tests", "--cp", "--title", "module:", "package:", "path:", "type:", "ext:", "* matches", "** matches",
		"T:<module>:<qualified name>", "type:<qualified name>", "Exit codes")
	if page == helpOf(t, "--help") || page == helpOf(t, "check", "--help") {
		t.Error("query --help prints another command's page")
	}
}

// TestHelpOverview: --help names the commands, the scan options and the scan's exit codes 0, 1 and 2 (FR-077).
func TestHelpOverview(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"--template", "x", "-h"}, {"--help", "--nope"}, {"-h", "-o"}} {
		page := helpOf(t, args...)
		if !strings.HasPrefix(page, "Usage: depviewer [options]") || !strings.Contains(page, "src/{main,test}/{java,kotlin}") {
			t.Errorf("%v: %s", args, page)
		}
		mustName(t, page, "--help", "depviewer check", "depviewer query", "--out", "--cp", "--no-tests", "--title", "--views",
			"--template", "--version", "check --help", "query --help", "Exit codes",
			"0  the file was written", "1  the scan failed", "2  invalid arguments")
	}
}

// TestHelpLinksInAClone: a build from a clone, and a release build without a version, names the
// local docs (FR-077).
func TestHelpLinksInAClone(t *testing.T) {
	for _, v := range []string{"", "dev"} {
		withVersion(t, v, func() {
			for _, args := range [][]string{{"--help"}, {"check", "--help"}, {"query", "--help"}} {
				page := helpOf(t, args...)
				mustName(t, page, v+" "+strings.Join(args, " "), "docs/usage.md", "docs/agents.md")
				if strings.Contains(page, "https://") {
					t.Errorf("%q %v links the web:\n%s", v, args, page)
				}
			}
		})
	}
}

// TestHelpLinksOfARelease: a release build links the docs at its own tag and names no path of a
// clone (FR-077).
func TestHelpLinksOfARelease(t *testing.T) {
	withVersion(t, "v1.2.3", func() {
		for _, args := range [][]string{{"--help"}, {"check", "--help"}, {"query", "--help"}} {
			page := helpOf(t, args...)
			mustName(t, page, strings.Join(args, " "), "https://github.com/flbaue/depviewer/blob/v1.2.3/docs/usage.md",
				"https://github.com/flbaue/depviewer/blob/v1.2.3/docs/agents.md")
			rest := strings.ReplaceAll(page, "https://github.com/flbaue/depviewer/blob/v1.2.3/docs/", "")
			if strings.Contains(rest, "docs/") {
				t.Errorf("%v names a path of a clone:\n%s", args, page)
			}
		}
	})
}
