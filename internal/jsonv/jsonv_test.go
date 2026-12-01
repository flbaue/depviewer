package jsonv

import (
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

// TestParseErrors also holds the JSON only the Java core's own reader accepts, an intended
// difference of FR-072: +1, 01, unknown escapes, raw tabs in strings, .5 and 1.
func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", "{", `{"a" 1}`, "[1,]", "[1", `{"a": 1`, `{"a"`, "1 2", "nul", `{"a":1}x`, "[+1]", "[01]", `["\q"]`, "[\"a\tb\"]", "[.5]", "[1.]", `[1, {"a": }]`, `{"a": [1}`, `{"a": tru}`} {
		if _, err := Parse(in); err == nil || !strings.HasPrefix(err.Error(), "invalid JSON: ") {
			t.Errorf("Parse(%q): %v, want an invalid JSON error", in, err)
		}
	}
}

func TestParseNumbers(t *testing.T) {
	v, err := Parse(`[1, -2.5, 1e3, 1e999]`)
	if err != nil {
		t.Fatal(err)
	}
	l := v.([]any)
	if l[0] != 1.0 || l[1] != -2.5 || l[2] != 1000.0 || !math.IsInf(l[3].(float64), 1) {
		t.Errorf("numbers = %v", l)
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

func TestNumber(t *testing.T) {
	cases := map[float64]string{
		0: "0", 3: "3", -3: "-3", 999999999999999: "999999999999999", 1e15: "1.0E15", -1e15: "-1.0E15",
		1.5: "1.5", -0.25: "-0.25", math.Inf(1): "Infinity",
	}
	for in, want := range cases {
		if got := Number(in); got != want {
			t.Errorf("Number(%v) = %s, want %s", in, got, want)
		}
	}
}

func TestJavaDouble(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{1, "1.0"}, {0, "0.0"}, {math.Copysign(0, -1), "-0.0"}, {1.5, "1.5"}, {-2, "-2.0"},
		{0.001, "0.001"}, {0.000999, "9.99E-4"}, {9999999, "9999999.0"}, {1e7, "1.0E7"}, {1.25e7, "1.25E7"},
		{-1e7, "-1.0E7"}, {1e-5, "1.0E-5"}, {123.456, "123.456"}, {1e21, "1.0E21"},
		{math.NaN(), "NaN"}, {math.Inf(1), "Infinity"}, {math.Inf(-1), "-Infinity"},
		// one shortest digit: Java (JDK 19 and later) takes the closest decimal with two digits
		{5e-324, "4.9E-324"}, {1e-323, "9.9E-324"}, {7e-323, "6.9E-323"}, {1e23, "1.0E23"}, {2e23, "2.0E23"},
	}
	for _, c := range cases {
		if got := JavaDouble(c.in); got != c.want {
			t.Errorf("JavaDouble(%v) = %s, want %s", c.in, got, c.want)
		}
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

func TestStrAndShow(t *testing.T) {
	if Str(nil) != nil {
		t.Error("Str(nil) is nil")
	}
	if Str("x") != "x" || Str(1.0) != "1.0" || Str(true) != "true" || Str(2) != "2" {
		t.Error("Str of string, number, bool, int")
	}
	o := NewObject().Set("a", 1.0).Set("b", []any{"x", nil, false})
	if got := Show(o); got != "{a=1.0, b=[x, null, false]}" {
		t.Errorf("Show = %s", got)
	}
	if got := Show(NewObject()); got != "{}" {
		t.Errorf("Show(empty) = %s", got)
	}
	if got := Show(int64(5)); got != "5" {
		t.Errorf("Show(int64) = %s", got)
	}
}

func TestInt(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{2.9, 2}, {-2.9, -2}, {5, 5}, {"5", 0}, {nil, 0}, {math.NaN(), 0},
		{1e12, math.MaxInt32}, {-1e12, math.MinInt32}, {float64(math.MaxInt32), math.MaxInt32}, {float64(math.MinInt32), math.MinInt32},
		{float64(math.MaxInt32 - 1), math.MaxInt32 - 1}, {float64(math.MinInt32 + 1), math.MinInt32 + 1},
	}
	for _, c := range cases {
		if got := Int(c.in); got != c.want {
			t.Errorf("Int(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestDecode(t *testing.T) {
	r := "\uFFFD"
	cases := map[string]string{
		"Gr\xf6\xdfe": "Gr" + r + r + "e", "ok ü😀": "ok ü😀", "a\xff": "a" + r,
		// as Java decodes them: one U+FFFD per malformed sequence
		"\xe2\x82": r, "\xe2\x82A": r + "A", "\xf0\x9f\x98": r, "\xf0\x9f": r, "\xe0\xa0": r, "\xed\x9f": r, "\xed\xa0\x80": r,
		"\xc0\xaf": r + r, "\xe0\x80\xaf": r + r + r, "\xf4\x90\x80\x80": r + r + r + r, "\xf8\x88\x80\x80": r + r + r + r,
		"\xc2": r, "\x80": r, "\xc2A": r + "A", "\xf0\x9f\x98A": r + "A", "\xf4\x8f\xbf\xbf": "\U0010FFFF", "\xed\x9f\xbf": "\uD7FF",
		"\xe2\x82\xac\xff": "€" + r,
	}
	for in, want := range cases {
		if got := Decode([]byte(in)); got != want {
			t.Errorf("Decode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLessOrdersByUTF16(t *testing.T) {
	// U+FF5E sorts after a character above U+FFFF in UTF-16, before it in UTF-8.
	if !Less("\U0001F600", "\uFF5E") || Less("\uFF5E", "\U0001F600") || !Less("a", "b") || !Less("a", "ab") || Less("ab", "a") || Less("a", "a") {
		t.Error("Less")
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
