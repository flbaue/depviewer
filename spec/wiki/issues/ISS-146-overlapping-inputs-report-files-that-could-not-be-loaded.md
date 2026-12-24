---
id: ISS-146
type: issue
title: Overlapping inputs report files that could not be loaded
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

# Overlapping inputs report files that could not be loaded

**What's unresolved.** What should a scan say when one input lies in another?

**Affects.** [[BB-009-typescript-extractor]], [[FR-002-find-modules-by-their-build-markers]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `depviewer proj proj/apps/app` prints `1 file(s) could not be loaded`, although the model has the file.

**Options.**
1. Drop an input that lies in another one before the scan. (Recommended.)
2. Only correct the message.

**Resolution.** Open.
