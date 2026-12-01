package arch

import (
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// The expected values in this file come from the Java core (Architecture, Rules) on JDK 17, so the
// Go core gives the same results and messages (spec FR-073).

const pathModel = `{"nodes":[
{"n":"m","k":"module"},
{"n":"index.ts","k":"file","p":0,"path":"index.ts"},
{"n":"index.ts","k":"file","p":0,"path":"a/index.ts"},
{"n":"Foo.java","k":"file","p":0,"path":"Foo.java"},
{"n":"Foo.java","k":"file","p":0,"path":"src/a/Foo.java"},
{"n":"Foo.java","k":"file","p":0,"path":"src/a/b/Foo.java"}
]}`

// TestPathSelectorsUseSlash: a path: selector separates segments with '/', also for '*' and '**/'.
func TestPathSelectorsUseSlash(t *testing.T) {
	nodes := parseModel(t, pathModel)
	expectSelect(t, nodes, []string{"path:src/*/Foo.java"}, "src/a/Foo.java")
	expectSelect(t, nodes, []string{"path:*.java"}, "Foo.java")
	expectSelect(t, nodes, []string{"path:**/index.ts"}, "index.ts", "a/index.ts")
	expectSelect(t, nodes, []string{"path:src/**"}, "src/a/Foo.java", "src/a/b/Foo.java")
}

// TestCompileAsJava: a glob becomes the regular expression the Java core builds, also where a
// "**" follows a "**." and Java's pattern keeps a \Q quote open (it matches nearly nothing then).
func TestCompileAsJava(t *testing.T) {
	cases := []struct {
		glob    string
		sep     rune
		java    string
		matches map[string]bool
	}{
		{"**.**", '.', `(?:.*\Q(?:\Q.\E.*)?`, map[string]bool{"": true, "a": false, "a.b": false, `(?:\Q.`: true, `x(?:\Q.y`: true}},
		{"a.**.**", '.', `\Qa\E\Q.\E(?:.*\Q(?:\Q.\E.*)?`, map[string]bool{"a": false, "a.b": false, `a(?:\Q.`: false}},
		{"**/**", '/', `(?:.*\Q(?:\Q/\E.*)?`, map[string]bool{"": true, "a/b": false}},
		{"a.***", '.', `\Qa\E\Q.\E.*[^.]*`, map[string]bool{"a.b": true, "a.b.c": true}},
		{`com\E.x`, '.', `\Qc\E\Qo\E\Qm\E\Q\\E\QE\E\Q.\E\Qx\E`, map[string]bool{`com\E.x`: true}},
		{"**.**.a", '.', `(?:.*\Q.\E)?(?:.*\Q.\E)?\Qa\E`, map[string]bool{"a": true, "b.a": true}},
		{".**", '.', `(?:\Q.\E.*)?`, map[string]bool{"": true, ".": true, ".a": true}},
		{"src/*/Foo.java", '/', `\Qs\E\Qr\E\Qc\E\Q/\E[^/]*\Q/\E\QF\E\Qo\E\Qo\E\Q.\E\Qj\E\Qa\E\Qv\E\Qa\E`, map[string]bool{"src/a/Foo.java": true, "src/a/b/Foo.java": false}},
	}
	for _, c := range cases {
		re := compile(c.glob, c.sep)
		java := strings.ReplaceAll(c.java, ".*", javaDot+"*") // Java's '.' written for Go
		if got := strings.TrimSuffix(strings.TrimPrefix(re.String(), `\A(?:`), `)\z`); got != java {
			t.Errorf("compile(%q, %q) = %s, want Java's %s", c.glob, c.sep, got, c.java)
		}
		for s, want := range c.matches {
			if got := re.MatchString(s); got != want {
				t.Errorf("compile(%q, %q) on %q = %v, want %v", c.glob, c.sep, s, got, want)
			}
		}
	}
}

// TestCompileCharactersAsJava: line terminators and characters above U+FFFF, as Java treats them.
func TestCompileCharactersAsJava(t *testing.T) {
	// Java's '.' stops at a line terminator, its [^.] does not.
	for _, lt := range []string{"\n", "\r", "\u0085", "\u2028", "\u2029"} {
		if compile("a**b", '/').MatchString("a"+lt+"b") || !compile("a*b", '.').MatchString("a"+lt+"b") {
			t.Errorf("line terminator %q: ** matches it or * does not", lt)
		}
	}
	// Java quotes the two UTF-16 halves of a character above U+FFFF apart, so it never matches.
	if compile("a\U0001F600.*", '.').MatchString("a\U0001F600.b") || !compile("\u00e4/*", '/').MatchString("\u00e4/x") ||
		!compile("\uffff*", '.').MatchString("\uffffx") {
		t.Error("a glob with a character above U+FFFF matches, or one with a character below does not")
	}
}

// TestResolveDoubleStarAfterDoubleStar: such a selector resolves instead of stopping the core.
func TestResolveDoubleStarAfterDoubleStar(t *testing.T) {
	nodes := nodesOf(t)
	r := resolveView(t, viewJSON(`{"id": "all", "match": ["package:**.**", "type:com.**.**"]}`, ``), nodes)
	isGroup(t, r, nodes, "com.example.domain", "")
}

func loadMsg(t *testing.T, path string) string {
	t.Helper()
	_, err := Load(path)
	if err == nil {
		return ""
	}
	inv, ok := err.(*Invalid)
	if !ok {
		t.Fatalf("Load(%s): %v is not Invalid", path, err)
	}
	return strings.TrimPrefix(inv.Msg, path+": ")
}

// TestLoadViewIDsAsJava: view ids are equal as Java's equals() sees them: numbers by value (0 and -0
// differ), objects whatever their key order, a number never equals a string.
func TestLoadViewIDsAsJava(t *testing.T) {
	cases := map[string]string{
		`{"views": [{"id": 1, "groups": []}, {"id": 2, "groups": []}]}`:   "",
		`{"views": [{"id": 0}, {"id": -0}]}`:                              "",
		`{"views": [{"id": "1.0"}, {"id": 1}]}`:                           "",
		`{"views": [{"id": true}, {"id": false}]}`:                        "",
		`{"views": [{"id": [1, "a"]}, {"id": ["1", "a"]}]}`:               "",
		`{"views": [{"id": 1}, {"id": 1.0}]}`:                             `view id "1.0" is used twice`,
		`{"views": [{"id": true}, {"id": true}]}`:                         `view id "true" is used twice`,
		`{"views": [{"id": [1, "a"]}, {"id": [1, "a"]}]}`:                 `view id "[1.0, a]" is used twice`,
		`{"views": [{"id": {"a": 1, "b": 2}}, {"id": {"b": 2, "a": 1}}]}`: `view id "{b=2.0, a=1.0}" is used twice`,
	}
	for file, want := range cases {
		if got := loadMsg(t, writeTemp(t, "ids.json", file)); got != want {
			t.Errorf("%s: got %q, want %q", file, got, want)
		}
	}
}

// TestLoadChecksRuleKindFirst: an unknown kind is reported before the other fields, as in Java.
func TestLoadChecksRuleKindFirst(t *testing.T) {
	file := `{"views": [{"id": "v", "rules": [{"id": "r", "kind": "layer", "severity": "high", "tests": 1, "edgeKinds": []}]}]}`
	want := `view "v": rule "r": unknown kind "layer" (layers, forbid, allow-only, independent, no-cycles or no-ungrouped)`
	if got := loadMsg(t, writeTemp(t, "rule.json", file)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestLoadRejectsMalformedUTF8: Java's Files.readString stops at the first malformed sequence and
// reports its length; it does not replace it.
func TestLoadRejectsMalformedUTF8(t *testing.T) {
	inID := func(b string) string { return `{"views":[{"id":"` + b + `","groups":[]}]}` }
	atEnd := func(b string) string { return `{"views":[{"id":"x"}]}` + b }
	cases := map[string]int{
		inID("\x80"): 1, inID("\xc0\x80"): 1, inID("\xc3"): 1, inID("\xc3A"): 1, inID("\xf8"): 1, inID("\xff"): 1,
		inID("\xe0\x80\x80"): 3, inID("\xe2A\x80"): 3, inID("\xe2\x82A"): 3, inID("\xed\xa0\x80"): 3, inID("\xe0\x80"): 3,
		inID("\xf0\x80\x80\x80"): 4, inID("\xf4\x90\x80\x80"): 4, inID("\xf0\x9fA\x80"): 4, inID("L\xf6sung"): 4,
		atEnd("\xe2\x82"): 1, atEnd("\xe2A"): 2, atEnd("\xf0\x9f\x98"): 1, atEnd("\xf5\x80"): 1, atEnd("\xf0A"): 1,
		atEnd("\xe2\x82A"): 3, atEnd("\xf0\x80\x80\x80"): 4, inID("\xed\xbf\xbf"): 3,
		// valid characters at the edges (U+00E4, U+10000, U+10FFFF) before a malformed sequence
		inID("\xc3\xa4\xe0\x80\x80"): 3, inID("\xf0\x90\x80\x80\xe0\x80\x80"): 3, inID("\xf4\x8f\xbf\xbf\xe0\x80\x80"): 3,
	}
	for file, n := range cases {
		want := "cannot read (Input length = " + strconv.Itoa(n) + ")"
		if got := loadMsg(t, writeTemp(t, "bad.json", file)); got != want {
			t.Errorf("%q: got %q, want %q", file, got, want)
		}
	}
}

// TestLoadReadErrorsAsJava: the reason Java's NIO exceptions give for a file that cannot be read.
func TestLoadReadErrorsAsJava(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(plain, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	loop := filepath.Join(dir, "loop.json")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"":                              "cannot read (Is a directory)", // Java's empty path is the current folder
		loop:                            "cannot read (" + loop + ": Too many levels of symbolic links or unable to access attributes of symbolic link)",
		dir:                             "cannot read (Is a directory)",
		filepath.Join(plain, "x.json"):  "cannot read (" + filepath.Join(plain, "x.json") + ": Not a directory)",
		filepath.Join(dir, "none.json"): "cannot read (" + filepath.Join(dir, "none.json") + ")",
	}
	if os.Geteuid() != 0 { // root reads any file
		locked := writeTemp(t, "locked.json", "{}")
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		cases[locked] = "cannot read (" + locked + ")"
	}
	for path, want := range cases {
		if got := loadMsg(t, path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}

// TestFingerprintsAsJava: the exact fingerprints of the Java core on the mini model; a violation
// without a target or without both ends has them at -1.
func TestFingerprintsAsJava(t *testing.T) {
	_, _, _, vs := rulesFixture(t)
	var got []string
	for _, v := range vs {
		got = append(got, v.Kind+" "+v.Fingerprint+" "+strconv.Itoa(v.From)+","+strconv.Itoa(v.To))
	}
	want := []string{
		"layers layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double) 24,31",
		"no-cycles layers|no-pkg-cycles|cycle:P:fixture:com.example.domain,P:fixture:com.example.service -1,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.app 3,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.infra 6,-1",
		"no-ungrouped layers|all-grouped|P:fixture:com.example.notify 7,-1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("violations:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestEdgeKindsWithoutAnalysis: a model without provenance still names its dependency kinds, so a
// rule with edgeKinds finds its edges.
func TestEdgeKindsWithoutAnalysis(t *testing.T) {
	m := parseModelObject(t, miniModel)
	m.Remove("analysis")
	g := NewGraph(m)
	a, err := Load(writeTemp(t, "forbid.json", `{"views": [{"id": "v", "groups": [
{"id": "svc", "match": ["package:com.example.service.**"]}, {"id": "dom", "match": ["package:com.example.domain.**"]}],
"rules": [{"id": "no-calls", "kind": "forbid", "from": "dom", "to": "svc", "edgeKinds": ["call"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	vs := Check(a.Views[0], g, Resolve(a.Views[0], nodesOf(t)))
	want := "v|no-calls|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)"
	if len(vs) != 1 || vs[0].Fingerprint != want {
		t.Errorf("violations without analysis: %+v, want one %s", vs, want)
	}
}
