---
id: ISS-173
type: issue
title: The documentation does not name four limits of Dart
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The documentation does not name four limits of Dart

**What's unresolved.** Which limits of the Dart analysis should `docs/languages.md` name?

**Affects.** [[BB-010-dart-extractor]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. The code behaves as designed, but `docs/languages.md` does not say it:
- Files in `example/`, `benchmark/`, `hook/`, `test_driver/` and at the root of the package are not scanned, and no note says so.
- A file with only `export` lines has no dependencies.
- Of a conditional import, only the default counts.
- A constructor called through a `typedef` links to the class.

**Options.**
1. Name all four in `docs/languages.md`, and print a note for the folders. (Recommended.)
2. Only add the text.

**Resolution.** Open.
