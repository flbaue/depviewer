"""Checks of `depviewer query` on the fixture
(spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md).

Usage: query.py <dir>, with the JSON outputs scripts/check.sh writes there:
  path.json              path package:com.example.domain package:com.example.service
  dependents.json        dependents package:com.example.domain
  deps.json              dependencies package:com.example.domain
  deps-notests.json      the same with --no-tests on the model
  deps-scan-notests.json the same with --no-tests on a scan of test/fixture
  deps-file.json         the same with --no-tests --level file
  collection.json        dependents ext:java.util.Collection
  cycles.json            cycles --level package
  nopath.json            path package:com.example.service package:com.example.app (exit 1)
"""
import json
import os
import sys

failures = []


def check(cond, msg):
    if not cond:
        failures.append(msg)


d = sys.argv[1]
docs = {n[:-5]: json.load(open(os.path.join(d, n), encoding="utf-8")) for n in os.listdir(d) if n.endswith(".json")}


def names(doc):
    return sorted(e.get("path") if e["kind"] == "file" else e["q"] for e in doc["elements"])


# Criterion 1: one hop, domain -> service, with the call Order.total() -> PriceCalculator.gross(double).
p = docs["path"]["path"]
check([(h["from"]["q"], h["to"]["q"]) for h in p] == [("com.example.domain", "com.example.service")], f"path: {p}")
check(any(x["kind"] == "call" and x["from"]["q"] == "com.example.domain.Order.total()"
          and x["to"]["q"] == "com.example.service.PriceCalculator.gross(double)" for h in p for x in h["dependencies"]),
      "path: the call Order.total() -> PriceCalculator.gross(double) is missing")

# Criterion 2.
check(names(docs["dependents"]) == ["com.example.app", "com.example.domain.event", "com.example.infra",
                                    "com.example.notify", "com.example.service"], f"dependents: {names(docs['dependents'])}")

# Criterion 3: with and without --no-tests, on the model and on a scan.
for n in ("deps-notests", "deps-scan-notests"):
    check(names(docs[n]) == ["com.example.service", "java.lang", "java.util"], f"{n}: {names(docs[n])}")
check(names(docs["deps"]) == ["(unresolved)", "com.example.service", "java.lang", "java.util"], f"deps: {names(docs['deps'])}")
for e in docs["deps"]["elements"]:
    check(e["test"] == (e["q"] == "(unresolved)"), f"deps: {e['q']} test is {e['test']}")

# Criterion 4.
check(names(docs["deps-file"]) == ["java.lang", "java.util", "src/main/java/com/example/service/PriceCalculator.java"],
      f"deps --level file: {names(docs['deps-file'])}")

# Criterion 5.
check(names(docs["collection"]) == ["com.example.service"], f"dependents of java.util.Collection: {names(docs['collection'])}")
check([e["kind"] for e in docs["collection"]["elements"]] == ["package"], "dependents of an external are packages")

# Criterion 6.
cs = docs["cycles"]["cycles"]
check([sorted(m["q"] for m in c["members"]) for c in cs] == [["com.example.domain", "com.example.service"]], f"cycles: {cs}")
check(all(c["dependencies"] for c in cs), "cycles: no dependencies that close the cycle")

# Criterion 7 (the exit code is checked in check.sh): an empty path.
check(docs["nopath"]["path"] == [], f"no path: {docs['nopath'].get('path')}")

# Criterion 8: the fields of every document, element and dependency.
ELEMENT = {"key", "q", "kind", "test"}
DEP = {"from", "to", "kind", "lines", "count", "exact", "test"}


def dep_ok(x, where):
    check(set(x) == DEP, f"{where}: dependency fields {sorted(x)}")
    check("q" in x["from"] and "q" in x["to"] and set(x["from"]) <= {"q", "path"} and set(x["to"]) <= {"q", "path"},
          f"{where}: dependency ends {x['from']} {x['to']}")


def element_ok(e, where, deps=True):
    want = ELEMENT | {"dependencies"} if deps else ELEMENT
    check(want <= set(e) <= want | {"path"}, f"{where}: element fields {sorted(e)}")
    check(e["kind"] == "file" or not str(e.get("path", "")).startswith("?"), f"{where}: path {e.get('path')}")
    for x in e.get("dependencies", []):
        dep_ok(x, where)


for n, doc in docs.items():
    check(doc.get("format") == 1, f"{n}: format {doc.get('format')}")
    check(doc.get("title") == "fixture" and doc.get("generated"), f"{n}: title and generated")
    check([a.get("language") for a in doc.get("analysis") or []] == ["java", "kotlin"], f"{n}: analysis")
    for e in doc.get("elements", []):
        element_ok(e, n)
    check(all(e.get("path") for e in docs["deps-file"]["elements"] if e["kind"] == "file"), "file elements have a path")
    for h in doc.get("path", []):
        element_ok(h["from"], n, False)
        element_ok(h["to"], n, False)
        for x in h["dependencies"]:
            dep_ok(x, n)
    for c in doc.get("cycles", []):
        for m in c["members"]:
            element_ok(m, n, False)
        for x in c["dependencies"]:
            dep_ok(x, n)

if failures:
    print("\n".join("FAIL: " + f for f in failures))
    sys.exit(1)
print("ok")
