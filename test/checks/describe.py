"""The text of `depviewer describe` (spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md).

Usage: describe.py <architecture file> <text> [<max lines>]
  The text names every group by its id and its name, the order of each layers rule and every rule
  by its id, in at most <max lines> lines (default 30).
"""
import json
import sys

arch = json.load(open(sys.argv[1], encoding="utf-8"))
text = open(sys.argv[2], encoding="utf-8").read()
most = int(sys.argv[3]) if len(sys.argv) > 3 else 30
lines = text.splitlines()
failures = []
if len(lines) > most:
    failures.append(f"{len(lines)} lines, at most {most} allowed")
for view in arch.get("views", []):
    for g in view.get("groups", []):
        for word in (g["id"], g.get("name", g["id"])):
            if word not in text:
                failures.append(f"group {g['id']}: {word!r} is not named")
    for r in view.get("rules", []):
        if not any(line.startswith(f"  {r['id']} ({r['kind']}") for line in lines):
            failures.append(f"rule {r['id']} ({r['kind']}) has no line of its own")
        if r["kind"] == "layers" and " > ".join(r["order"]) not in text:
            failures.append(f"rule {r['id']}: the layer order {' > '.join(r['order'])} is not named")
if failures:
    print("FAIL describe:\n  " + "\n  ".join(failures) + "\n--- text:\n" + text)
    sys.exit(1)
print(f"ok describe ({len(lines)} lines)")
