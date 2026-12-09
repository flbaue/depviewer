package toolchain

import (
	"github.com/flbaue/depviewer/internal/discover"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypeScriptWithoutNode(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	t.Setenv("DEPVIEWER_NODE", filepath.Join(r.dir, "no-node"))
	must(t, r.tc.Scan([]discover.Module{module("a", "/a")}, true))
	if got := r.log.String(); got != "TypeScript/JavaScript: skipped - Node.js not found (install Node 18+ or set DEPVIEWER_NODE).\n" {
		t.Errorf("log = %q", got)
	}
}

func TestTypeScriptRun(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	node := fake(t, r.dir, "node")
	t.Setenv("DEPVIEWER_NODE", node)
	write(t, filepath.Join(r.dir, "describe.json"), `{"name": "ts", "version": "1", "contract": 1, "exact": false, "toolchain": {"tool": "typescript", "version": "5.9.3", "source": "project", "path": "/ts", "supported": true}}`)
	write(t, filepath.Join(r.dir, "fragment.json"), `{"contract": 1, "errors": 3, "nodes": [{"id": "f", "kind": "file", "path": "src/a.ts", "package": "src"}]}`)
	proj := filepath.Join(r.dir, "proj")
	write(t, filepath.Join(proj, "node_modules", "typescript", "package.json"), "{}")
	ms := []discover.Module{module("web", filepath.Join(proj, "web"), discover.File{Path: "src/a.ts"})}
	r.tc.Trusted = true // the project's own TypeScript runs only with --trust-project (FR-105)
	must(t, r.tc.Scan(ms, true))
	ext := filepath.Join(r.dir, "home", "extractors", "typescript", "extract.mjs")
	if got := read(t, filepath.Join(r.dir, "describe-args")); got != ext+" --describe "+filepath.Join(proj, "node_modules", "typescript")+" project\n" {
		t.Errorf("describe arguments = %s", got)
	}
	if got := read(t, filepath.Join(r.dir, "args")); !strings.HasPrefix(got, ext+" /") {
		t.Errorf("run arguments = %s", got)
	}
	if r.tc.Errors != 3 || !strings.Contains(r.m.JSON("", "", 0), `{"n":"a.ts","k":"file","p":1,"l":1,"path":"src/a.ts"}`) ||
		!strings.Contains(r.m.JSON("", "", 0), `{"n":"src","k":"package","p":0,"sep":"/"}`) {
		t.Errorf("model = %s", r.m.JSON("", "", 0))
	}
}

func TestTypeScriptCandidates(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	proj := filepath.Join(r.dir, "proj")
	write(t, filepath.Join(proj, "node_modules", "typescript", "package.json"), "{}")
	write(t, filepath.Join(r.dir, "pkg", "package.json"), "{}")
	tsc := script(t, filepath.Join(r.dir, "pkg", "bin", "tsc"), "")
	must(t, os.MkdirAll(filepath.Join(r.dir, "path"), 0o755))
	must(t, os.Symlink(tsc, filepath.Join(r.dir, "path", "tsc")))
	chdir(t, r.dir)
	t.Setenv("DEPVIEWER_TYPESCRIPT", "over/../ride")
	// Without --trust-project the project's own TypeScript is no candidate, and the log says why (FR-105).
	got, err := r.tc.candidates(&discover.Module{Dir: filepath.Join(proj, "a", "b")})
	must(t, err)
	want := []candidate{{"override", filepath.Join(r.dir, "ride")},
		{"path", filepath.Join(r.dir, "pkg")}, {"pinned", filepath.Join(r.dir, "home", "extractors", "typescript", "node_modules", "typescript")}}
	sameCandidates(t, got, want)
	if got := r.log.String(); got != "" {
		t.Errorf("with an override, the project's TypeScript is not reached: log = %q", got)
	}
	t.Setenv("DEPVIEWER_TYPESCRIPT", "")
	note := "TypeScript/JavaScript: TypeScript (project: " + filepath.Join(proj, "node_modules", "typescript") + ") runs only with --trust-project, trying the next one\n"
	_, _ = r.tc.candidates(&discover.Module{Dir: filepath.Join(proj, "c")})
	_, _ = r.tc.candidates(&discover.Module{Dir: filepath.Join(proj, "d")})
	if got := r.log.String(); got != note {
		t.Errorf("log = %q, want the note once", got)
	}
	t.Setenv("DEPVIEWER_TYPESCRIPT", "over/../ride")
	r.tc.Trusted = true
	got, err = r.tc.candidates(&discover.Module{Dir: filepath.Join(proj, "a", "b")})
	must(t, err)
	want = append(want[:1], append([]candidate{{"project", filepath.Join(proj, "node_modules", "typescript")}}, want[1:]...)...)
	sameCandidates(t, got, want)
	r.tc.Trusted = false
	// A tsc that is not in a package, and no project TypeScript.
	must(t, os.Remove(filepath.Join(r.dir, "pkg", "package.json")))
	t.Setenv("DEPVIEWER_TYPESCRIPT", "")
	got, _ = r.tc.candidates(&discover.Module{Dir: "/"})
	if len(got) != 1 || got[0].source != "pinned" {
		t.Errorf("candidates = %v", got)
	}
	must(t, os.Remove(tsc)) // a broken link on the PATH is no tsc
	if _, err := r.tc.candidates(&discover.Module{Dir: "/"}); err != nil {
		t.Errorf("broken tsc link: %v", err)
	}
}

func TestPinnedTypeScript(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	dir := filepath.Join(r.dir, "home", "extractors", "typescript")
	must(t, os.MkdirAll(dir, 0o755))
	bin := filepath.Join(r.dir, "nodebin")
	r.tc.node = script(t, filepath.Join(bin, "node"), "")
	script(t, filepath.Join(bin, "npm"), `echo "$PATH" > "`+r.dir+`/npm-path"; echo "npm: $*" >&2; exit 1`)
	first := r.tc.pinnedTypeScript()
	if first || r.tc.pinnedTypeScript() {
		t.Error("a failing npm ci leaves no pinned TypeScript, also when asked again")
	}
	want := "TypeScript/JavaScript: installing the extractor's pinned TypeScript (npm ci, one time)...\n" +
		"npm: ci --no-audit --no-fund --loglevel=error\nTypeScript/JavaScript: 'npm ci' failed in " + dir + "\n"
	if got := r.log.String(); got != want {
		t.Errorf("log =\n%s\nwant\n%s", got, want)
	}
	if got := read(t, filepath.Join(r.dir, "npm-path")); !strings.HasPrefix(got, bin+":") {
		t.Errorf("npm runs with node's folder first on the PATH: %s", got)
	}
	r = newRig(t, "typescript", "TypeScript/JavaScript")
	write(t, filepath.Join(r.dir, "home", "extractors", "typescript", "node_modules", "typescript", "package.json"), "{}")
	if !r.tc.pinnedTypeScript() || r.log.Len() != 0 {
		t.Errorf("an installed pinned TypeScript: %s", r.log.String())
	}
}

func TestPinnedCandidateIsSkippedWhenItCannotBeInstalled(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	no := false
	r.tc.pinnedReady = &no
	c, done, err := r.tc.try(candidate{"pinned", "/p"})
	if c != nil || done || err != nil || r.log.Len() != 0 {
		t.Errorf("try = %v %v %v, log %q: the pinned copy is not even described", c, done, err, r.log.String())
	}
}

func TestNpmBeside(t *testing.T) {
	dir := t.TempDir()
	if npmBeside("node") != "npm" || npmBeside(filepath.Join(dir, "node")) != "npm" {
		t.Error("npm from the PATH")
	}
	npm := script(t, filepath.Join(dir, "npm"), "")
	if npmBeside(filepath.Join(dir, "node")) != npm {
		t.Error("the npm next to node")
	}
}

func TestSetup(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	if r.tc.setup(filepath.Join(r.dir, "missing"), []string{"true"}, "") != -1 || r.log.String() != "extractor folder missing: "+filepath.Join(r.dir, "missing")+"\n" {
		t.Errorf("missing folder: %s", r.log.String())
	}
	r.log.Reset()
	if r.tc.setup(r.dir, []string{filepath.Join(r.dir, "nothing")}, "") != -1 || !strings.HasPrefix(r.log.String(), "could not run "+filepath.Join(r.dir, "nothing")+": ") {
		t.Errorf("missing command: %s", r.log.String())
	}
	if code := r.tc.setup(r.dir, []string{"sh", "-c", "pwd > out; exit 4"}, ""); code != 4 || strings.TrimSpace(read(t, filepath.Join(r.dir, "out"))) != r.dir {
		t.Errorf("exit code %d", code)
	}
}

func sameCandidates(t *testing.T, got, want []candidate) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("candidate %d = %v, want %v", i, got[i], want[i])
		}
	}
}
