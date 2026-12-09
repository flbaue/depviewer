"""Model checks for a scan of test/fixture/ with --classes after a build
(spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md).

usage: python3 classes.py <model.json> [names|stale]

With `names`, the scan without --classes. With `stale`, Channel.kt is newer than its classes: its
calls stay linked by name, while Notifications.kt's classes are read.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402

N = "com.example.notify."


def main():
    c = Checker(sys.argv[1])
    mode = sys.argv[2] if len(sys.argv) > 2 else ""
    stale = mode in ("names", "stale")
    announce = N + "Channel.Companion.announce(Channel)"
    # The overload the compiler chose, where the scan of the sources links the first one (FR-061).
    c.edge(announce, N + "Channel.describe(String)", "call", present=not stale)
    c.edge(announce, N + "Channel.describe()", "call", present=stale)
    # A function that calls both overloads: one call each, also inside one top-level declaration.
    both = N + "Channel.both()"
    c.edge(both, N + "Channel.describe(String)", "call", present=not stale)
    c.edge(both, N + "Channel.describe()", "call")
    count = [e[3] for e in c.data["edges"] if e[0] == c.by_q.get(both) and e[1] == c.by_q.get(N + "Channel.describe()")]
    c.check(count == [1 if not stale else 2], f"{both} -> describe(): count {count}")
    # A use the names miss is added from the classes.
    c.edge(N + "NotificationsKt.summary(OrderEvent)", N + "NotificationsKt.format(OrderEvent, Double)", "call", present=mode != "names")
    # The sources' dependencies stay, from Kotlin and from Java.
    c.edge(N + "NotificationService.publish(OrderEvent)", N + "NotificationsKt.format(OrderEvent, Double)", "call")
    c.edge(N + "NotificationService.publish(OrderEvent)", "com.example.domain.Order.total()", "call")
    c.edge("com.example.app.Main.main(String[])", N + "NotificationService.register(Notifier)", "call")
    # Compiler-generated code adds nothing: no constructor calls its super constructor, and no edge
    # stays inside one top-level declaration that the sources do not have.
    c.edge(N + "EmailNotifier.EmailNotifier(String)", "java.lang.Object", "new", present=False)
    c.edge("com.example.domain.Order.Line", "com.example.domain.Order", "uses", present=False)
    if c.failures:
        print("FAIL classes:", *c.failures, sep="\n  ")
        sys.exit(1)
    print(f"OK classes{' (' + mode + ')' if mode else ''}: {len(c.nodes) - 1} nodes, {len(c.data['edges'])} edges")


if __name__ == "__main__":
    main()
