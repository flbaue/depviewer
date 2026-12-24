---
id: BB-010
type: building-block
title: Dart extractor
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-014-spec-dart-support]]", "[[SRC-011-spec-multi-language-architecture]]"]
related: ["[[ISS-149-dart-packages-linked-by-path-lose-every-edge-between-them]]", "[[ISS-150-dart-writes-through-a-qualifier-give-no-edge]]", "[[ISS-151-dart-constructor-tear-offs-give-no-edge]]", "[[ISS-152-dart-doc-comments-create-dependencies]]", "[[ISS-153-dart-redirecting-factories-lose-their-target]]", "[[ISS-154-dart-dot-shorthands-get-the-wrong-edge-kind]]", "[[ISS-155-dart-libraries-with-many-parts-take-quadratic-time]]", "[[ISS-158-the-dart-error-count-is-wrong-in-both-directions]]", "[[ISS-159-types-of-dart-io-appear-under-private-libraries]]", "[[ISS-160-dart-primary-constructors-are-only-partly-modelled]]", "[[ISS-161-dart-object-patterns-do-not-count-member-access]]", "[[ISS-163-calls-of-dart-callable-objects-give-no-edge]]", "[[ISS-164-implicit-dart-constructor-calls-give-no-edge]]", "[[ISS-165-a-named-super-constructor-call-in-dart-counts-twice]]", "[[ISS-166-a-dart-mixin-application-is-read-as-a-type-alias]]", "[[ISS-167-dart-annotations-give-different-edges-for-each-form]]", "[[ISS-168-two-unnamed-dart-extensions-in-one-file-become-one-node]]", "[[ISS-169-a-dart-file-that-is-not-utf-8-is-empty-without-a-note]]", "[[ISS-170-dart-elements-start-at-their-doc-comment]]", "[[ISS-171-uses-of-an-excluded-generated-dart-file-vanish]]", "[[ISS-173-the-documentation-does-not-name-four-limits-of-dart]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-006-analyse-dart-with-the-dart-analyzer]]", "[[CON-010-extractors-pin-their-dependencies]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[EIF-004-dart-sdk-with-the-dart-analyzer]]"]
location: extractors/dart/
state: current
superseded-by:
---

# Dart extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`bin/extract.dart` on `package:analyzer`. Analyses all Dart packages of a scan that use the same Dart SDK in one run and prints one fragment with the module of every file. `bin/describe.dart` answers `--describe` and imports nothing, so an SDK too old for the analyzer can still be told so ([[FR-010-choose-the-toolchain-in-a-fixed-order]]).

## Interfaces

- **Provides:** the fragment format of [[CC-002-extractor-contract]] on stdout.
- **Needs:** [[EIF-004-dart-sdk-with-the-dart-analyzer]].
