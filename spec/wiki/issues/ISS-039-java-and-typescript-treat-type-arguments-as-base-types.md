---
id: ISS-039
type: issue
title: Java and TypeScript treat type arguments as base types
status: resolved
created: 2026-12-22
updated: 2026-12-24
sources: []
related: ["[[FR-003-analyse-java-with-the-jdk-compiler]]", "[[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[ISS-125-namespaces-and-mixin-calls-count-as-base-types]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Java and TypeScript treat type arguments as base types

**What's unresolved.** Which parts of a generic base type express inheritance?

**Affects.** [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** [Reviewed extractors/jvm/src/depviewer/JavaScanner.java](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/jvm/src/depviewer/JavaScanner.java#L292-L297). Scan `class Box<T> {} class Payload {} class User extends Box<Payload> {}`. JDK 21 and TypeScript 5.9.3 both produced two `extends` edges from User. Only Box is a base class. Java carries the kind into the argument subtree. [TypeScript](https://github.com/flbaue/depviewer/blob/b506329/extractors/typescript/extract.mjs#L274-L289) checks for any enclosing heritage clause.

**Options.**
1. Give Box the inheritance edge and Payload a `uses` edge. Check nested arguments and implemented interfaces too.
2. Keep clause-wide classification and document that rules filtering inheritance can also match ordinary type references.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-003-analyse-java-with-the-jdk-compiler]] and [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] state it. The steps `java` and `ts` of `scripts/check.sh` test it, also for nested arguments.
