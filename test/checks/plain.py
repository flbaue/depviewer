"""The modules and files of Java and Kotlin sources outside every src/<set>/{java,kotlin} folder
(spec/wiki/functional-requirements/FR-117-scan-java-and-kotlin-files-outside-every-source-root.md,
spec/wiki/functional-requirements/FR-118-name-a-plain-source-roots-module-after-its-project-folder.md).

Usage: plain.py <model.json> [<module>:<path>[!]...]
  The model must hold exactly these files; "!" marks a test file.
       plain.py <model.json> --module <module> <folder>
  The module must hold exactly the .java files of <folder> (relative paths).
"""
import json
import os
import sys

model = json.load(open(sys.argv[1], encoding="utf-8"))
nodes = model["nodes"]


def module(n):
    while n["k"] != "module":
        n = nodes[n["p"]]
    return n["n"]


files = {(module(n), n["path"], bool(n.get("t"))) for n in nodes if n["k"] == "file"}
if sys.argv[2:3] == ["--module"]:
    name, folder = sys.argv[3:]
    got = {p for m, p, _ in files if m == name}
    want = {os.path.relpath(os.path.join(d, f), folder).replace(os.sep, "/") for d, _, fs in os.walk(folder) for f in fs if f.endswith(".java")}
else:
    got = {f"{m}:{p}{'!' if t else ''}" for m, p, t in files}
    want = set(sys.argv[2:])
if got != want or not want:
    sys.exit(f"FAIL plain: missing {sorted(want - got)}, not expected {sorted(got - want)}")
print(f"plain: {len(got)} files ok")
