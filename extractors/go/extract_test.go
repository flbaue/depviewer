package main

import (
	"go/token"
	"path/filepath"
	"testing"
)

func TestGoWorkUses(t *testing.T) {
	w := filepath.Join(t.TempDir(), "w")
	work := []byte("go 1.26.0\n\nuse ./shop // the shop\nuse util\nuse (\n\t\"./quoted\"\n\tblock\n\t" +
		filepath.ToSlash(filepath.Join(w, "abs")) + "\n\t../lib\n)\nuse(./tight)\n")
	for _, dir := range []string{"shop", "util", "quoted", "block", "tight", "abs", "../lib"} {
		if !goWorkUses(work, w, filepath.Join(w, dir)) {
			t.Errorf("%s is listed", dir)
		}
	}
	for _, dir := range []string{"go", "1.26.0", "other", "the", "lib"} {
		if goWorkUses(work, w, filepath.Join(w, dir)) {
			t.Errorf("%s is not listed", dir)
		}
	}
}

func TestCmpVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		sign int
	}{{"1.26.0", "1.26.0", 0}, {"1.26.1", "1.26.0", 1}, {"1.26rc2", "1.26.0", -1}, {"1.28rc1", "1.26.0", 1},
		{"1.27.4", "1.99.0", -1}, {"1.28beta1", "1.28rc1", -1}, {"1.28rc1", "1.28rc2", -1},
		// Go's order: a language version comes before the pre-releases of its release
		{"1.27", "1.27rc1", -1}, {"1.27", "1.27.0", -1}, {"1.26", "1.26", 0}, {"1.27", "1.26.9", 1}} {
		if got := cmpVersion(c.a, c.b); sign(got) != c.sign {
			t.Errorf("cmpVersion(%s, %s) = %d", c.a, c.b, got)
		}
	}
}

func sign(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}

func TestGuessName(t *testing.T) {
	for _, c := range []struct {
		path, name string
		want       bool
	}{{"example.com/missing/thing", "thing", true}, {"example.com/other/v2", "other", true},
		{"gopkg.in/yaml.v3", "yaml", true}, {"github.com/x/go-redis", "redis", true}, {"github.com/x/kafka-go", "kafka", true},
		{"github.com/x/foo-bar", "foobar", true}, {"example.com/thing", "other", false}} {
		if got := guessName(c.path, c.name); got != c.want {
			t.Errorf("guessName(%s, %s) = %v", c.path, c.name, got)
		}
	}
}

func TestInnermost(t *testing.T) {
	spans := []span{{10, 50, "T", true}, {20, 30, "T.f", false}, {20, 25, "T.g", false}, {60, 90, "F", true}}
	for _, c := range []struct {
		pos  token.Pos
		want string
	}{{5, "file"}, {10, "T"}, {22, "T.f"}, {28, "T.f"}, {40, "T"}, {55, "file"}, {70, "F"}, {95, "file"}} {
		if got := innermost(spans, c.pos, "file"); got != c.want {
			t.Errorf("innermost(%d) = %s, want %s", c.pos, got, c.want)
		}
	}
}

func TestLastLine(t *testing.T) {
	for in, want := range map[string]string{
		"go: cannot load module gone listed in go.work file: open gone/go.mod: no such file\n\tgo work use\n": "go: cannot load module gone listed in go.work file: open gone/go.mod: no such file",
		"one\ntwo": "two",
		"only":     "only",
	} {
		if got := lastLine(in); got != want {
			t.Errorf("lastLine(%q) = %q", in, got)
		}
	}
}

func TestGoModRequires(t *testing.T) {
	mod := []byte("module example.com/app\n\ngo 1.26.0\n\nrequire example.com/app/api v1.0.0 // indirect\n\nrequire (\n\tgithub.com/google/uuid v1.6.0\n\t\"example.com/q\" v0.1.0\n)\n")
	got := goModRequires(mod)
	want := []string{"example.com/app/api", "github.com/google/uuid", "example.com/q"}
	if len(got) != len(want) {
		t.Fatalf("requires = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("requires = %v", got)
		}
	}
}
