---
id: RS-001
type: runtime-scenario
title: Scan a mixed repository into one viewer file
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-011-spec-multi-language-architecture]]", "[[SRC-012-spec-kotlin-support]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: []
tags: [runtime-scenario]
steps:
  - {from: "[[STK-002-developers]]", to: "[[BB-016-go-scanner-core]]", message: "depviewer -o out.html <dirs>"}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[EIF-001-scanned-code-base]]", message: discover modules by build markers}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-011-jvm-extractor]]", message: "one run for all Java and Kotlin modules: files, source roots and classpath"}
  - {from: "[[BB-011-jvm-extractor]]", to: "[[BB-008-kotlin-scanner]]", message: read Kotlin first with the Kotlin compiler}
  - {from: "[[BB-011-jvm-extractor]]", to: "[[BB-007-java-scanner]]", message: "Java files, classpath and the declarations of the Kotlin code as class files"}
  - {from: "[[BB-007-java-scanner]]", to: "[[EIF-002-jdk]]", message: parse and attribute}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-009-typescript-extractor]]", message: one run per toolchain for all TypeScript modules}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-010-dart-extractor]]", message: one run per Dart SDK for all Dart packages}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-017-go-extractor]]", message: one run per go for all Go modules}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-013-viewer]]", message: "merge the fragments, replace /*DEPS_DATA*/ with the model"}
realizes: ["[[FR-001-scan-a-code-base-into-one-model]]", "[[FR-009-write-the-viewer-or-the-model]]"]
decisions: []
state: current
superseded-by:
---

# Scan a mixed repository into one viewer file

> follows [[arc42]] (section 6)

## Notes

Extractors answer with a fragment on stdout and diagnostics on stderr. A missing toolchain skips its step with a note, except a missing JDK, which stops the scan ([[FR-007-skip-a-language-whose-toolchain-is-missing]]). Kotlin is read before Java is attributed, so `javac` knows the Kotlin declarations. Without a supported Kotlin compiler the Kotlin code is skipped with a note.
