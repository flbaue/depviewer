"""Tells whether the Java and the Go core wrote the same data (spec FR-071), for test/checks/dv.sh.

Usage: same_data.py json <java file> <go file>
       same_data.py html <template> <java file> <go file>

A JSON file is compared as parsed data: key order, white space and number format (1.0E7 and
10000000) do not count, and "generated" is left out, also the model's in a report of check. In an HTML file, the JSON the cores put in place
of the template's markers is compared the same way, and the rest of the file as text. Exits 1 and
prints where the files first differ.
"""
import json
import re
import sys

MARKERS = r"(/\*DEPS_DATA\*/null|/\*DEPS_VIEWS\*/null)"


def diff(a, b, at="$"):
    """The first place where a and b differ, or None."""
    if isinstance(a, bool) or isinstance(b, bool) or a is None or b is None:
        same = a is b
    elif isinstance(a, (int, float)) and isinstance(b, (int, float)):
        same = float(a) == float(b)
    elif isinstance(a, dict) and isinstance(b, dict):
        for k in sorted(set(a) | set(b)):
            if k not in a or k not in b:
                return "%s: key %r only in the %s core" % (at, k, "Java" if k in a else "Go")
            d = diff(a[k], b[k], "%s.%s" % (at, k))
            if d:
                return d
        return None
    elif isinstance(a, list) and isinstance(b, list):
        if len(a) != len(b):
            return "%s: %d items (Java) and %d (Go)" % (at, len(a), len(b))
        for i, (x, y) in enumerate(zip(a, b)):
            d = diff(x, y, "%s[%d]" % (at, i))
            if d:
                return d
        return None
    else:
        same = type(a) is type(b) and a == b
    return None if same else "%s: %s (Java) and %s (Go)" % (at, json.dumps(a)[:200], json.dumps(b)[:200])


def data(text):
    value = json.loads(text)
    if isinstance(value, dict):
        value.pop("generated", None)
        if isinstance(value.get("model"), dict):  # the JSON report of check (FR-074)
            value["model"].pop("generated", None)
    return value


def html_parts(template, html):
    """The texts the cores put in place of the template's markers, or None if html does not fit."""
    pieces = re.split(MARKERS, template)
    pattern = "".join("(.*?)" if i % 2 else re.escape(p) for i, p in enumerate(pieces))
    m = re.fullmatch(pattern, html, re.S)
    return list(m.groups()) if m else None


def compare_html(template, java, go):
    a, b = html_parts(template, java), html_parts(template, go)
    if a is None or b is None:
        return "the %s core's HTML does not fit the template" % ("Java" if a is None else "Go")
    for x, y in zip(a, b):
        try:
            d = diff(data(x), data(y))
        except ValueError:
            d = None if x == y else "the text in place of a marker differs"
        if d:
            return d
    return None


def main(args):
    read = lambda p: open(p, encoding="utf-8", newline="").read()  # keeps \r\n, which the text outside the markers must match
    if args[0] == "json":
        d = diff(data(read(args[1])), data(read(args[2])))
    else:
        d = compare_html(read(args[1]), read(args[2]), read(args[3]))
    if d:
        print(d)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
