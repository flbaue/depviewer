---
id: ISS-104
type: issue
title: The scan ignores the user's GOWORK
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The scan ignores the user's GOWORK

**What's unresolved.** Does the environment variable `GOWORK` apply to a scan?

**Affects.** [[BB-017-go-extractor]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5.

- With `GOWORK=off`, a project with a `go.work` is still read as a workspace. A build would use the required version.
- A `GOWORK` that names a file outside the project is ignored, so references between its modules become externals.

[[FR-109-load-go-modules-as-the-user-s-environment-says]] says that modules load as the user's environment says. The code is in `extractors/go/load.go:302-306`.

**Options.**
1. Honour `off` and an explicit path. (Recommended.)
2. Name the exception in [[FR-109-load-go-modules-as-the-user-s-environment-says]] and `docs/languages.md`.

**Resolution.** Open.
