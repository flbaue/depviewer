"""Tells whether two scans wrote the same data: the model, or the JSON report of check.

Usage: same_data.py json <file> <file>
       same_data.py json-unordered <file> <file>   # across platforms: nodes and edges as data, not in scan order

A JSON file is compared as parsed data: key order, white space and number format (1.0E7 and
10000000) do not count, and "generated" is left out, also the model's in a report of check. The CI
job on Windows uses json-unordered (spec FR-076); json compares a scan before and after a change
(AGENTS.md, rule 3). Exits 1 and prints where the files first differ.
"""
import json
import sys

def diff(a, b, at="$"):
    """The first place where a and b differ, or None."""
    if isinstance(a, bool) or isinstance(b, bool) or a is None or b is None:
        same = a is b
    elif isinstance(a, (int, float)) and isinstance(b, (int, float)):
        same = float(a) == float(b)
    elif isinstance(a, dict) and isinstance(b, dict):
        for k in sorted(set(a) | set(b)):
            if k not in a or k not in b:
                return "%s: key %r only in the %s file" % (at, k, "first" if k in a else "second")
            d = diff(a[k], b[k], "%s.%s" % (at, k))
            if d:
                return d
        return None
    elif isinstance(a, list) and isinstance(b, list):
        if len(a) != len(b):
            return "%s: %d items (first) and %d (second)" % (at, len(a), len(b))
        for i, (x, y) in enumerate(zip(a, b)):
            d = diff(x, y, "%s[%d]" % (at, i))
            if d:
                return d
        return None
    else:
        same = type(a) is type(b) and a == b
    return None if same else "%s: %s (first) and %s (second)" % (at, json.dumps(a)[:200], json.dumps(b)[:200])


def data(text):
    value = json.loads(text)
    if isinstance(value, dict):
        value.pop("generated", None)
        if isinstance(value.get("model"), dict):  # the JSON report of check (FR-038)
            value["model"].pop("generated", None)
    return value


def unordered(value):
    """A model as data, without the scan order: nodes keyed by their tree path and sorted, edges
    keyed by their endpoints and sorted. Two scans of the same project on different file systems
    walk the files in different order (the core walks in the file system's order), so only this
    form is comparable across platforms."""
    if not isinstance(value, dict) or not isinstance(value.get("nodes"), list) or not isinstance(value.get("edges"), list):
        return value
    value = json.loads(json.dumps(value))
    nodes = value["nodes"]
    keys = [None] * len(nodes)

    def key(i):
        if keys[i] is None:
            n = nodes[i]
            p = n.get("p")
            own = json.dumps([n.get("q") or n.get("path") or n["n"], n.get("k")])
            keys[i] = (key(p) if p is not None else "") + "/" + own
        return keys[i]

    for i in range(len(nodes)):
        key(i)
    if len(set(keys)) != len(keys):  # two nodes with one key would be interchangeable
        dup = next(k for k in keys if keys.count(k) > 1)
        raise ValueError("json-unordered: two nodes have the key %s" % dup)
    canon = dict(value)
    canon["nodes"] = [dict(n, p=keys[n["p"]] if n.get("p") is not None else None) for _, n in
                      sorted(enumerate(nodes), key=lambda t: keys[t[0]])]
    kinds = value.get("edgeKinds") or []
    canon["edges"] = sorted([keys[f], keys[t], kinds[k] if k < len(kinds) else k, c, lines]
                            for f, t, k, c, lines in value["edges"])
    for a in canon.get("analysis") or []:
        if isinstance(a.get("modules"), list):
            a["modules"] = sorted(a["modules"])
    if isinstance(canon.get("analysis"), list):
        canon["analysis"] = sorted(canon["analysis"], key=lambda a: json.dumps(a, sort_keys=True))
    return canon


def main(args):
    read = lambda p: open(p, encoding="utf-8").read()
    if args[0] == "json":
        d = diff(data(read(args[1])), data(read(args[2])))
    elif args[0] == "json-unordered":
        try:
            d = diff(unordered(data(read(args[1]))), unordered(data(read(args[2]))))
        except ValueError as e:
            d = str(e)
    else:
        sys.exit(__doc__)
    if d:
        print(d)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
