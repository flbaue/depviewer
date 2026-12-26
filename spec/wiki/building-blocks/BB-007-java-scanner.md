---
id: BB-007
type: building-block
title: Java scanner
status: accepted
created: 2026-11-27
updated: 2026-12-26
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-009-supported-languages]]"]
related: ["[[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]", "[[ISS-088-long-java-call-chains-stop-the-scan-or-lose-dependencies]]", "[[ISS-095-java-anonymous-classes-lose-their-constructor-call-and-base]]", "[[ISS-096-calls-of-java-record-accessors-link-to-the-record-not-the-co]]"]
tags: [building-block]
parent: "[[BB-011-jvm-extractor]]"
drivers: ["[[FR-003-analyse-java-with-the-jdk-compiler]]", "[[FR-008-resolve-library-types-from-the-classpath]]", "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[QR-004-no-dependency-is-invented]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[BB-004-model-and-json-writer]]", "[[EIF-002-jdk]]"]
location: extractors/jvm/src/depviewer/JavaScanner.java
state: current
superseded-by:
---

# Java scanner

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`JavaScanner`: parses and attributes Java sources with the javac Trees API inside the [[BB-011-jvm-extractor]] process and adds the exact dependencies to its model ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). All files are compiled in one javac run, unless two modules, or two source sets of a module, declare a class with the same qualified name: then `JavaGroups` compiles one run per module or source set with a copy and one for the others, each with all files without a copy. The files a run does not scan are read without their method bodies, unless a processor could read these or a library is incomplete ([[FR-099-keep-classes-with-the-same-name-in-different-modules]], [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]). `JavaRefs` resolves the recorded references once both languages are declared.

## Interfaces

- **Provides:** scan a set of Java files with a classpath.
- **Needs:** [[EIF-002-jdk]], [[BB-004-model-and-json-writer]].
