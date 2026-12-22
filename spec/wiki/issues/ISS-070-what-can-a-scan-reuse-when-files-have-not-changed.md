---
id: ISS-070
type: issue
title: What can a scan reuse when files have not changed?
status: open
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-096-reuse-the-results-of-unchanged-files]]"]
tags: [issue]
severity: minor
kind: question
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# What can a scan reuse when files have not changed?

**What's unresolved.** [[FR-096-reuse-the-results-of-unchanged-files]] asks for a model equal to that of a full scan. Does a scan reuse results per file, or per extractor run?

**Affects.** [[FR-096-reuse-the-results-of-unchanged-files]].

**Context / evidence.**
- The extractors for Java, TypeScript, Dart and Go resolve references with a compiler over whole modules, not file by file.
- A changed declaration can change how a file resolves that has no dependency on it. The open point of [[FR-096-reuse-the-results-of-unchanged-files]] says so for Kotlin and on-demand imports.
- [[FR-012-link-the-modules-of-a-monorepo]] analyses all modules of one toolchain in one run, so that references between them resolve.

**Options.**
1. Reuse the fragment of a whole extractor run when nothing it reads has changed: sources, build and configuration files, libraries, options, toolchain and extractor. (Recommended first step: equality needs only a complete list of inputs.) After a change in one Java file, all Java and Kotlin is analysed again. It helps repeated checks and queries on unchanged code, and repositories with several languages.
2. Reuse results per file, with a rule for each language that finds the affected files. Faster after a small change, but a gap in a rule gives a wrong model without a message.
3. Leave out [[FR-096-reuse-the-results-of-unchanged-files]], and rely on `--model` for repeated queries.

**Resolution.** Open.
