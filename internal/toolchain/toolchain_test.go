package toolchain

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// script writes an executable shell script.
func script(t *testing.T, path, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake toolchains are shell scripts")
	}
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755))
	return path
}

// chdir changes the current folder for one test (testing.T.Chdir needs Go 1.24).
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	must(t, err)
	must(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func write(t *testing.T, path, content string) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte(content), 0o644))
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return string(data)
}

// fake is a toolchain executable that answers --describe with dir/describe.json (exit $DESCRIBE_EXIT)
// and a run with dir/fragment.json (exit $RUN_EXIT), keeping the request in dir/request.json and
// its arguments in dir/args.
func fake(t *testing.T, dir, name string) string {
	return script(t, filepath.Join(dir, name), `
for a; do last=$a; done
case " $* " in
  *" --version "*) exit 0 ;;
  *" --describe "*|*describe.dart*) echo "$@" >> "`+dir+`/describe-args"; echo "Picked up JAVA_TOOL_OPTIONS: x" >&2; echo "${DESCRIBE_ERR:-}" >&2; cat "`+dir+`/describe.json"; exit ${DESCRIBE_EXIT:-0} ;;
esac
cp "$last" "`+dir+`/request.json"
echo "$@" > "`+dir+`/args"
echo "extractor note" >&2
cat "`+dir+`/fragment.json"
exit ${RUN_EXIT:-0}
`)
}

func describeJSON(version string, supported bool, extra string) string {
	s := "false"
	if supported {
		s = "true"
	}
	return `{"name": "fake-x", "version": "1.2", "contract": 1` + extra + `, "toolchain": {"tool": "java", "version": "` + version +
		`", "source": "override", "path": "/fake/java", "supported": ` + s + `, "range": ">=17"}}`
}

type rig struct {
	dir string
	tc  *Toolchain
	m   *model.Model
	log *bytes.Buffer
}

// newRig is a toolchain of a language with a fake home and a clean environment.
func newRig(t *testing.T, language, label string) *rig {
	dir := t.TempDir()
	for _, v := range []string{"DEPVIEWER_JAVA", "DEPVIEWER_TYPESCRIPT", "DEPVIEWER_DART", "DEPVIEWER_NODE", "DEPVIEWER_FRAGMENTS", "DEPVIEWER_JAVA_OPTS", "JAVA_HOME", "DESCRIBE_EXIT", "RUN_EXIT", "DESCRIBE_ERR"} {
		t.Setenv(v, "")
	}
	// Only the tools the fake toolchains need, so no real JDK, Node or Dart is found.
	tools := filepath.Join(dir, "tools")
	must(t, os.MkdirAll(tools, 0o755))
	for _, tool := range []string{"sh", "cat", "cp", "true", "false", "pwd", "kill"} {
		if p, err := exec.LookPath(tool); err == nil {
			must(t, os.Symlink(p, filepath.Join(tools, tool)))
		}
	}
	t.Setenv("PATH", filepath.Join(dir, "path")+":"+tools)
	r := &rig{dir: dir, m: model.New(), log: &bytes.Buffer{}}
	classes := filepath.Join(dir, "classes")
	must(t, os.MkdirAll(classes, 0o755))
	r.tc = New(language, label, Resources{Home: filepath.Join(dir, "home"), JVMExtractor: classes}, r.m, r.log)
	return r
}

func (r *rig) jvm(t *testing.T, describe, fragment string) {
	r.tc.Required = true
	fake(t, r.dir, "java")
	t.Setenv("DEPVIEWER_JAVA", filepath.Join(r.dir, "java"))
	write(t, filepath.Join(r.dir, "describe.json"), describe)
	write(t, filepath.Join(r.dir, "fragment.json"), fragment)
}

func module(name, dir string, files ...discover.File) discover.Module {
	return discover.Module{Name: name, Dir: dir, Files: files}
}

const javaFragment = `{"contract": 1, "language": "java", "errors": 2, "packageSep": ".",
  "packages": [{"module": "app", "package": "com.x"}, {"module": null, "package": "y"}],
  "nodes": [
    {"kind": "package", "module": "app", "package": "com.z"},
    {"id": "f1", "kind": "file", "path": "src/com/x/A.java", "package": "com.x", "loc": 20, "test": true},
    {"id": "f2", "kind": "file", "path": "", "package": "com.x"},
    {"id": "f3", "kind": "file", "path": "lib/B.java", "module": "lib"},
    {"id": "com.x.A", "kind": "class", "name": "A", "parent": "f1", "line": 3, "loc": 10, "vis": "+", "static": true},
    {"id": "com.x.A.m()", "kind": "method", "name": "m()", "parent": "com.x.A", "line": 5, "q": "com.x.A.m()"},
    {"id": "com.x.A.n", "kind": "field", "name": "n", "parent": "com.x.A", "q": null},
    {"id": "ghost", "kind": "method", "name": "g", "parent": "nowhere"},
    {"id": "noname", "kind": "method", "parent": "com.x.A"},
    {"kind": "class", "name": "no id"},
    {"id": "nokind"}
  ],
  "externals": [{"id": "x:List", "package": "java.util", "name": "List", "kind": "interface"},
                {"id": "x:Q", "package": "q", "name": "Q", "q": "q.Inner.Q"},
                {"id": "x:none", "name": "nopackage"}],
  "edges": [
    {"from": "com.x.A.m()", "to": "x:List", "kind": "call", "line": 6},
    {"from": "com.x.A.m()", "to": "x:List", "kind": "call", "line": 7},
    {"from": "com.x.A", "to": "x:Q", "kind": "uses", "lines": [3, 4], "count": 5},
    {"from": "com.x.A", "to": "x:List", "kind": "extends", "lines": [8]},
    {"from": "com.x.A", "to": "x:List", "kind": "new", "lines": [], "count": 0},
    {"from": "com.x.A", "to": "nowhere", "kind": "uses"},
    {"from": "com.x.A", "to": "x:List", "kind": "imports"}
  ]}`

func TestJVMRunMergesTheFragment(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17.0.1", true, `, "exact": true`), javaFragment)
	t.Setenv("DEPVIEWER_JAVA_OPTS", " -Xmx300m  -Xss4m\t-Dx=a\tb ")
	r.tc.Options.Set("sourceRoots", []any{}).Set("classpath", "lib.jar")
	ms := []discover.Module{module("app", "/p/app", discover.File{Path: "src/A.java", Extra: []string{"sourceRoot", "0", "order", "0", "odd"}},
		discover.File{Path: "test/T.java", Test: true})}
	must(t, r.tc.Scan(ms, false))

	if got := r.log.String(); !strings.Contains(got, "Java/Kotlin: java 17.0.1 (override: /fake/java) for app\n") ||
		!strings.Contains(got, "extractor note\n") ||
		!strings.Contains(got, "Java/Kotlin: warning: 3 node(s) and 2 dependencies of app had unknown references and were dropped\n") {
		t.Errorf("log =\n%s", got)
	}
	cp := filepath.Join(r.dir, "classes")
	if got := read(t, filepath.Join(r.dir, "args")); !strings.HasPrefix(got, "-Xmx300m -Xss4m\t-Dx=a\tb -cp "+cp+" depviewer.JvmExtractor /") {
		t.Errorf("extractor arguments = %s", got)
	}
	if got := read(t, filepath.Join(r.dir, "describe-args")); got != "-cp "+cp+" depviewer.JvmExtractor --describe override\n" {
		t.Errorf("describe arguments = %s", got)
	}
	wantReq := `{"contract":1,"language":"jvm","root":"/p/app","module":"app","toolchain":{"tool":"java","version":"17.0.1","path":"/fake/java"},` +
		`"options":{"tests":false,"sourceRoots":[],"classpath":"lib.jar"},"modules":[{"name":"app","root":"/p/app"}],` +
		`"files":[{"path":"src/A.java","test":false,"module":"app","root":"/p/app","sourceRoot":"0","order":"0"}]}`
	if got := read(t, filepath.Join(r.dir, "request.json")); got != wantReq {
		t.Errorf("request =\n%s\nwant\n%s", got, wantReq)
	}
	if r.tc.Errors != 2 {
		t.Errorf("errors = %d", r.tc.Errors)
	}
	wantModel := `"analysis":[{"language":"jvm","modules":["app"],"tool":"java","version":"17.0.1","source":"override","exact":true,"extractor":{"name":"fake-x","version":"1.2"}}],` +
		`"edgeKinds":["uses","extends","implements","call","new","access"],"nodes":[{"n":"app","k":"module"},
{"n":"com","k":"package","p":0},
{"n":"x","k":"package","p":1,"q":"com.x"},
{"n":"z","k":"package","p":1,"q":"com.z"},
{"n":"A.java","k":"file","p":2,"l":1,"loc":20,"t":1,"path":"src/com/x/A.java"},
{"n":"lib","k":"module"},
{"n":"(default package)","k":"package","p":5},
{"n":"B.java","k":"file","p":6,"l":1,"path":"lib/B.java"},
{"n":"A","k":"class","p":4,"l":3,"loc":10,"t":1,"s":1,"v":"+","q":"com.x.A"},
{"n":"m()","k":"method","p":8,"l":5,"t":1,"q":"com.x.A.m()"},
{"n":"n","k":"field","p":8,"t":1},
{"n":"External","k":"ext-root"},
{"n":"java.util","k":"ext-package","p":11},
{"n":"List","k":"ext-type","p":12,"v":"interface","q":"java.util.List"},
{"n":"q","k":"ext-package","p":11},
{"n":"Q","k":"ext-type","p":14,"q":"q.Inner.Q"}],
"edges":[[9,13,3,2,[6,7]],
[8,15,0,5,[3,4]],
[8,13,1,1,[8]],
[8,13,4,1,[]]]}`
	if got := r.m.JSON("t", "g", 0); !strings.HasSuffix(got, wantModel) {
		t.Errorf("model =\n%s\nwant\n%s", got, wantModel)
	}
}

func TestRunGroupsModulesByToolchain(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17", true, ""), `{"contract": 1, "languages": [{"language": "java", "modules": ["a", "zz"], "exact": false},
	   {"language": "kotlin", "tool": "kotlinc", "version": 2, "source": "project"}, {"language": "none", "modules": ["zz"]}, 7]}`)
	must(t, r.tc.Scan([]discover.Module{module("a", "/a"), module("b", "/b"), module("a", "/a2")}, true))
	if got := strings.Count(r.log.String(), "for a, b, a\n"); got != 1 {
		t.Errorf("one run for three modules:\n%s", r.log.String())
	}
	got := jsonv.Write(r.m.Analysis)
	want := `[{"language":"java","modules":["a"],"tool":"java","version":"17","source":"override","exact":false,"extractor":{"name":"fake-x","version":"1.2"}},` +
		`{"language":"kotlin","modules":["a","b"],"tool":"kotlinc","version":"2","source":"project","exact":true,"extractor":{"name":"fake-x","version":"1.2"}}]`
	if got != want {
		t.Errorf("analysis =\n%s\nwant\n%s", got, want)
	}
	if !strings.Contains(read(t, filepath.Join(r.dir, "request.json")), `"modules":[{"name":"a","root":"/a"},{"name":"b","root":"/b"},{"name":"a","root":"/a2"}]`) {
		t.Error("the request names every module of the run")
	}
	if strings.Count(read(t, filepath.Join(r.dir, "describe-args")), "\n") != 1 {
		t.Error("a candidate is described once")
	}
}

func TestRecordWithoutLanguages(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	c := &choice{tool: "typescript", version: "5", source: "path", exact: false, extractor: "e", extractorVersion: "1"}
	r.tc.record(jsonv.NewObject(), []*discover.Module{{Name: "a"}, {Name: "a"}}, c)
	if got := jsonv.Write(r.m.Analysis); got != `[{"language":"typescript","modules":["a"],"tool":"typescript","version":"5","source":"path","exact":false,"extractor":{"name":"e","version":"1"}}]` {
		t.Errorf("analysis = %s", got)
	}
}

func TestEachSourceGetsItsOwnProvenance(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	frag, _ := jsonv.Parse(`{"contract": 1}`)
	run := &run{}
	run.add(&discover.Module{Name: "a"}, &choice{source: "project", path: "/ts", tool: "typescript", version: "5"})
	run.add(&discover.Module{Name: "b"}, &choice{source: "path", path: "/ts", tool: "typescript", version: "5"})
	run.add(&discover.Module{Name: "c"}, &choice{source: "project", path: "/ts", tool: "typescript", version: "5"})
	keys, groups := run.group(func(c *choice) string { return jsonv.Key(c.source) })
	for _, k := range keys {
		r.tc.record(frag.(*jsonv.Object), run.pick(groups[k]), run.choices[groups[k][0]])
	}
	got := jsonv.Write(r.m.Analysis)
	if !strings.Contains(got, `"modules":["a","c"],"tool":"typescript","version":"5","source":"project"`) || !strings.Contains(got, `"modules":["b"],"tool":"typescript","version":"5","source":"path"`) {
		t.Errorf("analysis = %s", got)
	}
}

func TestFragmentFailures(t *testing.T) {
	cases := []struct{ fragment, exit, want string }{
		{`{}`, "3", "extractor failed for app (exit code 3)"},
		{`null`, "0", "the extractor printed no fragment for app"},
		{`[1]`, "0", "the extractor printed no fragment for app"},
		{`{"contract": 2}`, "0", "the extractor printed contract 2, this depviewer reads contract 1; app"},
		{`{"contract": "1"}`, "0", `the extractor printed contract "1", this depviewer reads contract 1; app`},
		{`{"language": "java"}`, "0", "the extractor printed contract (none), this depviewer reads contract 1; app"},
		{`{"contract": 1, "nodes": 7}`, "0", `the extractor printed a broken fragment for app ("nodes" is not a list)`},
		{`{"contract": 1`, "0", "extractor failed for app (invalid JSON"},
	}
	for _, c := range cases {
		required, optional := fragmentFailure(t, c.fragment, c.exit, true), fragmentFailure(t, c.fragment, c.exit, false)
		if !strings.HasPrefix(required, "error: Java/Kotlin: "+c.want) || !strings.HasSuffix(required, "; no model written") {
			t.Errorf("required, %s: %s", c.fragment, required)
		}
		if !strings.Contains(optional, "Java/Kotlin: "+c.want) || !strings.HasSuffix(optional, ", skipped\n0 nodes") {
			t.Errorf("optional, %s: %s", c.fragment, optional)
		}
	}
}

// fragmentFailure scans with a broken fragment and returns the error, or the log and the number of nodes.
func fragmentFailure(t *testing.T, fragment, exit string, required bool) string {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17", true, ""), fragment)
	r.tc.Required = required
	t.Setenv("RUN_EXIT", exit)
	err := r.tc.Scan([]discover.Module{module("app", "/a")}, true)
	var f *Failed
	if errors.As(err, &f) {
		return "error: " + f.Msg
	}
	return fmt.Sprintf("%s%d nodes", r.log.String(), len(r.m.Nodes))
}

func TestExtractorThatCannotStart(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.tc.Required = false
	ms := []*discover.Module{{Name: "app"}}
	run := &run{modules: ms, choices: []*choice{{command: []string{filepath.Join(r.dir, "missing")}}}}
	frag, err := r.tc.fragment(run, filepath.Join(r.dir, "req.json"))
	if frag != nil || err != nil || !strings.Contains(r.log.String(), "Java/Kotlin: extractor failed for app (") {
		t.Errorf("%v %v %s", frag, err, r.log.String())
	}
}

func TestKeepFragments(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("17", true, ""), `{"contract": 1}`)
	keep := filepath.Join(r.dir, "kept", "deep")
	t.Setenv("DEPVIEWER_FRAGMENTS", keep)
	must(t, r.tc.Scan([]discover.Module{module("a", "/a")}, true))
	must(t, r.tc.Scan([]discover.Module{module("b", "/b")}, true))
	if got := read(t, filepath.Join(keep, "jvm-2.fragment.json")); got != `{"contract": 1}` {
		t.Errorf("fragment = %q", got)
	}
	if !strings.Contains(read(t, filepath.Join(keep, "jvm-1.request.json")), `"module":"a"`) {
		t.Error("the request is kept")
	}
	write(t, filepath.Join(r.dir, "blocker"), "")
	t.Setenv("DEPVIEWER_FRAGMENTS", filepath.Join(r.dir, "blocker"))
	err := r.tc.Scan([]discover.Module{module("c", "/c")}, true)
	if err == nil || !strings.HasPrefix(err.Error(), "Java/Kotlin: extractor failed for c (") {
		t.Errorf("a run that cannot be kept is skipped, which stops a required language: %v", err)
	}
}

// TestMalformedUTF8InAFragment: encoding/json turns each malformed byte in a string into one U+FFFD,
// where the former Java core's decoder gave one per broken sequence (FR-072). The kept fragment holds the
// extractor's bytes.
func TestMalformedUTF8InAFragment(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	fragment := "{\"contract\": 1, \"packageSep\": \".\", \"nodes\": [{\"id\": \"f\", \"kind\": \"file\", \"path\": \"A.java\", \"package\": \"p\"}," +
		" {\"id\": \"c\", \"kind\": \"class\", \"name\": \"\xe2\x82A\", \"parent\": \"f\"}]}"
	r.jvm(t, describeJSON("17", true, ""), fragment)
	keep := filepath.Join(r.dir, "kept")
	t.Setenv("DEPVIEWER_FRAGMENTS", keep)
	must(t, r.tc.Scan([]discover.Module{module("app", "/a")}, true))
	var names []string
	for _, n := range r.m.Nodes {
		if n.Kind == "class" {
			names = append(names, n.Name)
		}
	}
	if len(names) != 1 || names[0] != "\uFFFD\uFFFDA" {
		t.Errorf("class names = %q", names)
	}
	if got := read(t, filepath.Join(keep, "jvm-1.fragment.json")); got != fragment {
		t.Errorf("kept fragment = %q", got)
	}
}

func TestChooseReportsEachCandidate(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, describeJSON("11", false, ""), `{}`)
	path := fake(t, filepath.Join(r.dir, "path"), "java")
	write(t, filepath.Join(r.dir, "path", "describe.json"), describeJSON("11", false, ""))
	home := filepath.Join(r.dir, "jdk")
	must(t, os.MkdirAll(filepath.Join(home, "bin"), 0o755))
	must(t, os.Symlink(path, filepath.Join(home, "bin", "java")))
	t.Setenv("JAVA_HOME", home) // the same JDK as on the PATH: tried once
	err := r.tc.Scan([]discover.Module{module("app", "/a")}, true)
	want := "Java/Kotlin: no supported JDK found for app (install a JDK 17 or later or set DEPVIEWER_JAVA); no model written"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v", err)
	}
	log := r.log.String()
	if !strings.Contains(log, "Java/Kotlin: JDK 11 (override: "+filepath.Join(r.dir, "java")+") is not supported (needs >=17), trying the next one\n") ||
		strings.Count(log, "is not supported") != 2 {
		t.Errorf("log =\n%s", log)
	}
}

func TestChooseReasons(t *testing.T) {
	cases := []struct{ describe, exit, stderr, want string }{
		{`{"name": "x", "contract": 1, "toolchain": {"problem": "a JRE without the Java compiler"}}`, "0", "",
			"JDK (override: %s): a JRE without the Java compiler, trying the next one"},
		{`{}`, "1", "Error: could not find\njava.lang.UnsupportedClassVersionError: too new",
			"JDK (override: %s) could not be run: java.lang.UnsupportedClassVersionError: too new, trying the next one"},
		{`{}`, "1", "first\r\nsecond", "JDK (override: %s) could not be run: first, trying the next one"},
		{`{}`, "1", " ", "JDK (override: %s) could not be run, trying the next one"},
		{`not json`, "0", "", "JDK (override: %s) could not be run: invalid JSON"},
		{"\x0b{}\x00", "0", "", "JDK (override: %s) could not be run: invalid JSON"}, // only JSON white space is skipped (FR-072)
		{`{"toolchain": 5}`, "0", "", "JDK (override: %s) could not be run, trying the next one"},
		{`{}`, "1", strings.Repeat("x", 170), "JDK (override: %s) could not be run: " + strings.Repeat("x", 160) + "..., trying the next one"},
	}
	for _, c := range cases {
		r := newRig(t, "jvm", "Java/Kotlin")
		r.jvm(t, c.describe, `{}`)
		t.Setenv("DESCRIBE_EXIT", c.exit)
		t.Setenv("DESCRIBE_ERR", c.stderr)
		_ = r.tc.Scan([]discover.Module{module("app", "/a")}, true)
		want := "Java/Kotlin: " + strings.Replace(c.want, "%s", filepath.Join(r.dir, "java"), 1)
		if !strings.Contains(r.log.String(), want) {
			t.Errorf("log =\n%s\nwant %s", r.log.String(), want)
		}
	}
}

func TestCandidateThatCannotStart(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	r.tc.Required = true
	t.Setenv("DEPVIEWER_JAVA", filepath.Join(r.dir, "no-such-java"))
	_ = r.tc.Scan([]discover.Module{module("app", "/a")}, true)
	if !strings.Contains(r.log.String(), "Java/Kotlin: JDK (override: "+filepath.Join(r.dir, "no-such-java")+") could not be run: ") {
		t.Errorf("log = %s", r.log.String())
	}
}

func TestAnotherContractSkipsTheLanguage(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	fake(t, r.dir, "dart")
	t.Setenv("DEPVIEWER_DART", filepath.Join(r.dir, "dart"))
	write(t, filepath.Join(r.dir, "describe.json"), `{"name": "d", "version": "9", "contract": 2, "toolchain": {"supported": true}}`)
	must(t, r.tc.Scan([]discover.Module{module("a", "/a"), module("b", "/b")}, true))
	if got := r.log.String(); got != "Dart: extractor d 9 speaks contract 2, this depviewer speaks contract 1; skipped\n" {
		t.Errorf("log = %q", got)
	}
	r = newRig(t, "jvm", "Java/Kotlin")
	r.jvm(t, `{"name": "j", "version": "1", "toolchain": {"supported": true}}`, `{}`)
	err := r.tc.Scan([]discover.Module{module("a", "/a")}, true)
	if err == nil || err.Error() != "Java/Kotlin: the extractor speaks another contract; no model written" ||
		!strings.Contains(r.log.String(), "extractor j 1 speaks contract (none),") {
		t.Errorf("err = %v, log = %s", err, r.log.String())
	}
}

func TestOptionalLanguageWithoutToolchain(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	must(t, os.MkdirAll(filepath.Join(r.dir, "home", "extractors", "dart"), 0o755))
	must(t, r.tc.Scan([]discover.Module{module("a", "/nowhere")}, true))
	if got := r.log.String(); got != "Dart: skipped a - no supported Dart SDK found (install Dart 3.11 or later or set DEPVIEWER_DART).\n" {
		t.Errorf("log = %q", got)
	}
	r = newRig(t, "typescript", "TypeScript/JavaScript")
	if got := r.tc.hint(); got != "add typescript to the project or set DEPVIEWER_TYPESCRIPT" || r.tc.toolName() != "TypeScript" {
		t.Errorf("hint = %s", got)
	}
}

func TestScanWithoutModulesDoesNothing(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	t.Setenv("DEPVIEWER_NODE", filepath.Join(r.dir, "no-node"))
	if err := r.tc.Scan(nil, true); err != nil || r.log.Len() != 0 {
		t.Errorf("%v %s", err, r.log.String())
	}
}

func TestNoHome(t *testing.T) {
	for _, lang := range []string{"jvm", "typescript", "dart"} {
		r := newRig(t, lang, "L")
		r.tc.res = Resources{}
		fake(t, r.dir, "node")
		t.Setenv("DEPVIEWER_NODE", filepath.Join(r.dir, "node"))
		err := r.tc.Scan([]discover.Module{module("a", "/a")}, true)
		if err == nil || !strings.Contains(err.Error(), "DEPVIEWER_HOME") {
			t.Errorf("%s: %v", lang, err)
		}
	}
	r := newRig(t, "jvm", "L")
	r.tc.res = Resources{Home: "/h"}
	if err := r.tc.checkResources(); err == nil || !strings.Contains(err.Error(), "DEPVIEWER_JVM_EXTRACTOR") {
		t.Errorf("jvm without extractor: %v", err)
	}
	r.tc.res = Resources{JVMExtractor: r.dir}
	if err := r.tc.checkResources(); err != nil {
		t.Errorf("jvm with extractor: %v", err)
	}
	r.tc.res = Resources{JVMExtractor: r.dir + string(filepath.ListSeparator) + filepath.Join(r.dir, "no-classes") + string(filepath.ListSeparator)}
	if err := r.tc.checkResources(); err != nil {
		t.Errorf("a class path of several entries is left to java: %v", err)
	}
	r.tc.res = Resources{JVMExtractor: filepath.Join(r.dir, "no-classes")}
	if err := r.tc.checkResources(); err == nil || err.Error() != "Java/Kotlin: the jvm extractor is missing: "+filepath.Join(r.dir, "no-classes")+
		" does not exist; set DEPVIEWER_JVM_EXTRACTOR, or run ./depviewer once to build it in DEPVIEWER_HOME" {
		t.Errorf("jvm with a missing extractor: %v", err)
	}
}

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
	got, err := r.tc.candidates(&discover.Module{Dir: filepath.Join(proj, "a", "b")})
	must(t, err)
	want := []candidate{{"override", filepath.Join(r.dir, "ride")}, {"project", filepath.Join(proj, "node_modules", "typescript")},
		{"path", filepath.Join(r.dir, "pkg")}, {"pinned", filepath.Join(r.dir, "home", "extractors", "typescript", "node_modules", "typescript")}}
	if len(got) != len(want) {
		t.Fatalf("candidates = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("candidate %d = %v, want %v", i, got[i], want[i])
		}
	}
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

func TestDart(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	dart := fake(t, r.dir, "dart")
	t.Setenv("DEPVIEWER_DART", dart)
	write(t, filepath.Join(r.dir, "describe.json"), `{"name": "dx", "version": "1", "contract": 1, "toolchain": {"tool": "dart", "version": "3.11.0", "source": "override", "path": "`+dart+`", "supported": true}}`)
	write(t, filepath.Join(r.dir, "fragment.json"), `{"contract": 1}`)
	dir := filepath.Join(r.dir, "home", "extractors", "dart")
	write(t, filepath.Join(dir, ".dart_tool", "package_config.json"), "{}")
	must(t, r.tc.Scan([]discover.Module{module("app", "/a")}, true))
	if got := read(t, filepath.Join(r.dir, "describe-args")); got != "--packages="+filepath.Join(dir, "describe_packages.json")+" "+filepath.Join(dir, "bin", "describe.dart")+" override\n" {
		t.Errorf("describe arguments = %s", got)
	}
	if got := read(t, filepath.Join(r.dir, "args")); !strings.HasPrefix(got, "--packages="+filepath.Join(dir, ".dart_tool", "package_config.json")+" "+filepath.Join(dir, "bin", "extract.dart")+" /") {
		t.Errorf("run arguments = %s", got)
	}
}

func TestDartThatDoesNotRun(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	t.Setenv("DEPVIEWER_DART", script(t, filepath.Join(r.dir, "dart"), "exit 1"))
	if d := r.tc.describe(candidate{"override", filepath.Join(r.dir, "dart")}); d != nil || r.tc.why != "" {
		t.Errorf("describe = %v, why %q", d, r.tc.why)
	}
}

func TestDartPubGet(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	dir := filepath.Join(r.dir, "home", "extractors", "dart")
	must(t, os.MkdirAll(dir, 0o755))
	bad := script(t, filepath.Join(r.dir, "bad"), `echo "$@" >> "`+r.dir+`/pub"; exit 1`)
	first := r.tc.dartCommand(bad)
	if first != nil || r.tc.dartCommand(bad) != nil {
		t.Error("a failed dart pub get gives no command, also when asked again")
	}
	want := "Dart: installing the extractor's dependencies (dart pub get, one time)...\nDart: 'dart pub get' failed in " + dir + ", trying the next Dart SDK\n"
	if got := r.log.String(); got != want {
		t.Errorf("log =\n%s", got)
	}
	if got := read(t, filepath.Join(r.dir, "pub")); got != "pub get\n" {
		t.Errorf("pub get runs once per SDK: %q", got)
	}
	good := script(t, filepath.Join(r.dir, "good"), "exit 0")
	if cmd := r.tc.dartCommand(good); len(cmd) != 3 || cmd[0] != good {
		t.Errorf("command = %v", cmd)
	}
}

func TestDartCandidates(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	path := script(t, filepath.Join(r.dir, "path", "dart"), "")
	t.Setenv("DEPVIEWER_DART", "/o/dart")
	fvm := script(t, filepath.Join(r.dir, "p", ".fvm", "flutter_sdk", "bin", "dart"), "")
	got := dartCandidates(&discover.Module{Dir: filepath.Join(r.dir, "p", "sub")})
	want := []candidate{{"override", "/o/dart"}, {"project", fvm}, {"path", path}}
	if len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("candidates = %v", got)
	}
}

func TestProjectDart(t *testing.T) {
	dir := t.TempDir()
	sdk := filepath.Join(dir, "flutter")
	dart := script(t, filepath.Join(sdk, "bin", "dart"), "")
	config := func(p, content string) string {
		write(t, filepath.Join(dir, p, ".dart_tool", "package_config.json"), content)
		return filepath.Join(dir, p)
	}
	cases := map[string]string{
		config("ok", `{"flutterRoot": "file://`+sdk+`"}`):        dart,
		config("slash", `{"flutterRoot": "file://`+sdk+`/"}`):    dart,
		config("none", `{"configVersion": 2}`):                   "",
		config("relative", `{"flutterRoot": "flutter"}`):         "",
		config("host", `{"flutterRoot": "file://host`+sdk+`"}`):  "",
		config("http", `{"flutterRoot": "http://x`+sdk+`"}`):     "",
		config("query", `{"flutterRoot": "file://`+sdk+`?a=1"}`): "",
		config("frag", `{"flutterRoot": "file://`+sdk+`#a"}`):    "",
		config("opaque", `{"flutterRoot": "file:x"}`):            "",
		config("bad", `{"flutterRoot": "%zz"}`):                  "",
		config("nodart", `{"flutterRoot": "file://`+dir+`/ok"}`): "",
		config("list", `[1]`):                                    "",
		config("broken", `{`):                                    "",
		filepath.Join(dir, "plain"):                              "",
	}
	for p, want := range cases {
		if got := projectDart(filepath.Join(p, "lib")); got != want {
			t.Errorf("projectDart(%s) = %q, want %q", filepath.Base(p), got, want)
		}
	}
	unreadable := filepath.Join(dir, "dirconfig", ".dart_tool", "package_config.json")
	must(t, os.MkdirAll(unreadable, 0o755))
	if flutterDart(unreadable) != "" {
		t.Error("an unreadable config names no SDK")
	}
}

func TestJVMCandidates(t *testing.T) {
	r := newRig(t, "jvm", "Java/Kotlin")
	if got := jvmCandidates(); len(got) != 0 {
		t.Errorf("no JDK: %v", got)
	}
	path := script(t, filepath.Join(r.dir, "path", "java"), "")
	other := script(t, filepath.Join(r.dir, "jdk", "bin", "java"), "")
	t.Setenv("JAVA_HOME", filepath.Join(r.dir, "jdk"))
	t.Setenv("DEPVIEWER_JAVA", "/o/java")
	got := jvmCandidates()
	if len(got) != 3 || got[0] != (candidate{"override", "/o/java"}) || got[1] != (candidate{"path", path}) || got[2] != (candidate{"path", other}) {
		t.Errorf("candidates = %v", got)
	}
	must(t, os.Remove(path))
	if got := jvmCandidates(); len(got) != 2 || got[1] != (candidate{"path", other}) {
		t.Errorf("JAVA_HOME only: %v", got)
	}
	t.Setenv("JAVA_HOME", filepath.Join(r.dir, "nojdk"))
	if got := jvmCandidates(); len(got) != 2 || got[1] != (candidate{"path", filepath.Join(r.dir, "nojdk", "bin", "java")}) {
		t.Errorf("a JAVA_HOME without java is still tried: %v", got)
	}
}

func TestOnPath(t *testing.T) {
	r := newRig(t, "jvm", "J")
	write(t, filepath.Join(r.dir, "a", "tool"), "") // not executable
	must(t, os.MkdirAll(filepath.Join(r.dir, "b", "tool"), 0o755))
	exe := script(t, filepath.Join(r.dir, "c", "tool"), "")
	t.Setenv("PATH", "::"+filepath.Join(r.dir, "a")+":"+filepath.Join(r.dir, "b")+":"+filepath.Join(r.dir, "c")+"/")
	if got := onPath("tool"); got != exe {
		t.Errorf("onPath = %q", got)
	}
	t.Setenv("PATH", filepath.Join(r.dir, "a")+"/..//c//") // filepath.Join cleans the entry (FR-072)
	if got := onPath("tool"); got != exe {
		t.Errorf("onPath = %q", got)
	}
	// ".." after a symbolic link is resolved in the text, not through the link as the file system
	// does, which would find the other tool.
	other := script(t, filepath.Join(r.dir, "elsewhere", "c", "tool"), "")
	must(t, os.MkdirAll(filepath.Join(r.dir, "elsewhere", "sub"), 0o755))
	must(t, os.Symlink(filepath.Join(r.dir, "elsewhere", "sub"), filepath.Join(r.dir, "link")))
	t.Setenv("PATH", filepath.Join(r.dir, "link")+"/../c")
	if got := onPath("tool"); got != exe || got == other {
		t.Errorf("onPath = %q", got)
	}
	if onPath("none") != "" {
		t.Error("a missing tool")
	}
}

func TestChoiceKeyAndText(t *testing.T) {
	dir := t.TempDir()
	must(t, os.Symlink(dir, filepath.Join(dir, "link")))
	a, b := &choice{path: dir}, &choice{path: filepath.Join(dir, "link")}
	if a.key() != b.key() {
		t.Error("a link has its target's key")
	}
	if (&choice{path: "/no/such"}).key() != jsonv.Key("/no/such") || (&choice{}).key() != jsonv.Key(nil) {
		t.Error("an unresolvable or missing path")
	}
	if got := (&choice{tool: "t", version: nil, source: "s", path: "p"}).String(); got != "t null (s: p)" {
		t.Errorf("String = %s", got)
	}
}

func TestKeepFailureSkipsAnOptionalLanguage(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	t.Setenv("DEPVIEWER_DART", fake(t, r.dir, "dart"))
	write(t, filepath.Join(r.dir, "describe.json"), `{"contract": 1, "toolchain": {"supported": true}}`)
	write(t, filepath.Join(r.dir, "fragment.json"), `{"contract": 1}`)
	write(t, filepath.Join(r.dir, "home", "extractors", "dart", ".dart_tool", "package_config.json"), "{}")
	write(t, filepath.Join(r.dir, "blocker"), "")
	t.Setenv("DEPVIEWER_FRAGMENTS", filepath.Join(r.dir, "blocker", "x"))
	if err := r.tc.Scan([]discover.Module{module("app", "/a")}, true); err != nil || !strings.Contains(r.log.String(), "Dart: extractor failed for app (") ||
		!strings.HasSuffix(r.log.String(), "), skipped\n") {
		t.Errorf("%v\n%s", err, r.log.String())
	}
}

// TestSetupRunsARelativePathEntryFromTheWorkingFolder: a program found through a relative PATH
// entry runs from depviewer's working folder, also for a setup in the extractor folder (FR-072).
func TestSetupRunsARelativePathEntryFromTheWorkingFolder(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	work := filepath.Join(r.dir, "work")
	script(t, filepath.Join(r.dir, "rel", "tool"), "exit 3")  // below the working folder
	script(t, filepath.Join(work, "rel", "tool"), "exit 4")   // below the extractor folder
	script(t, filepath.Join(work, "only", "other"), "exit 5") // found from the extractor folder only
	chdir(t, r.dir)
	t.Setenv("PATH", "rel:only:"+os.Getenv("PATH"))
	if code := r.tc.setup(work, []string{"tool"}, ""); code != 3 {
		t.Errorf("exit code %d, want 3: a relative entry is relative to the working folder", code)
	}
	if code := r.tc.setup(work, []string{"other"}, ""); code != -1 {
		t.Errorf("exit code %d, want -1: the extractor folder is not searched", code)
	}
	// onPath finds a dart that dart pub get then runs: from the working folder too.
	if p := onPath("tool"); !filepath.IsAbs(p) {
		t.Errorf("onPath = %q, want an absolute path", p)
	} else if code := r.tc.setup(work, []string{p}, ""); code != 3 {
		t.Errorf("exit code %d, want 3: what onPath found runs", code)
	}
	// A relative path given as such, as DEPVIEWER_DART=rel/tool, counts from the command's own
	// folder, as in the former Java core.
	if code := r.tc.setup(work, []string{filepath.Join("rel", "tool")}, ""); code != 4 {
		t.Errorf("exit code %d, want 4: a relative override is relative to the extractor folder", code)
	}
}

func TestSetupDoesNotSearchTheNodeFolder(t *testing.T) {
	r := newRig(t, "typescript", "TypeScript/JavaScript")
	work := filepath.Join(r.dir, "work")
	must(t, os.MkdirAll(work, 0o755))
	script(t, filepath.Join(r.dir, "nb", "tool"), "exit 7")
	if code := r.tc.setup(work, []string{"tool"}, filepath.Join(r.dir, "nb", "node")); code != -1 {
		t.Errorf("exit code %d: node's folder is on the child's PATH only", code)
	}
}

func TestRelativePathEntry(t *testing.T) {
	r := newRig(t, "jvm", "J")
	script(t, filepath.Join(r.dir, "rel", "tool"), "exit 0")
	chdir(t, r.dir)
	t.Setenv("PATH", "rel")
	if !works("tool", "x") {
		t.Error("a program found through a relative PATH entry runs from the working folder")
	}
}

func TestExitCode(t *testing.T) {
	_, _, code, err := capture([]string{"sh", "-c", "kill -9 $$"})
	if err != nil || code != 137 {
		t.Errorf("killed: %d %v", code, err)
	}
	_, _, code, err = capture([]string{"sh", "-c", "exit 5"})
	if err != nil || code != 5 {
		t.Errorf("exit 5: %d %v", code, err)
	}
	if _, _, _, err := capture([]string{"/no/such/tool"}); err == nil {
		t.Error("a missing tool is an error")
	}
	if !works("true", "x") || works("false", "x") || works("/no/such/tool", "x") {
		t.Error("works")
	}
}

func TestHelpers(t *testing.T) {
	t.Setenv("SOME_VAR_X", "v")
	got := fmt.Sprintf("%q", []any{firstReason([]byte(" a b\t\n")), truncate("abc", 2), truncate("ab", 2), truncate("äöü", 2), firstReason([]byte{0x41, 0xe9}),
		firstReason([]byte("Picked up X\n\n  \n")), Env("NO_SUCH_VARIABLE_X", "d"), Env("SOME_VAR_X", "d"), (&Failed{"m"}).Error(),
		or(nil, "d"), or(2.0, "d"), retain([]string{"a", "b", "c"}, []any{"c", 1.0, "a"})})
	want := `["a b" "ab..." "ab" "äö..." "A\xe9" "" "d" "v" "m" "d" "2" ["a" "c"]]`
	if got != want {
		t.Errorf("helpers = %s\nwant      %s", got, want)
	}
	if !strings.Contains(NoHome("viewer").Error(), "embeds no viewer; set DEPVIEWER_HOME") {
		t.Error("NoHome")
	}
	if fmt.Sprint(isContract(1.0), isContract(1.7), isContract(2.0), isContract("1"), isContract(nil)) != "true true false false false" {
		t.Error("isContract")
	}
}
