---
id: ISS-186
type: issue
title: Pages still describe Kotlin as it was before the compiler
status: resolved
created: 2026-12-26
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]"]
tags: [issue]
severity: minor
kind: contradiction
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Pages still describe Kotlin as it was before the compiler

**What's unresolved.** [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced the analysis of Kotlin by name on 2026-12-24. Some pages still state the old design or leave out the new one. Should they be corrected?

**Affects.** [[BB-011-jvm-extractor]], [[DR-002-the-scanner-core-is-a-static-go-binary]], [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]], [[FR-163-read-compiled-classes-over-mcp]], [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[DN-001-developer-machine]], [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Context / evidence.** Read on 2026-12-26 at commit `507c1dc`.

- **[[BB-011-jvm-extractor]] contradicts itself.** One side, its first sentence: "Extractor for Java and Kotlin, written in Java, with a plugin for the Kotlin compiler written in Kotlin". The other side, its end: "Later uses the Kotlin compiler for exact Kotlin" and "Until that replaces it, the name-based Kotlin parser stays in it". The parser is gone from `extractors/jvm/src/depviewer/`.
- **[[DR-002-the-scanner-core-is-a-static-go-binary]]**, point 3 of the accepted decision: "The name-based Kotlin parser stays Java inside the jvm extractor." [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]] removed that parser, but its `amends:` names only [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]].
- **[[FR-163-read-compiled-classes-over-mcp]]** says that until the delivery of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], Java code next to Kotlin needs `classes` together with `classpath`, and "`docs/agents.md` says so". The delivery is done, and `docs/agents.md` no longer says so.
- **[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]** describes the fields of the model without `declared`, the Kotlin versions the modules declare. [[FR-164-report-when-kotlin-is-read-with-another-version]] added it to the entries of `analysis` (`internal/model/model.go:186`).
- **[[DN-001-developer-machine]]** names the Kotlin compiler in its text, but not in `technology:`.
- **[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]** has only [[BB-011-jvm-extractor]] in `building-blocks:`, while [[BB-008-kotlin-scanner]] names it as a driver.

**Options.**
1. Correct all of them in one run: delete the two sentences in [[BB-011-jvm-extractor]], add [[DR-002-the-scanner-core-is-a-static-go-binary]] to `amends:` of [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]], and complete the others. (Recommended: the code does not change.) [[FR-163-read-compiled-classes-over-mcp]] and [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] are delivered, so the same run confirms their delivery.
2. Correct only [[BB-011-jvm-extractor]], [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]], [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]] and [[DN-001-developer-machine]], and leave the two delivered requirements as they are.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[BB-011-jvm-extractor]] no longer names the old parser, [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]] amends [[DR-002-the-scanner-core-is-a-static-go-binary]], and the other pages are complete. The maintainer confirmed that the meaning of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and [[FR-163-read-compiled-classes-over-mcp]] did not change, so both stay `implemented`. The accepted pages that changed are back in `review`.
