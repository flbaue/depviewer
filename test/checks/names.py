#!/usr/bin/env python3
"""Names with a line break (spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md):

  names.py write <folder>    a project per language whose folders, files and modules have such names
  names.py check <text>...   no name started a line, and each file has names with the break replaced
"""
import os
import re
import sys

NAME = "x\n::error::y"
FILES = {
    f"j{NAME}/A.java": "class A { Nope n; }\n",
    f"j{NAME}/{NAME}.java": "class B { A a; Nope n; }\n",
    f"k{NAME}/src/main/kotlin/{NAME}.kt": "package k\nclass K { val n: Nope = 1 }\nclass L(val k: K)\n",
    "g/go.mod": "module example.com/g\n\ngo 1.21\n",
    f"g/{NAME}.go": "package g\n\nfunc A() { nope() }\n",
    "t/package.json": '{"name": "t\\n::error::m"}\n',
    "t/a.ts": "export function a() {}\n",
    "d/pubspec.yaml": 'name: d\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n',
    f"d/lib/{NAME}.dart": "int one() => 1;\n",
}


def write(folder):
    for path, text in FILES.items():
        path = os.path.join(folder, path)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)


def check(path):
    with open(path, encoding="utf-8", newline="") as f:
        text = f.read()
    for line in re.split(r"\r\n|\r|\n", text):
        if line.lstrip().startswith("::"):
            sys.exit(f"FAIL: {path}: a name starts a line: {line!r}")
    if " ::error::" not in text:
        sys.exit(f"FAIL: {path}: no name with a line break")


if __name__ == "__main__":
    for arg in sys.argv[2:]:
        (write if sys.argv[1] == "write" else check)(arg)
