package arch

import (
	"errors"
	"io/fs"
	"math"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// What the Java core's Architecture.load gets from the JDK, so that the Go core gives the same
// messages and results (spec FR-073).

// readReason is the message of the exception Java's Files.readString throws: the file for a missing
// or locked file, "<file>: <reason>" for another error on opening it, and the reason alone for an
// error while reading (a folder: "Is a directory").
func readReason(file string, err error) string {
	var pe *fs.PathError
	var errno syscall.Errno
	if !errors.As(err, &pe) || !errors.As(pe.Err, &errno) {
		return err.Error()
	}
	switch {
	case errno == syscall.ENOENT || errno == syscall.EACCES:
		return file
	case pe.Op != "open":
		return strerror(errno)
	case errno == syscall.ELOOP:
		return file + ": " + strerror(errno) + " or unable to access attributes of symbolic link"
	}
	return file + ": " + strerror(errno)
}

// strerror is the C library's text for an error number, which Java reports. Go's own text starts in
// lower case.
func strerror(e syscall.Errno) string {
	s := e.Error()
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// malformedLength is 0 for valid UTF-8, else the length that Java's UTF-8 decoder reports for the
// first malformed sequence when it must not replace it (String.decodeUTF8_UTF16, JDK 17 and later).
func malformedLength(b []byte) int {
	if utf8.Valid(b) {
		return 0
	}
	for len(b) > 0 {
		n, bad := javaSequence(b)
		if bad {
			return n
		}
		b = b[n:]
	}
	return 0 // not reached: utf8.Valid and Java reject the same sequences
}

// javaSequence is the length of the sequence at the start of b, or of its malformed part as Java
// counts it, and whether it is malformed.
func javaSequence(b []byte) (int, bool) {
	switch lead := b[0]; {
	case lead < 0x80:
		return 1, false
	case lead >= 0xc2 && lead <= 0xdf:
		return two(b)
	case lead >= 0xe0 && lead <= 0xef:
		return three(b)
	case lead >= 0xf0 && lead <= 0xf7:
		return four(b)
	}
	return 1, true // a continuation byte, C0, C1 or F8 to FF
}

func continuation(c byte) bool { return c&0xc0 == 0x80 }

func two(b []byte) (int, bool) {
	if len(b) < 2 || !continuation(b[1]) {
		return 1, true
	}
	return 2, false
}

// three: a whole 3-byte sequence that is overlong, a surrogate or has a bad continuation byte is
// malformed with length 3. One that the text cuts short is malformed with length 2 if its second
// byte is already wrong, else 1.
func three(b []byte) (int, bool) {
	if len(b) < 3 {
		if len(b) == 2 && badSecond(b[0], b[1]) {
			return 2, true
		}
		return 1, true
	}
	if badSecond(b[0], b[1]) || !continuation(b[2]) {
		return 3, true
	}
	c := rune(b[0]&0x0f)<<12 | rune(b[1]&0x3f)<<6 | rune(b[2]&0x3f)
	return 3, c >= 0xd800 && c <= 0xdfff
}

func badSecond(lead, second byte) bool {
	return lead == 0xe0 && second&0xe0 == 0x80 || !continuation(second)
}

// four: a whole 4-byte sequence that is overlong, above U+10FFFF or has a bad continuation byte is
// malformed with length 4, one that the text cuts short with length 1.
func four(b []byte) (int, bool) {
	if len(b) < 4 {
		return 1, true
	}
	if !continuation(b[1]) || !continuation(b[2]) || !continuation(b[3]) {
		return 4, true
	}
	c := rune(b[0]&0x07)<<18 | rune(b[1]&0x3f)<<12 | rune(b[2]&0x3f)<<6 | rune(b[3]&0x3f)
	return 4, c < 0x10000 || c > utf8.MaxRune
}

// equalsKey turns a JSON value into a map key that is equal for two values exactly when Java's
// equals() is true for them: numbers by their bits (0 and -0 differ), objects whatever the order of
// their keys, a number never equal to a string.
func equalsKey(v any) string {
	switch v := v.(type) {
	case string:
		return "s" + jsonv.JS(v)
	case float64:
		return "d" + strconv.FormatUint(math.Float64bits(v), 16)
	case bool:
		return "b" + strconv.FormatBool(v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = equalsKey(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *jsonv.Object:
		keys := append([]string{}, v.Keys()...)
		sort.Strings(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = jsonv.JS(k) + ":" + equalsKey(v.Get(k))
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return "null"
}
