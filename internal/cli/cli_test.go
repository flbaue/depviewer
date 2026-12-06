package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte(content), mode))
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	must(t, err)
	return string(data)
}

// env is a scan's world: a home with a viewer template, fake toolchains and projects.
type env struct{ dir, home string }

// toolchain is a fake JDK, Node.js or Dart SDK: --describe prints describe-<name>.json, a run
// keeps its request and prints fragment-<name>.json.
func (e *env) toolchain(t *testing.T, name, describe, fragment string) string {
	exe := filepath.Join(e.dir, "bin", name)
	writeFile(t, exe, `#!/bin/sh
for a; do last=$a; done
case " $* " in
  *" --version "*) exit 0 ;;
  *" --describe "*|*describe.dart*) cat "`+e.dir+`/describe-`+name+`.json"; exit 0 ;;
esac
cp "$last" "`+e.dir+`/request-`+name+`.json"
cat "`+e.dir+`/fragment-`+name+`.json"
`, 0o755)
	writeFile(t, filepath.Join(e.dir, "describe-"+name+".json"), describe, 0o644)
	writeFile(t, filepath.Join(e.dir, "fragment-"+name+".json"), fragment, 0o644)
	return exe
}

func describe(tool, version string) string {
	return `{"name": "x", "version": "1", "contract": 1, "toolchain": {"tool": "` + tool + `", "version": "` + version + `", "source": "override", "path": "/t", "supported": true}}`
}

func newEnv(t *testing.T) *env {
	if runtime.GOOS == "windows" {
		t.Skip("the fake toolchains are shell scripts")
	}
	dir := t.TempDir()
	e := &env{dir: dir, home: filepath.Join(dir, "home")}
	writeFile(t, filepath.Join(e.home, "viewer.html"), "<script>const D = /*DEPS_DATA*/null; /*DEPS_DATA*/null;</script>", 0o644)
	for _, v := range []string{"DEPVIEWER_JAVA", "DEPVIEWER_TYPESCRIPT", "DEPVIEWER_DART", "DEPVIEWER_NODE", "DEPVIEWER_FRAGMENTS", "DEPVIEWER_JAVA_OPTS", "JAVA_HOME", "DEPVIEWER_JVM_EXTRACTOR"} {
		t.Setenv(v, "")
	}
	tools := filepath.Join(dir, "tools")
	must(t, os.MkdirAll(tools, 0o755))
	for _, tool := range []string{"sh", "cat", "cp"} {
		p, err := exec.LookPath(tool)
		must(t, err)
		must(t, os.Symlink(p, filepath.Join(tools, tool)))
	}
	t.Setenv("PATH", tools)
	t.Setenv("DEPVIEWER_HOME", e.home)
	must(t, os.MkdirAll(filepath.Join(e.home, "build", "depviewer-classes"), 0o755))
	t.Setenv("DEPVIEWER_JAVA", e.toolchain(t, "java", describe("java", "17"), `{"contract": 1, "packageSep": ".", "errors": 1,
	  "nodes": [{"id": "f", "kind": "file", "path": "src/main/java/A.java", "package": "a"},
	            {"id": "a.A", "kind": "class", "name": "A", "parent": "f", "line": 1},
	            {"id": "a.A.m()", "kind": "method", "name": "m()", "parent": "a.A", "line": 2}],
	  "edges": [{"from": "a.A.m()", "to": "a.A", "kind": "uses", "lines": [2, 3], "count": 2}]}`))
	return e
}

// project creates files below dir/name.
func (e *env) project(t *testing.T, name string, files ...string) string {
	p := filepath.Join(e.dir, name)
	for _, f := range files {
		writeFile(t, filepath.Join(p, f), "", 0o644)
	}
	return p
}

func scanWith(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Main(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestHelpAndVersion(t *testing.T) {
	code, out, _ := scanWith("--version")
	if code != 0 || !strings.HasPrefix(out, "dev") || !strings.HasSuffix(out, "\n") {
		t.Errorf("--version: %d %q", code, out)
	}
	Version = "v1.2.3"
	defer func() { Version = "" }()
	if _, out, _ := scanWith("--version"); out != "v1.2.3\n" {
		t.Errorf("release --version: %q", out)
	}
}

func TestDevVersion(t *testing.T) {
	info := func(settings ...debug.BuildSetting) *debug.BuildInfo { return &debug.BuildInfo{Settings: settings} }
	cases := map[string]*debug.BuildInfo{
		"dev":           nil,
		"dev ":          info(debug.BuildSetting{Key: "vcs.time", Value: "aa655d9123"}),
		"dev  ":         info(debug.BuildSetting{Key: "vcs.revision", Value: "aa655d"}),
		"dev (aa655d9)": info(debug.BuildSetting{Key: "vcs", Value: "git"}, debug.BuildSetting{Key: "vcs.revision", Value: "aa655d9123"}),
		"dev (1234567)": info(debug.BuildSetting{Key: "vcs.revision", Value: "1234567"}),
	}
	for want, in := range cases {
		if got := devVersion(in); got != strings.TrimSpace(want) {
			t.Errorf("devVersion = %q, want %q", got, want)
		}
	}
}

func TestBadArguments(t *testing.T) {
	newEnv(t)
	cases := map[string][]string{
		"depviewer: unknown option --nope\n":                                             {"--nope"},
		"depviewer: unknown option -\n":                                                  {"-"},
		"depviewer: -o needs a value\n":                                                  {"x", "-o"},
		"depviewer: --views needs a value\n":                                             {"--views"},
		"depviewer: unknown command \"no//such/\" (check, query, or a folder to scan)\n": {"no//such/"},
		// Too short to be a check: a scan with a template that does not exist (FR-078).
		"depviewer: --template x: no such file\n": {"--template", "x"},
	}
	for want, args := range cases {
		code, _, errOut := scanWith(args...)
		if code != 2 || errOut != want {
			t.Errorf("%v: %d %q, want %q", args, code, errOut, want)
		}
	}
	// Without arguments: a scan of the current folder, which holds no sources (FR-078).
	if code, _, errOut := scanWith(); code != 1 || errOut != "depviewer: no source files found (.java, .kt, .ts/.js, .dart)\n" {
		t.Errorf("no arguments: %d %q", code, errOut)
	}
}

func TestNoSourceFiles(t *testing.T) {
	e := newEnv(t)
	code, _, errOut := scanWith(e.project(t, "empty", "README.md"))
	if code != 1 || errOut != "depviewer: no source files found (.java, .kt, .ts/.js, .dart)\n" {
		t.Errorf("%d %q", code, errOut)
	}
}

func TestJSONScan(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java", "src/main/kotlin/K.kt", "src/test/java/T.java", "src/main/java/module-info.java")
	writeFile(t, filepath.Join(p, "pom.xml"), "<artifactId>shop-core</artifactId>", 0o644)
	out := filepath.Join(e.dir, "out.json")
	code, stdout, errOut := scanWith("-o", out, "--cp", "", p)
	if code != 0 || stdout != "" {
		t.Fatalf("%d %s", code, errOut)
	}
	want := "Scanning 2 Java and 1 Kotlin files in 1 module(s)...\n" +
		"Java/Kotlin: java 17 (override: /t) for shop-core\n" +
		"2 types, 1 members, 2 dependencies (1 distinct) -> " + out + "\n"
	want = strings.Replace(want, "2 types", "1 types", 1)
	if errOut != want {
		t.Errorf("log =\n%s\nwant\n%s", errOut, want)
	}
	model := read(t, out)
	if !strings.HasPrefix(model, `{"title":"shop","generated":"`) || !strings.Contains(model, `"errors":1,"analysis":[{"language":"jvm","modules":["shop-core"]`) ||
		!strings.HasSuffix(model, `"edges":[[4,3,0,2,[2,3]]]}`) {
		t.Errorf("model = %s", model)
	}
	req := read(t, filepath.Join(e.dir, "request-java.json"))
	for _, s := range []string{
		`"options":{"tests":true,"sourceRoots":[{"dir":"`, // the roots in the file system's order
		`{"dir":"` + p + `/src/main/java","project":"` + p + `","module":"shop-core","test":false}`,
		`{"dir":"` + p + `/src/test/java","project":"` + p + `","module":"shop-core","test":true}`,
		`"classpath":""}`,
		`"files":[{"path":"src/main/kotlin/K.kt","test":false,"module":"shop-core","root":"` + p + `","sourceRoot":"`, // Kotlin first
		`","order":"0"}`,
		`{"path":"src/test/java/T.java","test":true,`,
		`"order":"2"}`,
	} {
		if !strings.Contains(req, s) {
			t.Errorf("request lacks %s:\n%s", s, req)
		}
	}
	if strings.Contains(req, "module-info") {
		t.Error("module-info.java is not analysed")
	}
}

func TestNoTestsAndTitle(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java", "src/test/java/T.java")
	out := filepath.Join(e.dir, "out.json")
	code, _, errOut := scanWith("--no-tests", "--title", "", "-o", out, p)
	if code != 0 || !strings.HasPrefix(errOut, "Scanning 1 Java and 0 Kotlin files in 1 module(s)...\n") {
		t.Fatalf("%d %s", code, errOut)
	}
	if !strings.HasPrefix(read(t, out), `{"title":"","generated"`) {
		t.Errorf("an empty --title is kept: %s", read(t, out)[:40])
	}
	if req := read(t, filepath.Join(e.dir, "request-java.json")); strings.Contains(req, "T.java") || !strings.Contains(req, `"tests":false`) || strings.Contains(req, "classpath") {
		t.Errorf("request = %s", req)
	}
}

func TestModuleCountByName(t *testing.T) {
	e := newEnv(t)
	a := e.project(t, "a", "x/src/main/java/A.java", "y/src/main/java/B.java", "y/src/test/java/C.java")
	for _, d := range []string{"x", "y"} {
		writeFile(t, filepath.Join(a, d, "pom.xml"), "<artifactId>same</artifactId>", 0o644)
	}
	_, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.json"), a)
	if !strings.HasPrefix(errOut, "Scanning 3 Java and 0 Kotlin files in 1 module(s)...\n") {
		t.Errorf("log = %s", errOut)
	}
}

func TestHTML(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "A.java")
	chdir(t, e.dir)
	code, _, errOut := scanWith(p)
	if code != 0 {
		t.Fatal(errOut)
	}
	html := read(t, filepath.Join(e.dir, "deps.html"))
	if !strings.HasPrefix(html, `<script>const D = {"title":"shop",`) || strings.Contains(html, "DEPS_DATA") || strings.Count(html, `"title":"shop"`) != 2 {
		t.Errorf("html = %s", html)
	}
	if !strings.HasSuffix(errOut, "-> "+filepath.Join(e.dir, "deps.html")+"\n") {
		t.Errorf("log = %s", errOut)
	}
	tpl := filepath.Join(e.dir, "t.html")
	writeFile(t, tpl, "no marker", 0o644)
	// A template without a marker fails the scan; a file that does not exist is an invalid argument (FR-078).
	for args, want := range map[string]string{
		"--template " + tpl:                   "1 depviewer: template has no data marker: " + tpl + "\n",
		"--template " + e.dir + "//none.html": "2 depviewer: --template " + e.dir + "//none.html: no such file\n",
		"--views v.json":                      "2 depviewer: --views v.json: no such file\n",
	} {
		code, _, errOut := scanWith(append(strings.Fields(args), "-o", "x.html", p)...)
		if got := fmt.Sprint(code, " ", errOut[strings.LastIndex(strings.TrimSuffix(errOut, "\n"), "\n")+1:]); got != want {
			t.Errorf("%s: %q, want %q", args, got, want)
		}
	}
	if code, _, errOut := scanWith("--views", "v.json", "-o", "x.json", p); code != 2 {
		t.Errorf("a --views that does not exist, with .json: %d %s", code, errOut)
	}
}

func TestViews(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	// A views file without patterns or rules is embedded as it is, trimmed (FR-026).
	raw := "{\n  \"views\": [ { \"id\": \"v\", \"name\": \"V\", \"groups\": [], \"assign\": {} } ]\n}\n"
	writeFile(t, filepath.Join(e.dir, "raw.json"), raw, 0o644)
	out := filepath.Join(e.dir, "raw.html")
	if code, _, errOut := scanWith("--views", filepath.Join(e.dir, "raw.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	html := read(t, out)
	if !strings.Contains(html, `const V = {`) || !strings.Contains(html, `"views": [ { "id": "v", "name": "V", "groups": [], "assign": {} } ]`) ||
		strings.Contains(html, "DEPS_VIEWS") {
		t.Errorf("raw views not embedded verbatim: %s", html)
	}
	// Patterns are resolved against the model and embedded as matched (FR-073, FR-041).
	arch := `{"views": [{"id": "v", "groups": [{"id": "g", "match": ["package:a"]}], "assign": {}}]}`
	writeFile(t, filepath.Join(e.dir, "arch.json"), arch, 0o644)
	out = filepath.Join(e.dir, "arch.html")
	if code, _, errOut := scanWith("--views", filepath.Join(e.dir, "arch.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	if html = read(t, out); !strings.Contains(html, `"matched":{"P:shop:a":"g"}`) {
		t.Errorf("resolved views missing: %s", html)
	}
	// An invalid architecture file: exit 1, with a message that names the file and the reason (FR-073).
	writeFile(t, filepath.Join(e.dir, "v2.json"), `{"version": 2, "views": []}`, 0o644)
	code, _, errOut := scanWith("--views", filepath.Join(e.dir, "v2.json"), "-o", filepath.Join(e.dir, "x.html"), p)
	want := "depviewer: --views " + filepath.Join(e.dir, "v2.json") + ": version 2 is not supported (this depviewer reads version 1)\n"
	if code != 1 || !strings.HasSuffix(errOut, want) {
		t.Errorf("v2: %d %q, want suffix %q", code, errOut, want)
	}
	// A .json output ignores --views, as the former Java core did.
	if code, _, errOut := scanWith("--views", filepath.Join(e.dir, "raw.json"), "-o", filepath.Join(e.dir, "x.json"), p); code != 0 {
		t.Errorf("--views with .json: %d %s", code, errOut)
	}
}

// TestViewsNamesTheFile: a message names the --views file as the user gave it.
func TestViewsNamesTheFile(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	writeFile(t, filepath.Join(e.dir, "v2.json"), `{"version": 2, "views": []}`, 0o644)
	code, _, errOut := scanWith("--views", e.dir+"//v2.json", "-o", filepath.Join(e.dir, "x.html"), p)
	want := "depviewer: --views " + e.dir + "//v2.json: version 2 is not supported (this depviewer reads version 1)\n"
	if code != 1 || !strings.HasSuffix(errOut, want) {
		t.Errorf("%d %q, want suffix %q", code, errOut, want)
	}
	// An empty name is a name too, not a missing --views.
	code, _, errOut = scanWith("--views", "", "-o", filepath.Join(e.dir, "x.html"), p)
	if want := "depviewer: --views : no such file\n"; code != 2 || errOut != want {
		t.Errorf("--views \"\": %d %q, want suffix %q", code, errOut, want)
	}
}

// TestViewsCannotCloseTheScript: a views file embedded as it is cannot end the viewer's script
// element, whatever its names hold.
func TestViewsCannotCloseTheScript(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "src/main/java/A.java")
	writeFile(t, filepath.Join(e.home, "viewer.html"), `<script>const D = /*DEPS_DATA*/null; const V = /*DEPS_VIEWS*/null;</script>`, 0o644)
	writeFile(t, filepath.Join(e.dir, "x.json"), `{"views": [{"id": "v", "name": "</script><img src=x>", "groups": [], "assign": {}}]}`, 0o644)
	out := filepath.Join(e.dir, "x.html")
	if code, _, errOut := scanWith("--views", filepath.Join(e.dir, "x.json"), "-o", out, p); code != 0 {
		t.Fatal(errOut)
	}
	if html := read(t, out); strings.Count(html, "</script>") != 1 || !strings.Contains(html, `"name": "<\/script><img src=x>"`) {
		t.Errorf("views can close the script element: %s", html)
	}
}

func TestNoHome(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "A.java")
	t.Setenv("DEPVIEWER_HOME", "")
	code, _, errOut := scanWith("-o", filepath.Join(e.dir, "x.html"), p)
	if code != 1 || !strings.Contains(errOut, "DEPVIEWER_HOME") || !strings.Contains(errOut, "--template") || strings.Contains(errOut, "Scanning") {
		t.Errorf("html without a home: %d %s", code, errOut)
	}
	code, _, errOut = scanWith("-o", filepath.Join(e.dir, "x.json"), p)
	if code != 1 || !strings.Contains(errOut, "DEPVIEWER_HOME") || !strings.Contains(errOut, "DEPVIEWER_JVM_EXTRACTOR") {
		t.Errorf("jvm without a home: %d %s", code, errOut)
	}
	writeFile(t, filepath.Join(e.dir, "x.jar"), "", 0o644)
	t.Setenv("DEPVIEWER_JVM_EXTRACTOR", filepath.Join(e.dir, "x.jar"))
	if code, _, errOut := scanWith("-o", filepath.Join(e.dir, "x.json"), p); code != 0 {
		t.Errorf("jvm extractor without a home: %s", errOut)
	}
	if code, _, errOut := scanWith("--template", filepath.Join(e.home, "viewer.html"), "-o", filepath.Join(e.dir, "x.html"), p); code != 0 {
		t.Errorf("--template without a home: %s", errOut)
	}
}

func TestResources(t *testing.T) {
	t.Setenv("DEPVIEWER_HOME", "rel")
	t.Setenv("DEPVIEWER_JVM_EXTRACTOR", "")
	r := resources()
	if r.Home != absolute("rel") || r.JVMExtractor != filepath.Join(absolute("rel"), "build", "depviewer-classes") {
		t.Errorf("resources = %+v", r)
	}
	t.Setenv("DEPVIEWER_JVM_EXTRACTOR", "x.jar")
	if r := resources(); r.JVMExtractor != "x.jar" {
		t.Errorf("DEPVIEWER_JVM_EXTRACTOR = %+v", r)
	}
	t.Setenv("DEPVIEWER_HOME", "")
	t.Setenv("DEPVIEWER_JVM_EXTRACTOR", "")
	if r := resources(); r.Home != "" || r.JVMExtractor != "" {
		t.Errorf("no home = %+v", r)
	}
}

func TestToolchainNotes(t *testing.T) {
	e := newEnv(t)
	t.Setenv("DEPVIEWER_NODE", e.toolchain(t, "node", describe("typescript", "5.9.3"), `{"contract": 1, "errors": 2}`))
	t.Setenv("DEPVIEWER_TYPESCRIPT", "/ts")
	t.Setenv("DEPVIEWER_DART", e.toolchain(t, "dart", describe("dart", "3.11.0"), `{"contract": 1, "errors": 4}`))
	writeFile(t, filepath.Join(e.home, "extractors", "dart", ".dart_tool", "package_config.json"), "{}", 0o644)
	p := e.project(t, "mono", "web/a.ts", "web/b.js", "empty/README.md", "app/lib/a.dart", "lib2/README.md")
	writeFile(t, filepath.Join(p, "web", "package.json"), `{"name": "web"}`, 0o644)
	writeFile(t, filepath.Join(p, "empty", "package.json"), `{}`, 0o644)
	writeFile(t, filepath.Join(p, "app", "pubspec.yaml"), "name: app\n", 0o644)
	writeFile(t, filepath.Join(p, "lib2", "pubspec.yaml"), "name: nofiles\n", 0o644)
	out := filepath.Join(e.dir, "o.json")
	code, _, errOut := scanWith("-o", out, p)
	if code != 0 {
		t.Fatal(errOut)
	}
	for _, want := range []string{
		"Scanning 2 TypeScript/JavaScript files in 1 module(s), 1 Dart files in 2 module(s)...\n",
		"TypeScript/JavaScript: typescript 5.9.3 (override: /t) for web\n",
		"note: 2 TypeScript/JavaScript errors reported by the TypeScript/JavaScript toolchain\n",
		"note: 4 Dart errors reported by the Dart toolchain (unresolved imports? run 'dart pub get' / 'flutter pub get' in the project)\n",
	} {
		if !strings.Contains(errOut, want) {
			t.Errorf("log lacks %q:\n%s", want, errOut)
		}
	}
	// One run for both Dart modules, in the file system's order.
	if !strings.Contains(errOut, "Dart: dart 3.11.0 (override: /t) for app, nofiles\n") && !strings.Contains(errOut, "Dart: dart 3.11.0 (override: /t) for nofiles, app\n") {
		t.Errorf("log lacks one Dart run for app and nofiles:\n%s", errOut)
	}
	if strings.Contains(errOut, "Java/Kotlin errors") {
		t.Error("the jvm extractor's errors get no note")
	}
	if !strings.Contains(read(t, out), `"errors":6,`) {
		t.Errorf("errors of all toolchains: %s", read(t, out)[:80])
	}
}

func TestFileCounts(t *testing.T) {
	e := newEnv(t)
	cases := map[string][]string{
		"1 Java and 1 Kotlin files in 1 module(s)...":                                  {"A.java", "K.kt"},
		"1 Java and 0 Kotlin files in 1 module(s), 1 TypeScript/JavaScript files in 1": {"A.java", "w/package.json", "w/a.ts"},
		"1 Java and 0 Kotlin files in 1 module(s), 1 Dart files in 1 module(s)...":     {"A.java", "d/pubspec.yaml", "d/lib/a.dart"},
	}
	n := 0
	for want, files := range cases {
		n++
		p := e.project(t, "p"+strconv.Itoa(n), files...)
		_, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.json"), p)
		if !strings.HasPrefix(errOut, "Scanning "+want) {
			t.Errorf("%v: %s", files, errOut)
		}
	}
}

func TestOnlyTypeScript(t *testing.T) {
	e := newEnv(t)
	t.Setenv("DEPVIEWER_NODE", e.toolchain(t, "node", describe("typescript", "5.9.3"), `{"contract": 1}`))
	t.Setenv("DEPVIEWER_TYPESCRIPT", "/ts")
	p := e.project(t, "web", "a.ts")
	writeFile(t, filepath.Join(p, "package.json"), `{}`, 0o644)
	_, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.json"), p)
	if !strings.HasPrefix(errOut, "Scanning 1 TypeScript/JavaScript files in 1 module(s)...\n") || strings.Contains(errOut, "Java/Kotlin") {
		t.Errorf("log = %s", errOut)
	}
}

func TestScanStopsOnAFailedExtractor(t *testing.T) {
	e := newEnv(t)
	writeFile(t, filepath.Join(e.dir, "fragment-java.json"), "null", 0o644)
	p := e.project(t, "shop", "A.java")
	out := filepath.Join(e.dir, "o.json")
	code, _, errOut := scanWith("-o", out, p)
	if code != 1 || !strings.HasSuffix(errOut, "depviewer: Java/Kotlin: the extractor printed no fragment for shop; no model written\n") {
		t.Errorf("%d %s", code, errOut)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("no model is written")
	}
}

func TestUnwritableOutput(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "shop", "A.java")
	// A folder in the way: the reason is the system's (FR-078; the other cases are in TestScanFailureExits1).
	must(t, os.MkdirAll(filepath.Join(e.dir, "o.json"), 0o755))
	code, _, errOut := scanWith("-o", filepath.Join(e.dir, "o.json"), p)
	if want := "depviewer: cannot write " + filepath.Join(e.dir, "o.json") + ": is a directory\n"; code != 1 || !strings.HasSuffix(errOut, want) {
		t.Errorf("%d %q, want suffix %q", code, errOut, want)
	}
}

// TestMessagesNameThePathAsGiven: a message names a path as the user gave it (FR-071: the wording may differ).
func TestMessagesNameThePathAsGiven(t *testing.T) {
	dir := t.TempDir()
	if _, err := viewerHTML(dir+"//no/such.html/", "{}", "", false); err == nil || !strings.Contains(err.Error(), "viewer template not found: "+dir+"//no/such.html/ (") {
		t.Errorf("missing template: %v", err)
	}
	empty := filepath.Join(dir, "empty.html")
	must(t, os.WriteFile(empty, nil, 0o644))
	if _, err := viewerHTML(dir+"//empty.html", "{}", "", false); err == nil || err.Error() != "template has no data marker: "+dir+"//empty.html" {
		t.Errorf("template without marker: %v", err)
	}
	code, _, errOut := scanWith("-o", filepath.Join(dir, "x.json"), dir, dir+"//empty.html/")
	if code != 2 || errOut != "depviewer: not a directory: "+dir+"//empty.html/\n" {
		t.Errorf("%d %s", code, errOut)
	}
}

func TestParseDefaults(t *testing.T) {
	show := func(o *options) string {
		return fmt.Sprintf("%q out=%s cp=%v:%s title=%v noTests=%v", o.inputs, o.out, o.hasCP, o.cp, o.hasTitle, o.noTests)
	}
	o, err := parse(nil)
	must(t, err)
	if got := show(o); got != `["."] out=deps.html cp=false: title=false noTests=false` {
		t.Errorf("defaults = %s", got)
	}
	chdir(t, t.TempDir())
	must(t, os.MkdirAll("a", 0o755))
	must(t, os.MkdirAll("b", 0o755))
	o, err = parse([]string{"--classpath", "c", "-cp", "d", "--out", "o.json", "a", "b"})
	must(t, err)
	if got := show(o); got != `["a" "b"] out=o.json cp=true:d title=false noTests=false` {
		t.Errorf("options = %s", got)
	}
}

// chdir changes the current folder for one test (testing.T.Chdir needs Go 1.24).
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	must(t, err)
	must(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}
