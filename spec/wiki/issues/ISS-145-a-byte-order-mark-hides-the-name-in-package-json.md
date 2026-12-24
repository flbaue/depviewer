---
id: ISS-145
type: issue
title: A byte order mark hides the name in package.json
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A byte order mark hides the name in package.json

**What's unresolved.** Should discovery accept a byte order mark in `package.json`?

**Affects.** [[BB-016-go-scanner-core]], [[FR-002-find-modules-by-their-build-markers]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`. A module whose `package.json` starts with a byte order mark is named after its folder. No note says so.

**Options.**
1. Strip the mark before parsing. (Recommended.)
2. Print a note when a `package.json` does not parse.

**Resolution.** Open.
