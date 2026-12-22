package discover

import (
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// jvmFiles scans the folder start below a tree and returns "module:path" for every Java and Kotlin
// file, sorted, with " (test)" behind the files of test roots.
func jvmFiles(t *testing.T, root, start string, tests bool, globs ...string) []string {
	t.Helper()
	in := filepath.Join(root, filepath.FromSlash(start))
	e, err := NewExcludes([]string{in}, globs, nil, "")
	must(t, err)
	roots, err := FindRoots(in, tests, e)
	must(t, err)
	roots, _ = SettlePlain(roots)
	java, kotlin, rootOf, err := JVMFiles(roots, e)
	must(t, err)
	got := []string{}
	for _, f := range append(java, kotlin...) {
		r := roots[rootOf[f]]
		s := r.Module + ":" + relSlash(r.ProjectDir, f)
		if r.Test {
			s += " (test)"
		}
		got = append(got, s)
	}
	sort.Strings(got)
	return got
}

// TestPlainRoots: which module and path a file gets (FR-117, FR-118).
func TestPlainRoots(t *testing.T) {
	jvm := map[string]string{"extractors/jvm/src/depviewer/Main.java": "package depviewer;", "extractors/jvm/src/depviewer/Model.java": "package depviewer;"}
	inJVM := []string{"jvm:depviewer/Main.java", "jvm:depviewer/Model.java"}
	for name, c := range map[string]struct {
		files map[string]string
		start string
		globs []string
		want  []string
	}{
		"next to a source folder": {files: map[string]string{"app/src/main/java/a/A.java": "package a;", "tools/gen/src/g/Gen.java": "package g;"},
			want: []string{"app:src/main/java/a/A.java", "gen:g/Gen.java"}},
		"excluded": {files: map[string]string{"app/src/main/java/a/A.java": "package a;", "tools/gen/src/g/Gen.java": "package g;"}, globs: []string{"tools"},
			want: []string{"app:src/main/java/a/A.java"}},
		"only the source folders excluded": {files: map[string]string{"legacy/src/main/java/X.java": "", "tools/Gen.java": ""}, globs: []string{"legacy"},
			want: []string{"tools:Gen.java"}},
		"any source set": {files: map[string]string{"app/src/main/java/a/A.java": "package a;", "app/src/integrationTest/java/a/ItA.java": "package a;",
			"app/src/testFixtures/kotlin/F.kt": "", "app/src/commonMain/kotlin/C.kt": ""},
			want: []string{"app:src/commonMain/kotlin/C.kt", "app:src/integrationTest/java/a/ItA.java (test)", "app:src/main/java/a/A.java", "app:src/testFixtures/kotlin/F.kt (test)"}},
		"resources": {files: map[string]string{"app/src/main/java/a/A.java": "package a;", "app/src/test/resources/fixtures/Broken.java": "package broken;",
			"api/com/example/resources/UserResource.java": "package com.example.resources;"},
			want: []string{"api:com/example/resources/UserResource.java", "app:src/main/java/a/A.java"}},
		"a package called resources": {files: map[string]string{"tool/src/acme/resources/Loader.java": "package acme.resources;"},
			want: []string{"tool:acme/resources/Loader.java"}},
		"skipped folders": {files: map[string]string{"x/build/gen/B.java": "", "x/A.java": "", "x/module-info.java": ""}, want: []string{"x:A.java"}},
		"from the root":   {files: jvm, want: inJVM},
		"from extractors": {files: jvm, start: "extractors", want: inJVM},
		"from src":        {files: jvm, start: "extractors/jvm/src", want: inJVM},
		"one package folder": {files: map[string]string{"tools/codegen/Gen.java": "package codegen;"},
			want: []string{"tools:codegen/Gen.java"}},
		"another package": {files: map[string]string{"scripts/Run.java": "package a.b;"}, want: []string{"scripts:Run.java"}},
		"a default package above": {files: with(jvm, "extractors/Hello.java", ""),
			want: append([]string{"extractors:Hello.java"}, inJVM...)},
		"kotlin without the common package": {files: map[string]string{"kt/src/A.kt": "package com.acme", "kt/src/util/B.kt": "package com.acme.util"},
			want: []string{"kt:A.kt", "kt:util/B.kt"}},
		"one name": {files: map[string]string{"services/a/src/X.java": "", "libs/a/src/Y.java": ""}, want: []string{"a:X.java", "a:Y.java"}},
		"nested roots stay apart": {files: map[string]string{"x/p/A.java": "package p;", "x/y/q/B.java": "package q;", "x/y/C.java": "package other;"},
			want: []string{"x:p/A.java", "y:C.java", "y:q/B.java"}},
		"the default package below the default package": {files: map[string]string{"x/A.java": "", "x/sub/B.java": ""}, want: []string{"x:A.java", "x:sub/B.java"}},
		// The root of a file never lies above the scanned folder: the files of a scan stay below it.
		"a package folder as start": {files: map[string]string{"p/src/main/java/com/acme/x/X.java": "package com.acme.x;", "p/src/main/java/com/acme/y/Y.java": "package com.acme.y;"},
			start: "p/src/main/java/com", want: []string{"com:acme/x/X.java", "com:acme/y/Y.java"}},
		// src/<set>/java counts only when src is in the scanned folder, so a clone in ~/src is no source set.
		"a clone below src": {files: map[string]string{"src/buf/java/core/src/main/java/A.java": "", "src/buf/java/util/src/main/java/B.java": ""}, start: "src/buf",
			want: []string{"core:src/main/java/A.java", "util:src/main/java/B.java"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := jvmFiles(t, tree(t, c.files), c.start, true, c.globs...); !reflect.DeepEqual(got, c.want) {
				t.Errorf("got  %v\nwant %v", got, c.want)
			}
		})
	}
}

func with(files map[string]string, path, content string) map[string]string {
	m := map[string]string{path: content}
	for k, v := range files {
		m[k] = v
	}
	return m
}

func TestPlainRootsWithoutTests(t *testing.T) {
	root := tree(t, map[string]string{"app/src/main/java/a/A.java": "package a;", "app/src/integrationTest/java/a/ItA.java": "package a;"})
	if got, want := jvmFiles(t, root, "", false), []string{"app:src/main/java/a/A.java"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// TestPlainRootOutside: a plain root is marked as outside, for the scan's note, only next to a source folder.
func TestPlainRootOutside(t *testing.T) {
	for _, set := range []string{"app/src/main/java/A.java", "app/src/test/java/A.java", ""} {
		files := map[string]string{"tools/gen/src/g/Gen.java": "package g;"}
		if set != "" {
			files[set] = ""
		}
		roots, err := FindRoots(tree(t, files), false, nil)
		must(t, err)
		plain := roots[len(roots)-1]
		if plain.Module != "gen" || len(plain.Files()) != 1 || plain.Outside != (set != "") {
			t.Errorf("with %q: %+v", set, plain)
		}
	}
}

// TestPlainRootBuilds: where the jars and compiled classes of a plain root are looked for: the
// folder above src and the scanned folder, besides the root itself.
func TestPlainRootBuilds(t *testing.T) {
	root := tree(t, map[string]string{"app/src/a/A.java": "package a;", "b/B.java": ""})
	roots, err := FindRoots(root, true, nil)
	must(t, err)
	got := map[string][]string{}
	for _, r := range roots {
		for _, b := range r.Builds {
			got[r.Module] = append(got[r.Module], relSlash(root, b))
		}
	}
	if want := map[string][]string{"app": {"app", "."}, "b": {"."}}; !reflect.DeepEqual(got, want) {
		t.Errorf("builds = %v, want %v", got, want)
	}
}

// TestSettlePlain: of two files with one path in modules of one name the first by path stays.
func TestSettlePlain(t *testing.T) {
	root := tree(t, map[string]string{"services/a/src/Main.java": "", "libs/a/src/Main.java": "", "services/a/src/X.java": "", "vendor/a/src/Main.java": ""})
	roots, err := FindRoots(root, true, nil)
	must(t, err)
	again, err := FindRoots(filepath.Join(root, "libs"), true, nil) // the same files from a second input are no clash
	must(t, err)
	roots, clashes := SettlePlain(append(roots, again...))
	var files, notes []string
	for _, r := range roots {
		for _, f := range r.Files() {
			files = append(files, relSlash(root, f))
		}
	}
	for _, c := range clashes {
		notes = append(notes, relSlash(root, c.Kept)+" "+relSlash(root, c.Dropped))
	}
	sort.Strings(files)
	if got := strings.Join(files, " "); got != "libs/a/src/Main.java services/a/src/X.java" {
		t.Errorf("files = %s", got)
	}
	if want := []string{"libs/a/src/Main.java services/a/src/Main.java", "libs/a/src/Main.java vendor/a/src/Main.java"}; !reflect.DeepEqual(notes, want) {
		t.Errorf("clashes = %v", notes)
	}
}

func TestPackageClause(t *testing.T) {
	for src, want := range map[string]string{
		"":                      "",
		"package a.b.c;":        "a.b.c",
		"package a.b\nimport x": "a.b",
		"\uFEFFpackage a;":      "a",
		"/* package no; */ // package no;\r\npackage /* x */ a . b /* y */ ;": "a.b",
		"/* outer /* inner */ package no */ package a":                        "a",
		"@file:JvmName(\"a)\\\"b\")\n@file:[A B(1)]\npackage k.x":             "k.x",
		"@Deprecated package a;":                                              "a",
		"@a.b.C(value = ')', x = @D(\"(\")) package z;":                       "z",
		"#!/usr/bin/env kotlin\npackage s":                                    "s",
		"package com.`in`.x":                                                  "com.in.x",
		"package größe.ä;":                                                    "größe.ä",
		"packages a;":                                                         "",
		"import a.b;\npackage c;":                                             "",
		"class A {}":                                                          "",
		"/* never closed":                                                     "",
		"@A(":                                                                 "",
		"@":                                                                   "",
		"package":                                                             "",
		"package a.":                                                          "a",
	} {
		if got := packageClause(src, strings.Contains(src, "inner")); got != want {
			t.Errorf("%q: %q, want %q", src, got, want)
		}
	}
	// Java's comments do not nest.
	if got := packageClause("/* a /* b */ package p;", false); got != "p" {
		t.Errorf("a Java comment nests: %q", got)
	}
}

// TestSettlePlainOverlap: an input below another one changes nothing about the files both scan, whatever their order.
func TestSettlePlainOverlap(t *testing.T) {
	root := tree(t, map[string]string{"a/src/p/A.java": "package p;", "a/p/B.java": "package p;", "it/src/itTest/java/q/C.java": "package q;"})
	settle := func(inputs ...string) []Root {
		var roots, used []Root
		for _, in := range inputs {
			r, err := FindRoots(filepath.Join(root, filepath.FromSlash(in)), true, nil)
			must(t, err)
			roots = append(roots, r...)
		}
		roots, _ = SettlePlain(roots)
		for _, r := range roots {
			if in := r.input; in == "" || in == root {
				used = append(used, r)
			} else {
				t.Errorf("%v: %s belongs to %s", inputs, r.Dir, in)
			}
		}
		return used
	}
	want := settle(".")
	for _, inputs := range [][]string{{"a/src/p", "."}, {".", "a/src/p"}, {"a", "a/src", "."}, {"it/src/itTest/java/q", "."}} {
		if got := settle(inputs...); !reflect.DeepEqual(got, want) {
			t.Errorf("%v: %+v, want %+v", inputs, got, want)
		}
	}
}

// TestSettlePlainTopFolder: the top folder is wider than a folder in it.
func TestSettlePlainTopFolder(t *testing.T) {
	top := string(filepath.Separator)
	file := filepath.Join(top, "app", "A.java")
	narrow, wide := newPlainRoot(filepath.Join(top, "app"), filepath.Join(top, "app")), newPlainRoot(top, filepath.Join(top, "app"))
	narrow.files, wide.files = []string{file}, []string{file}
	if roots, _ := SettlePlain([]Root{narrow, wide}); len(roots) != 1 || roots[0].input != top {
		t.Errorf("roots %+v", roots)
	}
}

// TestSettlePlainOwnedBySet: a file an earlier input scans in a src/<set>/java folder is no clash.
func TestSettlePlainOwnedBySet(t *testing.T) {
	root := tree(t, map[string]string{"shop/src/main/java/com/acme/X.java": "package com.acme;", "zother/com/acme/X.java": ""})
	var roots []Root
	for _, in := range []string{"shop", "shop/src/main/java/com", "zother/com"} {
		r, err := FindRoots(filepath.Join(root, filepath.FromSlash(in)), true, nil)
		must(t, err)
		roots = append(roots, r...)
	}
	roots, clashes := SettlePlain(roots)
	if len(clashes) != 0 || len(roots) != 2 {
		t.Errorf("roots %+v, clashes %v", roots, clashes)
	}
}
