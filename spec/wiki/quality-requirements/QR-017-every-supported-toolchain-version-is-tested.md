---
id: QR-017
type: quality-requirement
title: Every supported toolchain version is tested
status: accepted
created: 2026-12-24
updated: 2026-12-25
sources: ["[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: ["[[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]]", "[[ISS-182-nothing-plans-the-tests-that-qr-017-asks-for]]"]
tags: [quality-requirement]
dimensions: [reliable, maintainable]
priority: should
testable: true
---

# Every supported toolchain version is tested

**Q42 dimensions.** Reliable, maintainable.

A supported range is a promise that has to be checked and kept up to date ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). Without a test it can be wrong: TypeScript 5.0 was in the range but crashed the extractor ([[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]]). Requested by the maintainer on 2026-12-24.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A [[STK-005-contributors|contributor]] who changes an extractor or its range, or a new release of a toolchain.
- **Stimulus.** A PR, or the scheduled run.
- **Environment.** CI.
- **Response.** For each toolchain with a supported range (JDK, TypeScript, Dart and Go, Node.js as the runtime of the TypeScript extractor, and the Kotlin compiler with [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]), CI scans the language's fixture with the oldest supported version and with the newest release in the range. A scheduled job does the same with the newest stable release, also when it is outside the range.
- **Measure.** Every PR that changes code runs both ends of each range, and both pass. The scheduled job runs at least once a week and fails when the newest stable release breaks the scan or is outside the range. A release line that is known to be unsupported is recorded with its reason next to the extractor's range, such as TypeScript 7 on 2026-12-24. The job then tests the newest release before it and does not fail for the recorded line.

**Applies to.** [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[CON-010-extractors-pin-their-dependencies]], [[BB-009-typescript-extractor]], [[BB-010-dart-extractor]], [[BB-011-jvm-extractor]], [[BB-017-go-extractor]].
**Tensions.** More CI jobs per PR. Go already runs both versions.
