---
id: FR-117
type: functional-requirement
title: "Scan Java and Kotlin files outside every source root"
status: draft
created: 2026-12-10
updated: 2026-12-10
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: m6-easy-start
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Scan Java and Kotlin files outside every source root

## Rationale

[[FR-002-find-modules-by-their-build-markers]] scans a folder as a plain source root only when no `src/{main,test}/{java,kotlin}` folder exists anywhere below it. In depviewer's repository one fixture's `src/main/java` was enough to drop the 14 files of `extractors/jvm/src/`, and with them 2,623 dependencies, without a message.

## Requirement

`.java` and `.kt` files that lie in no `src/{main,test}/{java,kotlin}` folder, in no folder [[FR-002-find-modules-by-their-build-markers]] skips and in nothing [[FR-116-exclude-folders-from-a-scan]] excludes are scanned too. They form plain source roots, one per root folder their package clauses give ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]). The scan prints one note per plain root found this way, with its folder and number of files.

A tree without any `src/{main,test}/{java,kotlin}` folder is scanned as before.

## Acceptance criteria

- [ ] A tree with `app/src/main/java/a/A.java` and `tools/gen/src/g/Gen.java` (`package g`) gives the modules `app` and `gen`, and the scan prints a note naming `tools/gen/src` with 1 file.
- [ ] A scan of depviewer's repository with `--exclude 'test/**'` holds the 14 files of `extractors/jvm/src/`.
- [ ] With `--exclude tools`, the same tree gives only `app` and prints no note.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
