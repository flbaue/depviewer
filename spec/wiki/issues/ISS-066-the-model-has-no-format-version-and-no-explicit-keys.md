---
id: ISS-066
type: issue
title: The model has no format version and no explicit keys
status: resolved
created: 2026-12-22
updated: 2026-12-23
sources: []
related: ["[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-003-persisted-view-keys]]", "[[DT-012-persisted-view-key]]", "[[FR-132-group-types-independently-in-the-viewer]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]", "[[FR-160-write-the-model-in-one-versioned-format]]"]
tags: [issue]
severity: major
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-23
---

# The model has no format version and no explicit keys

**What's unresolved.** The model does not say which format it has, and its readers work out keys and languages themselves. Which fields does the model need before 1.0?

**Affects.** [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[CC-003-persisted-view-keys]], [[DT-012-persisted-view-key]], [[FR-132-group-types-independently-in-the-viewer]], [[FR-145-report-the-gaps-of-a-scan-in-check]], [[FR-146-tell-external-packages-of-different-ecosystems-apart]].

**Context / evidence.**
- The architecture file, the JSON report and the extractor contract carry a version. The model does not (`internal/model/model.go:187`), so a reader cannot tell an old model from a new one.
- The core and the viewer each build the persisted view keys from names (`internal/arch/resolve.go:249`, `viewer/20-data.js:43`).
- The core reads a file's language from its extension (`internal/arch/graph.go:232`), and so does the viewer for its badge (`viewer/30-analysis.js:140`). The extractor knows it.
- Three planned requirements extend the model or its keys: [[FR-132-group-types-independently-in-the-viewer]] (type keys), [[FR-145-report-the-gaps-of-a-scan-in-check]] (what was skipped) and [[FR-146-tell-external-packages-of-different-ecosystems-apart]] (ecosystems).

**Options.**
1. Define one versioned format first: `format`, what was skipped, a key on each element that has one, the language of each file and the ecosystem of each external. Build the three requirements on it. (Recommended: the format changes once.) The model grows by one key per element.
2. Add only `format` now, and let each requirement add its own fields. Less work at first, but the format changes with each of them, and keys stay built in two places.
3. Keep the model as it is. A reader tells versions apart by missing fields.

**Resolution.** The maintainer chose option 1 on 2026-12-23 ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]). [[FR-160-write-the-model-in-one-versioned-format]] defines the format, and [[FR-145-report-the-gaps-of-a-scan-in-check]] and [[FR-146-tell-external-packages-of-different-ecosystems-apart]] build on it. [[FR-132-group-types-independently-in-the-viewer]] was delivered meanwhile, so its keys stay as they are.
