"""Kotlin code that another version read than its modules declare, in the reports of check
(spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md).

  versions.py is <report.json> <used version, or none> [<entry>...]  the report has exactly these entries, each
        <declared, ? if unknown>|<source>|<modules, or * for any>|<text of the message and the fix>, and none
        has the text of a !|||<text>
  versions.py same <a.json> <b.json>            two reports have the same entries
  versions.py mcp <project> <rules> <report.json> <depviewer>  writes the report of the MCP tool check
"""
import json
import subprocess
import sys


def fail(msg):
    sys.exit("FAIL versions: " + msg)


def load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def check(path, used, *want):
    report = load(path)
    read = [a["version"] for a in report["model"]["analysis"] if a["language"] == "kotlin"]
    if read != ([] if used == "none" else [used]):
        fail(f"{path}: Kotlin was read with {read}, expected {used}")
    got = report["gaps"]["versions"]
    entries = [w.split("|", 3) for w in want]
    listed = [e for e in entries if e[0] != "!"]
    texts = [f"{v['message']} {v['fix'] or ''}" for v in got]
    ok = len(got) == len(listed) and not any(e[3] in t for e in entries if e[0] == "!" for t in texts)
    for (declared, source, modules, text), v, t in zip(listed, got, texts):
        ok = ok and v["used"] == used and v["source"] == source and text in t \
            and v["declared"] == (None if declared == "?" else declared) and modules in ("*", ",".join(v["modules"]))
    if not ok:
        fail(f"{path}: {json.dumps(got)}, expected {want}")


def same(a, b):
    x, y = load(a)["gaps"]["versions"], load(b)["gaps"]["versions"]
    if not x or x != y:
        fail(f"{b}: {json.dumps(y)}, expected {json.dumps(x)}")


def mcp(project, rules, out, binary):
    call = {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "check", "arguments": {"folders": [project], "rules": rules}}}
    run = subprocess.run([binary, "mcp"], input=json.dumps(call) + "\n", stdout=subprocess.PIPE, text=True, encoding="utf-8", check=True)
    with open(out, "w", encoding="utf-8") as f:
        f.write(json.loads(run.stdout.splitlines()[0])["result"]["content"][0]["text"])


{"is": check, "same": same, "mcp": mcp}[sys.argv[1]](*sys.argv[2:])
