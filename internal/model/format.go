package model

import (
	"regexp"
	"slices"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// Format is the format of the models this depviewer writes and the highest one it reads. It rises when an
// earlier reader would misread a model, not when an optional field joins
// (spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md).
const Format = 1

// TypeKinds are the node kinds of types.
var TypeKinds = map[string]bool{
	"class": true, "interface": true, "enum": true, "record": true, "annotation": true,
	"object": true, "typealias": true, "namespace": true, "mixin": true, "extension": true,
}

// Key is the persisted view key of an element, "" for a member, which has none
// (spec/wiki/domain-terms/DT-012-persisted-view-key.md). q is the qualified name, else the name.
func Key(kind, module, name, q, path string) string {
	switch kind {
	case "module":
		return "R:" + name
	case "package":
		return "P:" + module + ":" + q
	case "file":
		return "F:" + module + ":" + path
	case "ext-root":
		return "X"
	case "ext-package":
		return "XP:" + q
	case "ext-type":
		return "XT:" + q
	}
	if TypeKinds[kind] {
		return "T:" + module + ":" + q
	}
	return ""
}

var tsFileExt = regexp.MustCompile(`\A[^\n\r\x{85}\x{2028}\x{2029}]*\.[cm]?[jt]sx?\z`)

// LanguageOf is the language of a source file by its name, as the provenance names it; "" if unknown.
func LanguageOf(path string) string {
	switch {
	case strings.HasSuffix(path, ".java"):
		return "java"
	case strings.HasSuffix(path, ".kt"):
		return "kotlin"
	case strings.HasSuffix(path, ".dart"):
		return "dart"
	case strings.HasSuffix(path, ".go"):
		return "go"
	case tsFileExt.MatchString(path):
		return "typescript"
	}
	return ""
}

// AddSkipped records a module that was not scanned, with the causes (FR-148). The reason names no local path: models are shared.
func (m *Model) AddSkipped(module, language, reason string, causes ...any) {
	s := jsonv.NewObject().Set("module", module).Set("language", language).Set("reason", reason)
	if len(causes) > 0 {
		s.Set("causes", causes)
	}
	m.Skipped = append(m.Skipped, s)
}

// addEco records that an ecosystem has this external.
func (n *Node) addEco(eco string) {
	if !slices.Contains(n.Eco, eco) {
		n.Eco = append(n.Eco, eco)
	}
}

// key is the node's persisted view key, given its module's name.
func (n *Node) key(module string) string {
	q, ok := n.Q.(string)
	if !ok {
		q = n.Name
	}
	path, _ := n.Path.(string)
	return Key(n.Kind, module, n.Name, q, path)
}

// modules are the names of the module, or the external root, above each node.
func (m *Model) modules() []string {
	names := make([]string, len(m.Nodes))
	for i, n := range m.Nodes { // parents come before their children
		if n.Parent < 0 {
			names[i] = n.Name
		} else {
			names[i] = names[n.Parent]
		}
	}
	return names
}
