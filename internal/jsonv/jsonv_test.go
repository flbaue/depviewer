package jsonv

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestParseKeepsKeyOrderAndTypes(t *testing.T) {
	v, err := Parse(` {"b": 1, "a": [true, null, "x", 2.5], "c": {"d": false}, "b": 3} `)
	if err != nil {
		t.Fatal(err)
	}
	o := v.(*Object)
	if got := Write(o); got != `{"b":3,"a":[true,null,"x",2.5],"c":{"d":false}}` {
		t.Errorf("Write(Parse) = %s", got)
	}
	if len(o.Keys()) != 3 || o.Keys()[0] != "b" {
		t.Errorf("keys = %v, want b first, once", o.Keys())
	}
	if !o.Has("a") || o.Has("z") || o.Get("z") != nil {
		t.Error("Has/Get of a present and a missing key")
	}
}

func TestParseNullValueIsPresent(t *testing.T) {
	v, _ := Parse(`{"a": null}`)
	o := v.(*Object)
	if !o.Has("a") || o.Get("a") != nil {
		t.Error("a null value is present and nil")
	}
}

func TestParseEmptyContainers(t *testing.T) {
	v, err := Parse(`[[], {}]`)
	if err != nil || Write(v) != `[[],{}]` {
		t.Errorf("got %v, %v", Write(v), err)
	}
}

// TestParseErrors also holds the JSON only the former Java core's own reader accepted, an intended
// difference of FR-072: +1, 01, unknown escapes, raw tabs in strings, .5, 1. and a number beyond
// float64. Malformed UTF-8 outside a string is an error for both cores.
func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", "{", `{"a" 1}`, "[1,]", "[1", `{"a": 1`, `{"a"`, "1 2", "nul", `{"a":1}x`, "[+1]", "[01]", `["\q"]`, "[\"a\tb\"]", "[.5]", "[1.]", `[1, {"a": }]`, `{"a": [1}`, `{"a": tru}`,
		"[1e400]", "[-1e400]", "\xff[]", "[1,\xff]"} {
		if _, err := Parse(in); err == nil || !strings.HasPrefix(err.Error(), "invalid JSON: ") {
			t.Errorf("Parse(%q): %v, want an invalid JSON error", in, err)
		}
	}
}

func TestParseNumbers(t *testing.T) {
	v, err := Parse(`[1, -2.5, 1e3, 1e308, 1e-400]`)
	if err != nil {
		t.Fatal(err)
	}
	l := v.([]any)
	if l[0] != 1.0 || l[1] != -2.5 || l[2] != 1000.0 || l[3] != 1e308 || l[4] != 0.0 {
		t.Errorf("numbers = %v", l)
	}
}

// TestParseMalformedUTF8: encoding/json turns each malformed byte in a string into one U+FFFD,
// where the former Java core's decoder gave one per broken sequence (FR-072).
func TestParseMalformedUTF8(t *testing.T) {
	r := "\uFFFD"
	v, err := Parse("[\"Gr\xf6\xdfe\", \"\xe2\x82A\", \"\xed\xa0\x80\", \"ok \u00fc\U0001F600\"]")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Gr" + r + r + "e", r + r + "A", r + r + r, "ok \u00fc\U0001F600"}
	for i, s := range v.([]any) {
		if s != want[i] {
			t.Errorf("string %d = %q, want %q", i, s, want[i])
		}
	}
}

func TestWriteValues(t *testing.T) {
	o := NewObject().Set("i", 7).Set("s", []string{"a", "b"}).Set("n", nil).Set("f", 1.5).Set("l", []any{})
	if got := Write(o); got != `{"i":7,"s":["a","b"],"n":null,"f":1.5,"l":[]}` {
		t.Errorf("Write = %s", got)
	}
	if got := Write([]any{1.0, "x", false}); got != `[1,"x",false]` {
		t.Errorf("Write list = %s", got)
	}
}

func TestWritePanicsOnOtherTypes(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	Write(struct{}{})
}

// TestNumber: numbers are written as encoding/json writes them, where the former Java core wrote
// 1.0E15 or 1.0E7 (FR-071: the number format may differ).
func TestNumber(t *testing.T) {
	cases := map[float64]string{
		0: "0", 3: "3", -3: "-3", 999999999999999: "999999999999999", 1e15: "1000000000000000", -1e15: "-1000000000000000",
		1e7: "10000000", 1.5: "1.5", -0.25: "-0.25", 0.000999: "0.000999", 1e-7: "1e-7", 1e21: "1e+21", 123.456: "123.456",
	}
	for in, want := range cases {
		if got := Number(in); got != want {
			t.Errorf("Number(%v) = %s, want %s", in, got, want)
		}
	}
}

// TestNumberPanicsOnWhatJSONCannotHold: Parse never gives NaN or an infinity, so writing one is a bug.
func TestNumberPanicsOnWhatJSONCannotHold(t *testing.T) {
	for _, d := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Number(%v) did not panic", d)
				}
			}()
			Number(d)
		}()
	}
}

func TestJS(t *testing.T) {
	in := "a\"b\\c\nd\re\tf<g>h&i\x01j k l\x1fm ü😀"
	u := `\` + "u" // the escape, built so that no tool turns it into the character
	want := `"a\"b\\c\nd\re\tf` + u + `003cg` + u + `003eh` + u + `0026i` + u + `0001j` + u + `2028k` + u + `2029l` + u + `001fm ü😀"`
	if got := JS(in); got != want {
		t.Errorf("JS = %s, want %s", got, want)
	}
	if JS(" ") != `" "` {
		t.Error("a space is not escaped")
	}
}

func TestStr(t *testing.T) {
	if Str(nil) != nil {
		t.Error("Str(nil) is nil")
	}
	if Str("x") != "x" || Str(1.0) != "1" || Str(1.5) != "1.5" || Str(true) != "true" || Str(2) != "2" {
		t.Error("Str of string, number, bool, int")
	}
}

// TestShow: a string as itself, any other value as its JSON, where the former Java core wrote Java's
// text, such as 1.0 or {a=1.0} (FR-072).
func TestShow(t *testing.T) {
	o := NewObject().Set("a", 1.0).Set("b", []any{"x", nil, false})
	if got := Show(o); got != `{"a":1,"b":["x",null,false]}` {
		t.Errorf("Show = %s", got)
	}
	if got := Show(NewObject()); got != "{}" {
		t.Errorf("Show(empty) = %s", got)
	}
	if Show(nil) != "null" || Show("a b") != "a b" || Show([]any{}) != "[]" {
		t.Error("Show of null, a string, an empty list")
	}
}

func TestInt(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{2.9, 2}, {-2.9, -2}, {5, 5}, {"5", 0}, {nil, 0}, {math.NaN(), 0},
		{1e12, 1e12}, {-1e12, -1e12}, {1e300, math.MaxInt}, {-1e300, math.MinInt},
		{float64(math.MaxInt), math.MaxInt}, {float64(math.MinInt), math.MinInt}, {float64(1 << 62), 1 << 62},
	}
	for _, c := range cases {
		if got := Int(c.in); got != c.want {
			t.Errorf("Int(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestIsNumberAndKey(t *testing.T) {
	if !IsNumber(1.0) || IsNumber(1) || IsNumber("1") || IsNumber(nil) {
		t.Error("IsNumber")
	}
	if Key(nil) == Key("") || Key("a") == Key("b") || Key("n") == Key(nil) {
		t.Error("Key keeps nil apart from every string")
	}
}

// TestWriteRawID: a RawID is written as it is, unescaped: only the MCP server's request ids (ISS-202).
func TestWriteRawID(t *testing.T) {
	o := NewObject().Set("id", RawID(`12345678901234567890`)).Set("s", RawID(`"x"`))
	if got := Write(o); got != `{"id":12345678901234567890,"s":"x"}` {
		t.Errorf("%s", got)
	}
}

// TestWriteRejectsRawMessage: json.RawMessage is not written specially; only RawID is (ISS-202).
// A json.RawMessage holding viewer data would bypass HTML escaping, so the writer refuses it.
func TestWriteRejectsRawMessage(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Write did not panic on json.RawMessage")
		}
	}()
	Write(NewObject().Set("id", json.RawMessage(`"<script>"`)))
}
