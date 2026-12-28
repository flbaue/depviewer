---
id: ISS-179
type: issue
title: The option require-complete accepts no expected causes
status: resolved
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
resolved: 2026-12-25
---

# The option require-complete accepts no expected causes

**What's unresolved.** Should `--require-complete` be able to accept errors that are expected in a project?

**Affects.** [[FR-145-report-the-gaps-of-a-scan-in-check]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `643c797` with JDK 21. A project whose Java code uses its own Kotlin code gives `java-kotlin-references` in a scan without a build. `check --require-complete` then exits 2. A team with such a project can build first and scan with `--classes --cp`, or do without the option, and then no other error fails the check either. The maintainer chose on 2026-12-24 to record this idea from the review of [PR 135](https://github.com/flbaue/depviewer/pull/135).

**Options.**
1. Leave it until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is delivered. (Recommended: its aim is that these errors disappear, and then no known cause is expected any more.)
2. Let the option take the codes to accept, such as `--accept java-kotlin-references`. The report still lists them.
3. Accept `java-kotlin-references` always. The option then no longer means that the scan saw everything.

**Resolution.** Option 1. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is delivered: Java gets the types of the Kotlin code without a build, and the extractor no longer reports `java-kotlin-references`, the only cause this Issue wanted to accept. The maintainer suggested on 2026-12-25 to close Issues of the old analysis as outdated.
