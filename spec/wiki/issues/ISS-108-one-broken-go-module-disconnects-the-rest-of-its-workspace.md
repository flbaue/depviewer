---
id: ISS-108
type: issue
title: One broken Go module disconnects the rest of its workspace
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

# One broken Go module disconnects the rest of its workspace

**What's unresolved.** What should happen to a workspace in which one module does not load?

**Affects.** [[BB-017-go-extractor]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. When one `go.mod` of a workspace has an unknown directive, every module loads alone. References between the healthy modules become externals, so rules between them stop matching. The errors are counted. The documentation names the fallback, but not this effect. The code is in `extractors/go/load.go:189-197`.

**Options.**
1. Load the workspace again without the broken modules, before loading each module alone. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
