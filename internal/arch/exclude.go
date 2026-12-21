package arch

import (
	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// Excludes returns the top-level "exclude" list of globs (spec FR-116), nil when absent.
// Load has checked it.
func (a *Architecture) Excludes() []string {
	l, _ := excludeList("", a.Root)
	return l
}

// ReadExcludes reads only the "exclude" list of an architecture file (spec FR-116), for the
// commands that need nothing else of it: the rest of the file is not validated.
func ReadExcludes(file string) ([]string, error) {
	_, root, err := read(file)
	if err != nil {
		return nil, err
	}
	obj, ok := root.(*jsonv.Object)
	if !ok {
		return nil, &Invalid{file + ": expected a JSON object"}
	}
	return excludeList(file, obj)
}

// excludeList is the "exclude" list of the file's root object: an array of globs, each one
// a glob a scan can use. nil when there is none.
func excludeList(file string, obj *jsonv.Object) ([]string, error) {
	if !obj.Has("exclude") {
		return nil, nil
	}
	l, ok := obj.Get("exclude").([]any)
	if !ok {
		return nil, &Invalid{file + `: "exclude" must be an array of globs`}
	}
	out := make([]string, 0, len(l))
	for _, v := range l {
		s, ok := v.(string)
		if !ok {
			return nil, &Invalid{file + `: "exclude" must be an array of globs, found ` + Show(v)}
		}
		if err := discover.CheckGlob(s); err != nil {
			return nil, &Invalid{file + `: "exclude": ` + err.Error()}
		}
		out = append(out, s)
	}
	return out, nil
}
