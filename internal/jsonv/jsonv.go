// Package jsonv reads and writes JSON as the Java core does (spec/wiki/building-blocks/BB-016-go-scanner-core.md):
// objects keep their key order, numbers are float64, and strings are written with the escapes of
// the model, so the Go core writes the same bytes (spec/wiki/quality-requirements/QR-006-internal-refactors-do-not-change-the-output.md).
//
// A value is nil, bool, float64, string, []any or *Object. Writing also takes int and []string.
package jsonv

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Object is a JSON object that keeps the order of its keys. A repeated key keeps its first place
// and its last value.
type Object struct {
	keys   []string
	values map[string]any
}

// NewObject returns an empty object.
func NewObject() *Object { return &Object{values: map[string]any{}} }

// Set adds or replaces a key and returns the object, so that literals chain.
func (o *Object) Set(key string, v any) *Object {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = v
	return o
}

// Get returns the value of a key; a missing key and a JSON null both give nil.
func (o *Object) Get(key string) any { return o.values[key] }

// Has tells whether the key is present, also with a null value.
func (o *Object) Has(key string) bool {
	_, ok := o.values[key]
	return ok
}

// Keys returns the keys in their order.
func (o *Object) Keys() []string { return o.keys }

// Remove deletes a key, keeping the order of the rest.
func (o *Object) Remove(key string) {
	if _, ok := o.values[key]; !ok {
		return
	}
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// Len is the number of keys.
func (o *Object) Len() int { return len(o.keys) }

// Parse reads one JSON value; text after it, other than white space, is an error.
func Parse(text string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	v, err := value(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid JSON: trailing characters")
	}
	return v, nil
}

func value(dec *json.Decoder) (any, error) {
	t, err := token(dec)
	if err != nil {
		return nil, err
	}
	switch t := t.(type) {
	case json.Delim:
		if t == '{' {
			return object(dec)
		}
		return array(dec)
	case json.Number:
		return number(t)
	default:
		return t, nil // nil, bool or string
	}
}

// token reads the next token; the end of the text inside a value is an error too.
func token(dec *json.Decoder) (json.Token, error) {
	t, err := dec.Token()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("invalid JSON: unexpected end")
	}
	if err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return t, nil
}

func number(n json.Number) (any, error) {
	f, err := strconv.ParseFloat(string(n), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return f, nil
}

func object(dec *json.Decoder) (any, error) {
	o := NewObject()
	for dec.More() {
		k, err := token(dec)
		if err != nil {
			return nil, err
		}
		v, err := value(dec)
		if err != nil {
			return nil, err
		}
		o.Set(k.(string), v)
	}
	if _, err := token(dec); err != nil {
		return nil, err
	}
	return o, nil
}

func array(dec *json.Decoder) (any, error) {
	l := []any{}
	for dec.More() {
		v, err := value(dec)
		if err != nil {
			return nil, err
		}
		l = append(l, v)
	}
	if _, err := token(dec); err != nil {
		return nil, err
	}
	return l, nil
}

// Write returns compact JSON. An integral number below 1e15 is written without a fraction, any
// other as Java writes a double.
func Write(v any) string {
	var b bytes.Buffer
	write(&b, v)
	return b.String()
}

func write(b *bytes.Buffer, v any) {
	switch v := v.(type) {
	case nil:
		b.WriteString("null")
	case string:
		b.WriteString(JS(v))
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case int:
		b.WriteString(strconv.Itoa(v))
	case float64:
		b.WriteString(Number(v))
	case *Object:
		writeObject(b, v)
	case []string:
		writeList(b, len(v), func(i int) { b.WriteString(JS(v[i])) })
	case []any:
		writeList(b, len(v), func(i int) { write(b, v[i]) })
	default:
		panic(fmt.Sprintf("jsonv: cannot write %T", v))
	}
}

func writeObject(b *bytes.Buffer, o *Object) {
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(JS(k))
		b.WriteByte(':')
		write(b, o.values[k])
	}
	b.WriteByte('}')
}

func writeList(b *bytes.Buffer, n int, item func(int)) {
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		item(i)
	}
	b.WriteByte(']')
}

// Number writes a number as the Java core's JSON writer does.
func Number(d float64) string {
	if d == math.Trunc(d) && math.Abs(d) < 1e15 {
		return strconv.FormatInt(int64(d), 10)
	}
	return JavaDouble(d)
}

// JavaDouble formats a double as Java's Double.toString: plain from 10^-3 up to 10^7, else in
// computerized scientific notation, always with a fraction.
func JavaDouble(d float64) string {
	switch {
	case math.IsNaN(d):
		return "NaN"
	case math.IsInf(d, 1):
		return "Infinity"
	case math.IsInf(d, -1):
		return "-Infinity"
	case d == 0:
		if math.Signbit(d) {
			return "-0.0"
		}
		return "0.0"
	}
	sign := ""
	if d < 0 {
		sign, d = "-", -d
	}
	if d >= 1e-3 && d < 1e7 {
		s := strconv.FormatFloat(d, 'f', -1, 64)
		if !strings.Contains(s, ".") {
			s += ".0"
		}
		return sign + s
	}
	return sign + scientific(d)
}

// scientific writes d (positive) as Java does: one digit, a fraction of at least one digit, E and the exponent.
// Where the shortest form has one digit, Java (JDK 19 and later) takes the closest decimal with two
// digits, which only differs from adding ".0" for the smallest subnormals (5e-324 is 4.9E-324).
func scientific(d float64) string {
	s := strconv.FormatFloat(d, 'e', -1, 64) // e.g. 1.2345e+07, 5e-05
	if !strings.Contains(s, ".") {
		s = strconv.FormatFloat(d, 'e', 1, 64) // e.g. 4.9e-324, 1.0e+23
	}
	mantissa, exp, _ := strings.Cut(s, "e")
	e, _ := strconv.Atoi(exp)
	return mantissa + "E" + strconv.Itoa(e)
}

// JS writes a string as a JSON string literal that is safe inside an HTML script element.
func JS(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		b.WriteString(escape(c))
	}
	b.WriteByte('"')
	return b.String()
}

var escapes = map[rune]string{
	'"': `\"`, '\\': `\\`, '\n': `\n`, '\r': `\r`, '\t': `\t`,
	'<': "\\u003c", '>': "\\u003e", '&': "\\u0026",
}

func escape(c rune) string {
	if e, ok := escapes[c]; ok {
		return e
	}
	if c < 0x20 || c == '\u2028' || c == '\u2029' {
		return fmt.Sprintf(`\u%04x`, c)
	}
	return string(c)
}

// Str is the Java core's str(): nil stays nil, a string stays itself, any other value becomes its
// Java text (a number 1 becomes "1.0"). The result is nil or a string.
func Str(v any) any {
	if v == nil {
		return nil
	}
	return Show(v)
}

// Show is a value as Java prints it: null, true, 1.0, text, [a, b] or {k=v}.
func Show(v any) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return JavaDouble(v)
	case int:
		return strconv.Itoa(v)
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = Show(x)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Object:
		parts := make([]string, len(v.keys))
		for i, k := range v.keys {
			parts[i] = k + "=" + Show(v.values[k])
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

// Int is Java's intValue() of a number, 0 for anything else: the fraction is dropped and the value
// is held to the int range.
func Int(v any) int {
	switch v := v.(type) {
	case float64:
		return clampInt(v)
	case int:
		return v
	}
	return 0
}

func clampInt(d float64) int {
	switch {
	case math.IsNaN(d):
		return 0
	case d >= math.MaxInt32:
		return math.MaxInt32
	case d <= math.MinInt32:
		return math.MinInt32
	}
	return int(d)
}

// IsNumber tells whether v is a JSON number.
func IsNumber(v any) bool {
	_, ok := v.(float64)
	return ok
}

// Decode turns bytes into text as Java's UTF-8 decoder does: each malformed sequence becomes one
// U+FFFD. A sequence is malformed from its first byte up to the byte that breaks it: a truncated
// sequence and an encoded surrogate are one U+FFFD each, an invalid first byte is one on its own.
func Decode(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var sb strings.Builder
	for len(b) > 0 {
		n, ok := sequence(b)
		if ok {
			sb.Write(b[:n])
		} else {
			sb.WriteRune(utf8.RuneError)
		}
		b = b[n:]
	}
	return sb.String()
}

// sequence returns the length of the UTF-8 sequence at the start of b, or of its malformed part,
// and whether it is a valid character.
func sequence(b []byte) (int, bool) {
	lead := b[0]
	switch {
	case lead < 0x80:
		return 1, true
	case lead >= 0xc2 && lead <= 0xdf:
		return continued(b, 2, 0x80, 0xbf)
	case lead >= 0xe0 && lead <= 0xef:
		return three(b)
	case lead >= 0xf0 && lead <= 0xf4:
		return continued(b, 4, secondLow(lead), secondHigh(lead))
	}
	return 1, false
}

// three is a 3-byte sequence; an encoded surrogate, which UTF-8 must not hold, is malformed as a whole.
func three(b []byte) (int, bool) {
	n, ok := continued(b, 3, secondLow(b[0]), 0xbf)
	if ok && b[0] == 0xed && b[1] >= 0xa0 {
		return 3, false
	}
	return n, ok
}

func secondLow(lead byte) byte {
	switch lead {
	case 0xe0:
		return 0xa0 // shorter forms are overlong
	case 0xf0:
		return 0x90
	}
	return 0x80
}

func secondHigh(lead byte) byte {
	if lead == 0xf4 {
		return 0x8f // above U+10FFFF
	}
	return 0xbf
}

// continued checks the continuation bytes of an n-byte sequence; the second must be in [low, high].
// A sequence that breaks, or that the text cuts short, is malformed up to that point.
func continued(b []byte, n int, low, high byte) (int, bool) {
	for i := 1; i < n; i++ {
		if i >= len(b) {
			return i, false
		}
		lo, hi := byte(0x80), byte(0xbf)
		if i == 1 {
			lo, hi = low, high
		}
		if b[i] < lo || b[i] > hi {
			return i, false
		}
	}
	return n, true
}

// Less orders texts as Java's String.compareTo does: by UTF-16 code units, not by UTF-8 bytes.
func Less(a, b string) bool {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

// Key turns a value that Str returned into a map key; nil gets a key no string has.
func Key(v any) string {
	if s, ok := v.(string); ok {
		return "s" + s
	}
	return "n"
}
