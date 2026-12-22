"""Deterministic inspect checks of the spec wiki (spec/.agents/skills/sys42-inspect/).

- Broken links: every [[link]] on a wiki page or source record names a page, a source record or
  another Markdown file of the vault, by its filename or one of its `aliases:`.
- Reciprocal `related:`: when page A lists B, B lists A.
- Sources: when a wiki page lists a source record in `sources:`, the record's `ingested-pages:` lists the page.
- Source drift: the archived original at each source record's `origin:` in `raw/` exists, and its
  sha256 matches the record. An origin outside `raw/` (a living doc such as `../AGENTS.md`, a URL
  or a verbal source) is skipped: its drift is an inspect finding for the maintainer.

Links may carry an alias (`[[X|a]]`, `[[X\\|a]]` in a table), a heading (`[[X#h]]`), a path or the
`.md` suffix, and may name any file of the vault. `_system/index.md` is checked too. Links in
inline or fenced code are text, not links.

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
URL = re.compile(r"^[a-z][a-z0-9+.-]*://", re.I)
FRONT = re.compile(r"---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\Z)", re.S)
CODE = re.compile(r"^(```|~~~).*?^\1[^\n]*$|`[^`\n]*`", re.S | re.M)


def read(path):
    return path.read_text(encoding="utf-8-sig").replace("\r\n", "\n")


def field(front, name):
    """A scalar, or a list in flow (`[a, b]`, also over several lines) or block (`- a`) style, as text."""
    found = re.search(rf"^{name}:[ \t]*(.*)$", front, re.M)
    if not found:
        return ""
    value, rest = found[1].strip(), front[found.end():]
    if value.startswith("["):
        value = flow(value + rest)
    elif not value:
        value = "\n".join(re.findall(r"^[ \t]*-[ \t]+(.*)$", re.match(r"(?:\n[ \t]*-[^\n]*)*", rest)[0], re.M))
    return value.strip().strip("\"'")


def flow(text):
    """The flow list at the start of text, up to its closing bracket."""
    depth = 0
    for i, c in enumerate(text):
        depth += {"[": 1, "]": -1}.get(c, 0)
        if depth == 0:
            return text[:i + 1]
    return text


def items(value):
    return [i.strip().strip("\"'") for i in re.split(r"[,\n]", value.strip("[]")) if i.strip().strip("\"'")]


def name_of(target):
    name = target.rstrip("\\").split("/")[-1].strip()
    return name[:-3] if name.endswith(".md") else name


def targets(text):
    return [name_of(t) for t in LINK.findall(CODE.sub("", text))]


def known_names(root):
    """Every file name of the vault, and each Markdown file's stem and aliases, mapped to its stem."""
    names = {}
    for path in root.rglob("*"):
        if path.is_file():
            names.setdefault(path.name, path.stem)
    for path in root.rglob("*.md"):
        names[path.stem] = path.stem
        front = FRONT.match(read(path))
        for alias in items(field(front[1], "aliases")) if front else []:
            names.setdefault(alias, path.stem)
    return names


def check(root):
    """The errors of the wiki under root, and the number of pages checked."""
    pages = sorted(root.glob("wiki/**/*.md")) + sorted(root.glob("raw/sources/*.md"))
    names, related, cited, errors = known_names(root), {}, {}, []
    for page in pages + [p for p in [root / "_system" / "index.md"] if p.is_file()]:
        text = read(page)
        errors += [f"{page.relative_to(root)}: broken link [[{t}]]" for t in targets(text) if t not in names]
        front = FRONT.match(text)
        if front and page in pages:
            related[page.stem] = {names.get(t, t) for t in targets(field(front[1], "related"))}
            for source in targets(field(front[1], "sources")):
                cited.setdefault(names.get(source, source), set()).add(page.stem)
    for page, others in sorted(related.items()):
        for other in sorted(others):
            if other in related and page not in related[other]:
                errors.append(f"{page}: related lists {other}, which does not list it back")
    for record in sorted(root.glob("raw/sources/*.md")):
        errors += drift(root, record)
        front = FRONT.match(read(record))
        listed = {names.get(t, t) for t in targets(field(front[1], "ingested-pages"))} if front else set()
        errors += [f"{record.stem}: ingested-pages lacks {p}" for p in sorted(cited.get(record.stem, set()) - listed)]
    return errors, len(pages)


def drift(root, record):
    front = FRONT.match(read(record))
    origin, sha = (field(front[1], "origin"), field(front[1], "sha256").lower()) if front else ("", "")
    if not origin.startswith("raw/"):
        return []  # a living doc, a URL or a verbal source: drift is for inspect
    path = root / origin
    if not path.is_file():
        return [f"{record.relative_to(root)}: origin {origin} does not exist"]
    if not re.fullmatch(r"[0-9a-f]{64}", sha):
        return [f"{record.relative_to(root)}: no sha256 for {origin}"]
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
        (root / "raw" / "sources" / "SRC-001-s.md").write_text(f'---\norigin: raw/s.md\nsha256: {sha}\n'
                                                                'ingested-pages: ["[[FR-002-b]]"]\n---\n')
        (root / "raw" / "sources" / "SRC-002-u.md").write_text("---\norigin: https://example.org/x\nsha256: n/a\n---\n")
        (root / "raw" / "sources" / "SRC-003-v.md").write_text("---\norigin: the maintainer, in a call\n---\n")
        (root / "raw" / "d.png").write_bytes(b"png")
        a = root / "wiki" / "x" / "FR-001-a.md"
        a.write_text('---\nrelated:\n  - "[[FR-002-b]]"\n---\n[[Q42]] [[SRC-001-s|s]] | [[FR-002-b\\|b]] |'
                     ' [[FR-002-b#Rationale]] [[wiki/x/FR-002-b.md]] ![[d.png]]\n')
        (root / "wiki" / "x" / "FR-002-b.md").write_text('---\nrelated: ["[[FR-001-a]]",\n  "[[Q42]]"]\nsources: ["[[SRC-001-s|s]]"]\n---\n'
                                                       '`[[not-a-link]]`\n```\n[[nor-this]]\n```\n')
        (root / "raw" / "sources" / "SRC-005-l.md").write_text("---\norigin: ../living.md\nsha256: 00\n---\n")
        (root / "_system" / "index.md").write_text("[[FR-001-a]]\n")
        if check(root)[0]:
            sys.exit(f"FAIL: wiki_links.py rejects a clean vault: {check(root)[0]}")
        a.write_text('---\nrelated: []\n---\n[[FR-404-gone]]\n')
        (root / "raw" / "s.md").write_text("changed\n")
        (root / "raw" / "sources" / "SRC-004-w.md").write_text("---\norigin: raw/gone.md\nsha256: n/a\n---\n")
        (root / "raw" / "t.md").write_text("t\n")
        (root / "wiki" / "x" / "FR-003-c.md").write_text('---\nrelated: ["[[Q42]]",\n  "[[FR-001-a]]"]\nsources: ["[[SRC-001-s]]"]\n---\n')
        (root / "raw" / "sources" / "SRC-006-t.md").write_text("---\norigin: raw/t.md\n---\n")
        (root / "_system" / "index.md").write_text("[[FR-405-gone]]\n")
        errors = "\n".join(check(root)[0])
        for wanted in ("FR-001-a.md: broken link [[FR-404-gone]]", "FR-002-b: related lists FR-001-a",
                       "FR-003-c: related lists FR-001-a", "SRC-001-s: ingested-pages lacks FR-003-c", "sha256 does not match", "origin raw/gone.md does not exist",
                       "no sha256 for raw/t.md", "index.md: broken link [[FR-405-gone]]"):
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
print(f"ok ({count} pages: links, related, sources, ingested pages)")
