package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
)

func initProject(t *testing.T) (*env, string, string) {
	t.Helper()
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java", "src/main/java/gen/G.java")
	return e, p, filepath.Join(p, "architecture.json")
}

// TestInitWrites: init writes a file that check reads, and says what it holds (FR-085).
func TestInitWrites(t *testing.T) {
	_, p, file := initProject(t)
	code, out, errOut := scanWith("init", p)
	want := "wrote " + file + ": 1 group, one per package, and the rules layers and no-cycles\n" +
		"next: name the groups, correct their order, then run depviewer check\n"
	if code != 0 || out != want || strings.Contains(errOut, "->") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if got := files(t, p); !reflect.DeepEqual(got, []string{"architecture.json", "src"}) {
		t.Errorf("files %v", got)
	}
	a, err := arch.Load(file)
	if err != nil || len(a.Views) != 1 || a.Root.Has("exclude") {
		t.Errorf("%v %s", err, read(t, file))
	}
	if code, out, errOut := scanWith("check", p); code != 0 {
		t.Errorf("check: %d %q %q", code, out, errOut)
	}
}

// TestInitCurrentFolder: without a folder, init drafts the current one (FR-085).
func TestInitCurrentFolder(t *testing.T) {
	_, p, file := initProject(t)
	chdir(t, p)
	code, out, errOut := scanWith("init", "--no-tests")
	if code != 0 || !strings.HasPrefix(out, "wrote architecture.json: ") {
		t.Fatalf("%d %q %q", code, out, errOut)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error(err)
	}
}

// TestInitKeepsAnExistingFile: an existing file stays as it is without --force, and nothing is
// scanned (FR-085).
func TestInitKeepsAnExistingFile(t *testing.T) {
	_, p, file := initProject(t)
	for _, text := range []string{"mine", ""} {
		writeFile(t, file, text, 0o644)
		code, out, errOut := scanWith("init", p)
		if want := "depviewer init: " + file + " exists (--force overwrites it)\n"; code != 2 || out != "" || errOut != want {
			t.Errorf("%d %q %q", code, out, errOut)
		}
		if got := read(t, file); got != text {
			t.Errorf("the file is %q", got)
		}
	}
	must(t, os.Remove(file))
	must(t, os.Symlink("nowhere.json", file))
	if code, _, _ := scanWith("init", p); code != 2 {
		t.Errorf("a dangling link: exit %d", code)
	}
}

// TestInitForce: --force replaces the file and keeps its exclude list, its mode and a link to it (FR-085).
func TestInitForce(t *testing.T) {
	e, p, file := initProject(t)
	target := filepath.Join(e.dir, "shared.json")
	writeFile(t, target, `{"version": 1, "exclude": ["**/gen"], "views": [{"id": "old"}]}`, 0o600)
	must(t, os.Symlink(target, file))
	code, _, errOut := scanWith("init", "--force", "--exclude", "**/tmp", "--exclude", "**/gen", p)
	if code != 0 || !strings.Contains(errOut, "1 Java and 0 Kotlin files") {
		t.Fatalf("%d %q", code, errOut)
	}
	a, err := arch.Load(target)
	must(t, err)
	if got := a.Excludes(); !reflect.DeepEqual(got, []string{"**/gen", "**/tmp"}) || strings.Contains(a.Text, "old") {
		t.Errorf("excludes %v in %s", got, a.Text)
	}
	link, err := os.Lstat(file)
	must(t, err)
	info, err := os.Stat(target)
	must(t, err)
	if link.Mode()&os.ModeSymlink == 0 || info.Mode().Perm() != 0o600 {
		t.Errorf("link %v, target %v", link.Mode(), info.Mode())
	}
	if got := files(t, e.dir); strings.Contains(strings.Join(got, " "), "tmp") {
		t.Errorf("left %v", got)
	}
}

// TestInitForceUnusable: a file whose exclude list cannot be read stays as it is even with --force:
// the list would be lost (FR-085).
func TestInitForceUnusable(t *testing.T) {
	_, p, file := initProject(t)
	for _, text := range []string{"{", `{"exclude": ["**/gen", "a//b"], "views": []}`} {
		writeFile(t, file, text, 0o644)
		code, out, errOut := scanWith("init", "--force", p)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "depviewer init: "+file+": ") ||
			!strings.HasSuffix(errOut, " (its exclude list cannot be kept; correct or delete the file)\n") {
			t.Errorf("%d %q %q", code, out, errOut)
		}
		if got := read(t, file); got != text {
			t.Errorf("the file is %q", got)
		}
	}
}

// TestInitForceLink: --force refuses a link that cannot be followed and keeps it (FR-085).
func TestInitForceLink(t *testing.T) {
	_, p, file := initProject(t)
	for _, target := range []string{"nowhere.json", "architecture.json"} { // the second links to itself
		must(t, os.Symlink(target, file))
		code, _, errOut := scanWith("init", "--force", p)
		if want := "depviewer init: " + file + " is a link to a file that cannot be read ("; code != 2 || !strings.HasPrefix(errOut, want) {
			t.Errorf("a link to %s: %d %q", target, code, errOut)
		}
		if got, err := os.Readlink(file); err != nil || got != target {
			t.Errorf("the link to %s is %q, %v", target, got, err)
		}
		must(t, os.Remove(file))
	}
}

// TestInitFileWrittenMeanwhile: a file that appears during the scan is not overwritten (FR-085).
func TestInitFileWrittenMeanwhile(t *testing.T) {
	e, p, file := initProject(t)
	exe := filepath.Join(e.dir, "bin", "java")
	writeFile(t, exe, strings.Replace(read(t, exe), "#!/bin/sh\n", "#!/bin/sh\necho mine > '"+file+"'\n", 1), 0o755)
	if code, _, errOut := scanWith("init", p); code != 2 || !strings.Contains(errOut, " exists (--force overwrites it)") {
		t.Errorf("%d %q", code, errOut)
	}
	if got := read(t, file); got != "mine\n" {
		t.Errorf("the file is %q", got)
	}
}

// TestInitNoCode: a scan that finds no code outside tests exits 1 and writes nothing (FR-085).
func TestInitNoCode(t *testing.T) {
	e, _, _ := initProject(t)
	p := e.project(t, "tests", "src/test/java/A.java")
	writeFile(t, filepath.Join(e.dir, "fragment-java.json"), `{"contract": 1, "packageSep": ".", "errors": 0, "nodes": [], "edges": []}`, 0o644)
	code, _, errOut := scanWith("init", p)
	if code != 1 || !strings.HasSuffix(errOut, "depviewer init: the scan found no code outside tests to draft from\n") {
		t.Errorf("%d %q", code, errOut)
	}
	if got := files(t, p); !reflect.DeepEqual(got, []string{"src"}) {
		t.Errorf("files %v", got)
	}
}

// TestInitMisuse: invalid arguments exit 2, a failed scan 1, and neither writes a file (FR-085, FR-078).
func TestInitMisuse(t *testing.T) {
	e, p, file := initProject(t)
	empty := e.project(t, "empty", "README.md")
	tests := e.project(t, "tests", "src/test/java/T.java")
	for _, c := range []struct {
		code int
		want string
		args []string
	}{
		{2, "unknown option --nope", []string{"--nope", p}},
		{2, "unknown option -o", []string{"-o", "x.json", p}},
		{2, "--cp needs a value", []string{p, "--cp"}},
		{2, "--exclude needs a value", []string{p, "--exclude"}},
		{2, "not a directory: /nonexistent", []string{"/nonexistent"}},
		{2, "init takes one project folder, not 2", []string{p, empty}},
		{2, "--exclude: ", []string{"--exclude", "a//b", p}},
		{1, "no source files found (.java, .kt, .ts/.js, .dart, .go)", []string{empty}},
		{1, "no source files found (.java, .kt, .ts/.js, .dart, .go)", []string{"--no-tests", tests}},
	} {
		code, out, errOut := scanWith(append([]string{"init"}, c.args...)...)
		if code != c.code || out != "" || !strings.HasPrefix(errOut, "depviewer init: "+c.want) {
			t.Errorf("%v: %d %q %q", c.args, code, out, errOut)
		}
	}
	if _, err := os.Stat(file); err == nil {
		t.Error("a file was written")
	}
}

// TestInitCannotWrite: a folder in the way exits 1 and leaves no temporary file.
func TestInitCannotWrite(t *testing.T) {
	_, p, file := initProject(t)
	must(t, os.MkdirAll(filepath.Join(file, "x"), 0o755))
	code, _, errOut := scanWith("init", "--force", p)
	if code != 1 || !strings.Contains(errOut, "depviewer init: cannot write "+file+": ") {
		t.Errorf("%d %q", code, errOut)
	}
	if got := files(t, p); !reflect.DeepEqual(got, []string{"architecture.json", "src"}) {
		t.Errorf("files %v", got)
	}
}

// TestInitScanOptions: the scan options reach the extractor.
func TestInitScanOptions(t *testing.T) {
	e, p, _ := initProject(t)
	code, _, errOut := scanWith("init", "--cp", "lib.jar", "--classes", "--trust-project", p)
	req := read(t, filepath.Join(e.dir, "request-java.json"))
	if code != 0 || !strings.Contains(req, "lib.jar") || !strings.Contains(req, `"classes"`) || !strings.Contains(errOut, "--trust-project: ") {
		t.Errorf("%d %q %s", code, errOut, req)
	}
}

// TestInitSummary: what init says about the draft (FR-085).
func TestInitSummary(t *testing.T) {
	for _, c := range []struct {
		draft arch.Draft
		want  string
	}{
		{arch.Draft{Per: "module", Groups: 2}, "wrote f: 2 groups, one per module, and the rules layers and no-cycles\n"},
		{arch.Draft{Per: "package", Groups: 3, Below: "p", Ungrouped: "p", Cycles: [][]string{{"a", "b", "c"}}},
			"wrote f: 3 groups, one per package below p, and the rules layers and no-cycles\n" +
				"note: the files directly in p are in no group\n" +
				"note: a, b, c depend on each other and share a layer\n"},
	} {
		if got := draftSummary("f", &c.draft); got != c.want+"next: name the groups, correct their order, then run depviewer check\n" {
			t.Errorf("%q", got)
		}
	}
}

// TestInitHelp: init --help names its options and exit codes, and the overview names init (FR-077).
func TestInitHelp(t *testing.T) {
	page := helpOf(t, "init", "--help")
	if page != helpOf(t, "init", "-h", "--nope") {
		t.Error("-h prints another page")
	}
	mustName(t, page, "init --help", "Usage: depviewer init", "--force", "--cp", "--classes", "--trust-project", "--no-tests",
		"--exclude", "Exit codes", "0  ", "1  ", "2  ")
	mustName(t, helpOf(t, "--help"), "--help", "depviewer init", "init --help")
}
