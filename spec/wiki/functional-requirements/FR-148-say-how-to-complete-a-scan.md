---
id: FR-148
type: functional-requirement
title: Say how to complete a scan
status: review
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-076-chat-show-the-causes-of-an-incomplete-scan-without-a-mouse]]", "[[SRC-078-chat-the-built-steps-of-m13-to-revisit]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: ["[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[DT-026-complete]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-002-extractor-contract]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]", "[[ISS-194-jvm-extractor-catches-only-failed-exception]]", "[[ISS-216-five-delivered-requirements-marked-outdated-by-related-only]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-011-jvm-extractor]]", "[[BB-017-go-extractor]]", "[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery: implemented
delivery-checked: "2027-01-02T01:40:03+00:00"
---

# Say how to complete a scan

## Rationale

A scan that is not [[DT-026-complete|complete]] says so with a number at most. A user or an agent cannot tell why, whether it matters and what to do about it. An agent can take "no violations" on such a scan for a pass.

## Requirement

For every skipped input and every language with errors, the gaps that [[FR-145-report-the-gaps-of-a-scan-in-check]] lists, depviewer says what happened, what it means for the result and what to try. Each cause has a stable code:

| Code | Cause | What to try |
|---|---|---|
| `java-library-missing` | A library is not on the classpath | Let the build write `target/classpath.txt` ([[FR-106-read-what-an-existing-build-wrote]]) or pass `--cp` |
| `kotlin-library-missing` | A library that Kotlin code uses is not on the classpath | As for `java-library-missing` |
| `processor-crashed` | An annotation processor threw an exception ([[FR-147-use-the-project-s-toolchain-on-every-scan]]) | Check that the project builds with the same JDK. Calls to generated members can be missing |
| `go-module-missing` | A module is not downloaded | `go mod download`, or `go get` for a package that no module in `go.mod` provides |
| `go-too-old` | The module needs a newer Go | Install the version it names or let `GOTOOLCHAIN` switch |
| `dart-packages-missing` | The package has no package configuration | `dart pub get` or `flutter pub get` |
| `npm-packages-missing` | An imported package is not installed | `npm install`, or the project's own package manager |
| `toolchain-missing` | A language was skipped because no supported toolchain was found, or Java code has errors because the Kotlin code it uses was skipped ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]) | Install one or set `DEPVIEWER_<TOOL>`. For Kotlin, build the project once, so that its compiler is in the cache of Gradle or Maven. The message names the supported range |
| `extractor-not-prepared` | A language was skipped because depviewer could not install or start its extractor | Allow the one-time download or restore depviewer's cache folder |
| `extractor-failed` | A module was skipped because depviewer's own extractor broke off or printed a broken result, or the Kotlin compiler ran out of memory | Report it to depviewer with the messages of the scan |
| `other-errors` | Any other error | Build the project and fix the first error shown |

- **Terminal.** Every scan prints one note per cause and module, with the suggestion.
- **JSON.** Each skipped input and each language with errors in `gaps` carries its causes, each with `code`, `message` and `fix`. The reports of `query` get the same `gaps` as those of `check`, so MCP has them too.
- **Viewer.** The tooltip of the *incomplete* mark names the causes and what to try. The section Scan of the overview has the same text, so that it can be read without a mouse, and lists each skipped module with its language, the reason and what to try ([[SRC-076-chat-show-the-causes-of-an-incomplete-scan-without-a-mouse]]). It lists each cause once, with the languages, their errors and the modules it concerns. Entries with the same message and the same advice are one cause there, whatever their code, and a skipped module counts with its reason. Entries with the code `toolchain-missing` and the same advice are one cause too, because the errors follow from the skipped module ([[SRC-079-chat-the-differences-between-m13-and-its-design]]). Next to the languages of [[FR-119-count-errors-per-language-and-mark-incomplete-languages]], which stay as they are, the header says *Scan incomplete* with the number of causes and leads to the list ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **Docs.** A page "Incomplete results" explains each code. `docs/agents.md` tells agents that no violations on an incomplete scan prove nothing, to try the fix and scan again, and otherwise to report the gap. The code `java-kotlin-references` of v0.6 is gone, because `javac` now knows the project's Kotlin code ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]).

When a library or package is missing, the other errors of a file that uses it count towards that cause. The same goes for a file that uses skipped Kotlin code. A file that uses none keeps `other-errors`.

depviewer only suggests a command and never runs it ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). Causes do not change the exit code. [[FR-145-report-the-gaps-of-a-scan-in-check]] says which gaps do.

## Acceptance criteria

- [x] A scan of a Java file that imports a class of a missing library prints `--cp` as a suggestion, and `check --format json` has the code `java-library-missing`.
- [x] A scan of a Kotlin file that imports a class of a missing library gives `kotlin-library-missing`.
- [x] A scan of valid Java code next to Kotlin code has no cause for Java when all libraries are on the classpath.
- [x] Without a supported Kotlin compiler, the Kotlin code and the Java files that use it give `toolchain-missing`.
- [x] Then a Java file that uses no Kotlin code and has an error still gives `other-errors`.
- [x] A scan of a copy of `test/fixture-dart/` without `.dart_tool/` gives `dart-packages-missing` in the JSON of `check` and `query`, and the viewer's tooltip names `dart pub get`.
- [x] The Go fixture's missing module gives `go-module-missing`, and the scan downloads nothing with `GOPROXY=off`.
- [x] Without a Dart SDK, a project with a Dart package gives `toolchain-missing` and names `DEPVIEWER_DART`.
- [x] A TypeScript project that imports a package without `node_modules` gives `npm-packages-missing`.
- [x] With a Dart SDK but a failing `dart pub get` for the extractor, a project with a Dart package gives `extractor-not-prepared`, not `toolchain-missing`.
- [x] When depviewer's extractor crashes or prints a broken result, its modules give `extractor-failed`.
- [x] A complete scan has no cause in any report.
- [x] The section Scan of the overview shows the causes of a language with errors, with the module and what to try, as visible text.
- [x] It lists each skipped module with its language, the reason and what to try, also when nothing of that language was scanned.
- [x] It names no cause and no skipped module for a complete scan, and shows HTML in a name as text.
- [x] A check fails when a code of the core is missing in the docs page.
- [ ] In the fixture, where Java and Kotlin miss the same library, the section Scan lists that cause once, with both languages and what to try.
- [ ] For the fixture the header says *Scan incomplete: 1 cause* and still marks both languages with their errors. Choosing the line, also with the keyboard, shows the list and moves the focus there. A complete scan has no such line.
- [ ] A scan that only skipped a module has the line too.
- [ ] Without a supported Kotlin compiler, the skipped Kotlin code and the Java errors that follow from it are one cause, with the module, the errors and the advice once.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
