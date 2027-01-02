---
id: ISS-190
type: issue
title: The context does not show who reads and writes the architecture file
status: resolved
created: 2026-12-27
updated: 2027-01-02
sources: []
related: ["[[EIF-001-scanned-code-base]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The context does not show who reads and writes the architecture file

**What's unresolved.** The context says that only `depviewer check` reads the architecture file, and that depviewer writes nothing but the baseline into a project. Both are out of date. Should the pages be completed?

**Affects.** [[EIF-001-scanned-code-base]], [[CTX-001-depviewer-context]], [[DT-014-architecture-file]].

**Context / evidence.** Read on 2026-12-27 at commit [`f86129e`](https://github.com/flbaue/depviewer/commit/f86129e74ebf3b7b5d36141d807d041ad98c8da6).

- **Who reads it.** [[EIF-001-scanned-code-base]] has one inbound flow for the architecture file and the baseline, with the trigger `depviewer check`. A scan that writes the viewer reads the file too ([[FR-157-show-the-architecture-on-every-scan]]), as do `query` ([[FR-116-exclude-folders-from-a-scan]]), `describe` ([[FR-082-describe-the-architecture-in-a-few-lines]]) and `edit` ([[FR-150-open-a-project-in-edit-mode]]), which also reads the baseline. [[DT-014-architecture-file]] says "read by `check`".
- **Who writes it.** The only outbound flow is the baseline. `depviewer init` writes the architecture file ([`internal/cli/init.go:130`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/internal/cli/init.go#L130), [[FR-085-propose-a-draft-architecture-file]]), and since 2026-12-27 *Save* in edit mode does too ([`internal/cli/editsave.go:68`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/internal/cli/editsave.go#L68), [[FR-153-save-the-draft-to-the-architecture-file]]). [[RS-005-shape-an-architecture-in-edit-mode]] shows that write to [[EIF-001-scanned-code-base]] already. [[DT-014-architecture-file]] says "Edited by hand and partly in the viewer".
- **The diagram.** The context diagram is projected from these flows, so it does not show that depviewer writes the architecture file. [[CTX-001-depviewer-context]] calls the project "inbound sources and rules".

[[ISS-188-architecture-pages-do-not-know-edit-mode]] lists other pages that do not know edit mode. [[FR-156-make-the-viewer-read-only]] will update [[DT-014-architecture-file]], but names neither [[EIF-001-scanned-code-base]] nor [[CTX-001-depviewer-context]].

**Done since.** [[DT-014-architecture-file]] names edit mode and every scan, read on 2027-01-02 at commit `60bcbe6`. [[EIF-001-scanned-code-base]] and [[CTX-001-depviewer-context]] are open.

**Options.**
1. Add the missing triggers and an outbound flow for the architecture file from `init` and *Save* to [[EIF-001-scanned-code-base]], and correct the sentence in [[CTX-001-depviewer-context]]. (Recommended: do it in the same run as [[ISS-188-architecture-pages-do-not-know-edit-mode]].) [[CTX-001-depviewer-context]] is `accepted`, so the edit sets it back to `review`.
2. Leave it. [[FR-156-make-the-viewer-read-only]], which this option waited for, is delivered without the two pages. The context diagram stays incomplete.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[EIF-001-scanned-code-base]] names every command that reads the architecture file, and the two that write it. [[CTX-001-depviewer-context]] says so too and is back in `review`.
