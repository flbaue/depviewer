"""Model checks for a scan of test/fixture/ with --classes after a build
(spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md).

usage: python3 classes.py <model.json>

The scan without --classes and one with classes older than their source pass the same checks, because
the Kotlin compiler resolves the sources exactly (FR-052).
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402

N = "com.example.notify."


def main():
    c = Checker(sys.argv[1])
    announce = N + "Channel.Companion.announce(Channel)"
    # The overload the compiler chose, not the first one.
    c.edge(announce, N + "Channel.describe(String)", "call")
    c.edge(announce, N + "Channel.describe()", "call", present=False)
    # A function that calls both overloads: one call each, also inside one top-level declaration.
    both = N + "Channel.both()"
    c.edge(both, N + "Channel.describe(String)", "call")
    c.edge(both, N + "Channel.describe()", "call")
    count = [e[3] for e in c.data["edges"] if e[0] == c.by_q.get(both) and e[1] == c.by_q.get(N + "Channel.describe()")]
    c.check(count == [1], f"{both} -> describe(): count {count}")
    # A use in an argument of a library function.
    c.edge(N + "NotificationsKt.summary(OrderEvent)", N + "NotificationsKt.format(OrderEvent, Double)", "call")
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
    print(f"OK classes: {len(c.nodes) - 1} nodes, {len(c.data['edges'])} edges")


if __name__ == "__main__":
    main()
