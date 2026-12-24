---
id: ISS-162
type: issue
title: Dart packages inside test lose the test flag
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

# Dart packages inside test lose the test flag

**What's unresolved.** To which module do the files of a package in `test/` belong?

**Affects.** [[BB-016-go-scanner-core]], [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]], [[FR-002-find-modules-by-their-build-markers]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`. A package `test/fix/` with its own `pubspec.yaml` is in the file list of both modules, so the number of files is too high. The files count as production code, and `--no-tests` still scans them. Their deliberate errors count for the project. The code is in `internal/discover/discover.go:234-259` and `extractors/dart/bin/extract.dart:47-51`.

**Options.**
1. Stop at a nested `pubspec.yaml`, and pass the test flag on to the nested package. (Recommended.)
2. Leave such packages to `--exclude`, and only correct the number of files.

**Resolution.** Open.
