---
id: ISS-109
type: issue
title: An import cycle between Go packages loses one direction
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# An import cycle between Go packages loses one direction

**What's unresolved.** Should the model show a cycle that Go refuses to compile?

**Affects.** [[BB-017-go-extractor]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. Packages `a` and `b` import each other. The edges from `a` to `b` are missing, so `no-cycles` reports nothing. The scan counts errors. `extractors/go/missing.go:30` leaves out a name when its package belongs to the project.

**Options.**
1. Look up such a name among the declarations of the project. (Recommended.)
2. Accept it, because the code does not compile and the errors are counted.

**Resolution.** Open.
