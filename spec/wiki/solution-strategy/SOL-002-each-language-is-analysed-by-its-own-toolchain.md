---
id: SOL-002
type: solution-strategy
title: Each language is analysed by its own toolchain
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]"]
related: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-012-link-the-modules-of-a-monorepo]]", "[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]"]
tags: [solution-strategy]
drivers: ["[[QR-004-no-dependency-is-invented]]", "[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
state: current
superseded-by:
---

# Each language is analysed by its own toolchain

> follows [[arc42]] (section 4)

## Strategy


- **No invented dependencies** ([[QR-004-no-dependency-is-invented]], [[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]) → each [[DT-019-extractor]] emits a [[DT-020-fragment]] under [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]. Every language uses its own compiler or analyzer, Kotlin the Kotlin compiler ([[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]).
- **Correct links inside monorepos** ([[FR-012-link-the-modules-of-a-monorepo]]) → one extractor per [[DT-021-ecosystem]], run once per scan with all modules of its languages. Decided in [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]].
- **Same syntax as the user's build** ([[FR-010-choose-the-toolchain-in-a-fixed-order]]) → try an explicit override first, then the project's own tools, then installed tools. TypeScript can fall back to a pinned compiler. For Java and Kotlin, try `java` on `PATH` and then `$JAVA_HOME/bin/java`. Without a supported JDK a JVM scan stops. Kotlin also needs a Kotlin compiler: an override, the version of the project from the cache of Gradle or Maven, then `kotlinc` on the `PATH` ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]). Without one the Kotlin code is skipped. Other languages with missing tools are skipped ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).
- **Trust is visible** ([[FR-011-record-the-provenance-of-every-language-and-module]]) → provenance per language and module, and `exact` on every violation ([[CC-006-exactness-before-completeness]]).
- The [[BB-011-jvm-extractor]] runs both [[BB-007-java-scanner]] and [[BB-008-kotlin-scanner]].
