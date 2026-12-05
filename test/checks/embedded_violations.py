"""Tells whether a viewer built with --views embeds the violations that check reports (FR-073).

Usage: embedded_violations.py <viewer.html> <report.json>

The report is `check --format json` with the same --rules file on the same project. Each embedded
violation is compared by rule, severity, kind and exactness, and by its edges as the qualified
names of their ends (the report's refs) or its keys (no-ungrouped). Exits 1 and prints both lists
when they differ.
"""
import json
import sys


def embedded(html, marker):
    start = html.index(marker) + len(marker)
    return json.JSONDecoder().raw_decode(html[start:].lstrip())[0]


def from_viewer(path):
    html = open(path, encoding="utf-8").read()
    nodes = embedded(html, "const EMBEDDED = ")["nodes"]
    views = embedded(html, "const EMBEDDED_VIEWS = ")
    found = []
    for view in views["views"]:
        for v in view.get("violations") or []:
            head = [v["rule"], v["severity"], v["kind"], v["exact"]]
            if "keys" in v:
                found.append(head + sorted(v["keys"]))
            else:
                found.append(head + sorted([nodes[f].get("q"), nodes[t].get("q")] for f, t in v["edges"]))
    return sorted(map(json.dumps, found))


def from_report(path):
    found = []
    for v in json.load(open(path, encoding="utf-8"))["violations"]:
        head = [v["rule"], v["severity"], v["kind"], v["exact"]]
        if v["kind"] == "no-ungrouped":
            found.append(head + [v["from"]["key"]])
        else:
            # A ref of an edge violation leaves out an end that is the violation's own.
            ends = [v.get("from", {}).get("q"), v.get("to", {}).get("q")]
            found.append(head + sorted([r.get("from", ends[0]), r.get("to", ends[1])] for r in v["refs"]))
    return sorted(map(json.dumps, found))


def main(args):
    viewer, report = from_viewer(args[0]), from_report(args[1])
    if viewer != report:
        print("embedded:\n  " + "\n  ".join(viewer) + "\nreported:\n  " + "\n  ".join(report))
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
