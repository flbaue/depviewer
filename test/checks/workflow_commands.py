#!/usr/bin/env python3
"""Checks the log of a step of the GitHub Action for workflow commands it did not mean to write
(spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md):

  workflow_commands.py <log>...

The runner reads a line as a command when it starts with :: after leading whitespace, and a line
with ##[ anywhere as an old-style command. Names from scanned code must never become one. Outside a
::stop-commands::<token> block, a command line must be ::stop-commands::, an annotation
::error|warning file=<path>,line=<n>,title=<rule>::<message> with no unescaped : or , in its
values, or the warning about changed-only. Prints the number of annotations.
"""
import re
import sys

ANNOTATION = re.compile(r"::(error|warning) file=[^,:]*,line=[0-9]+,title=[^,:]*::")
WARNING = "::warning::changed-only with the upload: "


def fail(msg):
    print("FAIL: " + msg, file=sys.stderr)
    sys.exit(1)


def check(path):
    stop, annotations = None, 0
    for line in re.split(r"\r\n|\r|\n", open(path, encoding="utf-8", errors="replace").read()):
        s = line.lstrip()
        if stop is not None:
            if s == "::" + stop + "::":
                stop = None
            continue
        if "##[" in line:
            fail(f"{path}: an old-style command: {line!r}")
        if not s.startswith("::"):
            continue
        m = re.fullmatch(r"::stop-commands::([0-9a-f]{32})", s)
        if m:
            stop = m.group(1)
        elif ANNOTATION.match(s):
            annotations += 1
        elif not s.startswith(WARNING):
            fail(f"{path}: a workflow command the action did not mean: {line!r}")
    if stop is not None:
        fail(f"{path}: the commands stay stopped")
    return annotations


if __name__ == "__main__":
    n = sum(check(p) for p in sys.argv[1:])
    print(f"ok ({n} annotations)")
