package discover

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// packageClause is the package a Java or Kotlin source declares, "" for the default package. It reads
// only what may stand before the clause: comments, which nest in Kotlin, annotations and a "#!" line.
func packageClause(src string, kotlin bool) string {
	c := clause{strings.TrimPrefix(src, "\uFEFF"), kotlin}
	if strings.HasPrefix(c.rest, "#!") {
		c.line()
	}
	for c.space(); strings.HasPrefix(c.rest, "@"); c.space() {
		c.annotation()
	}
	if c.name() != "package" {
		return ""
	}
	var parts []string
	for {
		c.space()
		n := c.name()
		if n == "" {
			break
		}
		parts = append(parts, n)
		c.space()
		if !strings.HasPrefix(c.rest, ".") {
			break
		}
		c.rest = c.rest[1:]
	}
	return strings.Join(parts, ".")
}

// clause is the source from the place the reader is at.
type clause struct {
	rest   string
	kotlin bool
}

func (c *clause) line() {
	_, c.rest, _ = strings.Cut(c.rest, "\n")
}

// space skips white space and comments.
func (c *clause) space() {
	for {
		c.rest = strings.TrimLeftFunc(c.rest, unicode.IsSpace)
		switch {
		case strings.HasPrefix(c.rest, "//"):
			c.line()
		case strings.HasPrefix(c.rest, "/*"):
			c.comment()
		default:
			return
		}
	}
}

// comment skips a block comment, to the end of the source when it is not closed.
func (c *clause) comment() {
	c.rest = c.rest[2:]
	for depth := 1; depth > 0; {
		end := strings.Index(c.rest, "*/")
		if end < 0 {
			c.rest = ""
			return
		}
		if start := strings.Index(c.rest[:end], "/*"); c.kotlin && start >= 0 {
			depth++
			c.rest = c.rest[start+2:]
			continue
		}
		depth--
		c.rest = c.rest[end+2:]
	}
}

// name takes a name, or a Kotlin name in backticks, "" if there is none.
func (c *clause) name() string {
	if strings.HasPrefix(c.rest, "`") {
		n, rest, _ := strings.Cut(c.rest[1:], "`")
		c.rest = rest
		return n
	}
	end := strings.IndexFunc(c.rest, func(r rune) bool {
		return r != '_' && r != '$' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.M, r)
	})
	if end < 0 {
		end = len(c.rest)
	}
	n := c.rest[:end]
	c.rest = c.rest[end:]
	return n
}

// annotation skips one annotation: @a.b.C(…), @file:C(…) or @file:[A B(…)].
func (c *clause) annotation() {
	c.rest = c.rest[1:]
	for {
		c.name()
		if !strings.HasPrefix(c.rest, ".") && !strings.HasPrefix(c.rest, ":") {
			break
		}
		c.rest = c.rest[1:]
	}
	save := c.rest
	if c.space(); strings.HasPrefix(c.rest, "(") || strings.HasPrefix(c.rest, "[") {
		c.brackets()
		return
	}
	c.rest = save
}

// brackets skips from an opening bracket to the one that closes it, past the brackets in literals
// and comments.
func (c *clause) brackets() {
	for depth := 0; c.rest != ""; {
		c.space()
		r, n := utf8.DecodeRuneInString(c.rest)
		c.rest = c.rest[n:]
		switch r {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '"', '\'':
			c.literal(r)
		}
		if depth == 0 {
			return
		}
	}
}

// literal skips the rest of a string or character literal that starts with quote.
func (c *clause) literal(quote rune) {
	escaped := false
	for i, r := range c.rest {
		if r == quote && !escaped {
			c.rest = c.rest[i+1:]
			return
		}
		escaped = r == '\\' && !escaped
	}
	c.rest = ""
}
