package arch

import (
	"strings"
	"testing"
)

// copiesModel has the type app.Config once per source set, a type of its own, and a file with two types.
const copiesModel = `{"title":"app","edgeKinds":["uses"],"nodes":[
{"n":"app","k":"module"},
{"n":"a","k":"package","p":0,"q":"a"},
{"n":"Platform.kt","k":"file","p":1,"path":"src/commonMain/kotlin/a/Platform.kt"},
{"n":"Platform","k":"class","p":2,"q":"a.Platform"},
{"n":"Platform.jvm.kt","k":"file","p":1,"path":"src/jvmMain/kotlin/a/Platform.jvm.kt"},
{"n":"Platform","k":"typealias","p":4,"q":"a.Platform"},
{"n":"Orders.kt","k":"file","p":1,"path":"src/commonMain/kotlin/a/Orders.kt"},
{"n":"OrderService","k":"class","p":6,"q":"a.OrderService"},
{"n":"Repository","k":"class","p":6,"q":"a.Repository"},
{"n":"save()","k":"method","p":8,"q":"a.Repository.save()"}
],"edges":[]}`

// TestEmbedTypes: the viewer gets the pattern matches and exclusions of types (FR-132). Copies that share a
// key are told apart by their index in the model.
func TestEmbedTypes(t *testing.T) {
	embed := func(groups string) string {
		a, err := Load(writeTemp(t, "a.json", `{"views":[{"id":"v","groups":[`+groups+`],"assign":{}}]}`))
		if err != nil {
			t.Fatal(err)
		}
		out, err := ResolvedViews(a, copiesModel)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for _, c := range []struct{ groups, want string }{
		{`{"id":"infra","match":["type:a.Repository"]}`, `"matched":{"T:app:a.Repository":"infra"}`},
		{`{"id":"infra","match":["type:a.Platform@class"]}`, `"matched":{"#3":"infra"}`},
		{`{"id":"infra","match":["type:a.Platform"]}`, `"matched":{"#3":"infra","#5":"infra"}`},
		{`{"id":"app","match":["path:**/Orders.kt","!type:a.Repository"]}`, `"excluded":{"T:app:a.Repository":["app"]}`},
	} {
		if out := embed(c.groups); !strings.Contains(out, c.want) {
			t.Errorf("%s: no %s in %s", c.groups, c.want, out)
		}
	}
}
