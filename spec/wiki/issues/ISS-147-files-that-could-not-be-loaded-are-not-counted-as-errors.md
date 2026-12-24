---
id: ISS-147
type: issue
title: Files that could not be loaded are not counted as errors
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Files that could not be loaded are not counted as errors

**What's unresolved.** Does a file that the extractor could not load count as an error?

**Affects.** [[BB-009-typescript-extractor]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. The extractor prints such files on standard error (`extractors/typescript/extract.mjs:420`). The field `errors` does not include them, so the language looks complete.

**Options.**
1. Count one error per file. (Recommended.)
2. Report them as skipped input with [[FR-145-report-the-gaps-of-a-scan-in-check]].

**Resolution.** Open.
