"""Deterministic inspect checks of the spec wiki (spec/_system/workflows/inspect.md, relations.md).

- Broken links: every [[link]] on a wiki page or source record names a page, a source record or
  another Markdown file of the vault, by its filename or one of its `aliases:`.
- Reciprocal `related:`: when page A lists B, B lists A.
- Source drift: the sha256 of each source record matches the file at its `origin:`, which exists.

Usage: python3 -I test/checks/wiki_links.py [spec-dir]   (default: spec)
       python3 -I test/checks/wiki_links.py --self-test   (it must catch planted errors)
"""
import hashlib
import re
import subprocess
import sys
import tempfile
from pathlib import Path

LINK = re.compile(r"\[\[([^\]|#]+)")
FRONT = re.compile(r"---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\Z)", re.S)


def read(path):
    return path.read_text(encoding="utf-8-sig").replace("\r\n", "\n")


def field(front, name):
    found = re.search(rf"^{name}:[ \t]*(.*)$", front, re.M)
    return found[1].strip().strip("\"'") if found else ""


def targets(text):
    return [t.split("/")[-1].strip() for t in LINK.findall(text)]


def known_names(root):
    """Filenames and aliases of every Markdown file in the vault."""
    names = set()
    for path in root.rglob("*.md"):
        names.add(path.stem)
        front = FRONT.match(read(path))
        if front:
            aliases = field(front[1], "aliases").strip("[]")
            names.update(a.strip().strip("\"'") for a in aliases.split(",") if a.strip())
    return names


def check(root):
    """The errors of the wiki under root, and the number of pages checked."""
    pages = sorted(root.glob("wiki/**/*.md")) + sorted(root.glob("raw/sources/*.md"))
    names, related, errors = known_names(root), {}, []
    for page in pages:
        text = read(page)
        errors += [f"{page.relative_to(root)}: broken link [[{t}]]" for t in targets(text) if t not in names]
        front = FRONT.match(text)
        if front:
            related[page.stem] = set(targets(field(front[1], "related")))
    for page, others in sorted(related.items()):
        for other in sorted(others):
            if other in related and page not in related[other]:
                errors.append(f"{page}: related lists {other}, which does not list it back")
    for record in sorted(root.glob("raw/sources/*.md")):
        errors += drift(root, record)
    return errors, len(pages)


def drift(root, record):
    front = FRONT.match(read(record))
    origin, sha = (field(front[1], "origin"), field(front[1], "sha256")) if front else ("", "")
    if not origin.startswith("raw/") or not re.fullmatch(r"[0-9a-f]{64}", sha):
        return []  # a verbal source or a URL has no file to hash
    path = root / origin
    if not path.is_file():
        return [f"{record.relative_to(root)}: origin {origin} does not exist"]
    if hashlib.sha256(path.read_bytes()).hexdigest() != sha:
        return [f"{record.relative_to(root)}: sha256 does not match {origin}"]
    return []


def self_test():
    """The check must pass a clean vault and catch each kind of planted error."""
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        (root / "wiki" / "x").mkdir(parents=True)
        (root / "raw" / "sources").mkdir(parents=True)
        (root / "_system").mkdir()
        (root / "_system" / "anchor.md").write_text("---\naliases: [Q42]\n---\n")
        (root / "raw" / "s.md").write_text("source\n")
        sha = hashlib.sha256(b"source\n").hexdigest()
        (root / "raw" / "sources" / "SRC-001-s.md").write_text(f"---\norigin: raw/s.md\nsha256: {sha}\n---\n")
        a = root / "wiki" / "x" / "FR-001-a.md"
        a.write_text('---\nrelated: ["[[FR-002-b]]"]\n---\n[[Q42]] [[SRC-001-s]]\n')
        (root / "wiki" / "x" / "FR-002-b.md").write_text('---\nrelated: ["[[FR-001-a]]"]\n---\n')
        if check(root)[0]:
            sys.exit(f"FAIL: wiki_links.py rejects a clean vault: {check(root)[0]}")
        a.write_text('---\nrelated: []\n---\n[[FR-404-gone]]\n')
        (root / "raw" / "s.md").write_text("changed\n")
        errors = "\n".join(check(root)[0])
        for wanted in ("broken link [[FR-404-gone]]", "does not list it back", "sha256 does not match"):
            if wanted not in errors:
                sys.exit(f"FAIL: wiki_links.py missed a planted error: {wanted}")
        run = subprocess.run([sys.executable, "-I", __file__, tmp], capture_output=True, text=True)
        if run.returncode != 1:
            sys.exit("FAIL: wiki_links.py does not exit 1 on an error")
    print("ok (self-test)")


if sys.argv[1:] == ["--self-test"]:
    self_test()
    sys.exit(0)
found, count = check(Path(sys.argv[1] if len(sys.argv) > 1 else "spec"))
for e in found:
    print("FAIL:", e)
if found:
    sys.exit(1)
print(f"ok ({count} pages: links, related, sources)")
