---
id: ISS-030
type: issue
title: Folding nested targets can lose violation references
status: open
created: 2026-12-21
updated: 2026-12-21
sources: []
related: ["[[DT-016-violation]]", "[[FR-038-report-violations-as-versioned-json]]"]
tags: [issue]
severity: major
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Folding nested targets can lose violation references

**What's unresolved.** Does every input reference reach the report exactly once regardless of edge order?

**Affects.** [[DT-016-violation]], [[FR-038-report-violations-as-versioned-json]].

**Context / evidence.** [Static review of internal/arch/rules.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/internal/arch/rules.go#L296-L339). Give one source three forbidden targets in order Outer.Inner, Outer, Outer.Inner.run. Inner folds into run first. Outer can then fold into the discarded Inner. Compare counts and lines across all six orders.

**Options.**
1. Resolve each target to its final destination before copying references.
2. Keep one violation per target and accept more report entries.

**Resolution.** Open.
