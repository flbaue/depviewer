---
id: FR-053
type: functional-requirement
title: Analyse Go
status: draft
created: 2026-11-27
updated: 2026-12-09
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-030-github-issue-14-language-go]]", "[[SRC-055-chat-go-support]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-051-analyse-more-languages]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
release: m7-more-languages
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Analyse Go

## Rationale

Requested in [[SRC-030-github-issue-14-language-go|issue #14]]. Go's own tooling resolves references exactly.

## Requirement

Go modules are analysed by an extractor written in Go on `golang.org/x/tools/go/packages` and `go/types` ([[EIF-007-go-toolchain-with-go-packages]]). It ships as source with `x/tools` vendored. The core compiles it with the `go` chosen as [[FR-010-choose-the-toolchain-in-a-fixed-order]] says, once per Go version into the user cache, with `GOTOOLCHAIN=local`, `GOFLAGS=-mod=vendor` and `GOPROXY=off`.

Supported is Go from the older of the two latest releases at the time `x/tools` was last bumped, with no upper bound. There is no pinned download of Go: without a supported `go`, Go is skipped ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).

All Go modules of a scan that use the same `go` load in one run ([[FR-012-link-the-modules-of-a-monorepo]]), so imports between them link to the real declarations, with or without a `go.work`.

## Acceptance criteria

- [ ] `test/checks/go.py` passes on `test/fixture-go/`, and `test/checks/contract.py` on the extractor's run.
- [ ] An import from one fixture module into the other links to its declaration, not to an external.
- [ ] With a Go older than the supported range, the scan skips Go with a note and keeps the other languages.
- [ ] CI runs the Go fixture with the oldest and the newest supported Go.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** [[FR-109-load-go-modules-without-running-the-projects-code]], [[FR-110-find-go-modules-packages-and-files]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].
