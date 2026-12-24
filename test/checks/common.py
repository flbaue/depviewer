"""Shared helpers for the model checks in this folder (one script per fixture project).

Each check names one fact about a fixture's sources. When you change the scanner on purpose,
update the expectation in the same commit (and say why in the commit message).
"""
import json
import re
import sys

TYPES = {"class", "interface", "enum", "record", "annotation", "object", "typealias", "namespace", "mixin", "extension"}
LANGUAGES = {"java": r"\.java", "kotlin": r"\.kt", "dart": r"\.dart", "go": r"\.go", "typescript": r"\.[cm]?[jt]sx?"}
ECOSYSTEMS = ["jvm", "npm", "dart", "go"]   # in the order the languages are scanned


class Checker:
    def __init__(self, path):
        self.failures = []
        self.data = json.load(open(path, encoding="utf-8"))
        self.nodes, kinds = self.data["nodes"], self.data["edgeKinds"]
        self.by_q = {}
        for i, n in enumerate(self.nodes):
            self.by_q.setdefault(self.qname(n), i)
        self.edges = {(f, t, kinds[k]): (c, lines) for f, t, k, c, lines in self.data["edges"]}
        # node() returns -1 for a missing node, which indexes this placeholder, so checks like
        # nodes[node(q)].get("t") report the missing node instead of crashing.
        self.nodes.append({"n": "", "k": "", "p": None, "missing": True})

    @staticmethod
    def qname(n):
        return n.get("q", n.get("path", n["n"]))

    def analysis(self, language, modules, tool, exact, extractor, unloaded=0):
        """The provenance entry of a language (spec FR-011), checked field by field. unloaded: the errors of its
        entry without modules, one for each module that did not load (spec FR-119); 0 when it has no such entry."""
        entries = [a for a in self.data.get("analysis") or [] if a.get("language") == language]
        none = [a.get("errors") for a in entries if not a.get("modules")]
        self.check(none == ([unloaded] if unloaded else []), f"analysis {language}: errors of modules that did not load: {none}")
        entries = [a for a in entries if a.get("modules")]
        self.check(len(entries) == 1, f"analysis: expected one {language} entry, found {len(entries)}")
        a = entries[0] if entries else {}
        self.check(sorted(a.get("modules", [])) == sorted(modules), f"analysis {language}: modules {a.get('modules')}")
        self.check(a.get("tool") == tool, f"analysis {language}: tool {a.get('tool')}")
        self.check(isinstance(a.get("version"), str) and a["version"][:1].isdigit(), f"analysis {language}: version {a.get('version')}")
        self.check(a.get("source") in ("override", "project", "path", "pinned"), f"analysis {language}: source {a.get('source')}")
        self.check(a.get("exact") is exact, f"analysis {language}: exact should be {exact}")
        x = a.get("extractor") or {}
        self.check(x.get("name") == extractor and isinstance(x.get("version"), str), f"analysis {language}: extractor {x}")
        return a

    def check(self, cond, msg):
        if not cond:
            self.failures.append(msg)

    def node(self, q, kind=None):
        i = self.by_q.get(q)
        self.check(i is not None, f"missing node {q}")
        if i is None:
            return -1
        if kind:
            self.check(self.nodes[i]["k"] == kind, f"{q}: expected kind {kind}, got {self.nodes[i]['k']}")
        return i

    def edge(self, src, dst, kind, present=True):
        f, t = self.by_q.get(src), self.by_q.get(dst)
        if f is None or t is None:
            self.check(not present, f"edge {src} -{kind}-> {dst}: endpoint missing")
            return
        found = (f, t, kind) in self.edges
        self.check(found == present, f"edge {src} -{kind}-> {dst} should {'exist' if present else 'not exist'}")
        if found and present:
            c, lines = self.edges[(f, t, kind)]
            self.check(c >= 1 and all(l > 0 for l in lines), f"edge {src} -{kind}-> {dst}: bad count/lines {c} {lines}")

    def parents_first(self):
        for i, n in enumerate(self.nodes[:-1]):
            if "p" in n:
                self.check(n["p"] < i, f"node {i} ({self.qname(n)}) appears before its parent")

    def errors_add_up(self):
        """The errors of the analysis entries add up to the model's (spec FR-119); an entry has none, not 0."""
        errors = [a["errors"] for a in self.data.get("analysis") or [] if "errors" in a]
        self.check(all(type(e) is int and e > 0 for e in errors), f"analysis: errors {errors} are not counts above 0")
        self.check(sum(errors) == self.data["errors"], f"analysis: errors {errors} do not add up to the model's {self.data['errors']}")

    def format_1(self, skipped):
        """The fields of format 1 (spec FR-160). Each key is built here as the viewer and the core did before it.
        skipped: the names of the modules left out; None: not checked."""
        self.check(self.data.get("format") == 1, f"format {self.data.get('format')!r}, expected 1")
        left_out = self.data.get("skipped")
        self.check(isinstance(left_out, list) and all(set(s) == {"module", "language", "reason", "causes"} and s["reason"] and s["causes"] for s in left_out),
                   f"skipped: {left_out!r}")
        if skipped is not None:
            self.check([s["module"] for s in left_out or []] == list(skipped), f"skipped: {left_out!r}, expected {list(skipped)}")
        module = []
        for i, n in enumerate(self.nodes[:-1]):
            k, q = n["k"], n.get("q", n["n"])
            m = module[n["p"]] if "p" in n else n["n"]
            module.append(m)
            key = {"module": f"R:{n['n']}", "package": f"P:{m}:{q}", "file": f"F:{m}:{n.get('path')}",
                   "ext-root": "X", "ext-package": f"XP:{q}", "ext-type": f"XT:{q}"}.get(k, f"T:{m}:{q}" if k in TYPES else None)
            self.check(n.get("key") == key, f"node {i}: key {n.get('key')!r}, expected {key!r}")
            if k == "file":
                self.check(n.get("lang") in LANGUAGES and re.search(LANGUAGES[n["lang"]] + "$", n["path"]), f"{n['path']}: language {n.get('lang')!r}")
            else:
                self.check("lang" not in n, f"node {i} ({k}) has a language")
            if k in ("ext-package", "ext-type"):
                eco = n.get("eco")
                self.check(eco and eco == [e for e in ECOSYSTEMS if e in eco], f"{q}: ecosystems {eco!r}")
            else:
                self.check("eco" not in n, f"node {i} ({k}) has an ecosystem")

    def finish(self, name, skipped=()):
        self.errors_add_up()
        self.format_1(skipped)
        if self.failures:
            print(f"{name}: model check FAILED ({len(self.failures)}):")
            for f in self.failures:
                print("  - " + f)
            sys.exit(1)
        print(f"{name}: model check ok ({len(self.nodes)} nodes, {len(self.edges)} edges)")
