// depviewer extractor for Go (spec/wiki/functional-requirements/FR-053-analyse-go.md and its children):
// why there are errors (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md).

package main

import (
	"regexp"
	"sort"
	"strings"
)

// fcause is a cause as the fragment names it (CC-002); the core has the texts.
type fcause struct {
	Code   string   `json:"code"`
	Module string   `json:"module"`
	Names  []string `json:"names,omitempty"`
}

// importError finds the package of an import that failed, as the type checker or go list says it.
var importError = regexp.MustCompile(`^could not import (\S+)|(?:provides|providing) package ([^\s;:]+)`)

// causeOf sorts an error that counts, which is in file: to a package that a download brings, or to the
// others. Other errors than imports follow from such a package when their file imports one.
func (m *module) causeOf(msg, file string) {
	g := importError.FindStringSubmatch(msg)
	switch {
	case g != nil && m.downloadable(g[1]+g[2]):
		m.miss(g[1] + g[2])
		m.missingIn[file] = true
	case g != nil:
		m.others = true
	default:
		m.otherIn[file] = true
	}
}

// hasOthers tells whether the module has an error that no missing package explains.
func (m *module) hasOthers() bool {
	for f := range m.otherIn {
		if f == "" || !m.missingIn[f] {
			return true
		}
	}
	return m.others
}

// downloadable tells whether an import path is neither of the module, unless a module it requires has
// it, nor of the standard library, such as fmt.
func (m *module) downloadable(p string) bool {
	own := within(p, m.name)
	for _, r := range m.requires {
		own = own && !within(p, r)
	}
	return !own && strings.Contains(strings.Split(p, "/")[0], ".")
}

func (m *module) miss(p string) {
	if !contains(m.missing, p) {
		m.missing = append(m.missing, p)
	}
}

// causes names why the modules have errors; one without errors has no cause.
func (e *extractor) causes() []fcause {
	out := []fcause{}
	for _, m := range append(e.modules[:len(e.modules):len(e.modules)], e.unloaded...) {
		if m.errors == 0 {
			continue
		}
		if m.unloaded != "" {
			out = append(out, fcause{Code: m.unloaded, Module: m.name})
			continue
		}
		if len(m.missing) > 0 {
			sort.Strings(m.missing)
			out = append(out, fcause{"go-module-missing", m.name, m.missing})
		}
		if m.hasOthers() {
			out = append(out, fcause{Code: "other-errors", Module: m.name})
		}
	}
	return out
}
