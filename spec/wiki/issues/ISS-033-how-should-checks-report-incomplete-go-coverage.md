---
id: ISS-033
type: issue
title: How should checks report incomplete Go coverage?
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: ["[[SRC-067-chat-gaps-in-a-scan]]"]
related: ["[[CC-006-exactness-before-completeness]]", "[[DT-024-exact]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# How should checks report incomplete Go coverage?

**What's unresolved.** How can a reviewer tell which dependencies an exact scan leaves out?

**Affects.** [[CC-006-exactness-before-completeness]], [[DT-024-exact]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** [Static review of extractors/go/edges.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/extractors/go/edges.go#L60-L70). A side-effect import such as `import _ "github.com/lib/pq"` registers a driver without referencing a symbol. [[FR-112-derive-go-dependencies-from-the-type-checker]] excludes imports. Compare the check summary for this case with a scan that skipped a module.

**Options.**
1. Show skipped inputs and excluded dependency kinds separately from resolution accuracy in CLI and machine-readable reports.
2. Also model side-effect imports as package dependencies and define which rules count them.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. Until it is built, [[FR-112-derive-go-dependencies-from-the-type-checker]] and `docs/languages.md` say that a side-effect import is not in the model. [[FR-145-report-the-gaps-of-a-scan-in-check]] specifies the gaps in the reports of `check` ([[SRC-067-chat-gaps-in-a-scan]]).
