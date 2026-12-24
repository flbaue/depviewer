---
id: ISS-178
type: issue
title: The causes of an incomplete scan have no count and no example
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: []
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The causes of an incomplete scan have no count and no example

**What's unresolved.** How much should the report of a cause say about the errors behind it?

**Affects.** [[FR-148-say-how-to-complete-a-scan]], [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[CC-002-extractor-contract]].

**Context / evidence.** Tested on 2026-12-24 at commit `643c797` with JDK 21. A cause has `code`, `message` and `fix`. The report gives the number of errors per language, not per cause. With two causes a reader cannot tell which one matters more. The code `other-errors` says "fix the first error it shows", but that error is only in the log of the scan, which readers of the JSON report or users of the MCP server do not see. The maintainer chose on 2026-12-24 to record this idea from the review of [PR 135](https://github.com/flbaue/depviewer/pull/135).

**Options.**
1. Add the number of errors and the first error, with file and line, to each cause in the model, the reports and the viewer's tooltip. (Recommended.) The extractors must then assign every error to one cause.
2. Add only the first error. That is less work, but the weight of each cause stays unknown.
3. Leave it. The log of the scan shows the first five errors of Java, without their cause.

**Resolution.** Open.
