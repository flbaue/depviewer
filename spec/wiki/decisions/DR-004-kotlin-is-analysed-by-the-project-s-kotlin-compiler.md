---
id: DR-004
type: decision-record
title: Kotlin is analysed by the project's Kotlin compiler
status: accepted
created: 2026-12-24
updated: 2027-01-02
sources: ["[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
related: []
tags: [decision-record]
aliases: []
kind: architecture
decided: "2026-12-24"
decision-makers: [Florian Bauer]
consulted: []
informed: []
drivers: ["[[QR-004-no-dependency-is-invented]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"]
amends: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
superseded-by: []
---

# Kotlin is analysed by the project's Kotlin compiler

> follows [[MADR]]

## Context and Problem Statement

A built-in parser reads Kotlin and links references by name ([[FR-004-analyse-kotlin-by-name]]). It misses or misplaces references that need types, and `javac` does not see Kotlin at all, so Java loses references to it ([[ISS-087-java-loses-common-references-to-kotlin-declarations]]). On 2026-12-24 the wiki had 19 open Issues about this. Each fix adds rules of the Kotlin language to depviewer. How should depviewer analyse Kotlin (first asked in [[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv|issue #7]])?

## Decision Drivers

- Compiler-exact dependencies ([[QR-004-no-dependency-is-invented]]).
- depviewer runs where the project can be built, with the project's toolchain ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).
- depviewer does not maintain a parser for a language that has a compiler.

## Considered Options

1. The project's own Kotlin compiler, which replaces analysis by name.
2. A Kotlin compiler that depviewer pins and downloads, never the project's.
3. Extend the built-in parser and the resolution by name.
4. The compiler, with analysis by name as a fallback.
5. Read only the compiled classes of an existing build.

## Decision Outcome

Chosen option: **1**, because it gives the types the compiler of the build sees and treats Kotlin like the other languages. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] says how. It replaces the pinned compiler (option 2), which the maintainer had confirmed on 2026-12-23 ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]).

### Consequences

- Good: Kotlin becomes exact, Java can resolve references to Kotlin, depviewer drops its Kotlin parser and downloads nothing for Kotlin.
- Bad: without a supported compiler on the machine, such as in a fresh checkout that was never built, Kotlin is not scanned. A Kotlin project then needs more than the JDK that [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]] names. The compiler's internal interfaces change between versions, so the extractor has to support and test a range of them. Results can differ between machines ([[ISS-009-results-can-differ-between-machines]]).

### Confirmation

The acceptance criteria of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]. Its trial tests first whether this works: finding the compiler, the range of versions and types for `javac` without a build. If the trial fails, this decision is reviewed.

## Pros and Cons of the Options

- **2:** one tested version and the same result everywhere, but a large download (the archive of Kotlin 2.4.0 has 87 MB), and another compiler than the build uses.
- **3:** needs no compiler, but leads to a Kotlin parser of depviewer's own, and inferred types stay out of reach.
- **4:** scans Kotlin on every machine, but keeps the parser to maintain and gives results of two qualities.
- **5:** no compiler to support, but needs a current build and loses source detail ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). It stays as the option `--classes` ([[FR-070-read-dependencies-from-compiled-classes]]).
