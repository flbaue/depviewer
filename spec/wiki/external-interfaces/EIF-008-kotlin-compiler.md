---
id: EIF-008
type: external-interface
title: Kotlin compiler
status: draft
created: 2027-01-02
updated: 2027-01-02
sources: ["[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]", "[[SRC-009-supported-languages]]"]
related: ["[[CTX-001-depviewer-context]]"]
tags: [external-interface]
partner: "Kotlin compiler 2.2 to 2.5, from the cache of Gradle or Maven, or a kotlinc"
tier:
short-title: Kotlin compiler
flows:
  - {data: Kotlin sources and classpath, direction: outbound, format: "compiler classes, in process", trigger: scan of a module with Kotlin code, label: compile}
  - {data: resolved declarations and references, direction: inbound, format: "compiler plugin, in process", label: references}
---

# Kotlin compiler

**Purpose.** Resolves Kotlin references exactly. It is the project's own compiler, and depviewer downloads none ([[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]).

**Flows.** The [[BB-011-jvm-extractor]] runs the compiler in its own process, with a plugin that records what each reference resolves to. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] says which compiler is chosen: `DEPVIEWER_KOTLIN`, the project's version in the cache of Gradle or Maven, or the `kotlinc` on the `PATH`. Without a supported one, the Kotlin code is skipped and Java is still scanned. The compiler runs on the [[EIF-002-jdk]].

**Belongs to.** [[CTX-001-depviewer-context]]
