package toolchain

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/flbaue/depviewer/internal/discover"
)

// goRig is a Go toolchain with a fake go in DEPVIEWER_GO, a fake extractor source and a user cache
// in the test's folder. The fake go answers go run (describe) with dir/describe.json, go env GOROOT
// with dir/goroot and go build with an extractor script that prints dir/fragment.json; each command
// keeps its folder, arguments and environment in dir.
func goRig(t *testing.T) (*rig, string) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake go is a shell script")
	}
	var tools []string
	for _, tool := range []string{"chmod", "env", "sleep"} {
		p, err := exec.LookPath(tool) // before newRig narrows the PATH
		must(t, err)
		tools = append(tools, p)
	}
	r := newRig(t, "go", "Go")
	for _, p := range tools {
		must(t, os.Symlink(p, filepath.Join(r.dir, "tools", filepath.Base(p))))
	}
	t.Setenv("HOME", r.dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(r.dir, "cache"))
	d := r.dir
	gobin := script(t, filepath.Join(d, "go"), `
case "$1" in
  run) pwd > "`+d+`/describe-pwd"; echo "$@" > "`+d+`/describe-args"; env > "`+d+`/describe-env"; cat "`+d+`/describe.json"; exit ${DESCRIBE_EXIT:-0} ;;
  env) [ -n "${ENV_EXIT:-}" ] && exit 1; echo "`+d+`/goroot" ;;
  build) [ -n "${BUILD_SLEEP:-}" ] && sleep "$BUILD_SLEEP"; echo build >> "`+d+`/builds"; pwd > "`+d+`/build-pwd"; env > "`+d+`/build-env"; [ -n "${BUILD_EXIT:-}" ] && exit 1
    printf '#!/bin/sh\necho "$PATH" > "`+d+`/run-path"\ncp "$1" "`+d+`/request.json"\ncat "`+d+`/fragment.json"\n' > "$3"; chmod +x "$3" ;;
esac
`)
	t.Setenv("DEPVIEWER_GO", gobin)
	for _, v := range []string{"BUILD_EXIT", "ENV_EXIT", "BUILD_SLEEP"} {
		t.Setenv(v, "")
	}
	write(t, filepath.Join(d, "home", "extractors", "go", "describe.go"), "package main\n")
	write(t, filepath.Join(d, "describe.json"), `{"name": "depviewer-go-extractor", "version": "0.1.0", "contract": 1, "toolchain": {"tool": "go", "version": "1.27.4", "source": "override", "path": "`+gobin+`", "supported": true}}`)
	write(t, filepath.Join(d, "fragment.json"), `{"contract": 1}`)
	return r, gobin
}

func TestGoCandidates(t *testing.T) {
	r := newRig(t, "go", "Go")
	t.Setenv("DEPVIEWER_GO", "/o/go")
	path := script(t, filepath.Join(r.dir, "path", "go"), "")
	got := goCandidates()
	if len(got) != 2 || got[0] != (candidate{"override", "/o/go"}) || got[1] != (candidate{"path", path}) {
		t.Errorf("candidates = %v", got)
	}
}

func TestGoScanDescribesCompilesOnceAndRuns(t *testing.T) {
	r, gobin := goRig(t)
	src := filepath.Join(r.dir, "home", "extractors", "go")
	must(t, r.tc.Scan([]discover.Module{module("example.com/a", "/a")}, true))
	if got := read(t, filepath.Join(r.dir, "describe-args")); got != "run "+filepath.Join(src, "describe.go")+" --describe "+gobin+" override\n" {
		t.Errorf("describe arguments = %s", got)
	}
	pwd := strings.TrimSpace(read(t, filepath.Join(r.dir, "describe-pwd")))
	if pwd == src || exists(pwd) {
		t.Errorf("describe must run in an empty folder it removes, ran in %s", pwd)
	}
	hasEnv(t, read(t, filepath.Join(r.dir, "describe-env")), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off", "GOFLAGS=\n")
	if got := strings.TrimSpace(read(t, filepath.Join(r.dir, "build-pwd"))); got != src {
		t.Errorf("the extractor compiles in %s", got)
	}
	hasEnv(t, read(t, filepath.Join(r.dir, "build-env")), "GOTOOLCHAIN=local", "GOFLAGS=-mod=vendor\n")
	if got := read(t, filepath.Join(r.dir, "run-path")); !strings.HasPrefix(got, filepath.Join(r.dir, "goroot", "bin")+string(os.PathListSeparator)) {
		t.Errorf("the extractor runs without the chosen go's bin folder first on the PATH: %s", got)
	}
	cache, err := os.UserCacheDir()
	must(t, err)
	dir := filepath.Join(cache, "depviewer", "go", "0.1.0-1.27.4-"+sourceHash(src))
	if !isRegular(filepath.Join(dir, exeName("extractor"))) || read(t, filepath.Join(dir, "done")) != "1.27.4" {
		t.Errorf("no compiled extractor with a done marker in %s", dir)
	}
	again := New("go", "Go", Resources{Home: filepath.Join(r.dir, "home")}, r.m, r.log)
	must(t, again.Scan([]discover.Module{module("example.com/a", "/a")}, true))
	if got := read(t, filepath.Join(r.dir, "builds")); got != "build\n" {
		t.Errorf("the extractor must compile once per source and Go version, builds: %q", got)
	}
}

// hasEnv checks that the output of env holds each variable, a value ending in \n matched whole.
func hasEnv(t *testing.T, env string, vars ...string) {
	t.Helper()
	for _, v := range vars {
		if !strings.Contains(env, "\n"+v) {
			t.Errorf("environment lacks %q", v)
		}
	}
}

func TestGoCompileThatFails(t *testing.T) {
	r, gobin := goRig(t)
	t.Setenv("BUILD_EXIT", "1")
	must(t, r.tc.Scan([]discover.Module{module("example.com/a", "/a"), module("example.com/b", "/b")}, true))
	if !strings.Contains(r.log.String(), "Go: compiling the extractor with "+gobin+" failed (exit 1)") ||
		!strings.Contains(r.log.String(), "Go: skipped example.com/b - the extractor could not be prepared (see above).") {
		t.Errorf("log =\n%s", r.log.String())
	}
	if got := read(t, filepath.Join(r.dir, "builds")); got != "build\n" {
		t.Errorf("a compile that failed must not be tried again for the next module, builds: %q", got)
	}
	if exists(filepath.Join(r.dir, "request.json")) {
		t.Error("an extractor that did not compile must not run")
	}
}

func TestDescribeGoThatFails(t *testing.T) {
	r, gobin := goRig(t)
	t.Setenv("DESCRIBE_EXIT", "1")
	if d := r.tc.describeGo(candidate{"override", gobin}, "override"); d != nil {
		t.Errorf("describe = %v", d)
	}
}

func TestGoBin(t *testing.T) {
	r, gobin := goRig(t)
	if got := goBin(candidate{"override", gobin}); got != filepath.Join(r.dir, "goroot", "bin") {
		t.Errorf("goBin = %s", got)
	}
	t.Setenv("ENV_EXIT", "1")
	if got := goBin(candidate{"override", gobin}); got != r.dir {
		t.Errorf("without go env GOROOT, goBin is the candidate's folder, got %s", got)
	}
}

func TestSourceHash(t *testing.T) {
	src := t.TempDir()
	write(t, filepath.Join(src, "extract.go"), "a")
	write(t, filepath.Join(src, "vendor", "modules.txt"), "v1")
	h := sourceHash(src)
	if len(h) != 12 {
		t.Errorf("hash %q", h)
	}
	write(t, filepath.Join(src, "vendor", "other", "x.go"), "ignored")
	if sourceHash(src) != h {
		t.Error("only the top-level files and vendor/modules.txt count")
	}
	write(t, filepath.Join(src, "vendor", "modules.txt"), "v2")
	if sourceHash(src) == h {
		t.Error("a change of the vendored modules must change the hash")
	}
	h = sourceHash(src)
	write(t, filepath.Join(src, "extract.go"), "b")
	if sourceHash(src) == h {
		t.Error("a change of the source must change the hash")
	}
}

func TestExeName(t *testing.T) {
	if exeName("extractor") != "extractor" && !windows {
		t.Error("no extension outside Windows")
	}
	onWindows(t)
	if got := exeName("extractor"); got != "extractor.exe" {
		t.Errorf("on Windows the extractor is %s", got)
	}
}

// Two first scans may compile the extractor at the same time, as parallel MCP tool calls do: both
// install it.
func TestGoCompilesInParallel(t *testing.T) {
	r, gobin := goRig(t)
	t.Setenv("BUILD_SLEEP", "0.3")
	src := filepath.Join(r.dir, "home", "extractors", "go")
	dir := filepath.Join(r.dir, "cache", "x")
	bin, marker := filepath.Join(dir, exeName("extractor")), filepath.Join(dir, "done")
	ok := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		tc := New("go", "Go", Resources{Home: filepath.Join(r.dir, "home")}, r.m, &bytes.Buffer{})
		go func() { ok <- tc.compileGo(candidate{"override", gobin}, src, dir, bin, marker, "1.27.4") }()
	}
	for i := 0; i < 2; i++ {
		if !<-ok {
			t.Error("one of two compiles at the same time failed")
		}
	}
	if names, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(names) != 0 {
		t.Errorf("temporary files left: %v", names)
	}
}
