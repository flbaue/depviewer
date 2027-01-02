package arch

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/flbaue/depviewer/internal/jsonv"
)

// TestPlaces: the violations of a rule from one file to another are one place, and an entry of a baseline is read
// without its code (FR-154).
func TestPlaces(t *testing.T) {
	_, g, _, vs := rulesFixture(t)
	var got []string
	for _, p := range Places(append(vs, vs[0]), g) {
		got = append(got, fmt.Sprintf("%s %s %q %s %d", p.View, p.Rule, p.What, p.At, p.Count))
	}
	for _, f := range []string{"v|r|T:m:a.Old#run(int, long)|XT:java.sql.Date", "v|r|cycle:P:m:a,T:m:b.B<K,V>,F:m:src/c.ts", "v|r|R:m", "odd", "v|r|S:x",
		"v|r|F:m:a|b.ts|F:m:src/c.ts", "v|r|F:m:c.ts|XT:a|b", "v|r|cycle:F:m:a|b.ts,F:m:c|d,e.ts"} {
		p := PlaceOf(f)
		got = append(got, fmt.Sprintf("%s %s %q", p.View, p.Rule, p.What))
	}
	want := []string{
		`layers all-grouped "package com.example.app is in no group" src/main/java/com/example/app/Main.java 1`,
		`layers layering "Order.java → OrderService.java" src/main/java/com/example/domain/Order.java:25 2`,
		`layers no-pkg-cycles "cycle com.example.domain, com.example.service" src/main/java/com/example/domain/Order.java:25 1`,
		`layers all-grouped "package com.example.infra is in no group" src/main/java/com/example/infra/InMemoryOrderRepository.java 1`,
		`layers all-grouped "package com.example.notify is in no group" src/main/kotlin/com/example/notify/Notifications.kt 1`,
		`v r "a.Old#run(int, long) → java.sql.Date"`, `v r "cycle a, b.B<K,V>, src/c.ts"`, `v r "m"`, `  "odd"`, `v r "S:x"`,
		`v r "a|b.ts → src/c.ts"`, `v r "c.ts → a|b"`, `v r "cycle a|b.ts, c|d,e.ts"`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestPlacesOutside: violations from one file to several types of an external package are one place, with each line
// once (FR-158).
func TestPlacesOutside(t *testing.T) {
	g := NewGraph(parseModelObject(t, `{"nodes": [{"n": "m", "k": "module"}, {"n": "A.java", "k": "file", "p": 0, "path": "a/A.java"}, {"n": "A", "k": "class", "p": 1, "q": "a.A"},
		{"n": "External", "k": "ext-root"}, {"n": "util", "k": "ext-package", "p": 3, "q": "java.util"}, {"n": "List", "k": "ext-type", "p": 4, "q": "java.util.List"},
		{"n": "Map", "k": "ext-type", "p": 4, "q": "java.util.Map"}, {"n": "io", "k": "ext-package", "p": 3, "q": "java.io"}, {"n": "B", "k": "class", "p": 1, "q": "a.B"}],
		"edgeKinds": ["uses"], "edges": [[2, 5, 0, 2, [9, 3]], [2, 6, 0, 1, [3]], [8, 6, 0, 1, [12]], [2, 7, 0, 1, [4]]]}`))
	v := loadView(t, `{"version": 1, "views": [{"id": "v", "groups": [{"id": "a", "name": "A", "match": ["package:a", "path:a/**"]}], "rules": [{"id": "r", "kind": "allow-only", "from": "a", "to": "a"}]}]}`)
	var got []string
	for _, p := range Places(Check(v, g, Resolve(v, g.Nodes)), g) {
		got = append(got, fmt.Sprintf("%s %s %d %s", p.What, p.At, p.Count, jsonv.Write(p.Found(g).Get("edges"))))
	}
	if x := PlaceOf("v|r|a.A|a.B").Found(g); x != nil {
		t.Errorf("a place without its violations has the entry %s", jsonv.Write(x))
	}
	want := []string{"A.java → java.util a/A.java:3, 9, 12 3 [[2,5],[2,6],[8,6]]", "A.java → java.io a/A.java:4 1 [[2,7]]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestDroppedPlaces: entries of a baseline show like the places that are still there, by file and external package, and
// those of one place are one. Without its code an entry has the name of its type (FR-154).
func TestDroppedPlaces(t *testing.T) {
	_, g, _, _ := rulesFixture(t)
	const order, prices = "T:fixture:com.example.domain.Order", "T:fixture:com.example.service.PriceCalculator"
	var got []string
	for _, p := range DroppedPlaces([]string{
		"v|r|" + order + "#total()|" + prices + "#gross(double)", "v|r|" + order + "#gone(int, long)|" + prices, "v|other|" + order + "|" + prices,
		"v|r|T:m:a.b.Old.Inner#run(int, long)|XT:java.sql.Date", "v|r|F:m:src/c.ts#f|XP:java.net.http", "v|r|T:m:a.b.Old<K,x.V>|T:m:main.run", "v|r|T:m:x/cart.Cart.Reset|T:m:a|b.C",
		"v|r|cycle:P:m:a,P:m:b", "v|r|P:m:a.b", "odd",
	}, g) {
		got = append(got, fmt.Sprintf("%s %s %q %d", p.View, p.Rule, p.What, p.Count))
	}
	want := []string{
		`v r "Order.java → OrderService.java" 2`, `v other "Order.java → OrderService.java" 1`, `v r "Old.Inner → java.sql" 1`, `v r "c.ts → java.net.http" 1`,
		`v r "Old<K,x.V> → run" 1`, `v r "Cart.Reset → C" 1`, `v r "cycle a, b" 1`, `v r "a.b" 1`, `  "odd" 1`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestDroppedFiles: in TypeScript and Dart the key of a type has its file, so an entry without its code has the name of
// the file, and is one with an entry whose code is there (FR-154).
func TestDroppedFiles(t *testing.T) {
	g := NewGraph(parseModelObject(t, `{"nodes": [{"n": "m", "k": "module"}, {"n": "a.ts", "k": "file", "p": 0, "path": "c#/a.ts"}, {"n": "Cart", "k": "class", "p": 1, "q": "c#/a.ts#Cart"},
		{"n": "b.ts", "k": "file", "p": 0, "path": "c#/b.ts"}, {"n": "External", "k": "ext-root"}, {"n": "(unresolved)", "k": "ext-package", "p": 4, "q": "(unresolved)"}, {"n": "?Here", "k": "ext-type", "p": 5, "q": "?Here"}],
		"edgeKinds": ["uses"], "edges": []}`))
	var got []string
	for _, p := range DroppedPlaces([]string{
		"v|r|T:m:c#/a.ts#Cart|F:m:c#/b.ts", "v|r|T:m:c#/a.ts#Cart#total()|F:m:c#/b.ts#f", "v|r|T:m:c#/a.ts#Gone#total()|T:m:c#/b.ts#Gone", "v|r|F:m:c#/a.ts##secret|F:m:c#/b.ts",
		"v|r|F:m:d#/a.ts#f|T:m:lib/src/cart.dart#Cart", "v|r|F:m:d#/b.ts#f|T:m:lib/src/cart.dart#Cart#add(int)", "v|r|F:m:c#/a.ts|XT:?Here", "v|r|F:m:c#/a.ts|XT:?com.example.Gone.run",
		"v|r|F:m:src/foo.java#pkg/bar.ts#f|F:m:gone.ts#Files#index.ts",
	}, g) {
		got = append(got, fmt.Sprintf("%s %d", p.What, p.Count))
	}
	want := []string{"a.ts → b.ts 4", "a.ts → cart.dart 1", "b.ts → cart.dart 1", "a.ts → (unresolved) 2", "bar.ts → gone.ts 1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
