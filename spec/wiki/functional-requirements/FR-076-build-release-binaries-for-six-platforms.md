---
id: FR-076
type: functional-requirement
title: "Build release binaries for six platforms"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]"]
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

The binary embeds `viewer.html` and a jar of [[BB-011-jvm-extractor]] compiled for Java 17, and runs that jar with the project's JDK. CI builds it for macOS, Linux and Windows on amd64 and arm64 ([[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]). A pushed tag `vX.Y.Z` publishes them as a GitHub Release with a `SHA256SUMS` file. `depviewer --version` prints the tag.

## Acceptance criteria

- [ ] CI produces six binaries, and the Linux amd64 one scans `test/fixture-dart` with no JDK on the `PATH`.
- [ ] The Linux amd64 binary scans `test/fixture` with a JDK 17 and nothing compiled in the working tree.
- [ ] Pushing a tag `vX.Y.Z` publishes a GitHub Release with the six binaries and `SHA256SUMS`, and the Linux amd64 binary prints `vX.Y.Z` for `--version`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
