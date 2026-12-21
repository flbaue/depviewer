package discover

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// tree creates files (path -> content) below a new temporary folder; a path ending in / is a folder.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, content := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if p[len(p)-1] == '/' {
			must(t, os.MkdirAll(full, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		must(t, os.WriteFile(full, []byte(content), 0o644))
	}
	return root
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestFindRoots(t *testing.T) {
	root := tree(t, map[string]string{
		"a/pom.xml":                           "<project><!-- <artifactId>no</artifactId> --><parent><artifactId>p</artifactId></parent>\n<artifactId>\n  shop-a </artifactId></project>",
		"a/src/main/java/X.java":              "",
		"a/src/test/kotlin/XT.kt":             "",
		"b/src/main/kotlin/Y.kt":              "",
		"target/src/main/java/Skipped.java":   "",
		"c/node_modules/src/main/java/Z.java": "",
	})
	roots, err := FindRoots(root, true, nil)
	must(t, err)
	got := map[string]Root{}
	for _, r := range roots {
		rel, _ := filepath.Rel(root, r.Dir)
		got[filepath.ToSlash(rel)] = r
	}
	if len(got) != 3 {
		t.Fatalf("roots = %v", got)
	}
	a := got["a/src/main/java"]
	if a.Module != "shop-a" || a.Test || a.ProjectDir != filepath.Join(root, "a") {
		t.Errorf("a = %+v", a)
	}
	if at := got["a/src/test/kotlin"]; !at.Test || at.Module != "shop-a" {
		t.Errorf("a's tests = %+v", at)
	}
	if b := got["b/src/main/kotlin"]; b.Module != "b" {
		t.Errorf("b = %+v", b)
	}
	roots, err = FindRoots(root, false, nil)
	must(t, err)
	if len(roots) != 2 {
		t.Errorf("without tests: %d roots", len(roots))
	}
}

func TestFindRootsOfAPlainFolderAndOfARoot(t *testing.T) {
	root := tree(t, map[string]string{"x/A.java": ""})
	roots, err := FindRoots(root, true, nil)
	must(t, err)
	if len(roots) != 1 || roots[0].Dir != root || roots[0].ProjectDir != root || roots[0].Module != filepath.Base(root) || roots[0].Test {
		t.Errorf("plain folder = %+v", roots)
	}
	// The start itself may be a source folder, and its name is never skipped.
	in := tree(t, map[string]string{"build/src/main/java/A.java": ""})
	roots, err = FindRoots(filepath.Join(in, "build"), true, nil)
	must(t, err)
	if len(roots) != 1 || roots[0].Dir != filepath.Join(in, "build", "src", "main", "java") {
		t.Errorf("skipped name as start = %+v", roots)
	}
	if _, err := FindRoots(filepath.Join(in, "missing"), true, nil); err == nil {
		t.Error("a missing folder is an error")
	}
}

func TestModuleName(t *testing.T) {
	root := tree(t, map[string]string{"p/pom.xml": "<project><parent><artifactId>up</artifactId></parent></project>", "q/pom.xml": "<artifactId>q1</artifactId>",
		"r/pom.xml": "<artifactId>\n\t r1 \r\n</artifactId>", "v/pom.xml": "<artifactId>\vv1\v</artifactId>"})
	if got := ModuleName(filepath.Join(root, "p")); got != "p" {
		t.Errorf("only a parent artifactId: %s", got)
	}
	if got := ModuleName(filepath.Join(root, "q")); got != "q1" {
		t.Errorf("artifactId: %s", got)
	}
	if got := ModuleName(filepath.Join(root, "r")); got != "r1" {
		t.Errorf("white space around the artifactId: %q", got)
	}
	if got := ModuleName(filepath.Join(root, "v")); got != "\vv1\v" {
		t.Errorf("a vertical tab is not white space for Go's \\s: %q", got)
	}
	if got := ModuleName(string(filepath.Separator)); got != "project" {
		t.Errorf("the file system root: %s", got)
	}
}

// TestPubspecNameAfterALineFeed: only \n ends a line for Go's (?m)^, where Java also ends one at
// \r, U+0085, U+2028 and U+2029 (FR-072).
func TestPubspecNameAfterALineFeed(t *testing.T) {
	for sep, want := range map[string]string{"\n": "n1", "\r\n": "n1", "\r": "d", "\u0085": "d", "\u2028": "d", "\u2029": "d", "\f": "d"} {
		root := tree(t, map[string]string{"d/pubspec.yaml": "description: x" + sep + "name: n1", "d/lib/a.dart": ""})
		_, dart, err := ToolchainModules(root, nil)
		must(t, err)
		if len(dart) != 1 || dart[0].Name != want {
			t.Errorf("%q: %+v, want the name %s", sep, dart, want)
		}
	}
	root := tree(t, map[string]string{"d/pubspec.yaml": "name: 'n.2-x'", "d/lib/a.dart": ""})
	if _, dart, _ := ToolchainModules(root, nil); len(dart) != 1 || dart[0].Name != "n.2-x" {
		t.Errorf("a name on the first line: %+v", dart)
	}
	root = tree(t, map[string]string{"d/pubspec.yaml": "name:\vn3", "d/lib/a.dart": ""})
	if _, dart, _ := ToolchainModules(root, nil); len(dart) != 1 || dart[0].Name != "d" {
		t.Errorf("a vertical tab is not white space for Go's \\s: %+v", dart)
	}
}

// TestFileNamesWithLineTerminators: Go's "." matches every character but \n, so a file name with
// \r, U+0085 or U+2028 is a TypeScript file like any other (FR-072).
func TestFileNamesWithLineTerminators(t *testing.T) {
	root := tree(t, map[string]string{"w/package.json": "{}", "w/src/b\rc.ts": "", "w/src/n\u0085x.ts": "", "w/src/ok.ts": "", "w/src/t\u2028.test.ts": ""})
	ts, _, err := ToolchainModules(root, nil)
	must(t, err)
	want := []File{{Path: "src/b\rc.ts"}, {Path: "src/n\u0085x.ts"}, {Path: "src/ok.ts"}, {Path: "src/t\u2028.test.ts", Test: true}}
	if len(ts) != 1 || !reflect.DeepEqual(ts[0].Files, want) {
		t.Errorf("files = %+v", ts)
	}
}

func TestNonUTF8PomAndByteOrder(t *testing.T) {
	root := tree(t, map[string]string{"p/pom.xml": "<?xml encoding=\"ISO-8859-1\"?><name>Gr\xf6\xdfe</name><artifactId>latin</artifactId>",
		"w/package.json": "{}", "w/\uFF5E.ts": "", "w/\U0001F600.ts": ""})
	if got := ModuleName(filepath.Join(root, "p")); got != "p" {
		t.Errorf("a pom.xml that is not UTF-8 is not read: %s", got)
	}
	ts, _, err := ToolchainModules(root, nil)
	must(t, err)
	if len(ts) != 1 || len(ts[0].Files) != 2 || ts[0].Files[0].Path != "\uFF5E.ts" {
		t.Errorf("files in the byte order of their paths, U+FF5E before U+1F600: %+v", ts)
	}
}

func TestJVMFiles(t *testing.T) {
	root := tree(t, map[string]string{
		"src/main/java/a/A.java":            "",
		"src/main/java/a/module-info.java":  "",
		"src/main/java/a/package-info.java": "",
		"src/main/java/a/K.kt":              "",
		"src/main/java/a/notes.txt":         "",
		"src/main/java/build/B.java":        "",
		"src/main/java/a/out/C.java":        "",
	})
	main := filepath.Join(root, "src", "main", "java")
	roots := []Root{{Dir: main}, {Dir: filepath.Join(main, "a")}}
	java, kotlin, rootOf, err := JVMFiles(roots, nil)
	must(t, err)
	if !reflect.DeepEqual(java, []string{filepath.Join(main, "a", "A.java")}) {
		t.Errorf("java = %v", java)
	}
	if !reflect.DeepEqual(kotlin, []string{filepath.Join(main, "a", "K.kt")}) {
		t.Errorf("kotlin = %v", kotlin)
	}
	if rootOf[java[0]] != 0 || rootOf[kotlin[0]] != 0 || len(rootOf) != 2 {
		t.Errorf("a file belongs to the first root it is found in: %v", rootOf)
	}
	if _, _, _, err := JVMFiles([]Root{{Dir: filepath.Join(root, "missing")}}, nil); err == nil {
		t.Error("a missing root is an error")
	}
}

func TestToolchainModules(t *testing.T) {
	root := tree(t, map[string]string{
		"web/package.json":            `{"name": "@shop/web"}`,
		"web/src/a.ts":                "",
		"web/src/b.tsx":               "",
		"web/src/types.d.ts":          "",
		"web/src/x.d.mts":             "",
		"web/src/y.d.cts":             "",
		"web/src/c.test.ts":           "",
		"web/tests/d.js":              "",
		"web/src/__tests__/e.mjs":     "",
		"web/src/style.css":           "",
		"web/node_modules/m/index.js": "",
		"web/dist/out.js":             "",
		"web/lib/package.json":        `not json`,
		"web/lib/f.cjs":               "",
		"node_modules/x/package.json": "{}",
		"app/pubspec.yaml":            "description: x\nname: 'shop_app'\n",
		"app/lib/main.dart":           "",
		"app/lib/build/gen.dart":      "",
		"app/test/main_test.dart":     "",
		"app/integration_test/i.dart": "",
		"app/bin/tool.dart":           "",
		"app/other/o.dart":            "",
		"app/lib/readme.md":           "",
		"noname/pubspec.yaml":         "version: 1\n",
		"noname/package.json":         `{"version": "1"}`,
		"noname/web/w.dart":           "",
	})
	ts, dart, err := ToolchainModules(root, nil)
	must(t, err)
	byName := map[string]Module{}
	for _, m := range append(ts, dart...) {
		byName[m.Name+"@"+filepath.Base(m.Dir)] = m
	}
	web := byName["@shop/web@web"]
	want := []File{{Path: "src/__tests__/e.mjs", Test: true}, {Path: "src/a.ts"}, {Path: "src/b.tsx"}, {Path: "src/c.test.ts", Test: true}, {Path: "tests/d.js", Test: true}}
	if !reflect.DeepEqual(web.Files, want) {
		t.Errorf("web files = %+v", web.Files)
	}
	if lib := byName["lib@lib"]; !reflect.DeepEqual(lib.Files, []File{{Path: "f.cjs"}}) {
		t.Errorf("a nested package.json is a module of its own, named by its folder without a name: %+v", byName)
	}
	app := byName["shop_app@app"]
	wantDart := []File{{Path: "bin/tool.dart"}, {Path: "integration_test/i.dart", Test: true}, {Path: "lib/main.dart"}, {Path: "test/main_test.dart", Test: true}}
	if !reflect.DeepEqual(app.Files, wantDart) {
		t.Errorf("app files = %+v", app.Files)
	}
	if nn := byName["noname@noname"]; len(nn.Files) != 1 || nn.Files[0].Path != "web/w.dart" {
		t.Errorf("a pubspec without a name: %+v", byName)
	}
	if _, ok := byName["noname@noname"]; !ok || len(ts) != 3 || len(dart) != 2 {
		t.Errorf("modules: %d TypeScript, %d Dart: %v", len(ts), len(dart), keys(byName))
	}
}

func TestGoModules(t *testing.T) {
	root := tree(t, map[string]string{
		"shop/go.mod":                       "module example.com/shop\n\ngo 1.26.0\n",
		"shop/main.go":                      "",
		"shop/cart/cart.go":                 "",
		"shop/cart/cart_test.go":            "",
		"shop/cart/windows.go":              "",
		"shop/build/build.go":               "",
		"shop/internal/out/out.go":          "",
		"shop/target/t.go":                  "",
		"shop/_skip.go":                     "",
		"shop/.hidden.go":                   "",
		"shop/build/tools/go.mod":           "module example.com/tools\n",
		"shop/build/tools/tools.go":         "",
		"node_modules/x/go.mod":             "module example.com/npm\n",
		"shop/cart/testdata/ignored.go":     "",
		"shop/cart/_hidden/hidden.go":       "",
		"shop/vendor/vendored/v.go":         "",
		"shop/nested/go.mod":                "module example.com/shop/nested\n",
		"shop/nested/nested.go":             "",
		"toolkit/go.mod":                    "module example.com/toolkit\n",
		"toolkit/toolkit.go":                "",
		"toolkit/vendor/example.com/x/x.go": "",
		"quoted/go.mod":                     "module \"example.com/quoted\" // a quoted path\n",
		"shop/notgo.txt":                    "",
	})
	mods, err := GoModules(root, nil)
	must(t, err)
	byName := map[string]Module{}
	for _, m := range mods {
		byName[m.Name] = m
	}
	// a module below build/ inside a module is found; one in node_modules outside any is not
	if len(mods) != 5 || byName["example.com/quoted"].Dir == "" || byName["example.com/tools"].Dir == "" {
		t.Fatalf("modules = %v", keys(byName))
	}
	shop := byName["example.com/shop"]
	// folders other languages skip as build output, such as build/, out/ and target/, are packages here
	want := []File{{Path: "build/build.go"}, {Path: "cart/cart.go"}, {Path: "cart/cart_test.go", Test: true}, {Path: "cart/windows.go"},
		{Path: "internal/out/out.go"}, {Path: "main.go"}, {Path: "target/t.go"}}
	if !reflect.DeepEqual(shop.Files, want) {
		t.Errorf("shop files = %+v", shop.Files) // no vendor/, testdata/, _hidden/, nested module
	}
	if tk := byName["example.com/toolkit"]; !reflect.DeepEqual(tk.Files, []File{{Path: "toolkit.go"}}) {
		t.Errorf("toolkit files = %+v", tk.Files)
	}
	if n := byName["example.com/shop/nested"]; !reflect.DeepEqual(n.Files, []File{{Path: "nested.go"}}) {
		t.Errorf("nested files = %+v", n.Files)
	}
}

// A package.json only the former Java core's reader accepted is malformed for the Go core, an intended
// difference of FR-072: the module is named after its folder.
func TestPackageJSONOnlyJavaAccepts(t *testing.T) {
	root := tree(t, map[string]string{"web/package.json": `{"name": "shop", "version": 01}`, "web/a.ts": ""})
	ts, _, err := ToolchainModules(root, nil)
	must(t, err)
	if len(ts) != 1 || ts[0].Name != "web" {
		t.Errorf("modules = %+v", ts)
	}
}

// TestPackageJSONAndPubspecThatAreNotUTF8: both are read, where the former Java core stopped with exit 1
// (FR-072). encoding/json turns each malformed byte of a name into U+FFFD, and the pubspec name
// ends at the first byte that is not a word character.
func TestPackageJSONAndPubspecThatAreNotUTF8(t *testing.T) {
	root := tree(t, map[string]string{"w/package.json": "{\"name\": \"Gr\xf6\xdfe\"}", "w/a.ts": "",
		"d/pubspec.yaml": "name: d\xf6x", "d/lib/a.dart": ""})
	ts, dart, err := ToolchainModules(root, nil)
	must(t, err)
	if len(ts) != 1 || ts[0].Name != "Gr\uFFFD\uFFFDe" {
		t.Errorf("package.json: %+v", ts)
	}
	if len(dart) != 1 || dart[0].Name != "d" {
		t.Errorf("pubspec.yaml: %+v", dart)
	}
}

func TestToolchainModulesOfANumberName(t *testing.T) {
	root := tree(t, map[string]string{"package.json": `{"name": 7}`, "a.js": ""})
	ts, _, err := ToolchainModules(root, nil)
	must(t, err)
	if len(ts) != 1 || ts[0].Name != "7" {
		t.Errorf("name = %+v", ts)
	}
}

func TestWalkDoesNotFollowLinks(t *testing.T) {
	root := tree(t, map[string]string{"real/src/main/java/A.java": "", "real/package.json": "{}", "real/a.ts": ""})
	link := filepath.Join(t.TempDir(), "link")
	must(t, os.Symlink(filepath.Join(root, "real"), link))
	roots, err := FindRoots(link, true, nil)
	must(t, err)
	if len(roots) != 1 || roots[0].Dir != link {
		t.Errorf("a linked start is not walked into: %+v", roots)
	}
	ts, _, err := ToolchainModules(link, nil)
	must(t, err)
	if len(ts) != 0 {
		t.Errorf("a linked start has no modules: %+v", ts)
	}
	must(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "inner")))
	java, _, _, err := JVMFiles([]Root{{Dir: root}}, nil)
	must(t, err)
	if len(java) != 1 {
		t.Errorf("a linked folder is not walked into: %v", java)
	}
}

func TestWalkErrors(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads every folder")
	}
	root := tree(t, map[string]string{"locked/x/A.java": "", "package.json": "{}"})
	must(t, os.Chmod(filepath.Join(root, "locked"), 0))
	defer func() { _ = os.Chmod(filepath.Join(root, "locked"), 0o755) }()
	if _, err := FindRoots(root, true, nil); err == nil {
		t.Error("an unreadable folder is an error")
	}
	if _, _, err := ToolchainModules(root, nil); err == nil {
		t.Error("an unreadable folder is an error")
	}
}

func TestSkipped(t *testing.T) {
	for rel, want := range map[string]bool{"a/b.java": false, "a/build/b.java": true, "node_modules": true, ".": false, "": false, "a/.git/x": true} {
		if skipped(rel) != want {
			t.Errorf("skipped(%q) != %v", rel, want)
		}
	}
}

func TestEndsWith(t *testing.T) {
	if !endsWith("/x/src/main/java", mains) || endsWith("/x/src/main/javax", mains) || endsWith("/x/asrc/main/java", mains) || !endsWith("src/test/kotlin", tests) {
		t.Error("endsWith compares whole segments")
	}
}

func keys(m map[string]Module) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}

// TestFlutterAndroidModule: the JVM module in android/ of a Flutter app is named after the app, and
// GeneratedPluginRegistrant.java is not scanned there (FR-069).
func TestFlutterAndroidModule(t *testing.T) {
	root := tree(t, map[string]string{
		"my_app/pubspec.yaml": "name: my_app\n",
		"my_app/android/app/src/main/java/com/example/my_app/MainActivity.java":              "",
		"my_app/android/app/src/main/java/io/flutter/plugins/GeneratedPluginRegistrant.java": "",
		"my_app/android/app/src/test/java/com/example/my_app/MainTest.java":                  "",
		"plugin/pubspec.yaml":                                                 "name: 'a_plugin'\n",
		"plugin/android/src/main/kotlin/a/Plugin.kt":                          "",
		"svc/src/main/java/io/flutter/plugins/GeneratedPluginRegistrant.java": "",
		"other/android/app/src/main/java/a/A.java":                            "",
		"my_app/android/lib/src/main/java/a/L.java":                           "",
		"my_app/android/app/feature/src/main/kotlin/a/F.kt":                   "",
	})
	roots, err := FindRoots(root, true, nil)
	must(t, err)
	got := map[string]string{}
	for _, r := range roots {
		rel, _ := filepath.Rel(root, r.Dir)
		got[filepath.ToSlash(rel)] = r.Module
	}
	want := map[string]string{
		"my_app/android/app/src/main/java": "android (my_app)",
		"my_app/android/app/src/test/java": "android (my_app)",
		"plugin/android/src/main/kotlin":   "android (a_plugin)",
		"svc/src/main/java":                "svc",
		"other/android/app/src/main/java":  "app", // no pubspec.yaml: not a Flutter app
		// Other modules of the app are named after their folder's path below the app.
		"my_app/android/lib/src/main/java":           "android/lib (my_app)",
		"my_app/android/app/feature/src/main/kotlin": "android/app/feature (my_app)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("modules = %v, want %v", got, want)
	}
	java, _, _, err := JVMFiles(roots, nil)
	must(t, err)
	var names []string
	for _, f := range java {
		rel, _ := filepath.Rel(root, f)
		names = append(names, filepath.ToSlash(rel))
	}
	sort.Strings(names)
	wantFiles := []string{
		"my_app/android/app/src/main/java/com/example/my_app/MainActivity.java",
		"my_app/android/app/src/test/java/com/example/my_app/MainTest.java",
		"my_app/android/lib/src/main/java/a/L.java",
		"other/android/app/src/main/java/a/A.java",
		"svc/src/main/java/io/flutter/plugins/GeneratedPluginRegistrant.java", // only skipped in a Flutter app
	}
	if !reflect.DeepEqual(names, wantFiles) {
		t.Errorf("java = %v", names)
	}
}

// TestGoModIgnores: the ignore directives of a go.mod (Go 1.25) keep folders, and modules in them,
// out of the model (FR-110).
func TestGoModIgnores(t *testing.T) {
	got := goModIgnores("module m\n\nignore ./web // the frontend\nignore (\n\tstatic\n\t\"./docs\"\n)\n")
	if !reflect.DeepEqual(got, []string{"./web", "static", "./docs"}) {
		t.Errorf("ignores = %q", got)
	}
	root := tree(t, map[string]string{
		"go.mod":                        "module example.com/m\n\nignore ./web\nignore static\n",
		"m.go":                          "",
		"web/node_modules/pkg/g.go":     "",
		"web/node_modules/other/go.mod": "module example.com/other\n",
		"a/static/s.go":                 "",
		"a/web/w.go":                    "", // ./web is the root's web only
	})
	mods, err := GoModules(root, nil)
	must(t, err)
	if len(mods) != 1 || !reflect.DeepEqual(mods[0].Files, []File{{Path: "a/web/w.go"}, {Path: "m.go"}}) {
		t.Errorf("modules = %+v", mods)
	}
}

// TestGoModulesOutsideAModule: what go build ignores counts only inside a Go module (FR-110), so a
// module in _tools/ or .tools/ outside any module is found; node_modules/ is still skipped.
func TestGoModulesOutsideAModule(t *testing.T) {
	root := tree(t, map[string]string{
		"app/go.mod":            "module example.com/app\n",
		"_tools/go.mod":         "module example.com/tools\n",
		".dev/go.mod":           "module example.com/dev\n",
		"node_modules/x/go.mod": "module example.com/npm\n",
	})
	mods, err := GoModules(root, nil)
	must(t, err)
	var names []string
	for _, m := range mods {
		names = append(names, m.Name)
	}
	sort.Strings(names)
	if !reflect.DeepEqual(names, []string{"example.com/app", "example.com/dev", "example.com/tools"}) {
		t.Errorf("modules = %v", names)
	}
}
