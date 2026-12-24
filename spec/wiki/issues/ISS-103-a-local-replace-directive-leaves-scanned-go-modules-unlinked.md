---
id: ISS-103
type: issue
title: A local replace directive leaves scanned Go modules unlinked
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A local replace directive leaves scanned Go modules unlinked

**What's unresolved.** Should a module that `replace` points to a scanned folder link to that folder?

**Affects.** [[BB-017-go-extractor]], [[FR-053-analyse-go]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. `app` has `replace example.com/lib => ../lib`, both modules are scanned, and there is no `go.work`. The call `lib.L()` becomes an external, although the model has `lib.L`. The rule `forbid module:app -> module:lib` exits 0 with 0 errors and no note. [[FR-053-analyse-go]] makes such imports externals "as go build sees them", but `go build` compiles that very folder. The code is in `extractors/go/edges.go:235-251`.

**Options.**
1. Link the reference when its declaration lies in a scanned module, as for a `go.work`. (Recommended.)
2. Keep the external and print a note that names the two modules.

**Resolution.** Open.
