package discover

import (
	"errors"
	"regexp"
	"strings"
)

// compileGlob compiles a glob into a regex. A glob matches /-separated paths:
// * within one folder or file name, ** across folders (spec FR-116).
//
// ** as a full segment matches zero or more segments: "test/**" matches "test"
// and everything below it, "**/foo" matches "foo" at any depth, "a/**/b" matches
// "a/b", "a/x/b", "a/x/y/b".
func compileGlob(glob string) (*regexp.Regexp, error) {
	if glob == "" {
		return nil, errors.New("empty glob")
	}
	segments := strings.Split(glob, "/")
	for _, s := range segments {
		if s == "" {
			return nil, errors.New("empty segment in glob " + glob)
		}
	}
	var b strings.Builder
	b.WriteString("^")
	needSlash := false
	for i, seg := range segments {
		first := i == 0
		last := i == len(segments)-1
		if seg == "**" {
			switch {
			case first && last:
				b.WriteString(".*")
			case first:
				b.WriteString("(?:.*/)?")
				needSlash = false
			case last:
				b.WriteString("(?:/.*)?")
				needSlash = false
			default:
				b.WriteString("/(?:.*/)?")
				needSlash = false
			}
			continue
		}
		if needSlash && !first {
			b.WriteString("/")
		}
		for _, c := range seg {
			if c == '*' {
				b.WriteString("[^/]*")
			} else {
				b.WriteString(regexp.QuoteMeta(string(c)))
			}
		}
		needSlash = true
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// globber is a compiled set of globs matched against /-separated relative paths.
type globber struct {
	res []*regexp.Regexp
}

// newGlobber compiles every glob; an invalid glob is returned as an error.
func newGlobber(globs []string) (*globber, error) {
	g := &globber{}
	for _, glob := range globs {
		re, err := compileGlob(glob)
		if err != nil {
			return nil, err
		}
		g.res = append(g.res, re)
	}
	return g, nil
}

// match tells whether any glob matches the /-separated relative path.
func (g *globber) match(path string) bool {
	for _, re := range g.res {
		if re.MatchString(path) {
			return true
		}
	}
	return false
}
