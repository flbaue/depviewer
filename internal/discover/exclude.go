package discover

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Excludes is the set of exclude globs of a scan (spec FR-116). Each glob is
// relative to its own base folder: command-line globs to each scanned folder,
// globs from the architecture file to that file's folder.
type Excludes struct {
	entries []excludeEntry
}

type excludeEntry struct {
	re   *regexp.Regexp
	base string // absolute folder the glob is relative to
}

// NewExcludes builds the excludes for a scan. cliGlobs are relative to each of
// the inputs; archGlobs are relative to archDir (the architecture file's folder,
// "" when there is no architecture file).
func NewExcludes(inputs []string, cliGlobs, archGlobs []string, archDir string) (*Excludes, error) {
	e := &Excludes{}
	if err := e.add(inputs, cliGlobs); err != nil {
		return nil, err
	}
	if archDir != "" {
		if err := e.add([]string{archDir}, archGlobs); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// add compiles each glob once and applies it below each of the base folders.
func (e *Excludes) add(bases, globs []string) error {
	res := make([]*regexp.Regexp, 0, len(globs))
	for _, glob := range globs {
		re, err := compileGlob(glob)
		if err != nil {
			return err
		}
		res = append(res, re)
	}
	for _, base := range bases {
		abs, err := filepath.Abs(base)
		if err != nil {
			abs = filepath.Clean(base)
		}
		for _, re := range res {
			e.entries = append(e.entries, excludeEntry{re: re, base: abs})
		}
	}
	return nil
}

// empty tells whether there is no glob at all. A nil Excludes is empty.
func (e *Excludes) empty() bool { return e == nil || len(e.entries) == 0 }

// match tells whether the absolute path is excluded by any glob: the path itself
// or any folder above it matches (a matched folder is skipped whole, spec FR-116).
// The walk checks its start with match and everything below with matchOne, since it
// does not descend into an excluded folder. A nil Excludes matches nothing.
func (e *Excludes) match(absPath string) bool {
	if e == nil {
		return false
	}
	for p := absPath; ; p = filepath.Dir(p) {
		if e.matchOne(p) {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}

// matchOne tells whether the absolute path itself matches any glob. A glob never
// matches its own base folder, so "*" or ".*" do not exclude the scanned folder.
func (e *Excludes) matchOne(absPath string) bool {
	if e == nil {
		return false
	}
	for _, entry := range e.entries {
		rel, err := filepath.Rel(entry.base, absPath)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue // the base folder itself, or a path not below it
		}
		if entry.re.MatchString(filepath.ToSlash(rel)) {
			return true
		}
	}
	return false
}
