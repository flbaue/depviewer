"""Unique IDs in the spec wiki (spec/custom/conventions.md).

Every page in spec/wiki/ and every source record in spec/raw/sources/ must carry an `id:` that
matches its filename prefix (`FR-060-foo.md` holds `id: FR-060`), and no ID may appear twice.
Two PRs that each add a different `FR-060-*.md` merge without a Git conflict; this catches them.
No page may take an ID listed in spec/_system/retired-ids.md, which must exist and whose list lines
must read `- TYPE-NNN (date): why`, as IDs are never reused.

Usage: python3 -I test/checks/wiki_ids.py [spec-dir]   (default: spec)
       python3 -I test/checks/wiki_ids.py --self-test   (it must catch planted errors)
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
    retired_file = root / "_system" / "retired-ids.md"
    retired = set()
    if not retired_file.is_file():
        errors.append("_system/retired-ids.md is missing: it lists the IDs that are never reused")
    else:
        for n, line in enumerate(retired_file.read_text(encoding="utf-8").splitlines(), 1):
            m = re.match(r"- ([A-Z]+)-(\d{3,}) ", line)
            if m:
                retired.add((m[1], int(m[2])))
            elif re.match(r"\s*[-*+]\s", line):
                errors.append(f"_system/retired-ids.md:{n}: cannot read the line, write `- TYPE-NNN (date): why`")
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
        if key in retired:
            errors.append(f"{where}: retired id {page_id} (spec/_system/retired-ids.md)")
        seen.setdefault(key, where)
    return errors, len(pages), len(seen)


def self_test():
    """The check must catch a planted duplicate before it vouches for the real wiki."""
    with tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp, "wiki", "functional-requirements")
        folder.mkdir(parents=True)
        (folder / "FR-001-a.md").write_text("---\nid: FR-001\n---\n")
        if not any("retired-ids.md is missing" in e for e in check(Path(tmp))[0]):
            sys.exit("FAIL: wiki_ids.py accepts a wiki without _system/retired-ids.md")
        retired = Path(tmp, "_system", "retired-ids.md")
        retired.parent.mkdir()
        retired.write_text("# Retired IDs\n\nText.\n")
        if check(Path(tmp))[0]:
            sys.exit("FAIL: wiki_ids.py rejects a single valid page")
        (folder / "FR-001-b.md").write_text("---\nid: FR-001\n---\n")
        if not any("duplicate id FR-001" in e for e in check(Path(tmp))[0]):
            sys.exit("FAIL: wiki_ids.py missed a planted duplicate ID")
        run = subprocess.run([sys.executable, "-I", __file__, tmp], capture_output=True, text=True)
        if run.returncode != 1 or "duplicate id FR-001" not in run.stdout:
            sys.exit("FAIL: wiki_ids.py does not exit 1 on a duplicate ID")
        (folder / "FR-001-b.md").unlink()
        retired.write_text("# Retired IDs\n\n- FR-002 (retired)\n- FR-003 (retired)\n")
        if check(Path(tmp))[0]:
            sys.exit("FAIL: wiki_ids.py rejects a page whose ID is not retired")
        (folder / "FR-002-c.md").write_text("---\nid: FR-002\n---\n")
        if not any("retired id FR-002" in e for e in check(Path(tmp))[0]):
            sys.exit("FAIL: wiki_ids.py missed a reused retired ID")
        (folder / "FR-002-c.md").unlink()
        for line in ["* FR-004 (retired)", "- `FR-004` (retired)", "- [[FR-004-x]]"]:
            retired.write_text(f"# Retired IDs\n\n- FR-002 (retired)\n{line}\n")
            if not any("cannot read" in e for e in check(Path(tmp))[0]):
                sys.exit(f"FAIL: wiki_ids.py ignores the unreadable retired-ids.md line {line!r}")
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
