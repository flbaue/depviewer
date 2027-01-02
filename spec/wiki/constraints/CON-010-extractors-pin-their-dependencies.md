---
id: CON-010
type: constraint
title: Extractors pin their dependencies
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-003-adr-0001-architecture-for-language-support]]"]
related: ["[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]", "[[ISS-024-small-contradictions-between-pages]]"]
tags: [constraint]
category: technical
---

# Extractors pin their dependencies

**Constraint.** Each extractor lives in `extractors/<language>/`, is written in the language of its toolchain and pins its dependencies. TypeScript and Dart commit `package-lock.json` and `pubspec.lock` respectively. Go pins versions in `go.mod`, records checksums in `go.sum` and commits the dependency sources in `vendor/`. The Kotlin compilers that the jvm extractor is built against are pinned with their SHA-256 in `scripts/kotlin-plugin.sh` and are not part of the binary.

**Rationale / origin.** Results must not change because a dependency moved.

**Impact.** The `go-versions` job in `.github/workflows/check.yml` tests Go 1.26.0 and the latest stable Go release. The main check runs with JDK 17, Node.js 22 and Dart 3.12.0. JDK 25 provides a separate compilation and lint check, and scans one case that needs JDK 21, a `switch` over sealed types. The TypeScript fixtures are scanned with the pinned version and with 5.0.2, the oldest supported one. The Kotlin fixture is scanned with the oldest and the newest Kotlin version of each build of the extractor, six from 2.2.0 to 2.5.0. The other supported versions of Java, Node.js and Dart are not tested ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]).
