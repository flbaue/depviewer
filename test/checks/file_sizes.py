"""Hand-written files have at most 500 lines (spec/wiki/quality-requirements/QR-013-...).

Counts the lines of every tracked text file of a Git repository, apart from the exclusions below.
A file above 500 lines fails, unless test/checks/oversized.txt lists it and it has not grown beyond
the count recorded there. A listed file with at most 500 lines, or one no longer tracked, fails as
well: take it off the list. Symlinks and binary files (with a NUL byte) are skipped.

Usage: python3 -I test/checks/file_sizes.py [repository]   (default: .)
"""
import re
import subprocess
import sys
from pathlib import Path

LIMIT = 500
LIST = "test/checks/oversized.txt"
# Out of scope (QR-013): not written by hand here, or with a format that belongs to systems42.
EXCLUDED = re.compile(
    r"^(LICENSE|go\.sum|.*package-lock\.json|.*\.lock"
    r"|test/fixture[^/]*/.*|spec/raw/.*|spec/_system/.*|spec/_templates/.*|spec/\.agents/.*"
    r"|spec/dashboard\.sh)$"
)

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
tracked = subprocess.run(["git", "-C", str(root), "ls-files", "-z"], capture_output=True, check=True)
paths = [p for p in tracked.stdout.decode().split("\0") if p]
listed = {}
for row in (root / LIST).read_text(encoding="utf-8").splitlines():
    if row.strip() and not row.startswith("#"):
        path, count = row.rsplit(maxsplit=1)
        listed[path] = int(count)


def count_lines(path):
    """The number of lines of a text file, or None for a symlink, a binary or a missing file."""
    file = root / path
    if file.is_symlink() or not file.is_file():
        return None
    data = file.read_bytes()
    if b"\0" in data:
        return None
    return data.count(b"\n") + (1 if data and not data.endswith(b"\n") else 0)


errors = []
for path in paths:
    n = count_lines(path)
    if n is None or EXCLUDED.match(path):
        continue
    recorded = listed.get(path)
    if recorded is None and n > LIMIT:
        errors.append(f"{path} has {n} lines, more than {LIMIT}: split it")
    elif recorded is not None and n > recorded:
        errors.append(f"{path} has {n} lines, more than the {recorded} recorded in {LIST}: split it")
    elif recorded is not None and n <= LIMIT:
        errors.append(f"{path} has {n} lines: take it off {LIST}")
for path in sorted(set(listed) - set(paths)):
    errors.append(f"{path} is in {LIST} but not tracked: take it off the list")

for e in errors:
    print("FAIL:", e)
if errors:
    sys.exit(1)
print(f"ok ({len(paths)} files, {len(listed)} still above {LIMIT} lines)")
