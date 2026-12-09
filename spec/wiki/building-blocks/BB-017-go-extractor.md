---
id: BB-017
type: building-block
title: Go extractor
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-055-chat-go-support]]"]
related: []
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-053-analyse-go]]", "[[CON-010-extractors-pin-their-dependencies]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[EIF-007-go-toolchain-with-go-packages]]"]
location: extractors/go/
state: planned
superseded-by:
---

# Go extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

A Go program on `golang.org/x/tools/go/packages` and `go/types`, with `x/tools` vendored ([[CON-010-extractors-pin-their-dependencies]]). The core compiles it with the chosen `go` once per Go version into the user cache, behind a done marker. Loads all Go modules of a scan that use the same `go` in one run and prints one fragment. `--describe` only checks `go version`, so an unsupported Go is reported without a failed compile.

## Interfaces

- **Provides:** the fragment format of [[CC-002-extractor-contract]] on stdout.
- **Needs:** [[EIF-007-go-toolchain-with-go-packages]].
