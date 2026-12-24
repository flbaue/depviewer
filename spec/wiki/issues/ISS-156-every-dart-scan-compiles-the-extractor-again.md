---
id: ISS-156
type: issue
title: Every Dart scan compiles the extractor again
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

# Every Dart scan compiles the extractor again

**What's unresolved.** How long may a Dart scan of one small file take?

**Affects.** [[BB-006-toolchain-runner]], [[QR-003-the-check-takes-about-as-long-as-a-scan]], [[FR-006-analyse-dart-with-the-dart-analyzer]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`. A scan of one tiny file takes about 10 s, because `dart` compiles the analyzer from source on each run (`internal/toolchain/run.go:251`). A compiled kernel file handled the same request in 2.6 s.

**Options.**
1. Compile the extractor once into the cache, per SDK version, as for Go. (Recommended.)
2. Keep it and name the start time in `docs/languages.md`.

**Resolution.** Open.
