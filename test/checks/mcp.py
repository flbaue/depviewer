"""The MCP server of depviewer over stdio (spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md).

Usage: mcp.py <dir> <command...>
  Starts <command...> (the core with `mcp`) and speaks MCP to it over stdin and stdout. <dir> holds
  what scripts/check.sh wrote with the CLI: check.json (check --format json of test/fixture with
  test/fixture-architecture.json), query.json (query dependents package:com.example.domain
  --format json of build/fixture.json) and model.json (that model). The MCP check of the fixture
  must return the same violations as the CLI, and the query the same answer. model-excluded-cli.json
  cycles-excluded.json, dependents-excluded.json and check-excluded.json are the scan, query cycles,
  query dependents package:com.example.domain of test/fixture with --exclude '**/infra' and its
  check with --exclude '**/service', all --format json, which the tools with exclude must give too
  (FR-116).
"""
import json
import os
import subprocess
import sys

DIR, CMD = sys.argv[1], sys.argv[2:]
failures = []


def check(cond, msg):
    if not cond:
        failures.append(msg)


def load(name):
    return json.load(open(os.path.join(DIR, name), encoding="utf-8"))


proc = subprocess.Popen(CMD, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, encoding="utf-8")
next_id = 0


def send(msg):
    proc.stdin.write(json.dumps(msg) + "\n")
    proc.stdin.flush()


def request(method, params=None):
    global next_id
    next_id += 1
    send({"jsonrpc": "2.0", "id": next_id, "method": method, **({"params": params} if params is not None else {})})
    line = proc.stdout.readline()
    if not line:
        sys.exit("FAIL mcp: the server closed stdout; stderr:\n" + proc.stderr.read())
    reply = json.loads(line)
    check(reply.get("jsonrpc") == "2.0" and reply.get("id") == next_id, f"{method}: reply {reply}")
    return reply


def call(name, arguments):
    r = request("tools/call", {"name": name, "arguments": arguments})
    return r.get("result", {})


def answer(data):
    """The answer without when its model was made: a scan's time differs by the minute."""
    return {k: v for k, v in data.items() if k != "generated"} if isinstance(data, dict) else data


def text_json(result, what):
    texts = [c["text"] for c in result.get("content", []) if c.get("type") == "text"]
    check(texts, f"{what}: no text content: {result}")
    try:
        return json.loads(texts[0]) if texts else {}
    except ValueError:
        failures.append(f"{what}: the text is not JSON: {texts[0][:300]}")
        return {}


init = request("initialize", {"protocolVersion": "2025-06-18", "capabilities": {}, "clientInfo": {"name": "mcp.py", "version": "1"}})
res = init.get("result", {})
check(res.get("protocolVersion") == "2025-06-18", f"initialize: protocol {res.get('protocolVersion')}")
check("tools" in res.get("capabilities", {}) and res.get("serverInfo", {}).get("name") == "depviewer", f"initialize: {res}")
send({"jsonrpc": "2.0", "method": "notifications/initialized"})
check(request("ping").get("result") == {}, "ping")

tools = {t["name"]: t for t in request("tools/list").get("result", {}).get("tools", [])}
want = {"scan", "check", "update_baseline", "describe", "query_dependents", "query_dependencies", "query_path", "query_cycles", "is_allowed", "changes", "init"}
check(set(tools) == want, f"tools: {sorted(tools)}")
for name, t in tools.items():
    check(t.get("description") and t.get("inputSchema", {}).get("type") == "object", f"tool {name}: description and inputSchema")

# FR-116: every tool that scans takes an exclude array of globs.
for name in ("scan", "check", "update_baseline", "query_dependents", "query_dependencies",
             "query_path", "query_cycles", "is_allowed", "changes", "init"):
    props = tools[name].get("inputSchema", {}).get("properties", {})
    check("exclude" in props, f"tool {name}: no exclude argument")
    check(props.get("exclude", {}).get("type") == "array", f"tool {name}: exclude is not an array")
    check(props.get("exclude", {}).get("items", {}).get("type") == "string", f"tool {name}: exclude items are not strings")

# The criterion: the MCP check of the fixture gives the violations of check --format json.
r = call("check", {"folders": ["test/fixture"], "rules": "test/fixture-architecture.json"})
check(r.get("isError") is False, f"check: isError {r.get('isError')}")
got, cli = text_json(r, "check"), load("check.json")
check(got.get("violations") == cli["violations"] and got.get("summary") == cli["summary"], "check: other violations than check --format json")
check(len(cli["violations"]) == 3, f"check.json: {len(cli['violations'])} violations")
# Step 1 of the loop over MCP: record the baseline, then the check reports the violations as baselined.
model, baseline = os.path.join(DIR, "model.json"), os.path.join(DIR, "baseline.json")
r = call("update_baseline", {"baseline": baseline, "model": model, "rules": "test/fixture-architecture.json"})
check(r.get("isError") is False and "wrote 3 fingerprints" in r.get("content", [{}])[0].get("text", ""), f"update_baseline: {r}")
r = call("check", {"model": model, "rules": "test/fixture-architecture.json", "baseline": baseline})
check(text_json(r, "check with the baseline").get("summary", {}).get("baselined") == 3, "check with the baseline: not baselined")

# A query gives the answer of the CLI, apart from when the model was made.
r = call("query_dependents", {"selector": "package:com.example.domain", "model": os.path.join(DIR, "model.json")})
got, cli = text_json(r, "query_dependents"), load("query.json")
check(r.get("isError") is False and got == cli, "query_dependents: another answer than the CLI")
r = call("is_allowed", {"from": "package:com.example.service", "to": "package:com.example.infra",
                        "model": os.path.join(DIR, "model.json"), "rules": "test/fixture-architecture.json"})
got = text_json(r, "is_allowed")
check(got.get("allowed") is False and sorted(x["rule"] for x in got.get("rules", [])) == ["layering", "no-pkg-cycles"], f"is_allowed: {got}")
r = call("query_path", {"from": "package:com.example.service", "to": "package:com.example.app", "model": os.path.join(DIR, "model.json")})
check(r.get("isError") is False and text_json(r, "query_path").get("path") == [], f"query_path: an empty answer is no error: {r}")
r = call("describe", {"rules": "test/fixture-architecture.json"})
check(r.get("isError") is False and "layering (layers): app > infra > svc > dom" in r.get("content", [{}])[0].get("text", ""), f"describe: {r}")

# FR-158: the list of changes of the CLI, here since a file without the last rule.
before = load("../../test/fixture-architecture.json")
before["views"][0]["rules"].pop()
with open(os.path.join(DIR, "before.json"), "w", encoding="utf-8") as f:
    json.dump(before, f)
r = call("changes", {"model": model, "rules": "test/fixture-architecture.json", "sinceFile": os.path.join(DIR, "before.json")})
got = text_json(r, "changes").get("changes", [])
check([(c["what"], c["kind"], c["id"], c["adds"]) for c in got] == [("added", "rule", "no-pkg-cycles", 1)], f"changes: {got}")

# Invalid input is a tool error with the CLI's message; an unknown tool or method is a protocol error.
r = call("query_dependents", {"selector": "package:com.example.nothing", "model": os.path.join(DIR, "model.json")})
check(r.get("isError") is True and "selects nothing" in r.get("content", [{}])[0].get("text", ""), f"a selector that selects nothing: {r}")
r = call("check", {"folders": ["test/fixture"], "rules": 5})
check(r.get("isError") is True and "rules" in r.get("content", [{}])[0].get("text", ""), f"an argument of the wrong type: {r}")
check(request("tools/call", {"name": "nope", "arguments": {}}).get("error", {}).get("code") == -32602, "an unknown tool")
check(request("nope/nope").get("error", {}).get("code") == -32601, "an unknown method")

# FR-116: the scan tool with exclude leaves the matched folder out of the model.
excluded_model = os.path.join(DIR, "model-excluded.json")
r = call("scan", {"out": excluded_model, "folders": ["test/fixture"], "exclude": ["**/infra"]})
check(r.get("isError") is False, f"scan with exclude: {r}")
if os.path.exists(excluded_model):
    data = json.load(open(excluded_model, encoding="utf-8"))
    mods = {n["n"] for n in data.get("nodes", []) if n.get("k") == "module"}
    pkgs = {n.get("q", n["n"]) for n in data.get("nodes", []) if n.get("k") == "package"}
    check(not any("infra" in p for p in pkgs), f"scan with exclude: infra package still in the model: {pkgs}")
    full = json.load(open(os.path.join(DIR, "model.json"), encoding="utf-8"))
    full_pkgs = {n.get("q", n["n"]) for n in full.get("nodes", []) if n.get("k") == "package"}
    check(any("infra" in p for p in full_pkgs), "model.json: expected infra package for the comparison")
    check(len(data.get("nodes", [])) < len(full.get("nodes", [])), "scan with exclude: expected fewer nodes than without")
    cli = load("model-excluded-cli.json")
    check(data.get("nodes") == cli.get("nodes") and data.get("edges") == cli.get("edges"),
          "scan with exclude: another model than the CLI with --exclude")
r = call("query_cycles", {"folders": ["test/fixture"], "exclude": ["**/infra"]})
check(r.get("isError") is False and answer(text_json(r, "query_cycles with exclude")) == answer(load("cycles-excluded.json")),
      f"query_cycles with exclude: another answer than the CLI with --exclude: {r}")
r = call("query_dependents", {"selector": "package:com.example.domain", "folders": ["test/fixture"], "exclude": ["**/infra"]})
got, cli = text_json(r, "query_dependents with exclude"), load("dependents-excluded.json")
check(r.get("isError") is False and answer(got) == answer(cli), "query_dependents with exclude: another answer than the CLI with --exclude")
r = call("check", {"folders": ["test/fixture"], "rules": "test/fixture-architecture.json", "exclude": ["**/service"]})
got, cli = text_json(r, "check with exclude"), load("check-excluded.json")
check(got.get("violations") == cli["violations"] and got.get("summary") == cli["summary"],
      "check with exclude: other violations than check --exclude --format json")
check(cli["violations"] != load("check.json")["violations"], "check-excluded.json: the exclude should change the violations")

proc.stdin.close()
code = proc.wait(timeout=30)
check(code == 0, f"the server exits {code} at the end of its input")
if failures:
    print("FAIL mcp:\n  " + "\n  ".join(failures))
    sys.exit(1)
print(f"ok mcp ({len(tools)} tools)")
