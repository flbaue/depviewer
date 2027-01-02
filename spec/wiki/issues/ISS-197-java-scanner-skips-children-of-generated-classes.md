---
id: ISS-197
type: issue
title: Java scanner skips all children of a generated class
status: wontfix
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-007-java-scanner]]", "[[BB-011-jvm-extractor]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[QR-004-no-dependency-is-invented]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Java scanner skips all children of a generated class

**What's unresolved.** When `JavaScanner.visitClass()` detects a class as generated (e.g. by an annotation processor like Lombok), it returns null without visiting the class's members. Any hand-written code inside a partially-generated class would also be skipped. Is this the intended behaviour?

**Affects.** [[BB-007-java-scanner]], [[BB-011-jvm-extractor]], [[FR-147-use-the-project-s-toolchain-on-every-scan]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/JavaScanner.java:275`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/JavaScanner.java#L275):

```java
@Override
public Void visitClass(ClassTree ct, Void v) {
    Element e = element();
    if (!(e instanceof TypeElement) || !isNamed((TypeElement) e)) return super.visitClass(ct, v);
    if (generated(ct, ct.getSimpleName(), 'c')) return null;   // e.g. Lombok's @Builder class
    ...
}
```

The `generated()` check returns true when the source text at the class's position does not declare its name — the hallmark of a class injected by an annotation processor. Returning null (instead of `super.visitClass(ct, v)`) means the entire subtree is skipped: no members, no nested classes, no references inside the class body are scanned.

For a fully-generated class (e.g. Lombok's `@Builder` inner class), this is correct — there is no hand-written code inside. But consider a class where the processor adds some members but the developer also wrote code inside:

```java
@Component
class MyClass {           // not generated — scanned normally
    // hand-written code here is scanned
}
```

The concern is a class that the processor modifies in-place (adds members to an existing class) rather than one it creates from scratch. If the `generated()` heuristic ever misfires on a hand-written class, all its contents would be silently lost.

**Options.**
1. Keep the current behaviour and add a test with a partially-generated class to confirm the heuristic never misfires. (Recommended: documents the intent and guards against regression.)
2. Instead of returning null, scan the children but skip only the generated members. More complex; the current `generated()` checks on methods and fields already handle this at the member level.
3. Document the behaviour in `docs/languages.md` as a known limitation.

**Resolution.** Closed by the maintainer on 2027-01-02. The Issue names no case in which code is lost. A class that a processor only adds members to still declares its name in the source, so it is scanned, and only the added members are left out. `toolchain_lombok` in `scripts/check/toolchain.sh` scans such a class, `Customer` with `@Getter` and `@Builder`.
