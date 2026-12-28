---
id: BB-008
type: building-block
title: Kotlin scanner
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-012-spec-kotlin-support]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: ["[[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]", "[[ISS-077-one-unreadable-kotlin-file-stops-the-whole-scan]]", "[[ISS-078-kotlin-types-a-variable-by-the-first-name-of-its-initialiser]]", "[[ISS-079-kotlin-records-no-external-for-most-library-use]]", "[[ISS-080-a-brace-in-a-string-inside-a-kotlin-template-drops-the-rest]]", "[[ISS-081-kotlin-callable-references-without-a-receiver-give-no-edge]]", "[[ISS-082-kotlin-ignores-the-receiver-of-an-extension-function]]", "[[ISS-083-kotlin-takes-lambda-parameters-and-destructured-names-for-me]]", "[[ISS-084-private-kotlin-functions-of-the-same-name-link-to-the-wrong]]", "[[ISS-085-a-kotlin-super-call-links-to-the-class-s-own-override]]", "[[ISS-086-kotlin-constructor-parameters-are-unknown-in-initialisers]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]", "[[ISS-089-some-kotlin-declaration-forms-lose-their-body-or-name]]", "[[ISS-090-kotlin-operator-and-infix-calls-have-no-edge]]", "[[ISS-091-kotlin-takes-nested-function-declarations-for-calls]]", "[[ISS-092-a-kotlin-function-of-the-own-package-wins-over-an-explicit-i]]", "[[ISS-093-kotlin-loses-extensions-on-literals-and-inferred-values]]", "[[ISS-094-a-byte-order-mark-hides-the-package-and-imports-of-a-kotlin]]", "[[ISS-097-kotlin-file-names-with-a-dash-or-dot-give-the-wrong-facade-c]]", "[[ISS-098-kotlin-finds-inherited-nested-types-only-in-direct-supertype]]", "[[ISS-192-kotlin-row-parsing-breaks-on-paths-containing-at]]", "[[ISS-196-kotlin-facade-name-reimplementation-may-diverge]]", "[[ISS-198-kotlin-head-parser-may-miss-new-modifiers]]"]
tags: [building-block]
parent: "[[BB-011-jvm-extractor]]"
drivers: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-060-map-kotlin-declarations-to-model-elements]]", "[[FR-062-link-java-references-to-kotlin-declarations]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[QR-004-no-dependency-is-invented]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]"]
uses: ["[[BB-004-model-and-json-writer]]"]
location: extractors/jvm/src/depviewer/Kotlin*.java, SkippedKotlin.java, extractors/jvm/kotlin/
state: current
superseded-by:
---

# Kotlin scanner

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

Reads Kotlin with the Kotlin compiler, inside the [[BB-011-jvm-extractor]] process. `KotlinCompiler` picks the first supported compiler of the request and loads it with the plugin of its version group. The plugin (`extractors/jvm/kotlin/`) writes out the declarations, the resolved references and the class files that Java code needs. `KotlinScanner` puts them into the model. `KotlinFragments` gives the compiler each module and source set as a part of its own, so names that several of them declare stay apart ([[FR-131-keep-classes-with-the-same-name-in-different-source-sets]], [[FR-099-keep-classes-with-the-same-name-in-different-modules]]). `KotlinClasses` hands the class files to `javac`. `KotlinErrors` counts the compiler's errors and names missing libraries. `SkippedKotlin` finds the Java errors that come from skipped Kotlin code.

## Interfaces

- **Provides:** the Kotlin declarations and references of the model, the class files of the Kotlin code for [[BB-007-java-scanner]].
- **Needs:** [[BB-004-model-and-json-writer]], a Kotlin compiler 2.2 to 2.5.

## Open issues

- A module with a class named like one in a module it uses can lose calls of that class, and the compiler's errors for it are counted.
- Compiler plugins of the project do not run, so what they generate is unresolved.
