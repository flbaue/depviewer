// depviewer extractor for Go (spec/wiki/functional-requirements/FR-147-use-the-project-s-toolchain-on-every-scan.md):
// loading a workspace without changing it.

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// goWork is what go work edit -json prints.
type goWork struct {
	Go, Toolchain string
	Use           []struct{ DiskPath string }
	Replace       []struct{ Old, New goWorkModule }
}

type goWorkModule struct{ Path, Version string }

// loadEnv is the environment of a load. In workspace mode go adds missing checksums to go.work.sum beside
// the go.work even with -mod=readonly, so the load uses a copy of both in a temporary folder. A vendored
// workspace is loaded as it is: go finds vendor/ beside its go.work and needs no checksum.
func (e *extractor) loadEnv(m *module) ([]string, error) {
	env := e.env(m)
	if m.goWork == "" || m.vendored() {
		return env, nil
	}
	if e.workCopy[m.goWork] == "" {
		work, err := e.copyWork(m, env)
		if err != nil {
			return nil, err
		}
		e.workCopy[m.goWork] = work
	}
	return append(env, "GOWORK="+e.workCopy[m.goWork]), nil
}

// copyWork copies the module's go.work and go.work.sum to a folder of their own, with absolute paths. The
// go that loads the module reads the file, so that it knows every directive in it.
func (e *extractor) copyWork(m *module, env []string) (string, error) {
	cmd := exec.Command("go", "work", "edit", "-json", m.goWork)
	cmd.Dir, cmd.Env = m.root, env
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && len(ee.Stderr) > 0 {
			err = errors.New(string(ee.Stderr))
		}
		return "", err
	}
	var w goWork
	if err := json.Unmarshal(out, &w); err != nil {
		return "", err
	}
	if e.tmp == "" {
		if e.tmp, err = os.MkdirTemp("", "depviewer-go-work"); err != nil {
			return "", err
		}
	}
	dir, err := os.MkdirTemp(e.tmp, "")
	if err != nil {
		return "", err
	}
	if sum, err := os.ReadFile(m.goWork + ".sum"); err == nil {
		if err := os.WriteFile(filepath.Join(dir, "go.work.sum"), sum, 0o600); err != nil {
			return "", err
		}
	}
	work := filepath.Join(dir, "go.work")
	return work, os.WriteFile(work, []byte(w.text(filepath.Dir(m.goWork))), 0o600)
}

// text writes the go.work with the folders it names relative to dir as absolute paths.
func (w *goWork) text(dir string) string {
	abs := func(p string) string {
		if p = filepath.FromSlash(p); !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		return strconv.Quote(p)
	}
	var sb strings.Builder
	line := func(format string, a ...any) { _, _ = fmt.Fprintf(&sb, format+"\n", a...) }
	if w.Go != "" {
		line("go %s", w.Go)
	}
	if w.Toolchain != "" {
		line("toolchain %s", w.Toolchain)
	}
	for _, u := range w.Use {
		line("use %s", abs(u.DiskPath))
	}
	for _, r := range w.Replace {
		to := strconv.Quote(r.New.Path) + " " + r.New.Version
		if r.New.Version == "" { // a folder
			to = abs(r.New.Path)
		}
		line("replace %s %s => %s", strconv.Quote(r.Old.Path), r.Old.Version, to)
	}
	return sb.String()
}

// inWork names the project's go.work in go's message instead of the copy.
func (e *extractor) inWork(work string, err error) error {
	if c := e.workCopy[work]; c != "" {
		return errors.New(strings.ReplaceAll(err.Error(), c, work))
	}
	return err
}

// dropWorkCopies removes the copies after the last load.
func (e *extractor) dropWorkCopies() {
	if e.tmp != "" {
		_ = os.RemoveAll(e.tmp)
	}
}
