package toolchain

import (
	"path/filepath"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// TestErrorsPerLanguage: the errors of a run are in its analysis entries, which add up to the run's
// (FR-119). want lists language, modules and errors of each entry.
func TestErrorsPerLanguage(t *testing.T) {
	for name, c := range map[string]struct{ fragment, want string }{
		"one language": {`"errors": 3`, `[["jvm",["app","lib"],3]]`},
		"no errors":    {`"errors": 0`, `[["jvm",["app","lib"],null]]`},
		"per language": {`"errors": 5, "languages": [{"language": "java", "modules": ["app"], "errors": 4}, {"language": "kotlin", "modules": ["lib"], "errors": 1}]`,
			`[["java",["app"],4],["kotlin",["lib"],1]]`},
		"no module loaded": {`"errors": 2, "languages": [{"language": "go", "modules": [], "errors": 2}]`, `[["go",[],2]]`},
		"some modules did not load": {`"errors": 3, "languages": [{"language": "go", "modules": ["app"], "errors": 1}, {"language": "go", "modules": [], "errors": 2}]`,
			`[["go",["app"],1],["go",[],2]]`},
		"an entry without modules and errors": {`"errors": 0, "languages": [{"language": "go", "modules": []}]`, `[]`},
		"errors no entry has":                 {`"errors": 3, "languages": [{"language": "java", "modules": ["app"]}, {"language": "kotlin", "modules": ["lib"], "errors": 1}]`, `[["java",["app"],2],["kotlin",["lib"],1]]`},
		"errors and no entry":                 {`"errors": 3, "languages": []`, `[["jvm",[],3]]`},
		"more errors than the run's":          {`"errors": 3, "languages": [{"language": "java", "modules": ["app"], "errors": 2}, {"language": "kotlin", "modules": ["lib"], "errors": 9}]`, `[["java",["app"],2],["kotlin",["lib"],1]]`},
		"negative errors":                     {`"errors": -3, "languages": [{"language": "java", "modules": ["app"], "errors": -2}]`, `[["java",["app"],null]]`},
		"errors beyond any count":             {`"errors": 1e300`, `[["jvm",["app","lib"],1000000000]]`},
	} {
		r := newRig(t, "jvm", "Java/Kotlin")
		r.jvm(t, describeJSON("17.0.1", true, `, "exact": true`), `{"contract": 1, `+c.fragment+`}`)
		must(t, r.tc.Scan([]discover.Module{module("app", "/p/app", discover.File{Path: "A.java"}), module("lib", "/p/lib", discover.File{Path: "B.kt"})}, true))
		if got := entries(r.m.Analysis); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
		sum := 0
		for _, o := range r.m.Analysis {
			sum += jsonv.Int(o.(*jsonv.Object).Get("errors"))
		}
		if sum != r.tc.Errors {
			t.Errorf("%s: the entries have %d errors, the model %d", name, sum, r.tc.Errors)
		}
	}
}

// TestErrorsOfSeveralSources: a run whose modules found their toolchain in different places has an
// entry per place, and its errors count once.
func TestErrorsOfSeveralSources(t *testing.T) {
	for name, c := range map[string]struct{ fragment, want string }{
		"one language": {`{"errors": 3}`, `[["x",["a"],3],["x",["b"],null]]`},
		"languages":    {`{"errors": 3, "languages": [{"language": "x", "errors": 2}, {"language": "y", "modules": ["b"], "errors": 1}]}`, `[["x",["a"],2],["x",["b"],null],["y",["b"],1]]`},
	} {
		r := newRig(t, "x", "X")
		frag, err := jsonv.Parse(c.fragment)
		must(t, err)
		a, b := module("a", filepath.FromSlash("/a")), module("b", filepath.FromSlash("/b"))
		r.tc.provenance(frag.(*jsonv.Object), &run{modules: []*discover.Module{&a, &b}, choices: []*choice{{source: "path"}, {source: "override"}}}, nil)
		if got := entries(r.m.Analysis); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

func entries(analysis []any) string {
	out := []any{}
	for _, o := range analysis {
		a := o.(*jsonv.Object)
		out = append(out, []any{a.Get("language"), a.Get("modules"), a.Get("errors")})
	}
	return jsonv.Write(out)
}
