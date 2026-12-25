"""Models from before format 1 (spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md).

Usage: python3 -I test/checks/format.py old <deps.json> <old.json>              writes the model as a version before format 1 did
       python3 -I test/checks/format.py set <deps.json> <new.json> <format>     writes the model with another format
       python3 -I test/checks/format.py key <deps.json> <new.json> <old> <new>  writes the model with one key changed
       python3 -I test/checks/format.py skipped <deps.json> <module>=<language>=<text in the reason> ...
       python3 -I test/checks/format.py eco <deps.json> <external package or type> <ecosystem,...>
       python3 -I test/checks/format.py reports <old.report> <new.report>       a model without format gives the same report but for what it does not say
"""
import json
import sys


def fail(msg):
    print(f"FAIL format.py {sys.argv[2]}: {msg}")
    sys.exit(1)


what, model, *args = sys.argv[1:]
data = json.load(open(model, encoding="utf-8"))
if what == "old":
    del data["format"], data["skipped"]
    for n in data["nodes"]:
        for field in ("key", "lang", "eco"):
            n.pop(field, None)
    for a in data["analysis"]:
        a.pop("declared", None)
elif what == "reports":
    new = json.load(open(args[0], encoding="utf-8"))
    if data["gaps"]["skipped"] is not None or data["gaps"]["versions"] is not None:
        fail(f"the report of a model without format has the gaps {data['gaps']}")
    data["gaps"].update(skipped=[], versions=new["gaps"]["versions"])
    for a in new["model"]["analysis"]:
        a.pop("declared", None)
    if data != new:
        fail("a model without format gives another report")
elif what == "set":
    data["format"] = int(args[1])
elif what == "key":
    hits = [n for n in data["nodes"] if n.get("key") == args[1]]
    if len(hits) != 1:
        fail(f"{len(hits)} elements with the key {args[1]}")
    hits[0]["key"] = args[2]
elif what == "skipped":
    want = [a.split("=", 2) for a in args]
    got = data.get("skipped")
    if [[s["module"], s["language"]] for s in got or []] != [w[:2] for w in want] or not all(w[2] in s["reason"] for s, w in zip(got, want)):
        fail(f"skipped {got}, expected {want}")
elif what == "eco":
    got = [n.get("eco") for n in data["nodes"] if n["k"] in ("ext-package", "ext-type") and n.get("q", n["n"]) == args[0]]
    if got != [args[1].split(",")]:
        fail(f"{args[0]}: ecosystems {got}, expected one element with {args[1]}")
else:
    fail(f"unknown argument {what}")
if what in ("old", "set", "key"):
    json.dump(data, open(args[0], "w", encoding="utf-8"), ensure_ascii=False)
