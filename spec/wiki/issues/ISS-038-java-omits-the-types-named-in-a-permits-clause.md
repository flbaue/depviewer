---
id: ISS-038
type: issue
title: Java omits the types named in a permits clause
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-003-analyse-java-with-the-jdk-compiler]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Java omits the types named in a permits clause

**What's unresolved.** How should a sealed type refer to each subtype it explicitly permits?

**Affects.** [[FR-003-analyse-java-with-the-jdk-compiler]].

**Context / evidence.** [Reviewed extractors/jvm/src/depviewer/JavaScanner.java](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/jvm/src/depviewer/JavaScanner.java#L289-L297). With JDK 21, scan `sealed interface Parent permits Child {}` and `final class Child implements Parent {}`. The fragment contains only the reverse edge from Child to Parent. The visitor skips the permits clause. Rules cannot see the explicit reference from Parent.

**Options.**
1. Record a `uses` edge at each name in the explicit clause. Check that inferred permits add no source references.
2. Introduce a distinct kind so rules can filter these references separately. This changes the extractor contract.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-003-analyse-java-with-the-jdk-compiler]] states it, and the step `java` of `scripts/check.sh` tests it. A sealed type and its permitted subtypes in other files now form a cycle at type and file level, which the release notes must say.
