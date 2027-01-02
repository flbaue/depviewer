---
id: FR-053
type: functional-requirement
title: Analyse Go
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-030-github-issue-14-language-go]]", "[[SRC-056-chat-go-support]]"]
related: ["[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-051-analyse-more-languages]]"]
building-blocks: ["[[BB-017-go-extractor]]", "[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Analyse Go

## Rationale

Requested in [[SRC-030-github-issue-14-language-go|issue #14]]. Go's own tooling resolves references exactly.

## Requirement

Go modules are analysed by an extractor written in Go on `golang.org/x/tools/go/packages` and `go/types` ([[EIF-007-go-toolchain-with-go-packages]]). It ships as source with `x/tools` vendored. The core compiles it with the `go` chosen as [[FR-010-choose-the-toolchain-in-a-fixed-order]] says, once per Go version into the user cache, for the host platform, with `GOTOOLCHAIN=local`, `GOWORK=off`, `GOFLAGS=-mod=vendor` and `GOPROXY=off`. The core starts the extractor with the chosen Go's `bin` folder first on the `PATH`, because `go/packages` runs the `go` it finds there.

Supported is Go from the older of the two latest releases at the time `x/tools` was last bumped, with no upper bound. There is no pinned download of Go: without a supported `go`, Go is skipped ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).

One run per scan and chosen `go` ([[FR-012-link-the-modules-of-a-monorepo]]) loads the modules a `go.work` lists together, in workspace mode, and every other module alone, with its own `vendor/`. Imports between modules that no `go.work` joins become externals, as `go build` sees them.

## Acceptance criteria

- [ ] `test/checks/go.py` passes on `test/fixture-go/`, and `test/checks/contract.py` on the extractor's run.
- [ ] An import from one fixture module into another module of its `go.work` links to its declaration, not to an external.
- [ ] With a Go older than the supported range, the scan skips Go with a note and keeps the other languages.
- [ ] With `DEPVIEWER_GO` set and another Go on the `PATH`, provenance ([[FR-011-record-the-provenance-of-every-language-and-module]]) records `language: go`, the version of `DEPVIEWER_GO` and `exact: true`.
- [ ] CI runs the Go fixture with the oldest supported Go and the latest Go release.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** [[FR-109-load-go-modules-as-the-user-s-environment-says]], [[FR-110-find-go-modules-packages-and-files]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].
