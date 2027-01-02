---
id: ISS-195
type: issue
title: ClassMode innermost() silently drops references on tied lines
status: open
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[QR-004-no-dependency-is-invented]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# ClassMode innermost() silently drops references on tied lines

**What's unresolved.** When two declarations on the same line have the same length (`loc`), `ClassMode.innermost()` returns null and the reference is silently dropped. In minified or generated code where multiple declarations share a line, this loses dependencies without any error or warning. Should a fallback pick one, or should the loss be reported?

**Affects.** [[BB-011-jvm-extractor]], [[FR-070-read-dependencies-from-compiled-classes]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/ClassMode.java:370-390`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/ClassMode.java#L370-L390):

```java
Node innermost(Node file, int line, Node within, java.util.function.Predicate<Node> accept) {
    Node best = null;
    boolean tie = false;
    ...
    if (best == null || Math.max(n.loc, 1) < Math.max(best.loc, 1) || n.loc == best.loc && inside(n, best)) {
        best = n;
        tie = false;
    } else if (Math.max(n.loc, 1) == Math.max(best.loc, 1) && !inside(best, n)) {
        tie = true;   // two declarations on one line: the line does not tell which
    }
    ...
    return tie ? null : best;
}
```

When two sibling declarations on the same line have equal `loc`, `tie` is set and the method returns null. The caller in `link()` then skips the reference:

```java
Node from = innermost(r.file, ref.line, null, n -> true);
Node to = target(ref, r.place);
if (from == null || to == null || from == to) continue;
```

This is correct for the common case (the line genuinely cannot disambiguate), but in minified JVM languages (e.g. Clojure, Scala compiled to JVM, or Kotlin with `@JvmName` collisions) many declarations can share a single line. Each such reference is silently lost with no error count and no log message.

Read on 2027-01-02 at commit `60bcbe6`: leaving the edge out is what [[QR-004-no-dependency-is-invented]] asks for when a reference has no single declaration. Only the silence is open. The scan reads no Clojure or Scala.

**Options.**
1. Pick the first declaration in document order as a fallback when there is a tie, and log a warning. This breaks [[QR-004-no-dependency-is-invented]], because the edge can be wrong.
2. Count each tied reference as an error so the scan is marked incomplete. May be too noisy for minified code.
3. Keep the current behaviour and document the limitation in `docs/languages.md`. (Recommended.)

**Resolution.** Open.
