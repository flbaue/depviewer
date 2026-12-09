---
id: FR-109
type: functional-requirement
title: "Load Go modules without running the project's code"
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-055-chat-go-support]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
release: m7-more-languages
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Load Go modules without running the project's code

## Rationale

`go list`, which `go/packages` calls, can switch to a toolchain the project names, run the C compiler on the project's cgo files and download modules ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]], [[CON-003-no-network-access-during-a-scan]]).

## Requirement

Without `--trust-project`, the extractor loads with `GOTOOLCHAIN=local`, `CGO_ENABLED=0`, `GOPROXY=off` and `GOFLAGS=-mod=readonly`, and never runs `go generate`. A `toolchain` line in `go.mod` is not followed.

A module that is neither in the module cache nor vendored is still scanned: its imports become externals named by import path ([[FR-112-derive-go-dependencies-from-the-type-checker]]), and one hint per module says to run `go mod download`. Files with `import "C"` are left out with one note per module.

With `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]) the user's environment applies, including cgo, toolchain switching and module downloads.

## Acceptance criteria

- [ ] A `go.mod` whose `toolchain` line names a newer Go than the installed one scans with the installed one and downloads nothing.
- [ ] The fixture's cgo file is missing from the model and one note names its module.
- [ ] The fixture's missing module gives externals named by import path and one hint for its module.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
