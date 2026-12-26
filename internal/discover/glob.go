package discover

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
)

// CheckGlob tells why a glob cannot be used, nil if it can (spec FR-116).
func CheckGlob(glob string) error {
	_, err := compileGlob(glob)
	return err
}

// normalGlob is the glob in its plain form: / as the separator, without a leading ./ or a
// trailing /. An absolute glob, an empty segment and a . or .. segment are errors.
func normalGlob(glob string) (string, error) {
	g := filepath.ToSlash(glob)
	if strings.HasPrefix(g, "/") || filepath.IsAbs(glob) {
		return "", errors.New("glob " + glob + " is absolute: write it relative to the scanned folder")
	}
	for strings.HasPrefix(g, "./") {
		g = g[2:]
	}
	g = strings.TrimSuffix(g, "/")
	if g == "" {
		return "", errors.New("empty glob")
	}
	for _, s := range strings.Split(g, "/") {
		switch s {
		case "":
			return "", errors.New("empty segment in glob " + glob)
		case ".", "..":
			return "", errors.New("glob " + glob + " has a " + s + " segment")
		}
	}
	return g, nil
}

// compileGlob compiles a glob into a regex. A glob matches /-separated paths:
// * within one folder or file name, ** across folders (spec FR-116).
//
// ** as a full segment matches zero or more segments: "test/**" matches "test"
// and everything below it, "**/foo" matches "foo" at any depth, "a/**/b" matches
// "a/b", "a/x/b", "a/x/y/b". Consecutive ** segments match like one.
func compileGlob(glob string) (*regexp.Regexp, error) {
	g, err := normalGlob(glob)
	if err != nil {
		return nil, err
	}
	var segments []string
	for _, s := range strings.Split(g, "/") {
		if s == "**" && len(segments) > 0 && segments[len(segments)-1] == "**" {
			continue
		}
		segments = append(segments, s)
	}
	var b strings.Builder
	b.WriteString("(?s)^") // . matches also a line break, which a name can have
	for i, seg := range segments {
		afterLiteral := i > 0 && segments[i-1] != "**"
		b.WriteString(segmentRegex(seg, i == 0, i == len(segments)-1, afterLiteral))
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// segmentRegex is the regex of one segment. A ** writes the / it needs, a name segment
// writes a / before it when it follows another name segment.
func segmentRegex(seg string, first, last, afterLiteral bool) string {
	if seg == "**" {
		switch {
		case first && last:
			return ".*"
		case first:
			return "(?:.*/)?"
		case last:
			return "(?:/.*)?"
		default:
			return "/(?:.*/)?"
		}
	}
	var b strings.Builder
	if afterLiteral {
		b.WriteString("/")
	}
	for _, c := range seg {
		if c == '*' {
			b.WriteString("[^/]*")
		} else {
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}
