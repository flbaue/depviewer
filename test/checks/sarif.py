#!/usr/bin/env python3
"""Checks a SARIF report of `depviewer check --format sarif`
(spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md):

  sarif.py <report.sarif> [<report.json>] [--prefix <p>] [--exists <dir>] [--at '<uri>:<line> <ruleId>']...
           [--only <uri>] [--count <n>]

Always: the fields GitHub code scanning requires, a rule for every ruleId, and for every result a
location with a relative path and a start line, without which GitHub does not show it. With the JSON report of the same check: one result per violation, in its order, with
its rule, severity, fingerprint and baseline state, and for a violation between two elements its
source file (<p> + the path in the JSON report) and first line. --exists: each path names a file
below <dir>. --at: a result of that rule at that file and line, an error not in the baseline.
--only: every result with a location is in that file. --count: the number of results.
"""
import json
import os
import sys
from urllib.parse import unquote


def fail(msg):
    print("FAIL: " + msg, file=sys.stderr)
    sys.exit(1)


def text(obj, field, where):
    t = (obj.get(field) or {}).get("text")
    if not isinstance(t, str) or not t.strip():
        fail(f"{where}: no {field}.text")
    if field != "help" and len(t) > 1024:
        fail(f"{where}: {field}.text has {len(t)} characters, GitHub takes at most 1024")


def where(r):
    """uri:line of a result, uri without a line, None without a location."""
    locs = r.get("locations") or []
    if not locs:
        return None
    p = locs[0]["physicalLocation"]
    uri = p["artifactLocation"]["uri"]
    line = (p.get("region") or {}).get("startLine")
    return f"{uri}:{line}" if line else uri


def structure(s):
    if s.get("version") != "2.1.0" or "sarif-2.1.0" not in s.get("$schema", ""):
        fail(f"not SARIF 2.1.0: {s.get('version')} {s.get('$schema')}")
    runs = s.get("runs")
    if not isinstance(runs, list) or len(runs) != 1:
        fail("expected one run")
    driver = runs[0]["tool"]["driver"]
    if driver.get("name") != "depviewer" or not driver.get("version"):
        fail(f"driver: {driver.get('name')} {driver.get('version')}")
    rules = driver.get("rules")
    if not isinstance(rules, list):
        fail("no rules")
    ids = [r.get("id") for r in rules]
    if len(set(ids)) != len(ids) or not all(ids):
        fail(f"rule ids: {ids}")
    for r in rules:
        for f in ("shortDescription", "fullDescription", "help"):
            text(r, f, "rule " + r["id"])
        if r["defaultConfiguration"]["level"] not in ("error", "warning"):
            fail(f"rule {r['id']}: level {r['defaultConfiguration']}")
    results = runs[0].get("results")
    if not isinstance(results, list):
        fail("no results array")
    for i, r in enumerate(results):
        if r.get("ruleId") not in ids or ids[r.get("ruleIndex", -1)] != r["ruleId"]:
            fail(f"result {i}: ruleId {r.get('ruleId')}, ruleIndex {r.get('ruleIndex')}")
        if r.get("level") not in ("error", "warning", "note") or not r.get("message", {}).get("text"):
            fail(f"result {i}: level {r.get('level')}, message {r.get('message')}")
        locs = r.get("locations") or []
        if len(locs) != 1:
            fail(f"result {i} ({r['ruleId']}): {len(locs)} locations, GitHub shows a result only with one")
        a = locs[0]["physicalLocation"]["artifactLocation"]
        if a.get("uriBaseId") != "%SRCROOT%" or a["uri"].startswith("/") or ":" in a["uri"] or "\\" in a["uri"]:
            fail(f"result {i}: not a relative path: {a}")
        line = (locs[0]["physicalLocation"].get("region") or {}).get("startLine")
        if not isinstance(line, int) or line < 1:
            fail(f"result {i} ({r['ruleId']}): startLine {line}")
    return results


def same_as_json(results, report, prefix):
    vs = report["violations"]
    if len(results) != len(vs):
        fail(f"{len(results)} results for {len(vs)} violations")
    for i, (r, v) in enumerate(zip(results, vs)):
        esc = lambda s: s.replace("%", "%25").replace("/", "%2F")
        level = "note" if v["baselined"] else v["severity"]
        if r["ruleId"] != esc(v["view"]) + "/" + esc(v["rule"]) or r["level"] != level or r["properties"]["severity"] != v["severity"]:
            fail(f"result {i}: {r['ruleId']} {r['level']}, violation {v['view']}/{v['rule']} {v['severity']}")
        if r.get("fingerprints", {}).get("depviewer/v1") != v["fingerprint"]:
            fail(f"result {i}: fingerprints {r.get('fingerprints')}, want {v['fingerprint']}")
        if "baselineState" in r and (r["baselineState"] == "unchanged") != v["baselined"]:
            fail(f"result {i}: baselineState {r['baselineState']}, baselined {v['baselined']}")
        if "to" in v and v["from"].get("path"):
            want = prefix + v["from"]["path"] + f":{min(v['lines'] or [1])}"
            if where(r) != want:
                fail(f"result {i} ({r['ruleId']}): at {where(r)}, want {want}")


def main(args):
    results = structure(json.load(open(args[0])))
    opts, report, i = {"--prefix": "", "--at": []}, None, 1
    while i < len(args):
        if args[i] == "--at":
            opts["--at"].append(args[i + 1])
        elif args[i].startswith("--"):
            opts[args[i]] = args[i + 1]
        else:
            report, i = args[i], i - 1
        i += 2
    if report:
        same_as_json(results, json.load(open(report)), opts["--prefix"])
    if "--exists" in opts:
        for r in results:
            w = where(r)
            if not os.path.isfile(os.path.join(opts["--exists"], unquote(w.rsplit(":", 1)[0]))):
                fail(f"{r['ruleId']}: {w} is no file below {opts['--exists']}")
    for want in opts["--at"]:
        at, rule = want.split(" ")
        if not any(where(r) == at and r["ruleId"] == rule and r["level"] == "error"
                   and r.get("baselineState") != "unchanged" for r in results):
            fail(f"no new error {rule} at {at}: " + ", ".join(f"{where(r)} {r['ruleId']} {r.get('baselineState')}" for r in results))
    if "--only" in opts and any(where(r) and where(r).split(":")[0] != opts["--only"] for r in results):
        fail(f"a result outside {opts['--only']}: " + ", ".join(str(where(r)) for r in results))
    if "--count" in opts and len(results) != int(opts["--count"]):
        fail(f"{len(results)} results, want {opts['--count']}")
    print(f"ok ({len(results)} results)")


if __name__ == "__main__":
    main(sys.argv[1:])
