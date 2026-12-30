#!/usr/bin/env python3
"""ISS-214: the token of the Homebrew tap reaches one step, and scripts/tap.sh leaves it nowhere.

The job that has the token builds nothing and runs in a GitHub environment, which can keep the token to
version tags. scripts/tap.sh runs against a local repository in place of the tap.
"""
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
TOKEN = "secret-token-of-the-check"


def workflow():
    try:
        import yaml
    except ImportError:
        assert not os.environ.get("CI"), "PyYAML is not installed, CI must check release.yml"
        print("PyYAML not installed: release.yml is not checked")
        return
    text = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
    flow = yaml.safe_load(text)
    jobs = flow["jobs"]
    assert text.count("secrets.") == 1, "release.yml reads another secret, or one twice"
    assert flow["permissions"] == {}, "each job names its own permissions"
    writers = [n for n, j in jobs.items() if "write" in str(j.get("permissions"))]
    assert writers == ["release"], writers
    tap = jobs["tap"]
    assert tap["environment"] == "homebrew-tap" and tap["needs"] == "release", tap
    having = [s for s in tap["steps"] if "secrets." in str(s)]
    assert len(having) == 1 and list(having[0]["env"]) == ["TAP_TOKEN"], having
    runs = [s["run"].split()[0] for s in tap["steps"] if "run" in s]
    assert runs == ["scripts/tap.sh"], f"the job with the token runs more than the push: {runs}"
    assert having[0] is tap["steps"][-1], "a step runs after the one with the token"


def tap():
    with tempfile.TemporaryDirectory() as folder:
        d = Path(folder)
        env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        env.update(GIT_CONFIG_GLOBAL="/dev/null", GIT_CONFIG_NOSYSTEM="1", TAP_TOKEN=TOKEN)

        def git(*args):
            return subprocess.check_output(["git", *args], cwd=d, env=env, text=True)

        git("init", "-q", "--bare", "-b", "main", "tap.git")
        git("clone", "-q", "tap.git", "seed")
        git("-C", "seed", "-c", "user.name=T", "-c", "user.email=t@example.org", "commit", "-q", "--allow-empty", "-m", "seed")
        git("-C", "seed", "push", "-q", "origin", "HEAD:main")
        names = [f"depviewer-{s}-{a}" for s in ("darwin", "linux") for a in ("arm64", "amd64")]
        (d / "SHA256SUMS").write_text("".join(f"{i:064x}  {n}\n" for i, n in enumerate(names)))

        def run(tag, **extra):
            clone = d / f"clone-{len(list(d.glob('clone-*')))}"
            r = subprocess.run([ROOT / "scripts/tap.sh", tag, d / "SHA256SUMS", clone, d / "tap.git"],
                               env={**env, **extra}, text=True, capture_output=True, check=False)
            assert TOKEN not in r.stdout + r.stderr, "tap.sh prints the token"
            for f in clone.rglob("*"):
                assert not f.is_file() or TOKEN.encode() not in f.read_bytes(), f"the token is in {f}"
            return r

        r = run("v1.2.3")
        assert r.returncode == 0, r.stderr
        formula = git("-C", "tap.git", "show", "main:Formula/depviewer.rb")
        assert 'version "1.2.3"' in formula and f"{3:064x}" in formula, formula
        assert git("-C", "tap.git", "log", "-1", "--format=%s", "main").strip() == "depviewer v1.2.3"
        head = git("-C", "tap.git", "rev-parse", "main")
        again = run("v1.2.3")   # a job that is run again
        assert again.returncode == 0 and git("-C", "tap.git", "rev-parse", "main") == head, again.stderr
        assert run("1.2.3").returncode != 0, "a tag without v"
        assert run("v1.2.4", TAP_TOKEN="").returncode != 0, "no token"
        assert git("-C", "tap.git", "rev-parse", "main") == head


workflow()
tap()
print("release workflow ok")
