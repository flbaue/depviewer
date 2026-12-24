---
id: ISS-106
type: issue
title: Repeated Go constants lose the dependencies of their group
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]", "[[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Repeated Go constants lose the dependencies of their group

**What's unresolved.** Do constants that repeat the expression above them depend on what it names?

**Affects.** [[BB-017-go-extractor]], [[FR-112-derive-go-dependencies-from-the-type-checker]], [[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5, the main case twice. In `const ( A kinds.Kind = iota + kinds.Base; B; C )` only `A` depends on `kinds.Kind` and `kinds.Base`. `B` and `C` have no edges. Queries for the dependents of `kinds.Kind` miss them, while package rules still see `A`. [[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]] settled the similar case of shared declarations. The code is in `extractors/go/edges.go:168-176`.

**Options.**
1. Apply the references of the last explicit line to each constant that repeats it. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
