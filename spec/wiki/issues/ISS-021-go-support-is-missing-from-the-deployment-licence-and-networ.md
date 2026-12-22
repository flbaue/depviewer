---
id: ISS-021
type: issue
title: Go support is missing from the deployment, licence and network pages
status: resolved
created: 2026-12-11
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]"]
related: ["[[DN-001-developer-machine]]", "[[DN-006-ci-runner]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[CON-008-depviewer-is-open-source-under-the-agpl]]", "[[CON-003-no-network-access-during-a-scan]]", "[[CTX-001-depviewer-context]]", "[[EIF-006-package-registries]]", "[[CON-010-extractors-pin-their-dependencies]]"]
tags: [issue]
severity: major
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Go support is missing from the deployment, licence and network pages

**What's unresolved.** [[FR-053-analyse-go]] is delivered, but several pages that list toolchains, dependencies or network use do not name Go. Two of them are promises to users: the licence and the network use.

**Affects.**
- Toolchains. [[DN-001-developer-machine]] (lines 16 and 29) and [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]] (line 20) name a JDK, Node and Dart as the toolchains for scanning, and no Go. DN-001 names Go only for building depviewer from a clone. [[DN-006-ci-runner]] does not host [[BB-017-go-extractor]] and does not mention the `go-versions` job (`.github/workflows/check.yml:103-109`).
- Licence. [[CON-008-depviewer-is-open-source-under-the-agpl]], line 24, lists as the extractors' direct dependencies the TypeScript compiler and the Dart packages `analyzer` and `path`. It leaves out `golang.org/x/tools` v0.53.0 (BSD-3-Clause), which is vendored in `extractors/go/vendor/` and embedded in the release binary.
- Network under `--trust-project`. [[CON-003-no-network-access-during-a-scan]] (line 16) and [[FR-105-run-the-projects-build-only-when-trusted]] (line 31) say "depviewer runs no build tool yet". FR-105 adds that [[FR-101-read-declared-module-dependencies-from-build-files]] "will be the first". CON-003 (line 20), [[CTX-001-depviewer-context]] (line 50) and [[EIF-006-package-registries]] name the package registries as the only network neighbour. Yet with `--trust-project` the Go extractor loads with the user's environment ([[FR-109-load-go-modules-without-running-the-projects-code]]), including module downloads, toolchain switching and cgo. `extractors/go/load.go:293-301` sets `GOPROXY=off`, `GOTOOLCHAIN=local` and `CGO_ENABLED=0` only when the project is not trusted.
- Pinning. [[CON-010-extractors-pin-their-dependencies]], line 16, names `package-lock.json` and `pubspec.lock`, but not `go.sum` or `vendor/`.

**Context / evidence.** The Go implement run (`_system/log.md`, 2026-12-09) updated [[CON-014-a-scan-runs-no-code-of-the-scanned-project]], CTX-001, DN-008 and DT-005, but not the pages above. The delivered requirements are linked from this text only, not in `related:`, because a back-link on them would set off a drift check.

**Options.**
1. Add Go to each page, and record Go's module proxy and toolchain download as flows of EIF-006 under `--trust-project` — recommended: they are package registries, so the context needs no new neighbour.
2. The same, but with a new external interface for the Go module proxy — one more node in the context diagram.

Either way, FR-105 is delivered, so editing it sets off a drift check.

**Resolution.** On 2026-12-22 the maintainer chose option 1. The Go proxy delivers modules and toolchains through the existing package registries interface. The deployment, quality, licence and dependency pages now cover Go. FR-105 records the trust boundary and awaits a delivery check.
