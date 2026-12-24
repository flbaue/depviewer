package toolchain

import (
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

func TestInvalid(t *testing.T) {
	cases := map[string]string{
		`{}`: "",
		`{"nodes": [], "edges": [{"lines": null}, {"lines": [1, 2.5]}]}`: "",
		`{"packages": {}}`:                            `"packages" is not a list`,
		`{"externals": null}`:                         `"externals" is not a list`,
		`{"nodes": [1]}`:                              `"nodes" holds 1`,
		`{"nodes": [{}, null]}`:                       `"nodes" holds null`,
		`{"edges": [{"lines": [1, "2"]}]}`:            `an edge's "lines" are not numbers`,
		`{"edges": [{"lines": 3}]}`:                   `an edge's "lines" are not numbers`,
		`{"nodes": [{"lines": "x"}]}`:                 "",
		`{"edges": [], "nodes": [{}], "packages": 1}`: `"packages" is not a list`,
	}
	for in, want := range cases {
		v, err := jsonv.Parse(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := Invalid(v.(*jsonv.Object)); got != want {
			t.Errorf("Invalid(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestMergeFolderPackagesAndPackageNodes(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	v, _ := jsonv.Parse(`{"packages": [{"module": "m", "package": "lib/src"}, {"module": "m"}],
	  "nodes": [{"kind": "package", "module": "m", "package": "test"}, {"kind": "package", "package": "x"},
	            {"id": "f", "kind": "file", "path": "lib/a.dart", "package": null}],
	  "edges": [{"from": "f", "to": "f", "kind": "uses"}]}`)
	r.tc.merge("m", v.(*jsonv.Object))
	got := r.m.JSON("", "", 0)
	want := `"nodes":[{"n":"m","k":"module","key":"R:m"},
{"n":"lib","k":"package","p":0,"sep":"/","key":"P:m:lib"},
{"n":"src","k":"package","p":1,"q":"lib/src","sep":"/","key":"P:m:lib/src"},
{"n":"test","k":"package","p":0,"sep":"/","key":"P:m:test"},
{"n":"a.dart","k":"file","p":0,"l":1,"path":"lib/a.dart","key":"F:m:lib/a.dart","lang":"dart"}],
"edges":[]}`
	if got[len(got)-len(want):] != want {
		t.Errorf("model = %s", got)
	}
	if r.log.Len() != 0 {
		t.Errorf("an edge to itself is no unknown reference: %s", r.log.String())
	}
}
