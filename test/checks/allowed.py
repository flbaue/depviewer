"""Answers of `depviewer query allowed` on the fixture with test/fixture-architecture.json
(spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md).

Usage: allowed.py <dir>
  <dir> holds the JSON answers that scripts/check.sh wrote, one file per case (see below).
"""
import json
import os
import sys

failures = []


def check(cond, msg):
    if not cond:
        failures.append(msg)


def load(name):
    return json.load(open(os.path.join(sys.argv[1], name), encoding="utf-8"))


def rules(doc):
    return {r["rule"]: r for r in doc.get("rules", [])}


for name in ("allowed-svc-infra.json", "allowed-svc-infra-scan.json", "allowed-dom-svc.json", "allowed-app-svc.json",
             "allowed-dom-java.json", "allowed-dom-junit.json"):
    d = load(name)
    check(d.get("format") == 1 and d.get("title") == "fixture" and d.get("generated") and "analysis" in d, f"{name}: header")
    check(d.get("command") == "allowed" and len(d.get("selectors", [])) == 2, f"{name}: command and selectors")
    check(isinstance(d.get("allowed"), bool) and isinstance(d.get("rules"), list), f"{name}: allowed and rules")
    for r in d.get("rules", []):
        check({"view", "rule", "kind", "severity"} <= set(r), f"{name}: a rule lacks fields: {r}")
        check(("groups" in r) != ("members" in r), f"{name}: a rule has groups or members: {r}")

# The criterion: service -> infra breaks the layer order and closes a package cycle, on a scan and on a model.
for name in ("allowed-svc-infra.json", "allowed-svc-infra-scan.json"):
    d = load(name)
    r = rules(d)
    check(d["allowed"] is False, f"{name}: must not be allowed")
    check(sorted(r) == ["layering", "no-pkg-cycles"], f"{name}: rules {sorted(r)}")
    check(r.get("layering", {}).get("groups") == [{"from": "svc", "to": "infra"}], f"{name}: layering groups {r.get('layering')}")
    members = [m["q"] for m in r.get("no-pkg-cycles", {}).get("members", [])]
    check(members == ["com.example.domain", "com.example.infra", "com.example.service"], f"{name}: cycle members {members}")
    check(r.get("layering", {}).get("view") == "layers" and r["layering"].get("severity") == "error", f"{name}: view and severity")

# A dependency inside an existing cycle is part of it. The domain may use only itself and the JDK.
r = rules(load("allowed-dom-svc.json"))
check(sorted(r) == ["domain-pure", "layering", "no-pkg-cycles"], f"domain -> service: {sorted(r)}")
check(r.get("domain-pure", {}).get("groups") == [{"from": "dom", "to": "svc"}], f"domain -> service: {r.get('domain-pure')}")
check([m["q"] for m in r.get("no-pkg-cycles", {}).get("members", [])] == ["com.example.domain", "com.example.service"],
      f"domain -> service: cycle {r.get('no-pkg-cycles')}")

# Allowed: down the layers, and from the domain to the JDK, which domain-pure lets through.
for name in ("allowed-app-svc.json", "allowed-dom-java.json"):
    d = load(name)
    check(d["allowed"] is True and d["rules"] == [], f"{name}: must be allowed, got {d.get('rules')}")

# Not allowed: from the domain to a library that is not the JDK.
r = rules(load("allowed-dom-junit.json"))
check(sorted(r) == ["domain-pure"] and r["domain-pure"].get("groups") == [{"from": "dom", "to": "(external)"}],
      f"domain -> JUnit: {r}")

if failures:
    print("FAIL allowed:\n  " + "\n  ".join(failures))
    sys.exit(1)
print("ok allowed (6 answers)")
