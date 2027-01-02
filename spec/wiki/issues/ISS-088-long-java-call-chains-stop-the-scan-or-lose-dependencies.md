---
id: ISS-088
type: issue
title: Long Java call chains stop the scan or lose dependencies
status: open
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[BB-007-java-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Long Java call chains stop the scan or lose dependencies

**What's unresolved.** How deep an expression must the Java scanner survive?

**Affects.** [[BB-007-java-scanner]], [[CC-002-extractor-contract]], [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice.

- **Lost scan:** a fluent chain of 1,000 calls ends with a `StackOverflowError` in the compiler and exit code 1. No model is written. 900 calls fail too, 600 pass. Plain `javac` compiles the chain of 900.
- **Silent loss:** with a sum of 1,800 operands the analysis stops early. The scan exits 0 with a one-line warning, the model says `exact: true` with no errors, and the edges of that code are missing. Plain `javac` rejects a sum of that size.

The code is in `extractors/jvm/src/depviewer/JavaScanner.java:126-150`.

Tested again on 2027-01-02 at commit `60bcbe6` with JDK 21:

- A chain of 2,000 calls still ends the scan without a model. One of 1,000 calls is at the limit: one run was complete, another counted one error.
- The loss is no longer silent. The sum of 1,800 operands gives one error and a message that names the file. Its edges are still missing.

**Options.**
1. Run the extractor on a thread with a larger stack. (Recommended.)
2. Document `DEPVIEWER_JAVA_OPTS=-Xss...` as the workaround, which nobody has tried yet.

**Resolution.** Open.
