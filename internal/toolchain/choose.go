package toolchain

import (
	"fmt"
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// candidate is a place to look for a toolchain: where it came from and the folder or executable.
type candidate struct{ source, location string }

func (c candidate) key() string { return c.source + " " + c.location }

// choose returns the first candidate whose version the extractor supports, or nil: the module is skipped.
func (t *Toolchain) choose(m *discover.Module) (*choice, error) {
	if t.incompat {
		return nil, nil
	}
	cands, err := t.candidates(m)
	if err != nil {
		return nil, err
	}
	for _, c := range cands {
		ch, done, err := t.try(c)
		if done || err != nil {
			return ch, err
		}
	}
	if t.Required && t.unprepared {
		return nil, &Failed{fmt.Sprintf("%s: the extractor could not be prepared for %s (see above); no model written", t.Label, m.Name)}
	}
	if t.Required {
		return nil, &Failed{fmt.Sprintf("%s: no supported %s found for %s (%s); no model written", t.Label, t.toolName(), m.Name, t.hint())}
	}
	why := fmt.Sprintf("no supported %s found (%s)", t.toolName(), t.hint())
	if t.unprepared {
		why = "the extractor could not be prepared (see above)"
	}
	t.printf("%s: skipped %s - %s.\n", t.Label, m.Name, why)
	return nil, nil
}

// try describes one candidate. done means the search is over: with a choice, or without one when
// the extractor speaks another contract.
func (t *Toolchain) try(c candidate) (ch *choice, done bool, err error) {
	if known := t.described[c.key()]; known != nil {
		return known, true, nil
	}
	if t.passOver(c) {
		return nil, false, nil
	}
	d, tc := t.describeToolchain(c)
	if tc != nil && !isContract(d.Get("contract")) {
		return nil, true, t.incompatible(d)
	}
	if tc != nil && tc.Get("supported") == true {
		command := t.extractorCommand(c, d, tc)
		if command == nil { // reported by extractorCommand, once: the next module does not try it again
			t.reported[c.key()] = true
			t.unprepared = true
			return nil, false, nil
		}
		ch = newChoice(d, command)
		ch.env, t.nextEnv = t.nextEnv, nil
		t.described[c.key()] = ch
		return ch, true, nil
	}
	t.reportUnsupported(c, tc)
	return nil, false, nil
}

// passOver tells whether a candidate is not tried: it was reported as unsupported, or it is the
// pinned TypeScript and cannot be installed.
func (t *Toolchain) passOver(c candidate) bool {
	return t.reported[c.key()] || (c.source == "pinned" && t.Language == "typescript" && !t.pinnedTypeScript())
}

// describeToolchain is the candidate's --describe output and its toolchain object, nil if absent.
func (t *Toolchain) describeToolchain(c candidate) (d, tc *jsonv.Object) {
	d, _ = t.describe(c).(*jsonv.Object)
	if d != nil {
		tc, _ = d.Get("toolchain").(*jsonv.Object)
	}
	return d, tc
}

func isContract(v any) bool { return jsonv.IsNumber(v) && jsonv.Int(v) == Contract }

func contractText(v any) string {
	if v == nil {
		return "(none)"
	}
	return jsonv.Write(v)
}

// incompatible: the extractor itself does not fit, whatever the toolchain, so the language is skipped.
func (t *Toolchain) incompatible(d *jsonv.Object) error {
	t.printf("%s: extractor %s %s speaks contract %s, this depviewer speaks contract %d; skipped\n",
		t.Label, jsonv.Show(d.Get("name")), jsonv.Show(d.Get("version")), contractText(d.Get("contract")), Contract)
	t.incompat = true
	if t.Required {
		return &Failed{t.Label + ": the extractor speaks another contract; no model written"}
	}
	return nil
}

func (t *Toolchain) reportUnsupported(c candidate, tc *jsonv.Object) {
	if t.reported[c.key()] {
		return
	}
	t.reported[c.key()] = true
	where := c.source + ": " + c.location
	switch {
	case tc == nil:
		why := ""
		if t.why != "" {
			why = ": " + truncate(t.why, 160)
		}
		t.printf("%s: %s (%s) could not be run%s, trying the next one\n", t.Label, t.toolName(), where, why)
	case tc.Get("version") == nil:
		t.printf("%s: %s (%s): %s, trying the next one\n", t.Label, t.toolName(), where, jsonv.Show(tc.Get("problem")))
	default:
		t.printf("%s: %s %s (%s) is not supported (needs %s), trying the next one\n",
			t.Label, t.toolName(), jsonv.Show(tc.Get("version")), where, jsonv.Show(tc.Get("range")))
	}
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

// candidates are where to look, in this order: override, the project's own, the PATH, the pinned copy.
func (t *Toolchain) candidates(m *discover.Module) ([]candidate, error) {
	switch t.Language {
	case "jvm":
		return jvmCandidates(), nil
	case "typescript":
		return t.tsCandidates(m)
	case "go":
		return goCandidates(), nil
	}
	return t.dartCandidates(m), nil
}

// project adds the project's own toolchain at path to list, if the project is trusted. Otherwise it
// says once that it is not used: it would run code from the project folder (FR-105). With an
// override, which comes first, it says nothing.
func (t *Toolchain) project(list []candidate, path string) []candidate {
	if t.Trusted {
		return append(list, candidate{"project", path})
	}
	if len(list) == 0 && !t.reported["untrusted:"+path] {
		t.reported["untrusted:"+path] = true
		_, _ = fmt.Fprintf(t.log, "%s: %s (project: %s) runs only with --trust-project, trying the next one\n", t.Label, t.toolName(), path)
	}
	return list
}

// jvmCandidates: DEPVIEWER_JAVA, the java on the PATH, then $JAVA_HOME/bin/java. A JDK reached both
// ways is tried once. A Go binary has no JDK of its own to fall back to.
func jvmCandidates() []candidate {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_JAVA"); o != "" {
		list = append(list, candidate{"override", o})
	}
	java := onPath("java")
	if java != "" {
		list = append(list, candidate{"path", java})
	}
	if h := os.Getenv("JAVA_HOME"); h != "" {
		home := filepath.Join(h, "bin", "java")
		if p := program(home); p != "" {
			home = p // java.exe on Windows
		}
		if java == "" || !sameFile(java, home) {
			list = append(list, candidate{"path", home})
		}
	}
	return list
}

func sameFile(a, b string) bool {
	ra, err1 := realPath(a)
	rb, err2 := realPath(b)
	return err1 == nil && err2 == nil && ra == rb
}

func (t *Toolchain) tsCandidates(m *discover.Module) ([]candidate, error) {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_TYPESCRIPT"); o != "" {
		abs, _ := filepath.Abs(o)
		list = append(list, candidate{"override", abs})
	}
	if ts := projectTypeScript(m.Dir); ts != "" { // as Node resolves `typescript` from the module
		list = t.project(list, ts)
	}
	if tsc := onPath("tsc"); tsc != "" {
		real, err := realPath(tsc)
		if err != nil {
			return nil, err
		}
		if pkg := tscPackage(real); pkg != "" {
			list = append(list, candidate{"path", pkg})
		}
	}
	return append(list, candidate{"pinned", t.home("extractors", "typescript", "node_modules", "typescript")}), nil // npm ci when reached
}

// tscPackage is the TypeScript package of a tsc: <package>/bin/tsc, or on Windows npm's tsc.cmd
// next to node_modules/typescript. "" if there is none.
func tscPackage(tsc string) string {
	pkg := filepath.Dir(filepath.Dir(tsc))
	if !isRegular(filepath.Join(pkg, "package.json")) && windows {
		pkg = filepath.Join(filepath.Dir(tsc), "node_modules", "typescript")
	}
	if isRegular(filepath.Join(pkg, "package.json")) {
		return pkg
	}
	return ""
}

func projectTypeScript(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		ts := filepath.Join(d, "node_modules", "typescript")
		if isRegular(filepath.Join(ts, "package.json")) {
			return ts
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// dartCandidates: DEPVIEWER_DART, the project's Flutter SDK, the dart on the PATH. There is no
// pinned Dart SDK: it is too large to download on demand.
func (t *Toolchain) dartCandidates(m *discover.Module) []candidate {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_DART"); o != "" {
		list = append(list, candidate{"override", o})
	}
	if p := projectDart(m.Dir); p != "" {
		list = t.project(list, p)
	}
	if d := onPath("dart"); d != "" {
		list = append(list, candidate{"path", d})
	}
	return list
}

func isRegular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// windows is a variable so that the tests cover Windows on any system.
var windows = runtime.GOOS == "windows"

// isExecutable tells whether path is a file that runs: on Windows any file, as its extension decides.
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && (windows || info.Mode().Perm()&0o111 != 0)
}

// program is the executable at path, "" if there is none. On Windows it is path with one of the
// extensions of PATHEXT, such as java.exe or npm.cmd.
func program(path string) string {
	if !windows {
		if isExecutable(path) {
			return path
		}
		return ""
	}
	for _, ext := range strings.Split(Env("PATHEXT", ".com;.exe;.bat;.cmd"), ";") {
		if ext == "" {
			continue
		}
		if p := path + strings.ToLower(ext); isExecutable(p) {
			return p
		}
	}
	return ""
}

// onPath returns the first executable of that name on the PATH, or "". A relative entry counts
// from the working folder, and the result is absolute, also for a command with its own folder (FR-072).
func onPath(name string) string {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		if p := program(filepath.Join(dir, name)); p != "" {
			return absolute(p)
		}
	}
	return ""
}

// describe returns the extractor's --describe output for a candidate, or nil if it could not run;
// then t.why says why.
func (t *Toolchain) describe(c candidate) any {
	t.why = ""
	var cmd []string
	switch t.Language {
	case "jvm":
		cmd = []string{c.location, "-cp", t.jvm, "depviewer.JvmExtractor", "--describe"}
	case "typescript":
		cmd = []string{t.node, t.home("extractors", "typescript", "extract.mjs"), "--describe", c.location}
	case "go":
		return t.describeGo(c, c.source)
	default:
		// describe.dart imports nothing, so an SDK too old for the analyzer can still say which version it is.
		if !works(c.location, "--version") {
			return nil
		}
		cmd = []string{c.location, "--packages=" + t.home("extractors", "dart", "describe_packages.json"), t.home("extractors", "dart", "bin", "describe.dart")}
	}
	out, errOut, code, err := capture(append(cmd, c.source))
	if err != nil {
		t.why = err.Error()
		return nil
	}
	if code != 0 {
		t.why = firstReason(errOut)
		return nil
	}
	v, err := jsonv.Parse(string(out))
	if err != nil {
		t.why = err.Error()
		return nil
	}
	return v
}

// firstReason is why a describe failed, e.g. a JDK too old for the classes: the line that names
// UnsupportedClassVersionError, else the first line that is not JVM chatter.
func firstReason(stderr []byte) string {
	var lines []string
	for _, l := range strings.FieldsFunc(string(stderr), func(r rune) bool { return r == '\n' || r == '\r' }) {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "Picked up ") {
			lines = append(lines, l)
		}
	}
	for _, l := range lines {
		if strings.Contains(l, "UnsupportedClassVersionError") {
			return l
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}
