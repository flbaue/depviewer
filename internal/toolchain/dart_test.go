package toolchain

import (
	"github.com/flbaue/depviewer/internal/discover"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	// Without --trust-project the project's Flutter SDK is no candidate (FR-105).
	sameCandidates(t, r.tc.dartCandidates(&discover.Module{Dir: filepath.Join(r.dir, "p", "sub")}), []candidate{{"override", "/o/dart"}, {"path", path}})
	if got := r.log.String(); got != "" {
		t.Errorf("with an override: log = %q", got)
	}
	t.Setenv("DEPVIEWER_DART", "")
	sameCandidates(t, r.tc.dartCandidates(&discover.Module{Dir: filepath.Join(r.dir, "p", "sub")}), []candidate{{"path", path}})
	if got := r.log.String(); got != "Dart: Dart SDK (project: "+fvm+") runs only with --trust-project, trying the next one\n" {
		t.Errorf("log = %q", got)
	}
	t.Setenv("DEPVIEWER_DART", "/o/dart")
	r.tc.Trusted = true
	sameCandidates(t, r.tc.dartCandidates(&discover.Module{Dir: filepath.Join(r.dir, "p", "sub")}), []candidate{{"override", "/o/dart"}, {"project", fvm}, {"path", path}})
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

// The Dart extractor prints its notes before it analyses, so a run that fails afterwards still
// records the modules it was sent (the core then gives the pub get hint no second time). A module
// whose files a run leaves out is not recorded.
func TestDartSentAlsoWhenTheRunFails(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	dart := fake(t, r.dir, "dart")
	t.Setenv("DEPVIEWER_DART", dart)
	t.Setenv("RUN_EXIT", "3")
	write(t, filepath.Join(r.dir, "describe.json"), `{"name": "dx", "version": "1", "contract": 1, "toolchain": {"tool": "dart", "version": "3.11.0", "source": "override", "path": "`+dart+`", "supported": true}}`)
	write(t, filepath.Join(r.dir, "fragment.json"), `{"contract": 1}`)
	write(t, filepath.Join(r.dir, "home", "extractors", "dart", ".dart_tool", "package_config.json"), "{}")
	app := module("app", "/a", discover.File{Path: "lib/a.dart"})
	tests := module("tests", "/t", discover.File{Path: "test/t_test.dart", Test: true})
	must(t, r.tc.Scan([]discover.Module{app, tests}, false))
	if !strings.Contains(r.log.String(), "extractor failed for app, tests (exit code 3)") {
		t.Errorf("log = %s", r.log.String())
	}
	if len(r.tc.Sent) != 1 || r.tc.Sent[0] != "/a" {
		t.Errorf("sent = %v", r.tc.Sent)
	}
}

func TestNothingSentWhenTheExtractorCannotStart(t *testing.T) {
	r := newRig(t, "dart", "Dart")
	ms := []*discover.Module{{Name: "app", Dir: "/a"}}
	run := &run{modules: ms, choices: []*choice{{command: []string{filepath.Join(r.dir, "missing")}}}, sent: []string{"/a"}}
	if frag, _ := r.tc.fragment(run, filepath.Join(r.dir, "req.json")); frag != nil || len(r.tc.Sent) != 0 {
		t.Errorf("fragment %v, sent %v", frag, r.tc.Sent)
	}
}
