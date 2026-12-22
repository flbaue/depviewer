"""Run selected checks once and print compact evidence. Never auto-reuse results."""
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import tempfile
import time


def output(*args):
    return subprocess.check_output(args, text=True).strip()


def state():
    return output("git", "rev-parse", "HEAD"), not output("git", "status", "--porcelain")


def version(*args):
    try:
        result = subprocess.run(args, capture_output=True, text=True, timeout=10)
        if result.returncode == 0:
            return (result.stdout or result.stderr).splitlines()[0]
    except (OSError, subprocess.TimeoutExpired, IndexError):
        pass
    return None


def main(steps):
    os.chdir(Path(__file__).resolve().parents[1])
    names = [line.split()[0] for line in output("scripts/check.sh", "--list").splitlines()]
    if set(steps) - set(names):
        sys.exit("Expected step names from scripts/check.sh --list")
    Path("build").mkdir(exist_ok=True)
    folder = Path(tempfile.mkdtemp(dir="build", prefix="verification-")).resolve()
    log = folder / "check.log"
    skipped = folder / "skips"
    skipped.touch()
    tools = {"go": version("go", "version"), "javac": version("javac", "-version"),
             "node": version("node", "--version"), "dart": version("dart", "--version"),
             "python": platform.python_version()}
    revision, clean = state()
    start = time.monotonic()
    with log.open("wb") as stream:
        code = subprocess.call(["scripts/check.sh", *steps], stdout=stream,
                               stderr=subprocess.STDOUT,
                               env=dict(os.environ, DEPVIEWER_SKIP_LOG=str(skipped)))
    duration = round(time.monotonic() - start, 2)
    end, final_clean = state()
    skips = skipped.read_text(errors="replace").splitlines()
    stable = clean and final_clean and revision == end
    report = dict(revision=revision, end_revision=end, clean_at_start=clean,
                  clean_at_end=final_clean, steps=steps or names, duration_seconds=duration,
                  status="failed" if code else "incomplete" if skips else "passed",
                  skipped=skips, exit_code=code, tools=tools, platform=platform.platform(),
                  strict=os.getenv("DEPVIEWER_CHECK_STRICT") == "1",
                  network=os.getenv("DEPVIEWER_CHECK_NETWORK") == "1",
                  eligible_for_reuse=stable and not code and not skips,
                  log=str(log.relative_to(Path.cwd())))
    if code:
        with log.open("rb") as stream:
            stream.seek(max(0, log.stat().st_size - 2048))
            report["failure_tail"] = stream.read().decode(errors="replace").splitlines()[-12:]
    summary = json.dumps(report, indent=2)
    (folder / "report.json").write_text(summary + "\n")
    print(summary)
    return code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
