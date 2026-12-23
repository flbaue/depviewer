---
id: BB-017
type: building-block
title: Go extractor
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-056-chat-go-support]]"]
related: []
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-053-analyse-go]]", "[[CON-010-extractors-pin-their-dependencies]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[EIF-007-go-toolchain-with-go-packages]]"]
location: extractors/go/
state: current
superseded-by:
---

# Go extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

A Go program on `golang.org/x/tools/go/packages` and `go/types`, with `x/tools` vendored ([[CON-010-extractors-pin-their-dependencies]]). The core compiles it with the chosen `go` once per Go version into the user cache, behind a done marker. Loads the Go modules of a scan that use the same `go` in one run, joined as [[FR-053-analyse-go]] says, and prints one fragment. `--describe` is `describe.go`, standard library only, run with `go run` and `GOTOOLCHAIN=local GOWORK=off` in an empty folder, outside the extractor's module, whose `go` line an older Go would refuse. It checks `go version` and prints the handshake of [[CC-002-extractor-contract]], so an unsupported Go is reported without compiling the extractor.

The vendored `x/tools` files are not hand-written and go on the exclusions of the file-size check ([[QR-013-hand-written-files-have-at-most-500-lines]]).

## Interfaces

- **Provides:** the fragment format of [[CC-002-extractor-contract]] on stdout.
- **Needs:** [[EIF-007-go-toolchain-with-go-packages]].
