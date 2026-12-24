---
id: ISS-157
type: issue
title: Clearing the pub cache breaks Dart scans
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-006-toolchain-runner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Clearing the pub cache breaks Dart scans

**What's unresolved.** How does the scan notice that the packages of the Dart extractor are gone?

**Affects.** [[BB-006-toolchain-runner]], [[FR-006-analyse-dart-with-the-dart-analyzer]], [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`. After `dart pub cache clean`, each scan prints compile errors, skips Dart and exits 0. The marker `.pub-get-done` still says that the setup is done. It stays so until the user deletes the cache of depviewer. A CI job that keeps only `~/.cache` has the same problem. The code is in `internal/toolchain/run.go:235-251`.

**Options.**
1. Keep the packages in the cache folder of the extractor. (Recommended.)
2. Check that the packages exist and run `dart pub get` again when they do not.

**Resolution.** Open.
