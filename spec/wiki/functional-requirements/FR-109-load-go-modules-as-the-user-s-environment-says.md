---
id: FR-109
type: functional-requirement
title: "Load Go modules as the user's environment says"
status: review
created: 2026-12-09
updated: 2026-12-23
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: 2026-12-23T22:05:13+00:00
---

# Load Go modules as the user's environment says

## Rationale

`go list`, which `go/packages` calls, sees what the user's build sees only with the user's settings: the toolchain the project names, cgo and downloaded modules ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).

## Requirement

The extractor loads modules in the user's environment, including cgo, toolchain switching and module downloads, and never runs `go generate`. It passes `-mod=vendor` where the module, or its workspace when it has one, is vendored, and `-mod=readonly` elsewhere, as the last flag of the user's `GOFLAGS`. A workspace that is not vendored loads from a temporary copy of its `go.work` and `go.work.sum`. So vendored modules resolve from `vendor/`, and `go.mod`, `go.sum` and `go.work.sum` never change ([[FR-147-use-the-project-s-toolchain-on-every-scan]]).

- **A newer Go.** Go switches to the toolchain a `go` or `toolchain` line names, as `GOTOOLCHAIN` allows. Provenance records the Go version that loaded each module. When that Go cannot be started, the module is skipped with a note and counts as one error. When no switch is allowed and the `go` line of the `go.mod` needs a newer Go, the module is skipped with a note naming that version and counts as one error, in a Go entry without modules ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]).
- **A module or a workspace that does not load.** A module whose load fails is skipped with a note and counts as one error in the same way. The modules of a `go.work` that does not load, also because one of them needs a newer Go, load alone.
- **A missing module.** A module that is neither in the module cache nor vendored, and that Go cannot or may not download, does not stop the scan: its imports become externals named by import path ([[FR-112-derive-go-dependencies-from-the-type-checker]]), and one hint per module says to run `go mod download`.
- **cgo.** The platform stays `linux/amd64` ([[FR-110-find-go-modules-packages-and-files]]), so files with `import "C"` load where that is the host and has a C compiler, or where the user set `GOOS` and `GOARCH`. Otherwise they are left out with one note per module.

## Acceptance criteria

- [x] With `GOTOOLCHAIN=local`, a `go.mod` whose `go` line the installed Go supports and whose `toolchain` line names a newer Go scans with the installed Go.
- [x] With a `GOTOOLCHAIN` that names another version, the scan loads with it and provenance records it.
- [x] A module whose toolchain cannot be downloaded is skipped with a note and is one error, and the Go entry that counts it has no modules.
- [x] With `GOTOOLCHAIN=local`, a module whose `go` line needs a newer Go is skipped with a note naming that version and is one error, and the other fixture modules are in the model.
- [x] On a `linux/amd64` host with a C compiler, the fixture's cgo file is in the model. With `CGO_ENABLED=0` it is missing and one note names its module.
- [x] The fixture's missing module gives externals named by import path and one hint for its module.
- [x] The fixture's vendored module resolves without an error and without a hint.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
