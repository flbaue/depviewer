package cli

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// sarifResults parses a SARIF report and returns each result as "uri:line  ruleId".
func sarifResults(t *testing.T, report string) []string {
	t.Helper()
	var s struct {
		Version string `json:"version"`
		Runs    []struct {
			Results []struct {
				RuleID    string `json:"ruleId"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct{ URI string }    `json:"artifactLocation"`
						Region           struct{ StartLine int } `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(report), &s); err != nil || s.Version != "2.1.0" || len(s.Runs) != 1 {
		t.Fatalf("not SARIF 2.1.0 (%v):\n%s", err, report)
	}
	var out []string
	for _, r := range s.Runs[0].Results {
		at := "-"
		if len(r.Locations) > 0 {
			p := r.Locations[0].PhysicalLocation
			at = p.ArtifactLocation.URI
			if p.Region.StartLine > 0 {
				at += ":" + strconv.Itoa(p.Region.StartLine)
			}
		}
		out = append(out, at+"  "+r.RuleID)
	}
	return out
}

// TestCheckSARIF: --format sarif writes SARIF on stdout, with the model's paths for --model, and
// fails as the other formats do (spec FR-049).
func TestCheckSARIF(t *testing.T) {
	code, out, errOut := checkWith(t, "--format", "sarif")
	if code != 1 || errOut != "" {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	got := strings.Join(sarifResults(t, out), "\n")
	want := strings.Join([]string{
		"src/main/java/com/example/app/Main.java:1  layers/all-grouped",
		"src/main/java/com/example/domain/Order.java:25  layers/layering",
		"src/main/java/com/example/domain/Order.java:25  layers/no-pkg-cycles",
		"src/main/java/com/example/infra/InMemoryOrderRepository.java:1  layers/all-grouped",
		"src/main/kotlin/com/example/notify/Notifications.kt:1  layers/all-grouped",
	}, "\n")
	if got != want {
		t.Errorf("results:\n%s\nwant\n%s", got, want)
	}
	if code, _, _ := checkWith(t, "--format", "sarif", "--fail-on", "never"); code != 0 {
		t.Errorf("--fail-on never: exit %d", code)
	}
	// Without rules: a report without results.
	code, out, _ = scanWith("check", "--format", "sarif", "--rules", writeArch(t, `{"version": 1, "views": []}`), "--model", testdata(t, "model.json"))
	if code != 0 || len(sarifResults(t, out)) != 0 {
		t.Errorf("no rules: exit %d\n%s", code, out)
	}
}

// TestCheckSARIFPaths: when check scans, a result's path is relative to the current folder: the
// module's folder and the file's path in it.
func TestCheckSARIFPaths(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, filepath.Join("repo", "proj"), "src/main/java/A.java")
	writeFile(t, filepath.Join(p, "architecture.json"), `{"version": 1, "views": [{"id": "v", "name": "V", "groups": [],
	  "rules": [{"id": "all", "kind": "no-ungrouped"}]}]}`, 0o644)
	t.Chdir(filepath.Join(e.dir, "repo"))
	code, out, errOut := scanWith("check", "--format", "sarif", "proj")
	if code != 1 {
		t.Fatalf("exit %d\n%s", code, errOut)
	}
	if got := strings.Join(sarifResults(t, out), "\n"); !strings.HasPrefix(got, "proj/src/main/java/A.java") {
		t.Errorf("results:\n%s", got)
	}
}

// TestCheckChanged: --changed keeps the violations whose source is in a listed file and computes the
// exit code from what it keeps, but resolved entries from the whole model (spec FR-050).
func TestCheckChanged(t *testing.T) {
	dir := t.TempDir()
	list := func(lines ...string) string {
		p := filepath.Join(dir, "changed.txt")
		writeFile(t, p, strings.Join(lines, "\n"), 0o644)
		return p
	}
	code, out, _ := checkWith(t, "--changed", list("repo/src/main/java/com/example/domain/Order.java", ""))
	wantRun(t, "Order.java", code, out, 1, "src/main/java/com/example/domain/Order.java:25  error  layering  dom -> svc\n"+
		"    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)\n"+
		"src/main/java/com/example/domain/Order.java:25  error  no-pkg-cycles  cycle com.example.domain, com.example.service\n"+
		"    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)  src/main/java/com/example/domain/Order.java:25\n"+
		"    com.example.service.PriceCalculator.gross(double) -> com.example.domain.Order.total() (call)  src/main/java/com/example/service/OrderService.java:12\n"+
		kotlinLimit+"errors: 2, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n")
	code, out, _ = checkWith(t, "--changed", list("./src/main/java/com/example/service/OrderService.java"))
	if code != 1 || !strings.HasPrefix(out, "src/main/java/com/example/service/OrderService.java:12  error  no-pkg-cycles") ||
		!strings.HasSuffix(out, "errors: 1, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n") {
		t.Errorf("./OrderService.java: exit %d\n%s", code, out)
	}
	code, out, _ = checkWith(t, "--changed", list("README.md", "src/main/java/com/example/app/Other.java"))
	wantRun(t, "no violation in the listed files", code, out, 0, kotlinLimit+"errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n")
	code, out, _ = checkWith(t, "--changed", list("src/main/java/com/example/domain/Order.java"), "--format", "sarif")
	if got := strings.Join(sarifResults(t, out), ", "); code != 1 || got != "src/main/java/com/example/domain/Order.java:25  layers/layering, src/main/java/com/example/domain/Order.java:25  layers/no-pkg-cycles" {
		t.Errorf("SARIF: exit %d, %s", code, got)
	}
	// A baselined violation outside the listed files is neither reported nor resolved.
	b := filepath.Join(dir, "b.json")
	writeFile(t, b, baselinedJSON, 0o644)
	code, out, _ = checkWith(t, "--changed", list("src/main/java/com/example/app/Main.java"), "--baseline", b)
	if code != 1 || !strings.HasSuffix(out, "errors: 1, warnings: 0, baselined: 0, resolved: 1, overlaps: 0\n") || strings.Contains(out, "  layering  ") {
		t.Errorf("baseline: exit %d\n%s", code, out)
	}
}

// TestCheckChangedAbsolute: an absolute path in the list is taken relative to the current folder.
func TestCheckChangedAbsolute(t *testing.T) {
	abs, err := filepath.Abs("src/main/java/com/example/domain/Order.java")
	must(t, err)
	p := filepath.Join(t.TempDir(), "changed.txt")
	writeFile(t, p, abs+"\n", 0o644)
	code, out, _ := checkWith(t, "--changed", p)
	if code != 1 || !strings.HasSuffix(out, "errors: 2, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n") {
		t.Errorf("an absolute path: exit %d\n%s", code, out)
	}
}

// TestCheckChangedStdin: --changed - reads the list from stdin.
func TestCheckChangedStdin(t *testing.T) {
	stdin = strings.NewReader("src/main/java/com/example/domain/Order.java\n")
	defer func() { stdin = nil }()
	code, out, _ := checkWith(t, "--changed", "-")
	if code != 1 || !strings.HasSuffix(out, "errors: 2, warnings: 0, baselined: 0, resolved: 0, overlaps: 0\n") {
		t.Errorf("from stdin: exit %d\n%s", code, out)
	}
}

// TestCheckChangedInvalid: --changed with a file that cannot be read, or with --update-baseline, is
// invalid input.
func TestCheckChangedInvalid(t *testing.T) {
	m, r := testdata(t, "model.json"), testdata(t, "rules.json")
	cases := map[string][]string{
		"--changed needs a file":                        {"--changed"},
		"none.txt: cannot read (":                       {"--rules", r, "--changed", filepath.Join(t.TempDir(), "none.txt"), "--model", m},
		"--changed does not apply to --update-baseline": {"--rules", r, "--changed", "x", "--baseline", "b.json", "--update-baseline", "--model", m},
		"--format must be text, json or sarif":          {"--rules", r, "--format", "xml", "--model", m},
		"--format needs text, json or sarif":            {"--format"},
	}
	for want, args := range cases {
		code, out, errOut := scanWith(append([]string{"check"}, args...)...)
		if code != 2 || out != "" || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d %q %q, want %q", args, code, out, errOut, want)
		}
	}
}

// TestModuleDirs: the folders of the modules by name, each once, also two folders of one name.
func TestModuleDirs(t *testing.T) {
	f := &found{
		roots: []discover.Root{{Module: "m", ProjectDir: "/a"}, {Module: "m", ProjectDir: "/a"}, {Module: "m", ProjectDir: "/b"}},
		ts:    []discover.Module{{Name: "t", Dir: "/c"}},
		dart:  []discover.Module{{Name: "d", Dir: "/e"}, {Name: "m", Dir: "/b"}},
	}
	want := map[string][]string{"m": {"/a", "/b"}, "t": {"/c"}, "d": {"/e"}}
	if got := f.moduleDirs(); !reflect.DeepEqual(got, want) {
		t.Errorf("module folders %v, want %v", got, want)
	}
}

// TestLocate: a file is in its module's folder, relative to the current folder; of two folders of
// one name, in the one that has the file, else the first; on a model without folders, the model's path.
func TestLocate(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "one", "src", "A.java"), "", 0o644)
	writeFile(t, filepath.Join(dir, "two", "src", "B.java"), "", 0o644)
	model := `{"nodes":[{"n":"m","k":"module"},{"n":"A.java","k":"file","p":0,"path":"src/A.java"},
	  {"n":"B.java","k":"file","p":0,"path":"src/B.java"},{"n":"C.java","k":"file","p":0,"path":"src/C.java"}],"edges":[]}`
	v, err := jsonv.Parse(model)
	must(t, err)
	g := arch.NewGraph(v.(*jsonv.Object))
	t.Chdir(dir)
	m := &checkModel{graph: g, dirs: map[string][]string{"m": {filepath.Join(dir, "one"), filepath.Join(dir, "two")}}}
	got := []string{m.locate(1), m.locate(2), m.locate(3), m.locate(1)}
	if want := []string{"one/src/A.java", "two/src/B.java", "one/src/C.java", "one/src/A.java"}; !reflect.DeepEqual(got, want) {
		t.Errorf("located %v, want %v", got, want)
	}
	if got := (&checkModel{graph: g}).locate(2); got != "src/B.java" {
		t.Errorf("without folders: %s", got)
	}
	// A file of a plain root is where the scan read it, although the first folder has one too (FR-118).
	plain := &checkModel{graph: g, dirs: m.dirs, plainFiles: map[moduleFile]string{{"m", "src/A.java"}: filepath.Join(dir, "two", "src", "A.java")}}
	if got, all := plain.locate(1), plain.locations(1); got != "two/src/A.java" || !reflect.DeepEqual(all, []string{"two/src/A.java"}) {
		t.Errorf("a plain root's file: %s, %v", got, all)
	}
	fresh := &checkModel{graph: g, dirs: m.dirs}
	if got := fresh.locations(2); !reflect.DeepEqual(got, []string{"one/src/B.java", "two/src/B.java"}) {
		t.Errorf("the locations of B in both folders: %v", got)
	}
	if got := (&checkModel{graph: g, dirs: map[string][]string{"m": {filepath.Join(dir, "one")}}}).locations(1); !reflect.DeepEqual(got, []string{"one/src/A.java"}) {
		t.Errorf("one folder: %v", got)
	}
}

// TestReadChanged: the paths of the list, cleaned and with "/", their ends after a "/", and a path
// git diff quotes, unquoted; a line that only looks quoted stays as it is; a leading byte order mark
// is no part of the first path.
func TestReadChanged(t *testing.T) {
	p := filepath.Join(t.TempDir(), "changed.txt")
	writeFile(t, p, "\ufeff./a/b.java\r\n\n\"src/\\303\\234 \\\"x\\\".java\"\n\"bad\\q\"\n", 0o644)
	c, err := readChanged(p)
	must(t, err)
	wantPaths := map[string]bool{"a/b.java": true, `src/Ü "x".java`: true, `"bad\q"`: true}
	wantEnds := map[string]bool{"b.java": true, `Ü "x".java`: true}
	if !reflect.DeepEqual(c.paths, wantPaths) || !reflect.DeepEqual(c.ends, wantEnds) {
		t.Errorf("paths %v, ends %v", c.paths, c.ends)
	}
}

// TestCheckChangedEmpty: an empty list reports nothing, exits 0 and says so on stderr.
func TestCheckChangedEmpty(t *testing.T) {
	p := filepath.Join(t.TempDir(), "changed.txt")
	writeFile(t, p, "\n", 0o644)
	code, out, errOut := checkWith(t, "--changed", p, "--format", "sarif")
	if code != 0 || len(sarifResults(t, out)) != 0 || errOut != "note: --changed "+p+" lists no file, so no violation is reported\n" {
		t.Errorf("an empty list: exit %d, stderr %q", code, errOut)
	}
}

// TestCheckChangedJSON: the JSON report and its summary hold only the violations --changed keeps.
func TestCheckChangedJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "changed.txt")
	writeFile(t, p, "src/main/java/com/example/domain/Order.java\n", 0o644)
	code, out, _ := checkWith(t, "--changed", p, "--format", "json")
	var r struct {
		Summary    struct{ Error int } `json:"summary"`
		Violations []struct{ Rule string }
	}
	must(t, json.Unmarshal([]byte(out), &r))
	if code != 1 || r.Summary.Error != 2 || len(r.Violations) != 2 || r.Violations[0].Rule != "layering" || r.Violations[1].Rule != "no-pkg-cycles" {
		t.Errorf("exit %d, %+v", code, r)
	}
}
