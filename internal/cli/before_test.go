package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// beforeModel is the test model without its edge from PriceCalculator.gross back to Order.total(),
// so that edge of the cycle is new.
func beforeModel(t *testing.T) string {
	t.Helper()
	v, err := jsonv.Parse(read(t, testdata(t, "model.json")))
	must(t, err)
	m := v.(*jsonv.Object)
	edges := m.Get("edges").([]any)
	m.Set("edges", append([]any{edges[0]}, edges[2:]...))
	p := filepath.Join(t.TempDir(), "before.json")
	writeFile(t, p, jsonv.Write(m), 0o644)
	return p
}

// TestCheckBefore: with the model from before the change, each dependency of a cycle says whether it
// is new (spec FR-080). Lines do not count, so the same model marks nothing new.
func TestCheckBefore(t *testing.T) {
	code, out, _ := checkWith(t, "--before", testdata(t, "model.json"))
	wantRun(t, "the same model, text", code, out, 1, read(t, testdata(t, "report.txt")))
	code, out, _ = checkWith(t, "--before", testdata(t, "model.json"), "--format", "json")
	if code != 1 || strings.Count(out, `"new":false`) != 2 || strings.Contains(out, `"new":true`) {
		t.Errorf("the same model, json: %d %s", code, out)
	}
	before := beforeModel(t)
	code, out, _ = checkWith(t, "--before", before)
	want := strings.Replace(read(t, testdata(t, "report.txt")), "OrderService.java:12\n", "OrderService.java:12  new\n", 1)
	wantRun(t, "one new dependency, text", code, out, 1, want)
	code, out, _ = checkWith(t, "--before", before, "--format", "json")
	if code != 1 || strings.Count(out, `"new":true`) != 1 || strings.Count(out, `"new":false`) != 1 ||
		!strings.Contains(out, `"from":"com.example.service.PriceCalculator.gross(double)","to":"com.example.domain.Order.total()","path":"src/main/java/com/example/service/OrderService.java","lines":[12],"count":1,"new":true}`) {
		t.Errorf("one new dependency, json: %d %s", code, out)
	}
	if code, out, _ := checkWith(t, "--format", "json"); code != 1 || strings.Contains(out, `"new"`) {
		t.Errorf("without --before nothing is marked: %s", out)
	}
}

// TestCheckBeforeInvalid: a --before file that is not a model is invalid input, found before the scan.
func TestCheckBeforeInvalid(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"--before", filepath.Join(dir, "none.json")}, "none.json: cannot read (no such file or directory)"},
		{[]string{"--before", testdata(t, "rules.json")}, "not a depviewer model"},
		{[]string{"--before", testdata(t, "model.json"), "--baseline", filepath.Join(dir, "b.json"), "--update-baseline"}, "--before does not apply to --update-baseline"},
		{[]string{"--before"}, "--before needs a file"},
	} {
		code, out, errOut := checkWith(t, c.args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "depviewer check: ") || !strings.Contains(errOut, c.msg) {
			t.Errorf("%v: %d %q %q, want %q", c.args, code, out, errOut, c.msg)
		}
	}
	e := newEnv(t)
	p := e.project(t, "p", "src/main/java/A.java")
	code, _, errOut := scanWith("check", "--rules", testdata(t, "rules.json"), "--before", filepath.Join(dir, "none.json"), p)
	if code != 2 || strings.Contains(errOut, "Scanning") {
		t.Errorf("a bad --before is found before the scan: %d %q", code, errOut)
	}
	mustName(t, helpOf(t, "check", "--help"), "check --help", "--before")
}
