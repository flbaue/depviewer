---
id: ISS-174
type: issue
title: Packages named like build output are left out
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Packages named like build output are left out

**What's unresolved.** When is a folder named `build`, `out`, `bin`, `target`, `dist` or `coverage` build output?

**Affects.** [[BB-016-go-scanner-core]], [[FR-002-find-modules-by-their-build-markers]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]], [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]], [[FR-003-analyse-java-with-the-jdk-compiler]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f`, the main case twice. Discovery skips folders with these names at any depth and prints no note (`SkipDirs` in `internal/discover/discover.go`):
- **Java and Kotlin:** `src/main/java/com/acme/build/Builder.java` is missing. A class that uses it gets compile errors, and the hint blames missing libraries (`internal/discover/jvmroots.go:145` and `internal/discover/jvmroots.go:158`).
- **TypeScript:** `bin/app.ts`, the usual entry point of a CDK app, and `src/build/s.ts` are missing. [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]] does not list `bin` and `target`.
- **Dart:** `lib/src/target/x.dart` is missing, and its types become externals of the project's own package. [[FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed]] excludes only `.dart_tool/` and `build/`.

`docs/usage.md` promises that Go packages with such names are scanned.

**Options.**
1. Skip these folders only beside a build marker such as `package.json` or `pom.xml`, never below a source root. Print a note for each skipped folder that holds sources. (Recommended.)
2. Keep the list and print a note. The user sees the gap, but cannot scan the folder without renaming it.

**Resolution.** Open.
