---
id: FR-148
type: functional-requirement
title: Say how to complete a scan
status: review
created: 2026-12-23
updated: 2026-12-24
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[DT-026-complete]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-002-extractor-contract]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]"]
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
delivery-checked: "2026-12-24T15:15:35+00:00"
---

# Say how to complete a scan

## Rationale

A scan that is not [[DT-026-complete|complete]] says so with a number at most. A user or an agent cannot tell why, whether it matters and what to do about it. An agent can take "no violations" on such a scan for a pass.

## Requirement

For every skipped input and every language with errors, the gaps that [[FR-145-report-the-gaps-of-a-scan-in-check]] lists, depviewer says what happened, what it means for the result and what to try. Each cause has a stable code:

| Code | Cause | What to try |
|---|---|---|
| `java-library-missing` | A library is not on the classpath | Let the build write `target/classpath.txt` ([[FR-106-read-what-an-existing-build-wrote]]) or pass `--cp` |
| `java-kotlin-references` | `javac` does not see the project's Kotlin code | Build the project and scan with `--classes --cp` and the compiled classes. Without a build, depviewer matches these references by name and can lose calls |
| `processor-crashed` | An annotation processor threw an exception ([[FR-147-use-the-project-s-toolchain-on-every-scan]]) | Check that the project builds with the same JDK. Calls to generated members can be missing |
| `go-module-missing` | A module is not downloaded | `go mod download`, or `go get` for a package that no module in `go.mod` provides |
| `go-too-old` | The module needs a newer Go | Install the version it names or let `GOTOOLCHAIN` switch |
| `dart-packages-missing` | The package has no package configuration | `dart pub get` or `flutter pub get` |
| `npm-packages-missing` | An imported package is not installed | `npm install`, or the project's own package manager |
| `toolchain-missing` | A language was skipped because no supported toolchain was found | Install one or set `DEPVIEWER_<TOOL>` |
| `extractor-not-prepared` | A language was skipped because depviewer could not install or start its extractor | Allow the one-time download or restore depviewer's cache folder |
| `extractor-failed` | A module was skipped because depviewer's own extractor broke off or printed a broken result | Report it to depviewer with the messages of the scan |
| `other-errors` | Any other error | Build the project and fix the first error shown |

- **Terminal.** Every scan prints one note per cause and module, with the suggestion.
- **JSON.** Each skipped input and each language with errors in `gaps` carries its causes, each with `code`, `message` and `fix`. The reports of `query` get the same `gaps` as those of `check`, so MCP has them too.
- **Viewer.** The tooltip of the *incomplete* mark names the causes and what to try.
- **Docs.** A page "Incomplete results" explains each code. `docs/agents.md` tells agents that no violations on an incomplete scan prove nothing, to try the fix and scan again, and otherwise to report the gap. For `java-kotlin-references`, the reports name what is lost without a build as a known limit: some calls and accesses in expressions that use Kotlin code or its types. The docs say to build again after each change, because a scan with old classes looks complete. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is to record them without a build ([[ISS-087-java-loses-common-references-to-kotlin-declarations]]).

When a library or package is missing, the other errors of a file that uses it count towards that cause. An error counts as `java-kotlin-references` only when what it names is Kotlin code. Otherwise a file that uses Kotlin code would hide its real errors. Some valid Java code next to Kotlin still gives `other-errors`, such as throwing a Kotlin exception. The docs page says so.

depviewer only suggests a command and never runs it ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). Causes do not change the exit code. [[FR-145-report-the-gaps-of-a-scan-in-check]] says which gaps do.

## Acceptance criteria

- [x] A scan of a Java file that imports a class of a missing library prints `--cp` as a suggestion, and `check --format json` has the code `java-library-missing`.
- [x] A scan of `test/fixture/`, where Java uses Kotlin code, gives `java-kotlin-references` and suggests a build and `--classes --cp`.
- [x] A scan of that fixture after a build, with `--classes --cp` and its compiled classes, has no `java-kotlin-references`. Such a scan of a project with Java code next to Kotlin records the calls that are lost without a build.
- [x] With `java-kotlin-references`, the reports of `check` and `query` name as a known limit some calls and accesses in expressions that use Kotlin code or its types.
- [x] A Java file that uses Kotlin code and has another error gives `other-errors` too, also when the missing name is the name of a Kotlin member.
- [x] A scan of a copy of `test/fixture-dart/` without `.dart_tool/` gives `dart-packages-missing` in the JSON of `check` and `query`, and the viewer's tooltip names `dart pub get`.
- [x] The Go fixture's missing module gives `go-module-missing`, and the scan downloads nothing with `GOPROXY=off`.
- [x] Without a Dart SDK, a project with a Dart package gives `toolchain-missing` and names `DEPVIEWER_DART`.
- [x] A TypeScript project that imports a package without `node_modules` gives `npm-packages-missing`.
- [x] With a Dart SDK but a failing `dart pub get` for the extractor, a project with a Dart package gives `extractor-not-prepared`, not `toolchain-missing`.
- [x] When depviewer's extractor crashes or prints a broken result, its modules give `extractor-failed`.
- [x] A complete scan has no cause in any report.
- [x] A check fails when a code of the core is missing in the docs page.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
