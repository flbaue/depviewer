---
id: ISS-100
type: issue
title: The Go extractor needs about 350 MB of memory per module
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: major
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The Go extractor needs about 350 MB of memory per module

**What's unresolved.** How much memory may a scan of many Go modules need?

**Affects.** [[BB-017-go-extractor]], [[FR-109-load-go-modules-as-the-user-s-environment-says]], [[FR-053-analyse-go]], [[FR-145-report-the-gaps-of-a-scan-in-check]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5, the main case twice. N independent modules, each with one file that imports `net/http`:

| Modules | Peak memory | Time |
|---|---|---|
| 1 | 349 MB | 2.0 s |
| 10 | 3.4 GB | 14.8 s |
| 30 | 10.9 GB | 50 s |

With 2.5 GB of address space the extractor crashes on 10 modules. The scan skips all Go code and exits 0, and `check` misses two violations. [[FR-145-report-the-gaps-of-a-scan-in-check]] will make such a check fail, but the memory use stays. `extractors/go/load.go:219-222` type-checks every dependency from source with its function bodies, and `extractors/go/extract.go:107` keeps all packages until the end.

**Options.**
1. Drop the function bodies of files outside the project with `packages.Config.ParseFile`. A trial on 10 modules lowered the peak from 3.4 to 1.4 GB and the time from 7.6 to 3.9 s, with the same fragment. Then release the packages of each module after reading them. (Recommended.)
2. Run the extractor once per module. The peak stays at that of one module, but dependencies are checked again each time.

**Resolution.** Open.
