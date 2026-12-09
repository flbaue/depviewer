package toolchain

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// goCandidates: DEPVIEWER_GO, then the go on the PATH. There is no pinned download of Go (FR-053).
func goCandidates() []candidate {
	var list []candidate
	if o := os.Getenv("DEPVIEWER_GO"); o != "" {
		list = append(list, candidate{"override", o})
	}
	if g := onPath("go"); g != "" {
		list = append(list, candidate{"path", g})
	}
	return list
}

// hostGoEnv is the environment of a go command the core runs itself: on the host platform, whatever
// GOOS/GOARCH the user set for the analysis, with no toolchain switch, workspace or download.
func hostGoEnv(extra ...string) []string {
	return append(append(os.Environ(), "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=off",
		"GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH), extra...)
}

// describeGo runs the extractor's describe.go with the candidate go, standard library only, so an
// unsupported go is reported without compiling the extractor (BB-017). It runs in an empty folder,
// outside the extractor's module, whose go line an older go would refuse before describe.go could
// say which version it is.
func (t *Toolchain) describeGo(c candidate, source string) any {
	dir, err := os.MkdirTemp("", "depviewer-go-describe")
	if err != nil {
		t.why = err.Error()
		return nil
	}
	defer func() { _ = os.RemoveAll(dir) }()
	cmd := command(c.location, "run", filepath.Join(t.goSource(), "describe.go"), "--describe", c.location, source)
	cmd.Dir = dir
	cmd.Env = hostGoEnv("GOFLAGS=")
	out, errOut, code, err := captureCmd(cmd)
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

// goSource is the extractor's folder: extractors/go in a clone, build/_go-extractor in the files a
// release build unpacks, where it sits as a copy because go:embed takes no other module.
func (t *Toolchain) goSource() string {
	if src := t.home("extractors", "go"); exists(src) {
		return src
	}
	return t.home("build", "_go-extractor")
}

// goExtractor compiles the extractor with the chosen go, once per extractor source and Go version
// into the user cache, behind a done marker, for the host platform, with GOTOOLCHAIN=local
// GOWORK=off GOFLAGS=-mod=vendor and GOPROXY=off (FR-053, BB-017). It returns the command that runs
// it and sets t.nextEnv, the chosen go's bin folder first on the PATH, because go/packages runs the
// go it finds there.
func (t *Toolchain) goExtractor(c candidate, extractorVersion, version string) []string {
	version = strings.TrimPrefix(version, "go")
	src := t.goSource()
	cache, err := os.UserCacheDir()
	if err != nil || version == "" {
		t.printf("%s: no user cache for the compiled extractor (%v)\n", t.Label, err)
		return nil
	}
	// the source hash keeps a clone from running an extractor compiled from older source
	dir := filepath.Join(cache, "depviewer", "go", extractorVersion+"-"+version+"-"+sourceHash(src))
	bin, marker := filepath.Join(dir, exeName("extractor")), filepath.Join(dir, "done")
	if !exists(bin) || !exists(marker) {
		if !t.compileGo(c, src, dir, bin, marker, version) {
			return nil
		}
	}
	t.nextEnv = []string{"PATH=" + goBin(c) + string(os.PathListSeparator) + os.Getenv("PATH")}
	return []string{bin}
}

func (t *Toolchain) compileGo(c candidate, src, dir, bin, marker, version string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.printf("%s: cannot create %s: %v\n", t.Label, dir, err)
		return false
	}
	f, err := os.CreateTemp(dir, "extractor-*.tmp") // a name of its own: two first scans may compile at once
	if err != nil {
		t.printf("%s: cannot create %s: %v\n", t.Label, dir, err)
		return false
	}
	tmp := f.Name()
	_ = f.Close()
	defer func() { _ = os.Remove(tmp) }() // left only when another scan installed its extractor first
	cmd := command(c.location, "build", "-o", tmp, ".")
	cmd.Dir = src
	cmd.Env = hostGoEnv("GOFLAGS=-mod=vendor")
	cmd.Stderr = t.log
	code, err := exitCode(cmd.Run())
	if err != nil || code != 0 {
		t.printf("%s: compiling the extractor with %s failed (exit %d)\n", t.Label, c.location, code)
		return false
	}
	if err := os.Rename(tmp, bin); err != nil && !exists(bin) {
		t.printf("%s: cannot install the compiled extractor: %v\n", t.Label, err)
		return false
	}
	if err := os.WriteFile(marker, []byte(version), 0o644); err != nil {
		t.printf("%s: cannot write the done marker: %v\n", t.Label, err)
		return false
	}
	return true
}

// exeName is the name of a program on this platform: Windows runs only names with an extension.
func exeName(name string) string {
	if windows {
		return name + ".exe"
	}
	return name
}

// goBin is the bin folder of the chosen go's GOROOT, so that go/packages runs that go even when the
// candidate is a wrapper such as ~/go/bin/go1.26 in a folder without a go; else the candidate's folder.
func goBin(c candidate) string {
	cmd := command(c.location, "env", "GOROOT")
	cmd.Env = hostGoEnv()
	out, _, code, err := captureCmd(cmd)
	if root := strings.TrimSpace(string(out)); err == nil && code == 0 && root != "" {
		return filepath.Join(root, "bin")
	}
	return filepath.Dir(c.location)
}

// sourceHash is a short hash of the extractor's own files: the top-level files of its folder, which
// include go.mod, go.sum and the sources; vendor/modules.txt stands for the vendored code.
func sourceHash(src string) string {
	h := sha256.New()
	names, _ := filepath.Glob(filepath.Join(src, "*"))
	names = append(names, filepath.Join(src, "vendor", "modules.txt"))
	sort.Strings(names)
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			continue // a folder
		}
		_, _ = h.Write([]byte(filepath.Base(n) + "\x00"))
		_, _ = h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}
