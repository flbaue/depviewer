---
id: QR-009
type: quality-requirement
title: A project scans with the depviewer binary and its own toolchain
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]"]
related: ["[[QR-005-java-projects-scan-with-nothing-but-a-jdk]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[FR-071-ship-the-scanner-core-as-one-go-binary]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [quality-requirement]
dimensions: [operable, usable]
priority: must
testable: true
---

# A project scans with the depviewer binary and its own toolchain

**Q42 dimensions.** Operable, usable.

depviewer needs no toolchain of its own. A Dart project needs only the Dart SDK, a TypeScript project only Node, a Java project only a JDK, a Kotlin project a JDK and the Kotlin compiler that its own build puts into the cache of Gradle or Maven ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]), and a Go project only Go. The binary includes the Go extractor’s vendored dependencies. Replaces [[QR-005-java-projects-scan-with-nothing-but-a-jdk]] since the Go core ([[DR-002-the-scanner-core-is-a-static-go-binary]]) replaced the Java core ([[FR-075-replace-the-java-core-with-the-binary]]).

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A [[STK-002-developers|developer]] new to depviewer.
- **Stimulus.** Downloads the depviewer binary and runs `depviewer -o out.html <project>`.
- **Environment.** A machine with only the toolchain of the project's language (for example the Dart SDK and no JDK), no account.
- **Response.** The scan produces the HTML viewer, which opens offline from `file://`.
- **Measure.** Downloading the binary is the only install step. The one exception: pinned extractor dependencies are installed once from [[EIF-006-package-registries]].

**Applies to.** [[FR-001-scan-a-code-base-into-one-model]], [[FR-009-write-the-viewer-or-the-model]].
**Tensions.** Release binaries must be built for every supported platform ([[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]).
