package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// files lists the files in dir, to show that a call wrote nothing.
func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	must(t, err)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// TestMisuseExits2: invalid arguments exit 2 and write nothing (FR-078).
func TestMisuseExits2(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.dir, "a-file"), "", 0o644)
	out := filepath.Join(e.dir, "out")
	must(t, os.MkdirAll(out, 0o755))
	chdir(t, out)
	cases := map[string][]string{
		"depviewer: unknown option --bogus\n": {"--bogus", p},
		"depviewer: unknown option -\n":       {"-"},
		"depviewer: -o needs a value\n":       {"-o"},
		"depviewer: --views needs a value\n":  {p, "--views"},
		"depviewer: unknown command \"helpp\" (check, query, describe, init, edit, mcp, or a folder to scan)\n":                {"helpp"},
		"depviewer: unknown command \"no//such/\" (check, query, describe, init, edit, mcp, or a folder to scan)\n":            {"--no-tests", "no//such/"},
		"depviewer: unknown command \"" + e.dir + "/a-file\" (check, query, describe, init, edit, mcp, or a folder to scan)\n": {e.dir + "/a-file"},
		"depviewer: not a directory: /nonexistent\n":                                                                           {p, "/nonexistent"},
		"depviewer: -o x.txt: the output file must end in .html, .htm or .json\n":                                              {"-o", "x.txt", p},
		"depviewer: -o deps: the output file must end in .html, .htm or .json\n":                                               {"-o", "deps", p},
		"depviewer: --views /nonexistent.json: no such file\n":                                                                 {"--views", "/nonexistent.json", p},
		"depviewer: --views : no such file\n":                                                                                  {"--views", "", "-o", "x.json", p},
		"depviewer: --template /nonexistent.html: no such file\n":                                                              {"--template", "/nonexistent.html", p},
		"depviewer: --template x: no such file\n":                                                                              {"--template", "x"},
		"depviewer: check comes first, before the options (check --help)\n":                                                    {"--no-tests", "check"},
		"depviewer: query comes first, before the options (query --help)\n":                                                    {"-o", "x.json", "query"},
		"depviewer: describe comes first, before the options (describe --help)\n":                                              {"--no-tests", "describe"},
		"depviewer: mcp comes first, before the options (mcp --help)\n":                                                        {"-o", "x.json", "mcp"},
		"depviewer: init comes first, before the options (init --help)\n":                                                      {"-o", "x.json", "init"},
		"depviewer: edit comes first, before the options (edit --help)\n":                                                      {"-o", "x.json", "edit"},
	}
	for want, args := range cases {
		code, stdout, errOut := scanWith(args...)
		if code != 2 || stdout != "" || errOut != want {
			t.Errorf("%v: %d %q, want 2 %q", args, code, errOut, want)
		}
		if got := files(t, out); len(got) != 0 {
			t.Errorf("%v wrote %v", args, got)
		}
	}
	if code, _, errOut := scanWith("-o", "out.html", "--no-tests", p); code != 0 {
		t.Errorf("a valid scan: %d %s", code, errOut)
	}
}

// TestOutputNames: .json in any case writes the model, .html and .htm in any case the viewer (FR-078, FR-009).
func TestOutputNames(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	for name, viewer := range map[string]bool{"deps.JSON": false, "deps.Json": false, "deps.htm": true, "deps.HTML": true, "deps.HtM": true} {
		out := filepath.Join(e.dir, name)
		if code, _, errOut := scanWith("-o", out, p); code != 0 {
			t.Fatalf("%s: %d %s", name, code, errOut)
		}
		if got := strings.HasPrefix(read(t, out), "<script>"); got != viewer {
			t.Errorf("%s: viewer %v, want %v", name, got, viewer)
		}
	}
}

// TestScanFailureExits1: a folder without sources and an output that cannot be written exit 1 (FR-078).
func TestScanFailureExits1(t *testing.T) {
	e := newEnv(t)
	code, _, errOut := scanWith(e.project(t, "empty", "README.md"))
	if code != 1 || errOut != "depviewer: no source files found (.java, .kt, .ts/.js, .dart, .go)\n" {
		t.Errorf("no sources: %d %q", code, errOut)
	}
	p := e.project(t, "shop", "A.java")
	for _, name := range []string{"x.html", "x.json"} {
		out := filepath.Join(e.dir, "no", "dir", name)
		code, _, errOut = scanWith("-o", out, p)
		last := errOut[strings.LastIndex(strings.TrimSuffix(errOut, "\n"), "\n")+1:]
		if want := "depviewer: cannot write " + out + ": no such file or directory\n"; code != 1 || last != want {
			t.Errorf("%s: %d %q, want %q", name, code, last, want)
		}
	}
}

// TestCheckOutNames: check --out takes .html and .htm in any case, else exits 2 before it scans (FR-078, FR-036).
func TestCheckOutNames(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(p, "architecture.json"), `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:a"]}], "assign": {}, "rules": [{"id": "nc", "kind": "no-cycles", "level": "package"}]}]}`, 0o644)
	for _, name := range []string{"report.json", "report.txt", "report"} {
		out := filepath.Join(e.dir, name)
		code, _, errOut := scanWith("check", "--out", out, p)
		if want := "depviewer check: --out " + out + ": the viewer file must end in .html or .htm\n"; code != 2 || errOut != want {
			t.Errorf("%s: %d %q, want %q", name, code, errOut, want)
		}
		if _, err := os.Stat(out); err == nil {
			t.Errorf("%s was written", name)
		}
	}
	for _, name := range []string{"report.HTM", "report.Html"} {
		out := filepath.Join(e.dir, name)
		if code, _, errOut := scanWith("check", "--out", out, p); code != 0 {
			t.Errorf("%s: %d %s", name, code, errOut)
		}
		if _, err := os.Stat(out); err != nil {
			t.Errorf("%s was not written", name)
		}
	}
}

// TestProgressNamesNoTemporaryFile: check and query scan into a temporary model, which their
// progress lines do not name (FR-078).
func TestProgressNamesNoTemporaryFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(p, "architecture.json"), `{"views": [{"id": "v", "groups": [], "assign": {}, "rules": [{"id": "nc", "kind": "no-cycles", "level": "package"}]}]}`, 0o644)
	for _, args := range [][]string{{"query", "dependents", "package:a", p}, {"check", p}} {
		_, stdout, errOut := scanWith(args...)
		if !strings.Contains(errOut, "1 types, 1 members") || strings.Contains(stdout+errOut, "depviewer-check") || strings.Contains(errOut, " -> ") {
			t.Errorf("%v: %q %q", args, stdout, errOut)
		}
	}
}
