---
id: ISS-172
type: issue
title: The Dart extractor installs packages without enforcing its lock file
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-006-toolchain-runner]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The Dart extractor installs packages without enforcing its lock file

**What's unresolved.** Must the installation fail when a package differs from `pubspec.lock`?

**Affects.** [[BB-006-toolchain-runner]], [[CON-010-extractors-pin-their-dependencies]].

**Context / evidence.** Reviewed on 2026-12-24 at commit `527586f`.

> [!assumption]
> Found by reading the code, not reproduced.

`internal/toolchain/run.go:241` runs `dart pub get` without `--enforce-lockfile`. A package whose hash differs from the lock file would probably only cause a warning. [[CON-010-extractors-pin-their-dependencies]] says that extractors pin their dependencies.

**Options.**
1. Add `--enforce-lockfile`. (Recommended.)
2. Keep it when a supported SDK cannot install with the option.

**Resolution.** Open.
