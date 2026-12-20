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
	for _, in := range inputs {
		abs, err := filepath.Abs(in)
		if err != nil {
			abs = filepath.Clean(in)
		}
		g, err := newGlobber(cliGlobs)
		if err != nil {
			return nil, err
		}
		for _, re := range g.res {
			e.entries = append(e.entries, excludeEntry{re: re, base: abs})
		}
	}
	if len(archGlobs) > 0 && archDir != "" {
		abs, err := filepath.Abs(archDir)
		if err != nil {
			abs = filepath.Clean(archDir)
		}
		g, err := newGlobber(archGlobs)
		if err != nil {
			return nil, err
		}
		for _, re := range g.res {
			e.entries = append(e.entries, excludeEntry{re: re, base: abs})
		}
	}
	return e, nil
}

// match tells whether the absolute path is excluded by any glob: the path itself
// or any folder above it matches (a matched folder is skipped whole, spec FR-116).
// A nil Excludes matches nothing.
func (e *Excludes) match(absPath string) bool {
	if e == nil {
		return false
	}
	for p := absPath; ; p = filepath.Dir(p) {
		if e.matchOne(p) {
			return true
		}
		parent := filepath.Dir(p)
		if parent == p {
			return false
		}
	}
}

// matchOne tells whether the absolute path itself matches any glob.
func (e *Excludes) matchOne(absPath string) bool {
	for _, entry := range e.entries {
		rel, err := filepath.Rel(entry.base, absPath)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue // the path is not below this glob's base folder
		}
		if entry.re.MatchString(filepath.ToSlash(rel)) {
			return true
		}
	}
	return false
}
