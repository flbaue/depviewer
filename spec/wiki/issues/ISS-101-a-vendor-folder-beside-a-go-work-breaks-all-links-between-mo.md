---
id: ISS-101
type: issue
title: A vendor folder beside a go.work breaks all links between modules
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

# A vendor folder beside a go.work breaks all links between modules

**What's unresolved.** When does the extractor use a vendor folder in a workspace?

**Affects.** [[BB-017-go-extractor]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5, the main case twice. A `go.work` uses `.` and `./tools`. The root module has a `vendor/modules.txt` that lists a dependency. `tools` calls `L()` of the root module. The scan prints `its go.work does not load, so it loads alone` and `inconsistent vendoring`, the call becomes an external, and a rule `forbid tools -> lib` passes with exit code 0. Without the vendor folder the check fails as it should. `vendored()` in `extractors/go/load.go:307-323` only tests whether the file exists. Go uses a vendor folder in a workspace only when `modules.txt` starts with `## workspace`.

**Options.**
1. Require that header in a workspace, and its absence for a module that loads alone. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
