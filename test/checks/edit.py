#!/usr/bin/env python3
"""Runs depviewer edit and checks what it serves, whom it answers and how it ends (FR-150, FR-151, FR-153, FR-154, QR-015).

Usage: edit.py <dir> <depviewer>

<dir> holds shop, a copy of the fixture without an architecture file, and plain.html, its viewer; ruled, a copy
with test/fixture-architecture.json and a baseline.json with one old entry, and ruled.html, the viewer check --out wrote; and broken.json.
"""
import http.client
import json
import os
import re
import signal
import socket
import subprocess
import sys
import time
from urllib.parse import parse_qs, urlsplit

DIR, CMD = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
failures = []


def check(cond, msg):
    if not cond:
        failures.append(msg)


def read(*path):
    with open(os.path.join(DIR, *path), "rb") as f:
        return f.read()


def snapshot(name):
    """Every file of a project with its content."""
    top = os.path.join(DIR, name)
    return {os.path.relpath(os.path.join(d, f), top): read(d, f) for d, _, fs in os.walk(top) for f in fs}


def without_date(html):
    return re.sub(r'"generated":"[^"]*"', "", html)


class Edit:
    """A running depviewer edit in a process group of its own."""

    def __init__(self, *args, env=None):
        self.p = subprocess.Popen([CMD, "edit", *args], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, start_new_session=True, env=env)
        line = self.p.stdout.readline()
        found = re.search(r"http://\S+", line)
        if not found:
            sys.exit(f"FAIL: edit printed no address: {line!r} {self.p.stderr.read()}")
        self.url = found.group()
        at = urlsplit(self.url)
        self.host, self.port, self.key = at.hostname, at.port, parse_qs(at.query)["key"][0]

    def ask(self, method, path, body=None, **headers):
        c = http.client.HTTPConnection("127.0.0.1", self.port, timeout=10)
        c.putrequest(method, path, skip_host="Host" in headers)
        for k, v in headers.items():
            c.putheader(k.replace("_", "-"), v)
        if body is not None:
            c.putheader("Content-Length", str(len(body.encode())))
        c.endheaders(body.encode() if body is not None else None)
        r = c.getresponse()
        body = r.read().decode()
        c.close()
        return r.status, body

    def end(self):
        """Ctrl+C: the terminal sends it to the whole group."""
        os.killpg(self.p.pid, signal.SIGINT)
        try:
            code = self.p.wait(20)
        except subprocess.TimeoutExpired:
            self.p.kill()
            sys.exit("FAIL: edit does not end after Ctrl+C")
        check(code == 0, f"exit {code} after Ctrl+C")
        with socket.socket() as s:
            check(s.connect_ex(("127.0.0.1", self.port)) != 0, "the port is open after Ctrl+C")
        try:
            os.killpg(self.p.pid, 0)
            check(False, "a process of the group is left after Ctrl+C")
        except ProcessLookupError:
            pass


# The page is the viewer of a scan, and of check with an architecture file, in edit mode.
before = snapshot("ruled")
e = Edit("--no-browser", os.path.join(DIR, "ruled"))
check(e.host == "127.0.0.1", f"the address is {e.url}")
status, html = e.ask("GET", "/?key=" + e.key)
want = read("ruled.html").decode().replace("/*DEPS_EDIT*/null", '{"at":0,"undo":false,"redo":false,"unsaved":false}')
# Edit mode also says how the changes since the commit stand (FR-158). That differs with the repository of the folder.
CHANGES = re.compile(r',"changes":\{"id":"[0-9a-f]{64}","open":\d+,"states":\[[^\]]*\],"edited":\{\}\}')
check(status == 200 and len(CHANGES.findall(html)) == 1 and without_date(CHANGES.sub("", html)) == without_date(want), "the page differs from the viewer of check --out")

# Whom it answers (QR-015).
page, header = "/?key=" + e.key, {"X_Depviewer_Key": e.key}
for what, args, headers in [
    ("no key", ("GET", "/"), {}),
    ("a wrong key", ("GET", "/?key=" + "A" * len(e.key)), {}),
    ("no key for a start", ("POST", "/start/empty"), {}),
    ("the key in the address of a start", ("POST", "/start/empty?key=" + e.key), {}),
    ("a foreign Host", ("GET", page), {"Host": "evil.example:%d" % e.port}),
    ("a foreign Host for a start", ("POST", "/start/empty"), {"Host": "evil.example", **header}),
    ("a foreign Origin", ("GET", page), {"Origin": "https://evil.example"}),
    ("a foreign Origin for a start", ("POST", "/start/empty"), {"Origin": "null", **header}),
    *((f"{what} for {path}", ("POST", path + "?at=0" + more), headers) for path in ("/draft", "/undo", "/redo", "/discard", "/save", "/save/anew", "/review", "/review/file", "/keep", "/keep/all", "/back", "/take", "/leave", "/rescan", "/accept", "/accept/write", "/try") for what, more, headers in [
        ("no key", "", {}), ("the key in the address", "&key=" + e.key, {}), ("a foreign Host", "", {"Host": "evil.example", **header}),
        ("a foreign Origin", "", {"Origin": "https://evil.example", **header})]),
    ("an unknown path", ("GET", "/etc/passwd"), {}),
]:
    status, body = e.ask(*args, **headers)
    check(status == 403 and "<script>" not in body, f"{what}: {status} {body[:80]!r}")

# A change of the draft shows after a reload and in no file (FR-151).
rules = json.loads(read("ruled", "architecture.json"))
rules["views"][0]["assign"]["P:fixture:com.example.notify"] = "svc"
status, body = e.ask("POST", "/draft?at=0", json.dumps(rules), **header)
check(status == 200 and {k: v for k, v in json.loads(body)["edit"].items() if k != "changes"} == {"at": 1, "undo": True, "redo": False, "unsaved": True}, f"a change: {status} {body[:200]}")
_, html = e.ask("GET", page)
check('"P:fixture:com.example.notify":"svc"' in html, "a reload does not show the draft")
status, _ = e.ask("POST", "/draft?at=0", json.dumps(rules), **header)
check(status == 409, f"a change on an old state: {status}")
check(snapshot("ruled") == before, "a change of the draft wrote a file")

status, _ = e.ask("GET", page, Host="localhost:9999", Origin="http://127.0.0.1:9999")
check(status == 200, f"a forwarded port: {status}")
others = {i[4][0] for i in socket.getaddrinfo(socket.gethostname(), None, socket.AF_INET)}
with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
    try:
        s.connect(("192.0.2.1", 9))  # sends nothing: only asks which address would be used
        others.add(s.getsockname()[0])
    except OSError:
        pass
others = {a for a in others if not a.startswith("127.")}
for a in others:
    with socket.socket() as s:
        s.settimeout(5)
        check(s.connect_ex((a, e.port)) != 0, f"it answers on {a}")
if not others:
    print("note: this machine has no other address to try")
e.end()
check(snapshot("ruled") == before, "edit changed a file of the project")

# A save writes the architecture file and nothing else (FR-153).
e = Edit("--no-browser", os.path.join(DIR, "ruled"))
e.ask("POST", "/draft?at=0", json.dumps(rules), X_Depviewer_Key=e.key)
status, body = e.ask("POST", "/save?at=1", X_Depviewer_Key=e.key)
check(status == 200 and "saved" in json.loads(body), f"a save: {status} {body[:200]}")
e.end()
after = snapshot("ruled")
check(json.loads(after.pop("architecture.json")) == rules, "the saved file is not the draft")
del before["architecture.json"]
check(after == before, "a save changed another file")

# The numbers of accepting write nothing. Writing changes the baseline and nothing else (FR-154).
before = snapshot("ruled")
e = Edit("--no-browser", "--baseline", os.path.join(DIR, "ruled", "baseline.json"), os.path.join(DIR, "ruled"))
status, body = e.ask("POST", "/accept?at=0", X_Depviewer_Key=e.key)
offer = json.loads(body).get("accept", {})
check(status == 200 and offer.get("added") and len(offer["dropped"]) == 1, f"the numbers: {status} {body[-400:]}")
check(snapshot("ruled") == before, "the numbers changed a file")
status, body = e.ask("POST", "/accept/write?at=0", json.dumps({"id": offer.get("id"), "skipped": True}), X_Depviewer_Key=e.key)
check(status == 200 and "wrote" in json.loads(body), f"accepting: {status} {body[-400:]}")
e.end()
after = snapshot("ruled")
check(len(json.loads(after.pop("baseline.json"))) == sum(x["count"] for x in offer.get("added", [])), "the baseline is not what the numbers said")
del before["baseline.json"]
check(after == before, "accepting changed another file")

# Both starts, and no file is written.
before = snapshot("shop")
for how, names in {"draft": '"id":"no-cycles"', "empty": '"groups":[]'}.items():
    e = Edit("--no-browser", os.path.join(DIR, "shop"))
    _, html = e.ask("GET", "/?key=" + e.key)
    check('"start":{"file":"' in html and "/*DEPS_VIEWS*/null" in html, f"{how}: the page offers no start")
    status, _ = e.ask("POST", "/start/" + how + "?at=0", X_Depviewer_Key=e.key)
    check(status == 200, f"{how}: {status}")
    _, html = e.ask("GET", "/?key=" + e.key)
    check(names in html and '"start":{"file":"' not in html, f"{how}: the page does not show the start")
    e.end()
    check(snapshot("shop") == before, f"{how}: a file was written")

# The browser gets the address, and Ctrl+C does not reach it.
opened = os.path.join(DIR, "opened")
for name in ("xdg-open", "open"):
    with open(os.path.join(DIR, "bin", name), "w") as f:
        f.write(f'#!/bin/sh\nprintf %s "$1" > "{opened}"\nsleep 2\necho alive > "{opened}.after"\n')
    os.chmod(f.name, 0o755)
e = Edit(os.path.join(DIR, "shop"), env={**os.environ, "PATH": os.path.join(DIR, "bin") + os.pathsep + os.environ["PATH"]})
for _ in range(100):
    if os.path.exists(opened) and os.path.getsize(opened):
        break
    time.sleep(0.05)
check(read("opened").decode() == e.url, "the browser got another address")
e.end()
for _ in range(80):
    if os.path.exists(opened + ".after"):
        break
    time.sleep(0.05)
check(os.path.exists(opened + ".after"), "Ctrl+C ended the browser")

# A malformed file exits 2 and stays as it is.
broken = read("broken.json")
r = subprocess.run([CMD, "edit", "--no-browser", "--rules", os.path.join(DIR, "broken.json"), os.path.join(DIR, "shop")], capture_output=True, text=True, timeout=60)
check(r.returncode == 2 and "broken.json: " in r.stderr and not r.stdout, f"a malformed file: {r.returncode} {r.stderr}")
check(read("broken.json") == broken, "edit changed a malformed file")

for f in failures:
    print("FAIL:", f, file=sys.stderr)
sys.exit(1 if failures else 0)
