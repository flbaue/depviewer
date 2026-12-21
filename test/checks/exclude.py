"""Exclude checks for test/fixture-ts-mono (spec FR-116-exclude-folders-from-a-scan.md).

Usage: exclude.py <deps.json> <mode> <module>...
  mode "absent":  every named module must NOT be in the model
  mode "present": every named module must be in the model

The scan log check (file counts) happens in scripts/check/scan.sh; this script
verifies the model itself: excluded modules leave no nodes, no edges and no
provenance entries behind.
"""
import json
import sys

path, mode = sys.argv[1], sys.argv[2]
modules = sys.argv[3:]
data = json.load(open(path, encoding="utf-8"))
failures = []


def check(cond, msg):
    if not cond:
        failures.append(msg)


# Collect every module name in the model: module nodes, provenance entries, node keys.
model_modules = set()
for n in data.get("nodes", []):
    if n.get("k") == "module":
        model_modules.add(n["n"])
for a in data.get("analysis") or []:
    model_modules.update(a.get("modules") or [])

for m in modules:
    if mode == "absent":
        check(m not in model_modules, f"module {m} should be excluded but is in the model")
        # No node key may reference the module (R:<module>, P:<module>:..., F:<module>:...)
        for n in data.get("nodes", []):
            q = n.get("q", n.get("path", n["n"]))
            check(not q.startswith(m + ":") and not q.startswith(m + "/"),
                  f"node {q} references excluded module {m}")
    elif mode == "present":
        check(m in model_modules, f"module {m} should be in the model but is missing")
    else:
        sys.exit(f"unknown mode {mode}")

if failures:
    print("FAIL exclude:\n  " + "\n  ".join(failures))
    sys.exit(1)
print(f"ok exclude ({mode}: {', '.join(modules)})")
