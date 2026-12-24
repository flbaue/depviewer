---
id: ISS-087
type: issue
title: Java loses common references to Kotlin declarations
status: resolved
created: 2026-12-24
updated: 2026-12-24
sources: ["[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: ["[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-062-link-java-references-to-kotlin-declarations]]", "[[FR-148-say-how-to-complete-a-scan]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-24
---

# Java loses common references to Kotlin declarations

**What's unresolved.** Which Java references to Kotlin declarations must resolve?

**Affects.** [[BB-007-java-scanner]], [[FR-062-link-java-references-to-kotlin-declarations]], [[BB-008-kotlin-scanner]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. [[FR-062-link-java-references-to-kotlin-declarations]] says that none of these references appear as unresolved externals. These do, or are lost:

| Java code | Result |
|---|---|
| `import static k.UKt.helper; helper();` | `?j.M.helper` |
| `base()` inherited from a Kotlin class | `?j.M.base` |
| `super.hook()` on a Kotlin superclass | `?super.hook` |
| `new KSvc().process()` | `?<any>.process` |
| `l.forEach(s -> s.process())` | `?<any>.process` |
| second call in `s.next().process()` | nothing |
| `var d = p.dep(); d.run();` with a Kotlin `dep()` | nothing |

After a build, `--classes --cp` with the compiled classes records these calls. [[FR-148-say-how-to-complete-a-scan]] suggests it, and names the lost calls as a known limit of a scan without a build.

In reverse, Kotlin loses a member that a Java class inherits from a Kotlin class. Calls on typed variables, `INSTANCE`, companions and `UKt.f()` work. The code is in `extractors/jvm/src/depviewer/JavaScanner.java:307-310`, `extractors/jvm/src/depviewer/JavaScanner.java:431-441` and `extractors/jvm/src/depviewer/JavaRefs.java:51-66`.

**Options.**
1. Resolve static imports and Kotlin supertypes by name, and carry the declared type of a Kotlin member along a chain. (Recommended.)
2. Give the Java compiler generated stubs of the Kotlin declarations. All forms then resolve, but the stubs are a larger piece of work.

**Resolution.** Option 2, decided by the maintainer on 2026-12-24, as part of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]: its analysis gives `javac` the types of the Kotlin declarations. FR-052 is planned soon, so option 1 would be work for a short time. A test with depviewer built from [PR 135](https://github.com/flbaue/depviewer/pull/135#issuecomment-8025079164) supports this: with classes from Kotlin 2.4.0 on `--cp`, a probe project went from 27 Java errors to 0, and calls on what Kotlin code returns were recorded. The same test shows a risk: some links went to the class instead of the member, such as `new KEx("x")` to `KEx` instead of its constructor, and FR-052 has a criterion against that. Whether the types can come without a build is open and a question of FR-052's trial. Until FR-052 is delivered, the references above stay unresolved in a scan without a build.
