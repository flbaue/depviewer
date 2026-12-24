---
id: ISS-169
type: issue
title: A Dart file that is not UTF-8 is empty without a note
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

# A Dart file that is not UTF-8 is empty without a note

**What's unresolved.** What should a scan say about a Dart file it cannot decode?

**Affects.** [[BB-010-dart-extractor]], [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5. A file with one Latin-1 byte in a comment gives an empty file element. The scan reports 0 errors and no note. `dart analyze` is silent too.

**Options.**
1. Count an error and name the file. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
