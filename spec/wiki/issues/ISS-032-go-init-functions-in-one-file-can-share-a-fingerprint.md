---
id: ISS-032
type: issue
title: Go init functions in one file can share a fingerprint
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: []
related: ["[[DT-018-fingerprint]]", "[[FR-039-accept-existing-violations-in-a-baseline]]", "[[FR-111-map-go-declarations-to-model-elements]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Go init functions in one file can share a fingerprint

**What's unresolved.** Should accepting a violation in one `init()` also accept a new call from another `init()` in the same file?

**Affects.** [[DT-018-fingerprint]], [[FR-039-accept-existing-violations-in-a-baseline]], [[FR-111-map-go-declarations-to-model-elements]].

**Context / evidence.** [Static review of internal/arch/graph.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/internal/arch/graph.go#L65-L77). The extractor distinguishes declarations by position. The checker builds the source ID from the file key and the name `init()`, so adding blank lines preserves it. Baseline a forbidden call, then add a second `init()` in that file calling the same target under the same rule. Check whether both calls count as accepted.

**Options.**
1. Use a file-local ordinal and define how existing baselines migrate. Reordering functions can still change identity.
2. Treat all initialisers in a file as one source and document the scope of acceptance.

**Resolution.** The maintainer chose option 2 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-111-map-go-declarations-to-model-elements]] and `docs/languages.md` say that all `init` functions of a file are one source. Two calls from one function are one violation as well.
