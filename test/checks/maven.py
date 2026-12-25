"""Model checks for test/fixture-maven/: three Maven modules, two of which declare ex.util.Helper
(spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md).

usage: python3 maven.py <model.json>
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402


def module_of(nodes, i):
    while nodes[i].get("p") is not None:
        i = nodes[i]["p"]
    return nodes[i]["n"]


def main():
    c = Checker(sys.argv[1])
    nodes = c.nodes
    kinds = c.data["edgeKinds"]

    def find(q, module):
        hits = [i for i, n in enumerate(nodes) if n.get("q") == q and not n.get("missing") and module_of(nodes, i) == module]
        c.check(len(hits) == 1, f"{q} in {module}: expected one node, found {len(hits)}")
        return hits[0] if hits else -1

    def edge(f, t, kind, present=True, what=""):
        found = any(e[0] == f and e[1] == t and kinds[e[2]] == kind for e in c.data["edges"])
        c.check(f >= 0 and t >= 0 and found == present, f"edge {what} -{kind}-> should {'exist' if present else 'not exist'}")

    c.check(c.data.get("errors") == 0, f"errors: {c.data.get('errors')}, expected 0")

    # Both copies are in the model, each in its module.
    helper = {m: find("ex.util.Helper", m) for m in ("impl", "app")}
    help_ = {m: find("ex.util.Helper.help()", m) for m in ("impl", "app")}
    size = find("ex.util.Helper.size()", "app")
    c.check(not [i for i, n in enumerate(nodes) if n.get("q", "").startswith("ex.util.Helper.size") and module_of(nodes, i) == "impl"],
            "impl's Helper has no size()")
    c.check(not [i for i, n in enumerate(nodes) if n.get("q", "").startswith("ex.util.Helper") and module_of(nodes, i) == "client"],
            "client has no Helper")
    for m, i in helper.items():
        c.check(i >= 0 and nodes[nodes[i]["p"]].get("path", "").startswith("src/main/java/ex/util/"),
                f"Helper of {m} sits in its file")

    # Each copy keeps its own dependencies.
    edge(help_["impl"], find("ex.impl.Config.NAME", "impl"), "access", what="impl Helper.help -> Config.NAME")
    edge(help_["app"], find("ex.app.Settings.title()", "app"), "call", what="app Helper.help -> Settings.title")
    edge(help_["impl"], find("ex.app.Settings.title()", "app"), "call", False, what="impl Helper.help -> app Settings.title")

    # A call links to the copy in its own module.
    run = find("ex.impl.Service.run()", "impl")
    start = find("ex.app.Main.start()", "app")
    edge(run, help_["impl"], "call", what="impl Service.run -> impl Helper.help")
    edge(run, help_["app"], "call", False, what="impl Service.run -> app Helper.help")
    edge(start, help_["app"], "call", what="app Main.start -> app Helper.help")
    edge(start, help_["impl"], "call", False, what="app Main.start -> impl Helper.help")
    banner = find("ex.app.BannerKt.banner()", "app")
    edge(banner, help_["app"], "call", what="app banner -> app Helper.help")
    edge(banner, help_["impl"], "call", False, what="app banner -> impl Helper.help")
    # References between modules still resolve exactly.
    edge(start, run, "call", what="app Main.start -> impl Service.run")

    # client has no copy: its reference to Helper is ambiguous and left out, not linked to either copy
    # and not unresolved.
    go = find("ex.client.Client.go()", "client")
    edge(go, run, "call", what="client Client.go -> impl Service.run")
    for m in ("impl", "app"):
        edge(go, help_[m], "call", False, what=f"client Client.go -> {m} Helper.help")
    from_go = [e for e in c.data["edges"] if e[0] == go]
    c.check(all(not nodes[e[1]].get("q", "").lstrip("?").startswith("ex.util.Helper") for e in from_go),
            "client's reference to Helper is left out")
    c.check(not [n for n in nodes if n.get("k") == "ext-type" and "Helper" in n.get("q", "")], "Helper is not an external")
    c.check(size >= 0, "app Helper.size() exists")

    if c.failures:
        print("FAIL maven:", *c.failures, sep="\n  ")
        sys.exit(1)
    print(f"OK maven: {len(nodes) - 1} nodes, {len(c.data['edges'])} edges")


if __name__ == "__main__":
    main()
