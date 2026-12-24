"""Checks the copies of a class in several source sets (spec/wiki/functional-requirements/FR-131-keep-classes-with-the-same-name-in-different-source-sets.md).

Usage: python3 -I test/checks/sets.py <deps.json> <fact>...

A declaration is `<set>:<qualified name>`, in the file src/<set>/...; the set `*` is any set.
  errors=<n>             the model's errors; errors>0: at least one
  debug:a.Config         is in the model, once
  !main:a.Config         is not
  a:U -new-> a:C         the same, with an edge of this kind
  debug:a.U > debug:a.C  the first uses the second, or a member of it; ! for: does not
A name also stands for its members in a dependency. A method's name goes without its parameters.
"""
import json
import re
import sys

d = json.load(open(sys.argv[1], encoding="utf-8"))
nodes = d["nodes"]


def source_set(i):
    while nodes[i]["k"] != "file" and "p" in nodes[i]:
        i = nodes[i]["p"]
    parts = nodes[i].get("path", "").split("/")
    return parts[1] if parts[0] == "src" and len(parts) > 2 else ""


def key(i):
    return source_set(i), nodes[i].get("q", nodes[i]["n"]).split("(")[0]


def is_same(k, want, members):
    s, q = want.split(":", 1)
    return s in ("*", k[0]) and (k[1] == q or members and k[1].startswith(q + "."))


KINDS = ("module", "package", "file", "ext-root", "ext-package")
decls = [key(i) for i, n in enumerate(nodes) if n["k"] not in KINDS]
uses = [(key(e[0]), key(e[1])) for e in d["edges"]]
kinds = [d["edgeKinds"][e[2]] for e in d["edges"]]
failures = []
for fact in sys.argv[2:]:
    no, f = fact.startswith("!"), fact.lstrip("!")
    if f.startswith("errors="):
        ok = d["errors"] == int(f[7:])
    elif f == "errors>0":
        ok = d["errors"] > 0
    elif "-> " in f:
        a, kind, b = re.fullmatch(r"(.*) -(\w+)-> (.*)", f).groups()
        ok = any(k == kind and is_same(x, a, True) and is_same(y, b, True) for (x, y), k in zip(uses, kinds)) != no
    elif " > " in f:
        a, b = f.split(" > ")
        ok = any(is_same(x, a, True) and is_same(y, b, True) for x, y in uses) != no
    else:
        ok = sum(is_same(k, f, False) for k in decls) == (0 if no else 1)
    if not ok:
        failures.append(fact)
if failures:
    print(f"sets.py {sys.argv[1]}: errors {d['errors']}; not true:")
    print("".join(f"  - {f}\n" for f in failures) + "declarations:")
    print("".join(f"  {s}:{q}\n" for s, q in decls) + "dependencies:")
    print("".join(f"  {a[0]}:{a[1]} > {b[0]}:{b[1]}\n" for a, b in uses))
    sys.exit(1)
print(f"sets.py: ok ({len(sys.argv) - 2} facts)")
