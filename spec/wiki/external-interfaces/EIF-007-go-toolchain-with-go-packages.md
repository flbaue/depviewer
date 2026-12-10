---
id: EIF-007
type: external-interface
title: Go toolchain with go/packages
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-056-chat-go-support]]"]
related: ["[[CTX-001-depviewer-context]]"]
tags: [external-interface]
partner: "Go (lower bound only, FR-053) and golang.org/x/tools/go/packages"
tier:
short-title: Go toolchain
flows:
  - {data: modules and file lists, direction: outbound, format: request file, trigger: scan with a go.mod module, label: files}
  - {data: fragment, direction: inbound, format: JSON on stdout, label: fragment}
---

# Go toolchain with go/packages

**Purpose.** Resolves Go references exactly with `go/packages` and `go/types`.

**Flows.** The core starts the Go extractor once for all Go modules of a scan that use the same `go` ([[FR-053-analyse-go]]) and reads one JSON fragment from stdout. `go` is chosen as [[FR-010-choose-the-toolchain-in-a-fixed-order]] says: `DEPVIEWER_GO` or the `PATH`. The core puts that Go's `bin` folder first on the extractor's `PATH`. The extractor runs `go list` through `go/packages`, under the limits of [[FR-109-load-go-modules-without-running-the-projects-code]].

**Belongs to.** [[CTX-001-depviewer-context]]
