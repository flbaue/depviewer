---
id: ISS-180
type: issue
title: The reports do not name compiled classes that were too old to use
status: open
created: 2026-12-24
updated: 2026-12-28
sources: []
related: ["[[ISS-200-six-issue-pages-have-no-inbound-links]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The reports do not name compiled classes that were too old to use

**What's unresolved.** Should the reports say how many compiled classes `--classes` left out because they are older than their source?

**Affects.** [[FR-070-read-dependencies-from-compiled-classes]], [[FR-145-report-the-gaps-of-a-scan-in-check]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `643c797` with JDK 21 and classes from Kotlin 2.4.0. After the build, one Java and one Kotlin file were changed. The scan with `--classes --cp target/classes` printed "compiled classes: 1 read, 3 older than their source and left out". For the Kotlin file the scan lacks what only compiled classes show, such as the chosen overload. `check --require-complete` did not mention the old classes and exited 0. The number is only in the log.

No planned requirement covers this. [[FR-163-read-compiled-classes-over-mcp]] only brings `--classes` to the MCP tools, so an agent can then get such an answer too and sees no hint. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] gives exact Kotlin links without compiled classes, but `--classes` stays for Java and Kotlin ([[FR-070-read-dependencies-from-compiled-classes]]). After that, old classes lose much less, because the overload in the example is then found without them. The maintainer chose on 2026-12-24 to record the idea from the review of [PR 135](https://github.com/flbaue/depviewer/pull/135).

**Options.**
1. Name the number of old classes as a known limit in the reports, with the advice to build again. (Recommended: the scanner already counts them, and the exit code stays the same.)
2. Report a gap, so that `--require-complete` fails. After a fresh checkout with a cached build all sources can look newer, and the check would then fail for no real reason.
3. Leave it in the log only.

**Resolution.** Open.
