---
id: FR-109
type: functional-requirement
title: "Load Go modules without running the project's code"
status: accepted
created: 2026-12-09
updated: 2026-12-23
sources: ["[[SRC-056-chat-go-support]]"]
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
delivery: outdated
delivery-checked: "2026-12-09T18:33:54Z"
---

# Load Go modules without running the project's code

## Rationale

`go list`, which `go/packages` calls, can switch to a toolchain the project names, run the C compiler on the project's cgo files and download modules ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]], [[CON-003-no-network-access-during-a-scan]]).

## Requirement

Without `--trust-project`, the extractor loads with `GOTOOLCHAIN=local`, `CGO_ENABLED=0` and `GOPROXY=off`, and never runs `go generate`. A `toolchain` line in `go.mod` is not followed. It passes `-mod=vendor` where `vendor/modules.txt` exists and `-mod=readonly` elsewhere, as a flag on top of the user's `GOFLAGS`, so vendored modules resolve from `vendor/` and `go.mod` never changes.

A module whose `go` line, or a `go.work` whose `go` line, needs a newer Go than the chosen one is skipped with a note naming that version, and the other modules still scan, also those of a `go.work` that lists it (they then load alone).

A module that is neither in the module cache nor vendored is still scanned: its imports become externals named by import path ([[FR-112-derive-go-dependencies-from-the-type-checker]]), and one hint per module says to run `go mod download`. Files with `import "C"` are left out with one note per module.

With `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]) the user's environment applies, including cgo, toolchain switching and module downloads. The platform stays `linux/amd64` ([[FR-110-find-go-modules-packages-and-files]]), so cgo files load where that is the host or where the user set `GOOS` and `GOARCH`. Provenance records the Go version that loaded each module. A module whose load fails is skipped with a note and counts as one error, in a Go entry without modules ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]).

## Acceptance criteria

- [ ] A `go.mod` whose `go` line the installed Go supports and whose `toolchain` line names a newer Go scans with the installed Go and downloads nothing.
- [ ] A module whose `go` line needs a newer Go is skipped with a note naming that version, and the other fixture modules are in the model.
- [ ] The fixture's cgo file is missing from the model and one note names its module. With `--trust-project` on a `linux/amd64` host with a C compiler, it is in the model.
- [ ] The fixture's missing module gives externals named by import path and one hint for its module.
- [ ] The fixture's vendored module resolves without an error and without a hint.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
