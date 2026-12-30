// Package jsonv reads and writes JSON with encoding/json: objects keep their key order, numbers are
// float64, and strings are written with the escapes that keep them inside an HTML script element.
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
)

var lineBreaks = strings.NewReplacer("\r", " ", "\n", " ")

// RawID is a JSON text written as it is, unescaped: only the MCP server's request ids, which never
// reach the viewer. A type of its own, not json.RawMessage, so no viewer-bound data can take this path
// by accident and bypass the HTML escaping of JS (ISS-202).
type RawID string

// OneLine keeps a line of text output in one line: a name of the scanned code can have a line break
// (spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md).
func OneLine(s string) string { return lineBreaks.Replace(s) }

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
	if err != nil { // beyond float64, as encoding/json rejects it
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

// Write returns compact JSON.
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
	case RawID: // JSON text kept as it was read, such as a number beyond float64
		b.WriteString(string(v)) // not escaped for a <script>: only the MCP server's request ids, never the viewer's data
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

// Number writes a number as encoding/json does. NaN and the infinities, which no JSON text holds
// and Parse never returns, panic.
func Number(d float64) string {
	b, err := json.Marshal(d)
	if err != nil {
		panic("jsonv: " + err.Error())
	}
	return string(b)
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

// Str is nil for nil and Show of any other value, so the result is nil or a string.
func Str(v any) any {
	if v == nil {
		return nil
	}
	return Show(v)
}

// Show is a value as text: a string as itself, any other value as its JSON.
func Show(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return Write(v)
}

// Int is a number without its fraction, 0 for anything else. A number beyond the int range is
// held to it, since Go's conversion of such a float is undefined.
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
	case d >= math.MaxInt:
		return math.MaxInt
	case d <= math.MinInt:
		return math.MinInt
	}
	return int(d)
}

// IsNumber tells whether v is a JSON number.
func IsNumber(v any) bool {
	_, ok := v.(float64)
	return ok
}

// Key turns a value that Str returned into a map key; nil gets a key no string has.
func Key(v any) string {
	if s, ok := v.(string); ok {
		return "s" + s
	}
	return "n"
}
