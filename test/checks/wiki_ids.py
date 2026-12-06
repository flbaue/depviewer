"""Unique IDs in the spec wiki (spec/AGENTS.md, Commit policy).

Every page in spec/wiki/ and every source record in spec/raw/sources/ must carry an `id:` that
matches its filename prefix (`FR-060-foo.md` holds `id: FR-060`), and no ID may appear twice.
Two PRs that each add a different `FR-060-*.md` merge without a Git conflict; this catches them.

Usage: python3 -I test/checks/wiki_ids.py [spec-dir]   (default: spec)
       python3 -I test/checks/wiki_ids.py --self-test   (it must catch a planted duplicate)
"""
import re
import subprocess
import sys
import tempfile
from pathlib import Path


def check(root):
    """The errors of the wiki under root, and the number of pages and IDs."""
    pages = sorted(root.rglob("wiki/**/*.md")) + sorted(root.glob("raw/sources/*.md"))
    if not pages:
        return [f"no wiki pages under {root}"], 0, 0
    errors, seen = [], {}
    for page in pages:
        where = page.relative_to(root)
        text = page.read_text(encoding="utf-8-sig").replace("\r\n", "\n")
        front = re.match(r"---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\Z)", text, re.S)
        found = front and re.search(r"^id:\s*['\"]?([A-Z]+)-(\d{3,})['\"]?\s*(#.*)?$", front[1], re.M)
        if not found:
            errors.append(f"{where}: no TYPE-NNN id in the frontmatter")
            continue
        page_id = f"{found[1]}-{found[2]}"
        if not page.stem.startswith(page_id + "-"):
            errors.append(f"{where}: id {page_id} does not match the filename")
        key = (found[1], int(found[2]))  # FR-60 and FR-060 are the same ID
        if key in seen:
            errors.append(f"{where}: duplicate id {page_id}, also in {seen[key]}")
        seen.setdefault(key, where)
    return errors, len(pages), len(seen)


def self_test():
    """The check must catch a planted duplicate before it vouches for the real wiki."""
    with tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp, "wiki", "functional-requirements")
        folder.mkdir(parents=True)
        (folder / "FR-001-a.md").write_text("---\nid: FR-001\n---\n")
        if check(Path(tmp))[0]:
            sys.exit("FAIL: wiki_ids.py rejects a single valid page")
        (folder / "FR-001-b.md").write_text("---\nid: FR-001\n---\n")
        if not any("duplicate id FR-001" in e for e in check(Path(tmp))[0]):
            sys.exit("FAIL: wiki_ids.py missed a planted duplicate ID")
        run = subprocess.run([sys.executable, "-I", __file__, tmp], capture_output=True, text=True)
        if run.returncode != 1 or "duplicate id FR-001" not in run.stdout:
            sys.exit("FAIL: wiki_ids.py does not exit 1 on a duplicate ID")
    print("ok (self-test)")


if sys.argv[1:] == ["--self-test"]:
    self_test()
    sys.exit(0)
errors, pages, ids = check(Path(sys.argv[1] if len(sys.argv) > 1 else "spec"))
for e in errors:
    print("FAIL:", e)
if errors:
    sys.exit(1)
print(f"ok ({pages} pages, {ids} ids)")
