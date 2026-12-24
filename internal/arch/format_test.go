package arch

import (
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Models of format 1 and models from before it (spec FR-160).

const keyedModel = `{"format":1,"skipped":[],"edgeKinds":["uses"],"nodes":[
{"n":"m","k":"module","key":"R:m"},
{"n":"p","k":"package","p":0,"key":"P:m:p"},
{"n":"A","k":"file","p":1,"path":"A.kt","key":"F:m:other","lang":"java"},
{"n":"A","k":"class","p":2,"q":"p.A","key":"T:m:p.A"},
{"n":"f","k":"field","p":3},
{"n":"External","k":"ext-root","key":"X"},
{"n":"os","k":"ext-package","p":5,"key":"XP:os"},
{"n":"F","k":"ext-type","p":6,"q":"os.F","key":"XT:os.F"}],"edges":[]}`

func TestFormatProblem(t *testing.T) {
	const bad = `"format" must be a whole number from 1`
	for in, want := range map[string]string{
		`{}`:              "",
		`[]`:              "",
		`{"format": 1}`:   "",
		`{"format": 1.0}`: "",
		`{"format": 2}`:   "the model has format 2, this depviewer reads up to format 1: use a newer depviewer, or scan again with this one",
		`{"format": 0}`:   bad, `{"format": 1.5}`: bad, `{"format": 2.5}`: bad, `{"format": "1"}`: bad, `{"format": null}`: bad, `{"format": -1}`: bad,
	} {
		v, err := jsonv.Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := FormatProblem(v); got != want {
			t.Errorf("FormatProblem(%s) = %q, want %q", in, got, want)
		}
	}
}

// TestKeysOfAFormat1Model: a missing or broken key makes the model invalid, for every kind that has one.
func TestKeysOfAFormat1Model(t *testing.T) {
	if p := ModelProblem(parseModelObject(t, keyedModel)); p != "" {
		t.Fatalf("a model with keys: %s", p)
	}
	for _, key := range []string{"R:m", "P:m:p", "F:m:other", "T:m:p.A", "X", "XP:os", "XT:os.F"} {
		for _, broken := range []string{``, `,"key":""`, `,"key":5`, `,"key":null`} {
			in := strings.Replace(keyedModel, `,"key":"`+key+`"`, broken, 1)
			if p := ModelProblem(parseModelObject(t, in)); !strings.HasSuffix(p, ` needs a "key" that is a non-empty string`) {
				t.Errorf("%s as %q: %q", key, broken, p)
			}
		}
	}
	old := strings.Replace(strings.Replace(keyedModel, `"format":1,`, "", 1), `,"key":"X"`, "", 1)
	if p := ModelProblem(parseModelObject(t, old)); p != "" {
		t.Errorf("a model without a format needs no keys: %s", p)
	}
}

// TestKeysAndLanguagesAreRead: the graph and Resolve take the key and the language the model has.
func TestKeysAndLanguagesAreRead(t *testing.T) {
	root := parseModelObject(t, keyedModel)
	g := NewGraph(root)
	if g.Key[2] != "F:m:other" || g.Key[4] != "T:m:p.A" || g.ID[4] != "T:m:p.A#f" {
		t.Errorf("keys = %q, ids = %q", g.Key, g.ID)
	}
	if !g.Exact(3) {
		t.Error("the file is Java, whatever its name")
	}
	view := parseModelObject(t, `{"groups":[{"id":"g"}],"assign":{"F:m:other":"g","F:m:A.kt":"no"}}`)
	if got := Resolve(view, root.Get("nodes").([]any)).Group[3]; got != "g" {
		t.Errorf("the class is in %q", got)
	}
}

// TestAnOldModelsKeysAreBuilt: fields a model without a format has by chance do not count.
func TestAnOldModelsKeysAreBuilt(t *testing.T) {
	root := parseModelObject(t, strings.Replace(keyedModel, `"format":1,`, "", 1))
	DropFormatFields(root)
	g := NewGraph(root)
	if g.Key[2] != "F:m:A.kt" || g.Exact(3) {
		t.Errorf("key %q, exact %v", g.Key[2], g.Exact(3))
	}
	root = parseModelObject(t, keyedModel)
	DropFormatFields(root)
	if g := NewGraph(root); g.Key[2] != "F:m:other" {
		t.Errorf("a model with a format lost its key: %q", g.Key[2])
	}
}
