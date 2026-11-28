---
id: FR-076
type: functional-requirement
title: "Build release binaries for six platforms"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 19
goal: []
delivery:
delivery-checked:
---

# Build release binaries for six platforms

## Rationale

Slice 4 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: downloading the binary is the only install step ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]).

## Requirement

A build with the tag `release`, which only CI uses, embeds `viewer.html`, a jar of [[BB-011-jvm-extractor]] compiled for Java 17, which it runs with the project's JDK, and the TypeScript and Dart extractors with their lock files. On first use it unpacks the extractors into `<user cache>/depviewer/<first 12 hex digits of the sha256 of the embedded extractors>/`, and installs an extractor's pinned dependencies there once when its toolchain candidate is reached ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). Old folders are left alone. The lookup of [[FR-072-scan-with-the-go-core]] comes first, resource by resource, and the embedded file is the last fallback. CI builds it for macOS, Linux and Windows on amd64 and arm64 ([[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]). A pushed tag `vX.Y.Z` publishes them as a GitHub Release with a `SHA256SUMS` file. `depviewer --version` prints the tag, and `dev` plus the commit if known (e.g. `dev (aa655d9)`) for a build without one.

The release workflow also updates a Homebrew formula in a tap repository for macOS and Linux, with the URLs and sums of `SHA256SUMS`, using a token limited to the tap repository. The binaries are not signed. The release notes and `docs/quick-start.md` say how to open them past macOS Gatekeeper and Windows SmartScreen. A CI job on Windows scans `test/fixture` and `test/fixture-ts` with the Windows amd64 binary.

## Acceptance criteria

- [ ] CI produces six binaries, and the Linux amd64 one scans `test/fixture-dart` with no JDK on the `PATH`.
- [ ] The Linux amd64 binary, copied outside a clone with no `DEPVIEWER_HOME`, scans `test/fixture` with a JDK 17, and `test/fixture-ts` and `test/fixture-dart` with Node and the Dart SDK.
- [ ] A build without a tag prints `dev` for `--version`, followed by the commit in parentheses when built from a Git checkout.
- [ ] A changed embedded extractor unpacks into a new cache folder.
- [ ] After a release, `brew install` from the tap installs that version, and the formula's sums match `SHA256SUMS`.
- [ ] The Windows job scans `test/fixture` and `test/fixture-ts` with the Windows amd64 binary.
- [ ] Pushing a tag `vX.Y.Z` publishes a GitHub Release with the six binaries and `SHA256SUMS`, and the Linux amd64 binary prints `vX.Y.Z` for `--version`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
