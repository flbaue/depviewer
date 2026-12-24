"""Model checks for test/fixture-go (spec/wiki/functional-requirements/FR-053-analyse-go.md and children).

Usage: python3 -I test/checks/go.py <deps.json>
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402

c = Checker(sys.argv[1])
check, node, edge, nodes = c.check, c.node, c.edge, c.nodes

SHOP, UTIL, TOOL, NEST = "example.com/shop", "example.com/util", "example.com/toolkit", "example.com/shop/nested"
CART, MAIN, COST = SHOP + "/cart", SHOP + ".main", SHOP + ".cost"

# --- provenance and structure --------------------------------------------------
c.analysis("go", [SHOP, UTIL, TOOL, NEST], "go", True, "depviewer-go-extractor", unloaded=1)
# the three missing packages (each once, also .../v2, whose name go/types cannot know), the typo
# strings.Contans in status.go and undefinedInTest in cart/typo_test.go, and toonew, which does not load
check(c.data.get("errors") == 6, f"errors should be 6, got {c.data.get('errors')}")
check(c.data.get("edgeKinds") == ["uses", "extends", "implements", "call", "new", "access"], "edgeKinds changed")
for m in (SHOP, UTIL, TOOL, NEST):
    check(nodes[node(m, "module")].get("p") is None, f"module {m} must be a root")
c.parents_first()

pkg = node("cart", "package")
check(nodes[pkg].get("sep") == "/", "folder packages must be marked with sep '/'")
check(nodes[node("cart/cart.go", "file")]["p"] == pkg, "file must sit in its folder's package")
check(nodes[node("main.go", "file")]["p"] == node(SHOP, "module"), "root file sits in the module's root package")
check(nodes[node("cart/cart_test.go", "file")].get("t") == 1, "internal test file not flagged")
check(nodes[node("cart/ext_test.go", "file")].get("t") == 1, "external test file not flagged")
check(nodes[node("cart/ext_test.go", "file")]["p"] == pkg, "external test package sits in its folder's package")

# FR-110: excluded and skipped files are not in the model.
for absent in ("cart/windows.go", "cart/cgo.go", "cart/testdata/ignored.go", "cart/_hidden/hidden.go", "broken/broken.go"):
    check(absent not in c.by_q, f"{absent} must not be in the model")
check("example.com/toonew" not in c.by_q, "the module whose go line needs a newer Go must be skipped")
node("broken/ok.go", "file")          # the rest of the broken package is in the model
check(nodes[node("nested.go", "file")]["p"] == node(NEST, "module"), "nested.go must sit in its own module, not in example.com/shop")

# --- FR-111: declarations map to model elements --------------------------------
node(CART + ".Cart", "class")
node(CART + ".Priced", "interface")
node(CART + ".Priced.Price", "method")
node(CART + ".Item", "class")
node(CART + ".Item.Label", "method")
node(CART + ".Alias", "typealias")
node(CART + ".Total", "class")
check(nodes[node(CART + ".Cart.Price", "method")]["p"] == node(CART + ".Cart"),
      "method in the type's file must be a child of the type")
check(nodes[node(CART + ".Cart.Reset", "method")]["p"] == node("cart/extra.go"),
      "method in another file must be a top-level method T.M of that file")
check(nodes[node(CART + ".Cart.Reset")]["n"] == "Cart.Reset()", "a method in another file is named T.M()")
for q in (CART + ".Cart.Price", CART + ".Item.Label", UTIL + ".List.Push"):
    check(nodes[node(q)]["n"] == q.rsplit(".", 1)[1] + "()", f"a method in its type's file is named M(), got {nodes[node(q)]['n']}")
check(nodes[node(CART + ".Cart.Item", "field")]["p"] == node(CART + ".Cart"), "embedded field must sit in the struct")
check(nodes[node(CART + ".Cart.Discount", "field")]["p"] == node(CART + ".Cart"), "struct field must sit in the struct")
node(MAIN, "method")
node(COST, "method")
node(UTIL + ".Format", "method")
check(nodes[node(UTIL + ".Format")]["p"] == node("util.go"), "package-level function must sit in its file")
check(nodes[node(UTIL + ".DefaultUnit", "field")]["p"] == node("util.go"), "package-level var must sit in its file")
node(UTIL + ".MaxItems", "field")
node(UTIL + ".Celsius", "class")
node(UTIL + ".hidden", "method")
node("example.com/shop/cart.TestCart", "method")
node("example.com/shop/cart_test.TestExternal", "method")   # external test package uses its own path
check(nodes[node(CART + ".Exported", "method")].get("v") == "+", "exported name not '+'")
check(nodes[node(UTIL + ".hidden")].get("v") == "~", "unexported name not '~'")

# --- FR-112: dependencies from the type checker --------------------------------
edge(CART + ".Cart", CART + ".Item", "extends")                       # embedding
edge(COST, CART + ".Priced.Price", "call")                          # call through an interface
edge(MAIN, CART + ".Item.Label", "call")                            # promoted method
edge(MAIN, CART + ".Cart", "new")                                     # &cart.Cart{}
edge("example.com/shop/cart.TestCart", CART + ".Cart", "new")    # new(Cart)
edge(MAIN, UTIL + ".DefaultUnit", "access")                           # package-level variable of another package
edge(CART + ".Cart.Add", UTIL + ".DefaultUnit", "access")
edge(MAIN, UTIL + ".Format", "call")                                  # cross-module call links to the declaration
edge(MAIN, UTIL + ".Celsius", "uses")                                 # conversion
edge("cart/cart.go", CART + ".Priced", "uses")                        # var _ Priced = ...
edge("cart/cart.go", CART + ".Cart", "uses")                          # ... = (*Cart)(nil)
edge(MAIN, "fmt.Println", "call")
edge(MAIN, "net/http.MethodGet", "access")
node("fmt.Println", "ext-type")
node("net/http.MethodGet", "ext-type")
node("example.com/vendored.Do", "ext-type")                           # the vendored module is an external by import path
node("example.com/missing/thing.Name", "ext-type")                    # the missing module likewise
check(not any(k[2] == "implements" for k in c.edges), "Go has no implements edges")

# A type several names share counts for each of them, one call that gives all their values for the file (ISS-031).
SV = CART + "."
for n in ("sharedA", "sharedB", "Shared.first", "Shared.second"):
    edge(SV + n, CART + ".Item", "uses")
edge("cart/shared.go", CART + ".pair", "call")
for n in ("left", "right"):
    edge(SV + n, CART + ".pair", "call", present=False)
edge(SV + "only", CART + ".pair", "call")               # the other name is blank
edge(SV + "own1", CART + ".one", "call")                # a value of its own
edge(SV + "own2", CART + ".two", "call")
edge(SV + "own1", CART + ".two", "call", present=False)
edge(SV + "own3", CART + ".two", "call", present=False)   # the value of the blank name
edge("cart/shared.go", CART + ".two", "uses")

# Generics: a method on a generic receiver is a child of its type; type parameters and local types
# give no edge, not even to a package-level type of the same name.
LIST, T = UTIL + ".List", UTIL + ".T"
node(LIST, "class")
check(nodes[node(LIST + ".Push", "method")]["p"] == node(LIST), "method on a generic receiver must be a child of its type")
edge(UTIL + ".Map", T, "uses", present=False)
edge(UTIL + ".Local", T, "new", present=False)
edge(UTIL + ".Local", T, "uses", present=False)
edge(UTIL + ".OnlyC", UTIL + ".Celsius", "uses")                  # a constraint's type element
edge(UTIL + ".OnlyC", UTIL + ".Celsius", "extends", present=False)
edge(UTIL + ".Anon", T, "uses")                                    # embedded in an anonymous struct
edge(UTIL + ".Anon", T, "extends", present=False)
# FR-111: a method on an alias in the type's file is a child of the type the alias names, and every
# init is kept, apart from a function whose name is init followed by the init's line.
check(nodes[node(UTIL + ".Celsius.Kelvin", "method")]["p"] == node(UTIL + ".Celsius"), "a method on an alias must be a child of its type")
check(len([n for n in nodes if n.get("q") == UTIL + ".init"]) == 1, "the init of util.go is missing or merged")
node(UTIL + ".init32", "method")

# Fields: the struct a field belongs to decides the target; blank fields give no node.
ORDER = CART + ".Order"
edge(CART + ".OrderName", ORDER + ".Name", "access")
edge(CART + ".OrderName", CART + ".Item.Name", "access", present=False)
edge(CART + ".NewOrder", ORDER + ".Name", "access")              # written in a composite literal
check(not any(n["n"] == "_" for n in nodes), "blank fields must give no node")
edge(ORDER, CART + ".Item", "extends")                             # embedded through a pointer
edge(ORDER, LIST, "extends")                                       # embedded generic type of another package
check(nodes[node(ORDER + ".List", "field")]["p"] == node(ORDER), "embedded generic field must be named by its type")
edge(CART + ".Limit", UTIL + ".MaxItems", "access")                # from the variable, not its file
edge("cart/order.go", UTIL + ".MaxItems", "access", present=False)

# FR-110: a folder named build is a package of the module like any other.
check(nodes[node("build/build.go", "file")]["p"] == node("build", "package"), "build/build.go must sit in the package build")
edge(SHOP + ".run", SHOP + "/build.Run", "call")
check(UTIL + ".Tagged" not in c.by_q, "a file whose build tag the user did not set must not be in the model")

# FR-112: calling a function held in a package-level variable reads the variable.
edge(SHOP + ".run", UTIL + ".Handler", "access")
edge(SHOP + ".run", UTIL + ".Handler", "uses", present=False)
# A typo in a package that resolved gives no external: the type error counts, nothing else.
check("strings.Contans" not in c.by_q, "a name missing from a resolved package must not become an external")
check(not any(c.nodes[t]["n"] == "error" for s, t, _ in c.edges if s == c.by_q.get(UTIL + ".Check")),
      "the predeclared error gives no edge")
node(UTIL + ".Check", "method")

# FR-110: generated code with //line directives is in the model, at its lines in this file.
gen = node("gen.go", "file")
parse = nodes[node(UTIL + ".Parse", "method")]
check(parse["p"] == gen and parse["l"] == 9, f"Parse must sit in gen.go at line 9, got line {parse.get('l')}")
edge(UTIL + ".Parse", UTIL + ".MaxItems", "access")
check(not any(n["n"] in ("_", "_()") for n in nodes), "blank functions and types must give no node")
# FR-112: imports give no edge: util.go's own edges come only from its declarations.
check(not any(s == node("util.go") for s, _, _ in c.edges), "util.go must have no edge of its own (imports give none)")

# Workspace modules link both ways, whatever order discovery finds them in (FR-053).
edge(UTIL + ".Price", SHOP + "/money.Amount", "uses")

# A module no go.work joins with util sees util as an external, as go build does (FR-053).
def edges_from(q):
    f = c.by_q.get(q)
    return [(nodes[t], k) for (s, t, k) in c.edges if s == f]
nested_out = edges_from(NEST + ".Nested")
check(any(n["k"] == "ext-type" and c.qname(n) == UTIL + ".Format" and k == "call" for n, k in nested_out),
      f"{NEST}.Nested must call the external {UTIL}.Format, got {[(c.qname(n), n['k'], k) for n, k in nested_out]}")
check(not any(n["k"] != "ext-type" for n, k in nested_out), "a module outside the go.work must not link into util")

# Members of types of other packages give an external named by the type (FR-112).
edge(SHOP + ".status", "net/http.Response", "access")
edge(SHOP + ".replace", "strings.Replacer", "call")
check("net/http.StatusCode" not in c.by_q and "strings.Replace" not in c.by_q, "external members must be named by their type")
node("example.com/missing/other/v2.Name", "ext-type")              # a missing module with a major version suffix
node("example.com/missing/api/v1.Default", "ext-type")             # a missing package named by its last element, v1
check(sorted((c.qname(n), k) for n, k in edges_from(UTIL + ".Sum")) == [(UTIL + ".MaxItems", "access")],
      f"util.Sum must only read MaxItems (a local variable gives no edge), got {edges_from(UTIL + '.Sum')}")
check(sorted((c.qname(n), k) for n, k in edges_from(UTIL + ".NewLimit")) == [(UTIL + ".Limit", "access")],
      f"new(Limit) reads Limit and creates nothing, got {edges_from(UTIL + '.NewLimit')}")
edge(SHOP + ".method", "net/http.Request", "access")                 # a field read through an alias of *http.Request
check(not any(c.qname(c.nodes[t]) in ("error", "builtin.error") for _, t, _ in c.edges), "predeclared identifiers give no edge")

c.finish("go", skipped=["example.com/toonew"])
