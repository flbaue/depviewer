"""The option classes of the MCP tools (spec/wiki/functional-requirements/FR-163-read-compiled-classes-over-mcp.md).

Usage: mcp_classes.py <dir> <project> <command...>
  Starts <command...> (the core with `mcp`) and calls its tools on <project>, a built copy of
  test/fixture with its classes in target/classes. <dir> holds rules.json and check.json, the report
  of check --classes --cp <classes> --format json with these rules.
"""
import json
import os
import subprocess
import sys

DIR, PROJECT, CMD = sys.argv[1], sys.argv[2], sys.argv[3:]
RULES = os.path.join(DIR, "rules.json")
CP = {"folders": [PROJECT], "classpath": os.path.join(PROJECT, "target", "classes")}
MEMBER = "com.example.notify.NotificationService.register(Notifier)"

proc = subprocess.Popen(CMD, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, encoding="utf-8")


def call(name, arguments):
    """The JSON a tool answers with, without the time of its scan."""
    msg = {"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": name, "arguments": arguments}}
    proc.stdin.write(json.dumps(msg) + "\n")
    proc.stdin.flush()
    result = json.loads(proc.stdout.readline()).get("result", {})
    if result.get("isError") is not False:
        sys.exit(f"FAIL mcp_classes: {name}: {result}")
    return untimed(json.loads(result["content"][0]["text"]))


def untimed(data):
    data.pop("generated", None)
    if isinstance(data.get("model"), dict):
        data["model"].pop("generated", None)
    return data


def calls_member(answer):
    return any(d["to"]["q"] == MEMBER for e in answer["elements"] for d in e["dependencies"])


failures = []
with open(os.path.join(DIR, "check.json"), encoding="utf-8") as f:
    cli = untimed(json.load(f))
if call("check", {**CP, "classes": True, "rules": RULES}) != cli:
    failures.append("check with classes: another report than check --classes --cp --format json")
if call("check", {**CP, "rules": RULES})["violations"] == cli["violations"]:
    failures.append("check without classes: the same violations, so the comparison proves nothing")

MAIN = {**CP, "selector": "type:com.example.app.Main"}
if not calls_member(call("query_dependencies", {**MAIN, "classes": True})):
    failures.append(f"query_dependencies with classes does not find the call of {MEMBER}")
if calls_member(call("query_dependencies", MAIN)):
    failures.append(f"query_dependencies finds the call of {MEMBER} with classpath alone")

proc.stdin.close()
proc.wait(timeout=30)
if failures:
    sys.exit("FAIL mcp_classes:\n  " + "\n  ".join(failures))
print("ok mcp_classes")
