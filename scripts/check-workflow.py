"""Exercise agent guidance, strict skips and report validity without a compiler."""
from pathlib import Path
import json
import os
import re
import shutil
import subprocess
import tempfile


root = Path(__file__).resolve().parents[1]
guide = root / "AGENTS.md"
size = guide.stat().st_size
assert size <= 6000, size
for link in re.findall(r"\]\(([^)]+)\)", guide.read_text()):
    assert (root / link).is_file(), link
guides = subprocess.check_output(["git", "ls-files", "*AGENTS.md"], cwd=root, text=True)
for path in guides.splitlines():
    entry = (root / path).with_name("CLAUDE.md")
    assert "@AGENTS.md" in entry.read_text().splitlines(), entry
for command in re.findall(r"/(depviewer-[a-z-]+)", (root / "CLAUDE.md").read_text()):
    assert (root / ".claude/skills" / command / "SKILL.md").is_file(), command
for agent in ("reviewer", "code-search", "check-runner"):
    assert (root / ".claude/agents" / (agent + ".md")).is_file(), agent
for name in ("capture", "implement", "inspect", "recover", "report", "resolve"):
    assert (root / ".agents/skills" / ("sys42-" + name) / "SKILL.md").is_file()
for skill in (root / ".agents/skills").iterdir():
    alias = root / ".claude/skills" / skill.name
    assert (alias / "SKILL.md").samefile(skill / "SKILL.md"), alias
print(f"Root guide {size} bytes. Links and skill aliases resolve.")

with tempfile.TemporaryDirectory() as directory:
    repo = Path(directory)
    env = {k: v for k, v in os.environ.items() if not k.startswith(("GIT_", "DEPVIEWER_"))}
    env.update(GIT_CONFIG_GLOBAL="/dev/null", GIT_CONFIG_NOSYSTEM="1")

    def run(*args, code=0, **settings):
        result = subprocess.run(args, cwd=repo, env={**env, **settings}, text=True,
                                capture_output=True)
        assert result.returncode == code, (args, result.stdout, result.stderr)
        return result.stdout

    (repo / "scripts/check").mkdir(parents=True)
    for path in ("scripts/check-report.py", "scripts/check/summary.sh"):
        shutil.copy(root / path, repo / path)
    (repo / ".gitignore").write_text("/build/\n")
    check = repo / "scripts/check.sh"
    check.write_text("""#!/bin/sh
set -eu
if [ "$1" = --list ]; then echo sample; exit; fi
fail() { echo "$*"; exit 1; }
. scripts/check/summary.sh
STEP=sample
case "$CASE" in
  missing) skip 'no tool' ;;
  dirty) touch changed ;;
  failed) echo 'broken'; exit 7 ;;
esac
finish_checks
""")
    check.chmod(0o755)
    run("git", "init", "-b", "main")
    run("git", "add", ".")
    run("git", "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-m", "base")

    def report(case, code=0, strict="0"):
        return json.loads(run("python3", "-I", "scripts/check-report.py", "sample",
                              code=code, CASE=case, DEPVIEWER_CHECK_STRICT=strict))

    assert report("ok", strict="1")["eligible_for_reuse"]
    partial = report("missing")
    assert partial["status"] == "incomplete" and not partial["eligible_for_reuse"]
    strict = report("missing", 1, "1")
    assert strict["skipped"] == ["sample: no tool"] and strict["status"] == "failed"
    assert report("failed", 7)["failure_tail"] == ["broken"]
    assert not report("dirty")["eligible_for_reuse"]
    print("Verification report tests passed.")

    # A committed fix must be compared to main even if main has moved on.
    (repo / "changed").unlink()
    (repo / "test/checks").mkdir(parents=True)
    for path in ("scripts/compare-baseline.sh", "test/checks/same_data.py"):
        shutil.copy(root / path, repo / path)
    build = repo / "scripts/build.sh"
    build.write_text("""#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir build
cp scanner build/depviewer
""")
    build.chmod(0o755)

    def commit(value):
        scanner = repo / "scanner"
        scanner.write_text("""#!/bin/sh
[ -z "$DEPVIEWER_HOME$DEPVIEWER_JVM_EXTRACTOR" ] || exit 9
echo '""" + json.dumps({"n": value}) + "' > \"$2\"\n")
        scanner.chmod(0o755)
        run("git", "add", ".")
        run("git", "-c", "user.name=Test", "-c", "user.email=test@example.org",
            "commit", "--allow-empty", "-m", "fixture")
        return run("git", "rev-parse", "HEAD").strip()

    base = commit(1)
    run("git", "remote", "add", "origin", str(repo))
    compare = ("scripts/compare-baseline.sh", ".")
    assert "baseline " + base in run(*compare, code=1)
    run("git", "switch", "-c", "feature")
    same = commit(1)
    run("git", "switch", "main")
    commit(2)
    run("git", "switch", "feature")
    result = run(*compare, DEPVIEWER_HOME="outside", DEPVIEWER_JVM_EXTRACTOR="outside.jar")
    assert base in result and same in result
    different = commit(3)
    result = run(*compare, code=1)
    assert base in result and different in result
print("Merge-base comparison tests passed.")
