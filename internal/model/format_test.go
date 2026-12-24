package model

import (
	"strings"
	"testing"
)

// TestFormat: the fields a model of format 1 has beyond its tree (spec FR-160).
func TestFormat(t *testing.T) {
	m := New()
	m.AddSkipped("shop", "dart", "no <SDK>")
	a := m.Node("F:app:a/A.kt", "A.kt", "file", m.PackageNode("app", "a"))
	a.Path, a.Lang = "src/a/A.kt", "kotlin"
	c := m.Node("L:jvm:app:n1", "A", "class", a.Idx)
	c.Q = "a.A"
	m.Node("L:jvm:app:n2", "m()", "method", c.Idx).Q = "a.A.m()"
	m.External("os", "os.File", "File", "class", "go")
	m.External("os", "os.File", "File", nil, "npm")
	m.External("os", "os.File", "File", nil, "go")
	got := m.JSON("t", "g", 0)
	for _, want := range []string{
		`{"format":1,"title":"t","generated":"g","errors":0,"skipped":[{"module":"shop","language":"dart","reason":"no \u003cSDK\u003e"}],"analysis":[]`,
		`{"n":"app","k":"module","key":"R:app"}`,
		`{"n":"a","k":"package","p":0,"key":"P:app:a"}`,
		`{"n":"A.kt","k":"file","p":1,"path":"src/a/A.kt","key":"F:app:src/a/A.kt","lang":"kotlin"}`,
		`{"n":"A","k":"class","p":2,"q":"a.A","key":"T:app:a.A"}`,
		`{"n":"m()","k":"method","p":3,"q":"a.A.m()"}`,
		`{"n":"External","k":"ext-root","key":"X"}`,
		`{"n":"os","k":"ext-package","p":5,"key":"XP:os","eco":["go","npm"]}`,
		`{"n":"File","k":"ext-type","p":6,"v":"class","q":"os.File","key":"XT:os.File","eco":["go","npm"]}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the model lacks %s:\n%s", want, got)
		}
	}
}

// TestLanguageOf: a rule takes exact from the provenance entry of the file's language.
func TestLanguageOf(t *testing.T) {
	for path, want := range map[string]string{"a/A.java": "java", "a/A.kt": "kotlin", "a.dart": "dart", "cart/cart.go": "go",
		"a.ts": "typescript", "a.tsx": "typescript", "a.mjs": "typescript", "a.cts": "typescript", "a.jsx": "typescript", "README": "", "a.kts": ""} {
		if got := LanguageOf(path); got != want {
			t.Errorf("LanguageOf(%s) = %q, want %q", path, got, want)
		}
	}
}
