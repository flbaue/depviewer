---
id: ISS-107
type: issue
title: A go.work that uses a symlinked folder loses the module
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A go.work that uses a symlinked folder loses the module

**What's unresolved.** How should a workspace find a module behind a symlink?

**Affects.** [[BB-017-go-extractor]], [[FR-109-load-go-modules-as-the-user-s-environment-says]], [[FR-110-find-go-modules-packages-and-files]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. A `go.work` has `use ./lib`, and `lib` is a symlink to `reallib`. The module's code is missing, the note says `excluded by build constraints`, the scan reports 0 errors and `check` exits 0. `extractors/go/load.go:280-282` resolves symlinks, while `extractors/go/extract.go:168-178` compares plain paths.

**Options.**
1. Compare real paths, and count an error when a module with files gives no package. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
