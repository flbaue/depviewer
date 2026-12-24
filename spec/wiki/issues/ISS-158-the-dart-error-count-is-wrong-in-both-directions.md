---
id: ISS-158
type: issue
title: The Dart error count is wrong in both directions
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-010-dart-extractor]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The Dart error count is wrong in both directions

**What's unresolved.** Which diagnostics of the Dart analyzer count as errors?

**Affects.** [[BB-010-dart-extractor]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]], [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Dart 3.14.5.

- **Too many:** with `errors: {todo: error, unused_local_variable: error}` in `analysis_options.yaml`, code that compiles counts 2 errors.
- **Too few:** `undefined_function: ignore` and `// ignore:` hide unresolved names.
- **Not counted:** a file on which the analyzer crashes gives only a note, and Dart looks complete.

The code is in `extractors/dart/bin/extract.dart:73-78`.

**Options.**
1. Count the compile errors of the language, whatever the project configures, and one error per file that was skipped. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
