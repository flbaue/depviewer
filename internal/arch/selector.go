package arch

import (
	"regexp"
	"strings"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// TypeKinds are the node kinds a type: selector can name after @.
var TypeKinds = map[string]bool{
	"class": true, "interface": true, "enum": true, "record": true, "annotation": true,
	"object": true, "typealias": true, "namespace": true, "mixin": true, "extension": true,
}

var selectorKinds = map[string]bool{"module": true, "package": true, "path": true, "type": true, "ext": true}

// Selector is a parsed match pattern: [!]<kind>:<glob>[@typeKind]. * matches within one name
// segment, ** across segments (zero or more: a.** selects a too). The separator is '/' for paths
// and folder-based packages, '.' otherwise (spec FR-027).
type Selector struct {
	Text, Kind, TypeKind string
	Exclude              bool
	glob                 string
	dot, slash           *regexp.Regexp
}

// Parse reads one selector; the error text is the Java core's.
func Parse(text string) (Selector, error) {
	exclude := strings.HasPrefix(text, "!")
	s := text
	if exclude {
		s = s[1:]
	}
	colon := strings.Index(s, ":")
	if colon < 0 {
		return Selector{}, err("selector \"" + text + "\" must be <kind>:<pattern>")
	}
	kind, glob := s[:colon], s[colon+1:]
	typeKind := ""
	if !selectorKinds[kind] {
		return Selector{}, err("unknown selector kind \"" + kind + "\" in \"" + text + "\" (module, package, path, type or ext)")
	}
	if at := strings.LastIndex(glob, "@"); at >= 0 {
		if kind != "type" {
			return Selector{}, err("\"@\" is only allowed after type: selectors, in \"" + text + "\"")
		}
		typeKind = glob[at+1:]
		glob = glob[:at]
		if !TypeKinds[typeKind] {
			return Selector{}, err("unknown type kind \"" + typeKind + "\" in \"" + text + "\"")
		}
	}
	if glob == "" {
		return Selector{}, err("selector \"" + text + "\" has no pattern")
	}
	return Selector{Text: text, Kind: kind, TypeKind: typeKind, Exclude: exclude, glob: glob}, nil
}

type parseError string

func (e parseError) Error() string { return string(e) }

func err(msg string) error { return parseError(msg) }

// selects tells whether this selector, ignoring !, selects the node (a model JSON node object).
func (s *Selector) selects(node *jsonv.Object) bool {
	k, _ := node.Get("k").(string)
	subject, ok := s.subject(node, k)
	if !ok {
		return false
	}
	if s.Kind == "path" || s.Kind == "package" && node.Get("sep") == "/" {
		if s.slash == nil {
			s.slash = compile(s.glob, '/')
		}
		return s.slash.MatchString(subject)
	}
	if s.dot == nil {
		s.dot = compile(s.glob, '.')
	}
	return s.dot.MatchString(subject)
}

func (s *Selector) subject(node *jsonv.Object, k string) (string, bool) {
	switch s.Kind {
	case "module", "package":
		return fixedKind(k, s.Kind, name(node))
	case "path":
		if k != "file" {
			return "", false
		}
		p, ok := node.Get("path").(string)
		return p, ok
	case "type":
		if !TypeKinds[k] || s.TypeKind != "" && s.TypeKind != k {
			return "", false
		}
		return name(node), true
	default: // ext
		return extSubject(node, k)
	}
}

func fixedKind(k, want, n string) (string, bool) {
	if k != want {
		return "", false
	}
	return n, true
}

func extSubject(node *jsonv.Object, k string) (string, bool) {
	if k != "ext-package" && k != "ext-type" {
		return "", false
	}
	n := name(node)
	if strings.HasPrefix(n, "?") { // unresolved, not an external
		return "", false
	}
	return n, true
}

// compile turns a glob into the regular expression the Java core builds, with Java's "." written as
// javaDot, matched against the whole name. Go reads Java's \Q...\E quotes the same way. Where a "**" follows
// a "**.", Java cuts the separator's quote off text that does not end with it, which leaves a quote
// open: the pattern then matches almost nothing, here as in Java.
func compile(glob string, sep rune) *regexp.Regexp {
	q := quote(sep)
	g := []rune(glob)
	re := ""
	for i := 0; i < len(g); i++ {
		c := g[i]
		switch {
		case c == '*' && i+1 < len(g) && g[i+1] == '*':
			re, i = starStar(re, g, i, sep, q)
		case c == '*':
			re += "[^" + string(sep) + "]*" // '.' and '/' are literal in a class
		default:
			re += quote(c)
		}
	}
	return regexp.MustCompile(`\A(?:` + re + `)\z`)
}

// javaDot is Java's ".", which matches anything but a line terminator. Go's "." matches all of them
// except \n.
const javaDot = `[^\n\r\x{85}\x{2028}\x{2029}]`

// quote is Java's Pattern.quote of one character. Java splits a character above U+FFFF into two
// UTF-16 halves and quotes each, which never matches the character: an empty class does the same.
func quote(c rune) string {
	if c > 0xFFFF {
		return `[^\x00-\x{10FFFF}]`
	}
	return `\Q` + string(c) + `\E`
}

// starStar appends the pattern for a "**" at g[i], and returns the new re and index. The text it
// cuts is ASCII, so cutting bytes cuts what Java cuts in chars.
func starStar(re string, g []rune, i int, sep rune, q string) (string, int) {
	after := i+2 < len(g) && g[i+2] == sep
	before := re != "" && i > 0 && g[i-1] == sep
	switch {
	case after: // "**." : zero or more leading segments
		return re + "(?:" + javaDot + "*" + q + ")?", i + 2
	case before && i+2 == len(g): // ".**" at the end: the name itself or anything below
		return re[:len(re)-len(q)] + "(?:" + q + javaDot + "*)?", i + 1
	default:
		return re + javaDot + "*", i + 1
	}
}

// name is a node's full name: its qualified name, or its name when that is the same.
func name(node *jsonv.Object) string {
	if q, ok := node.Get("q").(string); ok {
		return q
	}
	return nameOf(node)
}

// nameOf is a node's "n" as text.
func nameOf(node *jsonv.Object) string {
	if n, ok := node.Get("n").(string); ok {
		return n
	}
	return jsonv.Show(node.Get("n"))
}

// select applies one group's match selectors in order; a ! selector removes what an earlier one
// matched. excluded, if given, receives what a ! selector removed or kept out.
func selectNodes(match []Selector, nodes []any, excluded []bool) []bool {
	out := make([]bool, len(nodes))
	for _, s := range match {
		for i := range nodes {
			if obj, ok := nodes[i].(*jsonv.Object); ok && s.selects(obj) {
				if out[i] == s.Exclude {
					out[i] = !s.Exclude
				}
				if excluded != nil {
					excluded[i] = s.Exclude
				}
			}
		}
	}
	return out
}
