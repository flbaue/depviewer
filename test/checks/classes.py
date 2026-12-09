"""Model checks for a scan of test/fixture/ with --classes after a build
(spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md).

usage: python3 classes.py <model.json> [stale]

With `stale`, Channel.kt is newer than its classes: its call stays linked by name.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402

N = "com.example.notify."


def main():
    c = Checker(sys.argv[1])
    stale = sys.argv[2:] == ["stale"]
    announce = N + "Channel.Companion.announce(Channel)"
    # The overload the compiler chose, where the scan of the sources links the first one (FR-061).
    c.edge(announce, N + "Channel.describe(String)", "call", present=not stale)
    c.edge(announce, N + "Channel.describe()", "call", present=stale)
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
    print(f"OK classes{' (stale)' if stale else ''}: {len(c.nodes) - 1} nodes, {len(c.data['edges'])} edges")


if __name__ == "__main__":
    main()
