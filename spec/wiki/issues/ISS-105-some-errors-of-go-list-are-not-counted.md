---
id: ISS-105
type: issue
title: Some errors of go list are not counted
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

# Some errors of go list are not counted

**What's unresolved.** Which errors that `go list` reports count?

**Affects.** [[BB-017-go-extractor]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5.

- A forbidden import of an `internal` package fails `go build`, but the scan reports 0 errors. Its position is relative to the module, and `extractors/go/errors.go:331` compares it with absolute paths.
- A `//go:embed` pattern without a matching file gives 0 errors, because the extractor does not ask `go/packages` for embedded files.

**Options.**
1. Resolve relative positions against the folder of the load, and request embedded files. (Recommended.)
2. Fix the positions and document that embed patterns are not checked.

**Resolution.** Open.
