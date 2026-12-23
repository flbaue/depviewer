"""Checks a scan whose annotation processor crashed: its model holds the same elements and dependencies as
the scan without processors, and only its Java entry has errors for the crash
(spec/wiki/functional-requirements/FR-147-use-the-project-s-toolchain-on-every-scan.md).

Usage: python3 -I test/checks/crashed.py <without.json> <crashed.json> one|some

one: exactly one error more. some: at least one, as each of several javac runs counts its own crash.
"""
import json
import sys

without, crashed = (json.load(open(p, encoding="utf-8")) for p in sys.argv[1:3])
bad = [f"{k} differ" for k in ("nodes", "edges") if without[k] != crashed[k]]


def errors(model):
    return {a["language"]: a.get("errors", 0) for a in model["analysis"]}


old, new = errors(without), errors(crashed)
more = new.pop("java") - old.pop("java")
if more != 1 if sys.argv[3] == "one" else more < 1:
    bad.append(f"java has {more} errors more")
if old != new:
    bad.append(f"the errors of the other languages differ: {old} and {new}")
print("\n".join(bad), end="\n" if bad else "")
sys.exit(1 if bad else 0)
