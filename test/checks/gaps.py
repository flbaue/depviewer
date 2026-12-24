"""The gaps of a scan in the reports of check
(spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md).

  gaps.py report <report.json> <gaps as JSON>    the report has exactly these gaps, a reason
                                                 without its advice in parentheses
  gaps.py same <a.json> <b.json>                 two reports have the same gaps and violations
  gaps.py limit <model.json> <file> [<name>...]  the file is in the model, and nothing in it depends
                                                 on an element other than those named
  gaps.py mcp <project> <report.json> <command>  the MCP server started by the command: its check of
                                                 the project returns the gaps of the CLI's report and
                                                 an error for an invalid architecture file, and
                                                 update_baseline writes only with allowIncomplete
"""
import json
import os
import subprocess
import sys


def fail(msg):
    sys.exit("FAIL gaps: " + msg)


def load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def report(path, want):
    got = load(path)["gaps"]
    for s in got["skipped"]:
        s["reason"] = s["reason"].split(" (")[0]  # without the advice, which names versions
    if got != json.loads(want):
        fail(f"{path}: {json.dumps(got)}, expected {want}")


def same(a, b):
    x, y = load(a), load(b)
    for field in ("gaps", "violations"):
        if x[field] != y[field]:
            fail(f"{field} differ: {json.dumps(x[field])} and {json.dumps(y[field])}")


def limit(model, name, *targets):
    m = load(model)
    nodes = m["nodes"]
    files = [i for i, n in enumerate(nodes) if n["k"] == "file" and n["n"] == name]
    if not files:
        fail(f"{model}: no file {name}")

    def inside(i):
        while i is not None and i != files[0]:
            i = nodes[i].get("p")
        return i is not None

    for e in m["edges"]:
        if inside(e[0]) and nodes[e[1]]["n"] not in targets:
            fail(f"{model}: {nodes[e[0]]['n']} depends on {nodes[e[1]]['n']}: no known limit any more, see internal/arch/gaps.go")


def mcp(project, cli, *command):
    server = subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8")

    def call(tool, arguments):
        server.stdin.write(json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": tool, "arguments": arguments}}) + "\n")
        server.stdin.flush()
        result = json.loads(server.stdout.readline())["result"]
        return result["isError"], result["content"][0]["text"]

    error, text = call("check", {"folders": [project]})
    if error or json.loads(text)["gaps"] != load(cli)["gaps"]:
        fail(f"mcp check: {text}")
    broken = os.path.join(project, "broken.json")
    with open(broken, "w", encoding="utf-8") as f:
        f.write('{"version": 2}')
    error, text = call("check", {"folders": [project], "rules": broken})
    os.remove(broken)
    if not error or "version 2" not in text:
        fail(f"mcp check with an invalid architecture file: {text}")
    baseline = os.path.join(project, "mcp-baseline.json")
    error, text = call("update_baseline", {"folders": [project], "baseline": baseline})
    if not error or os.path.exists(baseline) or "shop (dart)" not in text:
        fail(f"mcp update_baseline: {text}")
    error, text = call("update_baseline", {"folders": [project], "baseline": baseline, "allowIncomplete": True})
    if error or len(load(baseline)) != 1:
        fail(f"mcp update_baseline with allowIncomplete: {text}")
    os.remove(baseline)
    server.stdin.close()
    server.wait(timeout=60)


MODES = {"report": report, "same": same, "limit": limit, "mcp": mcp}
MODES[sys.argv[1]](*sys.argv[2:])
