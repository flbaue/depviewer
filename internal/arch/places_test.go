package arch

import (
	"fmt"
	"reflect"
	"testing"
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
