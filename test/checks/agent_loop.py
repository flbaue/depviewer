"""An agent shapes an architecture with MCP tools and file edits only, and edit mode opens the result
(spec/wiki/functional-requirements/FR-159-let-agents-edit-the-architecture-as-developers-do.md).

Usage: agent_loop.py <dir> <architecture file> <depviewer>
  <dir>/loop is a copy of test/fixture without an architecture file. <architecture file> is what `depviewer init`
  wrote for another copy with the same name.
"""
import json
import os
import re
import subprocess
import sys
import urllib.request

DIR, WANT, CMD = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
PROJECT = os.path.join(DIR, "loop")


def check(cond, msg):
    if not cond:
        sys.exit("FAIL: " + msg)


def read(name):
    with open(os.path.join(PROJECT, name), encoding="utf-8") as f:
        return f.read()


def write(name, data):
    with open(os.path.join(PROJECT, name), "w", encoding="utf-8") as f:
        json.dump(data, f, indent=2)


server = subprocess.Popen([CMD, "mcp"], cwd=PROJECT, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True, encoding="utf-8")


def call(name, want_error=False, **arguments):
    server.stdin.write(json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": name, "arguments": arguments}}) + "\n")
    server.stdin.flush()
    result = json.loads(server.stdout.readline()).get("result", {})
    text = result.get("content", [{}])[0].get("text", "")
    check(result.get("isError") is want_error, f"{name} {arguments}: {result}")
    return text


# Start a file.
call("init")
with open(WANT, encoding="utf-8") as f:
    check(read("architecture.json") == f.read(), "the tool init writes another file than depviewer init")
drafted = read("architecture.json")
check("architecture.json exists" in call("init", want_error=True) and read("architecture.json") == drafted, "init replaced an existing file")

# One scan, and then a group and a rule in a draft file.
call("scan", out="deps.json")
before = json.loads(call("check", model="deps.json", rules="architecture.json"))["violations"]
rules = json.loads(drafted)
view = rules["views"][0]
# The first group whose pattern selects an element gets it, so the new one comes before the group of the package.
view["groups"].insert(0, {"id": "prices", "name": "Prices", "match": ["type:com.example.service.PriceCalculator"]})
view.setdefault("rules", []).append({"id": "ask-the-service", "kind": "forbid", "from": "domain", "to": "prices", "description": "Orders ask the service for a price."})
write("draft.json", rules)
code = os.path.join(PROJECT, "src")
os.rename(code, code + ".away")   # a new scan would fail
effect = json.loads(call("check", model="deps.json", rules="draft.json"))["violations"]
new = {v["rule"] for v in effect} - {v["rule"] for v in before}
check(new == {"ask-the-service"}, f"the effect of the draft: {new}")
listed = json.loads(call("changes", model="deps.json", rules="draft.json", sinceFile="architecture.json"))["changes"]
got = [(x["what"], x["kind"], x["id"]) for x in listed]
check(got == [("added", "group", "prices"), ("added", "rule", "ask-the-service")], f"the changes of the draft: {got}")
check(read("architecture.json") == drafted, "a tool changed the architecture file")
os.replace(os.path.join(PROJECT, "draft.json"), os.path.join(PROJECT, "architecture.json"))

# Accept the violations, as the developer said.
call("update_baseline", baseline="baseline.json", model="deps.json", rules="architecture.json")
left = json.loads(call("check", model="deps.json", rules="architecture.json", baseline="baseline.json"))["violations"]
check(left and all(v["baselined"] for v in left), "the baseline does not accept the violations")
os.rename(code + ".away", code)
server.stdin.close()
check(server.wait(timeout=30) == 0, "the server does not end well")

# Edit mode opens what the agent made.
edit = subprocess.Popen([CMD, "edit", "--no-browser", "--baseline", "baseline.json", "."], cwd=PROJECT, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True)
try:
    found = re.search(r"http://\S+", edit.stdout.readline())
    check(found, "edit mode does not start")
    with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(found.group(), timeout=10) as r:
        html = r.read().decode()
finally:
    edit.terminate()
    edit.wait(30)
views = json.loads(re.search(r"const EMBEDDED_VIEWS = (.*);", html).group(1))["views"]
check(any(g["id"] == "prices" for g in views[0]["groups"]) and any(r["id"] == "ask-the-service" for r in views[0]["rules"]), "edit mode does not show the group and the rule")
check(len(views[0]["violations"]) == len(left) and all(v["baselined"] for v in views[0]["violations"]), "edit mode shows other violations")
print("ok (an agent without a browser)")
