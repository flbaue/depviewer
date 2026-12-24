---
id: ISS-113
type: issue
title: A scan runs a gopackagesdriver found on the PATH
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A scan runs a gopackagesdriver found on the PATH

**What's unresolved.** May a scan start the program `gopackagesdriver`?

**Affects.** [[BB-017-go-extractor]], [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]], [[FR-109-load-go-modules-as-the-user-s-environment-says]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5. The library `go/packages` starts a program named `gopackagesdriver` when it finds one on the `PATH`. A test program ran during a scan. The documentation does not mention it. Bazel projects use such a driver. Nobody has tested how a real one changes the model.

**Options.**
1. Set `GOPACKAGESDRIVER=off`, so that every scan uses the `go` command. (Recommended.)
2. Allow it as part of the user's toolchain and document it.

**Resolution.** Open.
