---
id: FR-076
type: functional-requirement
title: "Build release binaries for six platforms"
status: accepted
created: 2026-11-28
updated: 2026-12-22
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-041-chat-decisions-on-the-fifth-review-of-the-go-core-capture]]", "[[SRC-046-chat-decisions-on-the-plan-of-fr-076]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-098-remove-old-cache-folders]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 19
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Build release binaries for six platforms

## Rationale

Slice 4 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: downloading the binary is the only install step ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]).

## Requirement

A build with the tag `release`, which only CI uses, embeds these files through one `embed.go` at the repository root: `viewer/`; `build/depviewer.jar`, the jar of [[BB-011-jvm-extractor]] compiled for Java 17, which CI builds first; `extractors/typescript/extract.mjs`, `package.json` and `package-lock.json`; `extractors/dart/bin/`, `describe_packages.json`, `pubspec.yaml` and `pubspec.lock`. Only that file is behind the tag: an untagged file at the root declares the `fs.FS`, empty in a plain build, and `embed.go` fills it. The code that hashes and unpacks works on an `fs.FS` and is untagged, so [[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]] and [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]] cover it.

On first use the binary unpacks the jar and the extractors into `<user cache>/depviewer/<first 12 hex digits of the sha256 of all embedded files>/`, through a temporary folder next to it in `<user cache>/depviewer/`, which is then renamed. If another scan renamed its folder first, the binary uses that one and removes its own. On Windows the rename is retried a few times. An interrupted unpack leaves no folder at the final path, and leftover temporary folders are removed. It runs `npm ci` there when the pinned TypeScript candidate is reached ([[FR-010-choose-the-toolchain-in-a-fixed-order]]), and `dart pub get` with the first Dart SDK that passes `--describe`. If `dart pub get` fails, the next Dart SDK is tried in the same scan. Each runs again until it has written a done marker. Old folders are left alone, until [[FR-098-remove-old-cache-folders]]. The lookup of [[FR-072-scan-with-the-go-core]] comes first, resource by resource, and the embedded file is the last fallback.

CI builds the binary for macOS, Linux and Windows on amd64 and arm64 ([[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]). A pushed tag `vX.Y.Z` publishes them as a GitHub Release with a `SHA256SUMS` file. `depviewer --version` prints the tag, and `dev` plus the commit if known (e.g. `dev (aa655d9)`) for a build without one.

The release workflow also updates a Homebrew formula in a tap repository for macOS and Linux, with the URLs and sums of `SHA256SUMS`, using a token limited to the tap repository. The binaries are not signed. `README.md` points to the download ([[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]]). `docs/quick-start.md` describes the download and the tap, and it and the release notes say how to open the binary past macOS Gatekeeper and Windows SmartScreen. A CI job on Windows scans `test/fixture` and `test/fixture-ts` with the Windows amd64 binary.

**Changed since delivery.** Since [[FR-108-build-depviewer-from-a-clone-like-a-release]], `scripts/build.sh` sets the tag `release` too, not only CI, and a second tag leaves the jar out.

## Acceptance criteria

- [x] CI produces six binaries, and the Linux amd64 one scans `test/fixture-dart` with no JDK on the `PATH`.
- [x] The Linux amd64 binary, copied outside a clone with no `DEPVIEWER_HOME`, scans `test/fixture` with a JDK 17, and `test/fixture-ts` and `test/fixture-dart` with Node and the Dart SDK.
- [x] Started in a depviewer clone with no `DEPVIEWER_HOME`, the release binary uses its embedded files, not the clone's.
- [x] A build without a tag prints `dev` for `--version`, followed by the commit in parentheses when built from a Git checkout.
- [x] A change to any embedded file, the jar included, unpacks into a new cache folder.
- [x] A scan killed during the unpack leaves no folder at the final path, and the next scan unpacks again and removes the temporary folder.
- [x] A cache folder without a done marker for `npm ci` or `dart pub get` gets it run again on the next scan.
- [x] Two scans started at once on an empty cache both succeed.
- [x] After a release, `brew install` from the tap installs that version, and the formula's sums match `SHA256SUMS`.
- [x] With the same pinned JDK and TypeScript in both jobs, the Windows job's JSON for `test/fixture` and `test/fixture-ts` holds the same data as the Linux amd64 binary's, ignoring `generated` and the order of nodes and edges, which follows each file system's listing order.
- [x] Pushing a tag `vX.Y.Z` publishes a GitHub Release with the six binaries and `SHA256SUMS`, and the Linux amd64 binary prints `vX.Y.Z` for `--version`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** [[FR-098-remove-old-cache-folders]].
