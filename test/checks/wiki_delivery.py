"""Delivery drift of the spec wiki for CI (spec/_system/workflows/inspect.md, delivery.py).

Runs `delivery.py --dry-run` in the vault and fails on what it would newly mark `outdated`, on its
ERROR lines and on a crash. A page already `outdated`, or a use case listed for a recheck, is the
documented state until the requirement is rechecked, so it passes. In a shallow clone there is no
history to compare with, so the check is skipped.

Usage: python3 -I test/checks/wiki_delivery.py [spec-dir]   (default: spec)
       python3 -I test/checks/wiki_delivery.py --self-test   (on a throwaway Git repository)
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

# Git variables a hook exports would point the commands at another repository.
CLEAN = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
NEW_DRIFT = re.compile(r"^DRIFT \S+: .*\(dry run; not changed\)$")
KNOWN = re.compile(r"^(OK|SKIP|DRIFT|ERROR|REVIEW)\b")


def findings(vault):
    """The lines that fail the check, or None when it is skipped."""
    shallow = subprocess.run(["git", "rev-parse", "--is-shallow-repository"], cwd=vault, env=CLEAN,
                             capture_output=True, text=True).stdout.strip()
    if shallow == "true":
        return None
    run = subprocess.run([sys.executable, "_system/scripts/delivery.py", "--dry-run"], cwd=vault,
                         env=CLEAN, capture_output=True, text=True)
    lines = run.stdout.splitlines()
    bad = [l for l in lines if NEW_DRIFT.match(l) or l.startswith("ERROR")]
    crashed = run.returncode not in (0, 1) or "Traceback" in run.stderr
    if crashed or (run.returncode == 1 and not any(KNOWN.match(l) for l in lines)):
        bad.append(f"delivery.py exited {run.returncode}: {run.stderr.strip() or run.stdout.strip()}")
    if bad:
        bad += ["", run.stdout]  # the diffs, for the log
    return bad


PAGE = """---
id: {id}
type: functional-requirement
title: T
notation: agile
level: story
delivery: {state}
delivery-checked: 2026-10-28T10:00:00+01:00
---

# T

{body}
"""


def self_test(spec):
    with tempfile.TemporaryDirectory() as tmp:
        vault = Path(tmp)
        shutil.copytree(Path(spec) / "_system" / "scripts", vault / "_system" / "scripts",
                        ignore=shutil.ignore_patterns("tests", "__pycache__"))
        wiki = vault / "wiki" / "functional-requirements"
        wiki.mkdir(parents=True)
        env = {**CLEAN, "GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1"}
        git = lambda *a: subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@localhost", *a],
                                        cwd=vault, env=env, check=True, capture_output=True)
        git("init", "-q")
        a, b = wiki / "FR-001-a.md", wiki / "FR-002-b.md"
        a.write_text(PAGE.format(id="FR-001", state="implemented", body="Old."))
        b.write_text(PAGE.format(id="FR-002", state="implemented", body="Old."))
        git("add", "-A")
        git("commit", "-qm", "base")
        b.write_text(PAGE.format(id="FR-002", state="outdated", body="Older."))
        git("commit", "-qam", "FR-002 changed and marked outdated")
        if findings(vault):
            sys.exit(f"FAIL: wiki_delivery.py rejects a vault without drift: {findings(vault)}")
        b.write_text(PAGE.format(id="FR-002", state="outdated", body="New."))
        if findings(vault):
            sys.exit("FAIL: wiki_delivery.py fails on a page already outdated")
        a.write_text(PAGE.format(id="FR-001", state="implemented", body="New."))
        if not any(NEW_DRIFT.match(l) for l in findings(vault)):
            sys.exit("FAIL: wiki_delivery.py misses new drift")
        (wiki / "FR-003-c.md").write_text(PAGE.format(id="FR-003", state="implemented", body="X."))
        if not any("FR-003" in l and l.startswith("ERROR") for l in findings(vault)):
            sys.exit("FAIL: wiki_delivery.py misses a delivery record that is not committed")
        git("add", "-A")
        git("commit", "-qm", "all delivered")
        shallow = vault.parent / (vault.name + "-shallow")
        git("clone", "-q", "--depth", "1", vault.as_uri(), str(shallow))
        skipped = findings(shallow)
        shutil.rmtree(shallow)
        if skipped is not None:
            sys.exit("FAIL: wiki_delivery.py does not skip a shallow clone")
        script = vault / "_system" / "scripts" / "delivery.py"
        for broken in ("raise SystemExit('broken')\n", "print('OK FR-001: fine')\nraise NameError('boom')\n"):
            script.write_text(broken)
            if not any("exited" in l for l in findings(vault)):
                sys.exit(f"FAIL: wiki_delivery.py passes a crash of delivery.py: {broken!r}")
    print("ok (self-test)")


if sys.argv[1:] == ["--self-test"]:
    self_test("spec")
    sys.exit(0)
found = findings(Path(sys.argv[1] if len(sys.argv) > 1 else "spec"))
if found is None:
    print("skipped: a shallow clone has no history to compare with")
    sys.exit(0)
for line in found:
    print(line)
if found:
    print("FAIL: delivery.py --dry-run, see the lines above. A changed delivered requirement needs a "
          "recheck, or delivery.py in spec/ to mark it outdated. An uncommitted delivery record needs a commit.")
    sys.exit(1)
print("ok (no new delivery drift)")
