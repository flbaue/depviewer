---
id: FR-147
type: functional-requirement
title: Use the project's toolchain on every scan
status: review
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-011-record-the-provenance-of-every-language-and-module]]", "[[FR-109-load-go-modules-as-the-user-s-environment-says]]", "[[DT-025-trusted-project]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[ISS-197-java-scanner-skips-children-of-generated-classes]]", "[[ISS-216-five-delivered-requirements-marked-outdated-by-related-only]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]", "[[BB-017-go-extractor]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2027-01-02T15:06:59+00:00"
---

# Use the project's toolchain on every scan

## Rationale

Developers scan projects they already build, so asking them to trust the project only hides the better result behind a flag ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). The MCP tools do not offer the flag at all.

## Requirement

Every scan, also through `check`, `query`, `init` and MCP, does what `--trust-project` allowed ([[FR-105-run-the-projects-build-only-when-trusted]]): the project's own TypeScript and Flutter SDK take their place in the order of [[FR-010-choose-the-toolchain-in-a-fixed-order]], javac runs the annotation processors on the classpath, and Go loads modules as the user's environment says, including cgo, toolchain switching and module downloads ([[FR-109-load-go-modules-as-the-user-s-environment-says]]).

- **The flag is gone.** `--trust-project` exits 2 with a message that it is no longer needed. The model and the reports no longer carry `trusted`.
- **A crashing processor.** When an annotation processor throws an exception, javac runs again without processors. The scan names the crash in a note and counts it as an error, so Java is marked incomplete ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]).
- **Network.** depviewer itself downloads only its extractors' dependencies. Go follows its own settings, such as `GOPROXY`.
- **No change to the project.** A scan never writes `go.mod`, `go.sum` or `go.work.sum`, whatever `GOFLAGS` says. Every load passes `-mod=readonly`, or `-mod=vendor` where the module, or its workspace when it has one, is vendored. `-mod=readonly` alone does not stop Go from writing `go.work.sum`, so the load needs a further measure there. The platform default of [[FR-110-find-go-modules-packages-and-files]] stays.

The PR that builds this also updates the pages that describe the flag. [[CON-014-a-scan-runs-no-code-of-the-scanned-project]], [[FR-105-run-the-projects-build-only-when-trusted]] and [[DT-025-trusted-project]] are deprecated. [[CON-003-no-network-access-during-a-scan]], [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[FR-011-record-the-provenance-of-every-language-and-module]], [[FR-109-load-go-modules-as-the-user-s-environment-says]] and every other page and doc that names `--trust-project` or rests on CON-014 change, and so does the invariant in the root `AGENTS.md`. The release notes say that scripts must drop the flag and that `check` can report new violations.

## Acceptance criteria

- [x] A scan of a TypeScript project with a supported `node_modules/typescript` uses it and records `source: project`, with no option.
- [x] In a fixture class that calls a getter Lombok generates, the call links to the class, with no option.
- [x] On a `linux/amd64` host with a C compiler, the Go fixture's cgo file is in the model.
- [x] With `GOPROXY=off` and a module missing from the cache, the scan finishes, downloads nothing and hints at `go mod download`.
- [x] With `GOFLAGS=-mod=mod` and no `go.sum`, a scan leaves the project folder unchanged.
- [x] A scan of a `go.work` whose modules need a checksum that no `go.sum` or `go.work.sum` has leaves the project folder unchanged.
- [x] With a processor on the classpath that throws an exception, the scan finishes, has the dependencies of a scan without processors, and its `java` entry has `errors` above 0.
- [x] `depviewer --trust-project .` exits 2 and says that the option is no longer needed.
- [x] No model or report contains `trusted`.
- [x] A scan of a Maven, a Gradle and an npm project starts no `mvn`, `gradle` or `npm` process in the project.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
