#!/usr/bin/env python3
"""ISS-214: the token of the Homebrew tap reaches one step, and scripts/tap.sh leaves it nowhere.

The job that has the token builds nothing and runs in a GitHub environment, which can keep the token to
version tags. scripts/tap.sh runs against a local HTTP server in place of the tap, which wants the token for a push.
"""
import base64
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import os
from pathlib import Path
import re
import subprocess
import tempfile
import threading

ROOT = Path(__file__).resolve().parents[2]
TOKEN = "secret-token-of-the-check"


def workflow():
    try:
        import yaml
    except ImportError:
        assert not os.environ.get("CI"), "PyYAML is not installed, CI must check release.yml"
        print("PyYAML not installed: release.yml is not checked")
        return
    flow = yaml.safe_load((ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8"))
    jobs = flow["jobs"]
    # Also secrets['X'], toJSON(secrets) and secrets: inherit. The parsed text has no comments.
    assert len(re.findall(r"\bsecrets\b", str(flow), re.I)) == 1, "release.yml reads another secret, or one twice"
    assert flow["permissions"] == {}, "each job names its own permissions"
    writers = [n for n, j in jobs.items() if "write" in str(j.get("permissions"))]
    assert writers == ["release"], writers
    tap = jobs["tap"]
    assert tap["environment"] == "homebrew-tap" and tap["needs"] == "release", tap
    assert set(tap) == {"needs", "runs-on", "environment", "permissions", "steps"}, tap
    *before, push = tap["steps"]
    assert [s.get("uses", "").split("@")[0] for s in before] == ["actions/checkout", "actions/download-artifact"], \
        f"the job with the token does more than the push: {before}"
    assert push["env"] == {"TAP_TOKEN": "${{ secrets.HOMEBREW_TAP_TOKEN }}"}, push
    assert push["run"] == 'scripts/tap.sh "$GITHUB_REF_NAME" "$RUNNER_TEMP/SHA256SUMS" "$RUNNER_TEMP/tap"', push


def serve(root, env):
    """Serves the Git repositories in root like GitHub: anyone reads, a push needs the token."""
    want = "Basic " + base64.b64encode(f"x-access-token:{TOKEN}".encode()).decode()

    class Handler(BaseHTTPRequestHandler):
        def log_message(self, *args):  # pylint: disable=arguments-differ
            pass

        def answer(self):
            path, _, query = self.path.partition("?")
            body = self.rfile.read(int(self.headers.get("Content-Length") or 0))
            sent = self.headers.get("Authorization")
            if "receive-pack" not in self.path:
                assert sent is None, "the clone sends the token"
            elif sent != want:
                self.send_response(401)
                self.send_header("WWW-Authenticate", 'Basic realm="tap"')
                self.send_header("Content-Length", "0")
                self.end_headers()
                return
            cgi = {**env, "GIT_PROJECT_ROOT": str(root), "GIT_HTTP_EXPORT_ALL": "1", "PATH_INFO": path, "QUERY_STRING": query,
                   "REQUEST_METHOD": self.command, "CONTENT_TYPE": self.headers.get("Content-Type", ""), "REMOTE_USER": "x",
                   "CONTENT_LENGTH": str(len(body)), "HTTP_GIT_PROTOCOL": self.headers.get("Git-Protocol", ""),
                   "HTTP_CONTENT_ENCODING": self.headers.get("Content-Encoding", "")}
            out = subprocess.run(["git", "http-backend"], input=body, env=cgi, capture_output=True, check=True).stdout
            head, _, data = out.partition(b"\r\n\r\n")
            fields = dict(line.split(": ", 1) for line in head.decode().split("\r\n"))
            self.send_response(int(fields.pop("Status", "200").split()[0]))
            for name, value in {**fields, "Content-Length": str(len(data))}.items():
                self.send_header(name, value)
            self.end_headers()
            self.wfile.write(data)

        do_GET = do_POST = answer

    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


def tap():
    with tempfile.TemporaryDirectory() as folder:
        d = Path(folder)
        env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        env.update(GIT_CONFIG_GLOBAL="/dev/null", GIT_CONFIG_NOSYSTEM="1", GIT_TERMINAL_PROMPT="0", no_proxy="127.0.0.1", TAP_TOKEN=TOKEN)

        def git(*args):
            return subprocess.check_output(["git", *args], cwd=d, env=env, text=True)

        git("init", "-q", "--bare", "-b", "main", "tap.git")
        git("clone", "-q", "tap.git", "seed")
        git("-C", "seed", "-c", "user.name=T", "-c", "user.email=t@example.org", "commit", "-q", "--allow-empty", "-m", "seed")
        git("-C", "seed", "push", "-q", "origin", "HEAD:main")
        names = [f"depviewer-{s}-{a}" for s in ("darwin", "linux") for a in ("arm64", "amd64")]
        (d / "SHA256SUMS").write_text("".join(f"{i:064x}  {n}\n" for i, n in enumerate(names)))

        # A helper of the machine that stores what it is given must not get the token.
        (d / "gitconfig").write_text(f"[credential]\n\thelper = store --file={d / 'clone-store'}\n")
        env["GIT_CONFIG_GLOBAL"] = str(d / "gitconfig")
        git("-C", "tap.git", "config", "http.receivepack", "true")
        server = serve(d, env)
        url = f"http://127.0.0.1:{server.server_port}/tap.git"

        def run(tag, **extra):
            clone = d / f"clone-{len(list(d.glob('clone-*')))}"
            r = subprocess.run([ROOT / "scripts/tap.sh", tag, d / "SHA256SUMS", clone, url],
                               env={**env, **extra}, text=True, capture_output=True, check=False)
            assert TOKEN not in r.stdout + r.stderr, "tap.sh prints the token"
            for f in d.rglob("clone-*"):
                assert not f.is_file() or TOKEN not in f.read_text(), f"the token is in {f}"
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
        assert run("v1.2.4", TAP_TOKEN="wrong").returncode != 0, "a wrong token"
        assert git("-C", "tap.git", "rev-parse", "main") == head
        server.shutdown()


workflow()
tap()
print("release workflow ok")
