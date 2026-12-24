---
id: ISS-112
type: issue
title: Go calls inside a blank variable count as plain uses
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: minor
kind: ambiguity
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Go calls inside a blank variable count as plain uses

**What's unresolved.** Which edge kinds does code in `var _ = f(func() {...})` give?

**Affects.** [[BB-017-go-extractor]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. [[FR-112-derive-go-dependencies-from-the-type-checker]] gives `uses` for `var _ I = (*T)(nil)`, a check at compile time. `extractors/go/edges.go:231` applies this to every blank variable, also to code that runs. Whole Ginkgo test suites have that form, so a rule on `call` misses them.

**Options.**
1. Give `uses` only when the value has no function literal and no call. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
