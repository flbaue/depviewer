---
id: ISS-068
type: issue
title: Adding a language changes many places in the core
status: open
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-051-analyse-more-languages]]", "[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: risk
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Adding a language changes many places in the core

**What's unresolved.** The core and the viewer name each language in many places. Should one description per language replace them before C#, Python and Swift are added?

**Affects.** [[FR-051-analyse-more-languages]], [[BB-016-go-scanner-core]], [[FR-054-analyse-c]], [[FR-055-analyse-python]], [[FR-056-analyse-swift]].

**Context / evidence.**
- Nine functions of `internal/toolchain` branch on the language: `Scan`, `checkResources`, `useBundle`, `toolName`, `hint`, `candidates`, `passOver`, `describe` and `extractorCommand`.
- More places are in `internal/cli/scan.go`, `internal/arch/graph.go:232`, `viewer/20-data.js:65` and `viewer/30-analysis.js:140`. Step 4 of `extractors/AGENTS.md` lists the places to change by hand.
- A forgotten place fails quietly: without its case in `language()`, its files have no language, and their references count as exact even when the extractor resolves by name.

**Options.**
1. Describe each language once in Go: discovery, toolchain candidates, command, hints and file extensions. The rest of the core loops over the descriptions. (Recommended, before [[RDM-003-m7-more-languages]].) The viewer still needs its label and colour.
2. Let each extractor describe itself in a manifest file. It moves more out of the core, but toolchain choice needs code, not only data.
3. Keep the checklist and add a test that fails when a language is missing in one of the places.

**Resolution.** Open.
