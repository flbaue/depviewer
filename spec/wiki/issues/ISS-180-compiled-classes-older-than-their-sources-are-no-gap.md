---
id: ISS-180
type: issue
title: Compiled classes older than their sources are no gap
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: []
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Compiled classes older than their sources are no gap

**What's unresolved.** Should a scan whose compiled classes are older than their sources report a gap?

**Affects.** [[FR-070-read-dependencies-from-compiled-classes]], [[FR-145-report-the-gaps-of-a-scan-in-check]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `643c797` with JDK 21 and classes from Kotlin 2.4.0. After the build, one Java and one Kotlin file were changed. The scan with `--classes --cp target/classes` printed "compiled classes: 1 read, 3 older than their source and left out". `check --require-complete` listed no gap for them and exited 0. `javac` also read the old Kotlin classes from `--cp`, so it checks the Java code against Kotlin declarations that may have changed. `docs/agents.md` only tells the reader to build again after each change. The maintainer chose on 2026-12-24 to record this idea from the review of [PR 135](https://github.com/flbaue/depviewer/pull/135).

**Options.**
1. Report a gap with a cause of its own and the number of old classes, and let `--require-complete` fail on it. (Recommended: the scanner already counts them.) Classes on `--cp` that belong to a scanned module count too.
2. Report them as a known limit only. `--require-complete` still passes.
3. Leave it to the docs. A scan with old classes keeps looking complete.

**Resolution.** Open.
