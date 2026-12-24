package cli

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestPlainRootNotes: the scan names each plain root next to a source folder (FR-117) and both files
// of one path in modules of one name (FR-118).
// The fake extractor reports an error, whose cause is one more note.
func TestPlainRootNotes(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "app/src/main/java/a/A.java", "tools/gen/src/Gen.java")
	out := filepath.Join(e.dir, "out.json")
	note := "note: " + filepath.Join(p, "tools", "gen", "src") + " is outside every src/<set>/{java,kotlin} folder: 1 file scanned as module gen\n"
	if code, _, log := scanWith("-o", out, p); code != 0 || strings.Count(log, note) != 1 || strings.Count(log, "note: ") != 2 {
		t.Errorf("%d %s\nwant %s", code, log, note)
	}
	if code, _, log := scanWith("-o", out, "--exclude", "tools", p); code != 0 || strings.Count(log, "note: ") != 1 {
		t.Errorf("tools excluded: %d %s", code, log)
	}
	q := e.project(t, "q", "services/a/src/Main.java", "libs/a/src/Main.java")
	note = "note: " + filepath.Join(q, "services", "a", "src", "Main.java") + " is left out: module a already has " +
		filepath.Join(q, "libs", "a", "src", "Main.java") + " with the same path\n"
	if code, _, log := scanWith("-o", out, q); code != 0 || strings.Count(log, note) != 1 || strings.Count(log, "note: ") != 2 {
		t.Errorf("%d %s\nwant %s", code, log, note)
	}
}

// TestPlainRootNextToAProject: a plain root in the folder of a Maven project is a module of its own
// name, and its folders for jars and compiled classes reach the jvm extractor.
func TestPlainRootNextToAProject(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "shop/src/main/java/A.java", "shop/B.java")
	writeFile(t, filepath.Join(p, "shop", "pom.xml"), "<artifactId>shop-core</artifactId>", 0o644)
	if code, _, log := scanWith("-o", filepath.Join(e.dir, "out.json"), p); code != 0 {
		t.Fatalf("%d %s", code, log)
	}
	req := read(t, filepath.Join(e.dir, "request-java.json"))
	shop := filepath.Join(p, "shop")
	for _, s := range []string{
		`{"dir":"` + shop + `","project":"` + shop + `","module":"shop","test":false,"builds":["` + p + `"]}`,
		`{"path":"B.java","test":false,"module":"shop","root":"` + shop + `",`,
		`{"path":"src/main/java/A.java","test":false,"module":"shop-core",`,
	} {
		if !strings.Contains(req, s) {
			t.Errorf("the request lacks %s\n%s", s, req)
		}
	}
}

// TestPlainFiles: of two files with one path the scan knows the place of the one in the model.
func TestPlainFiles(t *testing.T) {
	e := newEnv(t)
	p := e.project(t, "p", "services/a/src/Main.java", "services/a/src/X.java", "libs/a/src/Main.java", "app/src/main/java/A.java")
	f, err := discoverAll(&options{inputs: []string{p}}, &strings.Builder{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[moduleFile]string{{"a", "Main.java"}: filepath.Join(p, "libs/a/src/Main.java"), {"a", "X.java"}: filepath.Join(p, "services/a/src/X.java")}
	if got := f.plainFiles(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
