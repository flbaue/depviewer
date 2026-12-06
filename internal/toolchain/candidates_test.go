package toolchain

import (
	"fmt"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
