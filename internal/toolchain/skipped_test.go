package toolchain

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

func wantSkipped(t *testing.T, r *rig, want string) {
	t.Helper()
	got := jsonv.Write(r.m.Skipped)
	if got != want {
		t.Errorf("skipped = %s, want %s", got, want)
	}
	if strings.Contains(got, r.dir) {
		t.Errorf("a reason names a local path: %s", got)
	}
}

// TestSkippedModules: every module left out of the model is in its list, with a reason without local
// paths (spec FR-160).
func TestSkippedModules(t *testing.T) {
	two := []discover.Module{module("a", "/a"), module("b", "/b")}
	r := newRig(t, "dart", "Dart")
	must(t, r.tc.Scan(two, true))
	const none = `no supported Dart SDK found (install Dart 3.11 or later or set DEPVIEWER_DART)`
	wantSkipped(t, r, `[{"module":"a","language":"dart","reason":"`+none+`"},{"module":"b","language":"dart","reason":"`+none+`"}]`)

	r = newRig(t, "typescript", "TypeScript/JavaScript")
	t.Setenv("DEPVIEWER_NODE", filepath.Join(r.dir, "no-node"))
	must(t, r.tc.Scan(two[:1], true))
	wantSkipped(t, r, `[{"module":"a","language":"typescript","reason":"Node.js not found (install Node 18+ or set DEPVIEWER_NODE)"}]`)

	r = newRig(t, "dart", "Dart")
	fake(t, r.dir, "dart")
	t.Setenv("DEPVIEWER_DART", filepath.Join(r.dir, "dart"))
	write(t, filepath.Join(r.dir, "describe.json"), `{"name": "d", "version": "9", "contract": 2, "toolchain": {"supported": true}}`)
	must(t, r.tc.Scan(two, true))
	const other = `the extractor speaks another contract`
	wantSkipped(t, r, `[{"module":"a","language":"dart","reason":"`+other+`"},{"module":"b","language":"dart","reason":"`+other+`"}]`)
}

// TestSkippedRuns: a run whose extractor fails, or prints no fragment the core can read, leaves its modules out.
func TestSkippedRuns(t *testing.T) {
	for name, c := range map[string]struct{ fragment, exit, reason string }{
		"exit code":        {`{}`, "3", "the extractor failed (exit code 3)"},
		"no JSON":          {`{`, "", "the extractor printed no fragment"},
		"no object":        {`[]`, "", "the extractor printed no fragment"},
		"another contract": {`{"contract": 2}`, "", "the extractor speaks another contract"},
		"broken fragment":  {`{"contract": 1, "nodes": [1]}`, "", "the extractor printed a broken fragment"},
		"broken skipped":   {`{"contract": 1, "skipped": {}}`, "", "the extractor printed a broken fragment"},
	} {
		r := newRig(t, "jvm", "Java/Kotlin")
		r.jvm(t, describeJSON("17.0.1", true, ""), c.fragment)
		r.tc.Required = false
		t.Setenv("RUN_EXIT", c.exit)
		must(t, r.tc.Scan([]discover.Module{module("a", "/a"), module("b", "/b")}, true))
		t.Log(name)
		wantSkipped(t, r, `[{"module":"a","language":"jvm","reason":"`+c.reason+`"},{"module":"b","language":"jvm","reason":"`+c.reason+`"}]`)
	}
}

// TestFragmentFields: the modules an extractor skipped itself, the language of a file and the
// ecosystem of an external (CC-002).
func TestFragmentFields(t *testing.T) {
	r := newRig(t, "go", "Go")
	v, err := jsonv.Parse(`{"skipped": [{"module": "new", "reason": "needs go >= 9"}, {"module": 1}, {"module": "x"}],
	  "nodes": [{"id": "a", "kind": "file", "path": "a.go"}, {"id": "b", "kind": "file", "path": "b.tmpl"},
	            {"id": "c", "kind": "file", "path": "c.go", "lang": "cgo"}],
	  "externals": [{"id": "x", "package": "os", "name": "File"}]}`)
	must(t, err)
	r.tc.merge("m", v.(*jsonv.Object))
	wantSkipped(t, r, `[{"module":"new","language":"go","reason":"needs go \u003e= 9"}]`)
	got := r.m.JSON("", "", 0)
	for _, want := range []string{`"key":"F:m:a.go","lang":"go"`, `"key":"F:m:b.tmpl","lang":"go"`, `"key":"F:m:c.go","lang":"cgo"`, `"key":"XT:os.File","eco":["go"]`} {
		if !strings.Contains(got, want) {
			t.Errorf("the model lacks %s: %s", want, got)
		}
	}
	for language, want := range map[string]string{"jvm": "jvm", "typescript": "npm", "dart": "dart", "go": "go"} {
		if got := New(language, "", Resources{}, nil, nil).ecosystem(); got != want {
			t.Errorf("the ecosystem of %s is %s, want %s", language, got, want)
		}
	}
}
