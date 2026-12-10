"""Hand-written files have at most 500 lines (spec/wiki/quality-requirements/QR-013-...).

Counts the lines of every text file Git tracks in a work tree (staged new files included), apart
from the exclusions below. A file above 500 lines fails, unless test/checks/oversized.txt lists it
and it has not grown beyond the count recorded there. A listed file with at most 500 lines, or one
that is excluded or gone, fails as well: take it off the list. Symlinks and binary files (with a
NUL byte) are skipped.

Usage: python3 -I test/checks/file_sizes.py [work tree]   (default: .)
       python3 -I test/checks/file_sizes.py --self-test   (checks the check on planted files)
"""
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

LIMIT = 500
LIST = "test/checks/oversized.txt"
# Out of scope (QR-013): not written by hand here, or with a format that belongs to systems42.
EXCLUDED = re.compile(
    r"^(LICENSE|go\.sum|.*package-lock\.json|.*\.lock"
    r"|test/fixture[^/]*/.*|extractors/go/vendor/.*|spec/raw/.*|spec/_system/.*|spec/docs/.*|spec/\.agents/.*|spec/\.claude/.*"
    r"|spec/custom/(stereotypes|templates)/README\.md|spec/dashboard\.sh|spec/Makefile)$"
)


def git_files(root):
    """The files Git tracks in the work tree root, or an error text."""
    try:
        top = subprocess.run(["git", "-C", str(root), "rev-parse", "--show-toplevel"],
                             capture_output=True, check=False)
        if top.returncode or Path(os.fsdecode(top.stdout.strip())).resolve() != root.resolve():
            return None, f"{root} is not the top of a Git work tree: the check needs a clone"
        out = subprocess.run(["git", "-C", str(root), "ls-files", "-z"],
                             capture_output=True, check=True).stdout
    except FileNotFoundError:
        return None, "git is not installed: the check needs it to list the files"
    return sorted({os.fsdecode(p) for p in out.split(b"\0") if p}), None


def read_list(root, errors):
    """The oversized files and their recorded counts."""
    listed = {}
    if not (root / LIST).is_file():
        return listed
    for row in (root / LIST).read_text(encoding="utf-8").splitlines():
        if not row.strip() or row.startswith("#"):
            continue
        parts = row.rsplit(maxsplit=1)
        if len(parts) != 2 or not parts[1].isdigit():
            errors.append(f"{LIST}: '{row}' is not '<path> <lines>'")
            continue
        listed[parts[0]] = int(parts[1])
    return listed


def count_lines(file):
    """The number of lines of a text file, or None for a symlink, a binary or a missing file."""
    if file.is_symlink() or not file.is_file():
        return None
    data = file.read_bytes()
    if b"\0" in data:
        return None
    return data.count(b"\n") + (1 if data and not data.endswith(b"\n") else 0)


def judge(path, n, recorded):
    """The error for one file in scope with n lines, or None."""
    if recorded is None:
        return f"{path} has {n} lines, more than {LIMIT}: split it" if n > LIMIT else None
    if n > recorded:
        return f"{path} has {n} lines, more than the {recorded} recorded in {LIST}: split it"
    if n <= LIMIT:
        return f"{path} has {n} lines: take it off {LIST}"
    return None


def check(root):
    """All errors of the work tree root, and the number of files and listed files."""
    paths, error = git_files(root)
    if error:
        return [error], 0, 0
    errors = []
    listed = read_list(root, errors)
    seen = set()
    for path in paths:
        n = count_lines(root / path)
        if n is None or EXCLUDED.match(path):
            continue
        seen.add(path)
        error = judge(path, n, listed.get(path))
        if error:
            errors.append(error)
    for path in sorted(set(listed) - seen):
        errors.append(f"{path} is in {LIST} but not a text file in scope: take it off the list")
    return errors, len(paths), len(listed)


def self_test():
    """Plants files in a repository of its own and expects each case to be caught or passed."""
    # Without the GIT_* variables a hook may set, git acts on the planted repository only.
    for key in [k for k in os.environ if k.startswith("GIT_")]:
        del os.environ[key]
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        if subprocess.run(["git", "init", "-q", tmp], check=False).returncode:
            sys.exit("FAIL: git init failed")

        def plant(path, lines, end="\n"):
            file = root / path
            file.parent.mkdir(parents=True, exist_ok=True)
            file.write_text("".join(f"{i}\n" for i in range(lines - 1)) + "x" + end)

        def expect(case, text):
            subprocess.run(["git", "-C", tmp, "add", "-A"], check=True)
            errors = check(root)[0]
            found = any(text in e for e in errors) if text else not errors
            if not found:
                sys.exit(f"FAIL: file_sizes.py self-test, {case}: {errors}")

        (root / LIST).parent.mkdir(parents=True)
        (root / LIST).write_text("# comment\nbig.txt 502\n")
        plant("ok.txt", 500)
        plant("big.txt", 502)
        plant("bin.dat", 900, "\0")
        for path in ["LICENSE", "test/fixture/A.java", "test/fixture-ts/a.ts", "spec/raw/s.md",
                     "spec/_system/log.md", "spec/docs/t.md", "spec/.agents/a.md", "spec/Makefile",
                     "spec/dashboard.sh", "extractors/x/package-lock.json", "x/pubspec.lock",
                     "go.sum"]:
            plant(path, 600)
        os.symlink("big.txt", root / "link.txt")
        (root / ".gitignore").write_text("build/\n")
        plant("build/viewer.html", 900)
        expect("files within the limit, excluded, ignored, binary or a symlink", None)
        for path in ["test/fixture-views.json", "spec/AGENTS.md", "spec/wiki/x.md", "spec/custom/conventions.md",
                     "LICENSE.md"]:
            plant(path, 501)
            expect(f"{path} is in scope", f"{path} has 501 lines")
            (root / path).unlink()
        plant("untracked.txt", 501)
        if check(root)[0]:
            sys.exit("FAIL: file_sizes.py self-test: a file Git does not track was counted")
        (root / "untracked.txt").unlink()
        plant("new.txt", 501)
        expect("a new file of 501 lines", "new.txt has 501 lines")
        plant("new.txt", 501, "")
        expect("501 lines without a final newline", "new.txt has 501 lines")
        (root / "new.txt").unlink()
        plant("big.txt", 503)
        expect("a listed file that grew", "big.txt has 503 lines, more than the 502")
        run = subprocess.run([sys.executable, "-I", __file__, tmp], capture_output=True, text=True)
        if run.returncode != 1 or "FAIL: big.txt has 503 lines" not in run.stdout:
            sys.exit("FAIL: file_sizes.py does not exit 1 on a file that grew")
        plant("big.txt", 501)
        expect("a listed file that shrank", None)
        plant("big.txt", 500)
        expect("a listed file small enough", "big.txt has 500 lines: take it off")
        (root / LIST).write_text("gone.txt 600\nLICENSE 600\nbroken\n")
        expect("a listed file that is gone", "gone.txt is in")
        expect("a listed file that is excluded", "LICENSE is in")
        expect("a malformed row", "'broken' is not")
        if check(root / "spec")[0] != [f"{root / 'spec'} is not the top of a Git work tree: "
                                        "the check needs a clone"]:
            sys.exit("FAIL: file_sizes.py self-test: a subfolder passed as a work tree")
    print("ok (self-test)")


if __name__ == "__main__":
    if sys.argv[1:] == ["--self-test"]:
        self_test()
        sys.exit(0)
    found, files, still = check(Path(sys.argv[1] if len(sys.argv) > 1 else "."))
    for e in found:
        print("FAIL:", e)
    if found:
        sys.exit(1)
    print(f"ok ({files} files, {still} still above {LIMIT} lines)")
