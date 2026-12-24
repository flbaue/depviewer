---
id: ISS-110
type: issue
title: Valid module lines in go.mod are misread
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

# Valid module lines in go.mod are misread

**What's unresolved.** Which forms of the `module` directive must discovery read?

**Affects.** [[BB-016-go-scanner-core]], [[FR-110-find-go-modules-packages-and-files]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`.

| Line in `go.mod` | Module name in the model |
|---|---|
| `module example.com/cm// Deprecated: x` | `example.com/cm//` |
| `module (` with the path on the next line | `(` |
| `module` line with an indent | the folder name |

In a `go.work`, the last two forms also lose all files, because the extractor uses the name as a load pattern. The code is in `internal/discover/golang.go:118` and `extractors/go/load.go:225`.

**Options.**
1. Read the line with the existing `directiveFields`, and load modules by folder. (Recommended.)
2. Ask `go mod edit -json` for the name. It reads every form, but starts one more process per module.

**Resolution.** Open.
