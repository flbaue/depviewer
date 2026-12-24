---
id: BB-008
type: building-block
title: Kotlin scanner
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-012-spec-kotlin-support]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: ["[[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]", "[[ISS-077-one-unreadable-kotlin-file-stops-the-whole-scan]]", "[[ISS-078-kotlin-types-a-variable-by-the-first-name-of-its-initialiser]]", "[[ISS-079-kotlin-records-no-external-for-most-library-use]]", "[[ISS-080-a-brace-in-a-string-inside-a-kotlin-template-drops-the-rest]]", "[[ISS-081-kotlin-callable-references-without-a-receiver-give-no-edge]]", "[[ISS-082-kotlin-ignores-the-receiver-of-an-extension-function]]", "[[ISS-083-kotlin-takes-lambda-parameters-and-destructured-names-for-me]]", "[[ISS-084-private-kotlin-functions-of-the-same-name-link-to-the-wrong]]", "[[ISS-085-a-kotlin-super-call-links-to-the-class-s-own-override]]", "[[ISS-086-kotlin-constructor-parameters-are-unknown-in-initialisers]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]", "[[ISS-089-some-kotlin-declaration-forms-lose-their-body-or-name]]", "[[ISS-090-kotlin-operator-and-infix-calls-have-no-edge]]", "[[ISS-091-kotlin-takes-nested-function-declarations-for-calls]]", "[[ISS-092-a-kotlin-function-of-the-own-package-wins-over-an-explicit-i]]", "[[ISS-093-kotlin-loses-extensions-on-literals-and-inferred-values]]", "[[ISS-094-a-byte-order-mark-hides-the-package-and-imports-of-a-kotlin]]", "[[ISS-097-kotlin-file-names-with-a-dash-or-dot-give-the-wrong-facade-c]]", "[[ISS-098-kotlin-finds-inherited-nested-types-only-in-direct-supertype]]"]
tags: [building-block]
parent: "[[BB-011-jvm-extractor]]"
drivers: ["[[FR-004-analyse-kotlin-by-name]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[QR-004-no-dependency-is-invented]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[BB-004-model-and-json-writer]]"]
location: extractors/jvm/src/depviewer/KotlinScanner.java, KotlinDeclarations.java, KotlinCopies.java, KotlinScopes.java, KotlinTypes.java, KotlinTokens.java
state: current
superseded-by:
---

# Kotlin scanner

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`KotlinScanner`: built-in lexer and parser for `.kt` files with name-based resolution, plus the matching of javac's errors for references from Java to Kotlin. A name that several source sets of a module declare has one declaration per set, and a reference goes to the copy its own set sees ([[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]). Runs inside the [[BB-011-jvm-extractor]] process ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]).

## Interfaces

- **Provides:** collect Kotlin declarations, resolve Kotlin references, link Java references to Kotlin.
- **Needs:** [[BB-004-model-and-json-writer]].

## Open issues

None. Results are approximate until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], an accepted risk ([[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]).
