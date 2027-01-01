---
id: RDM-020
type: roadmap-entry
title: "m13: edit mode"
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-073-chat-one-option-for-compiled-classes]]", "[[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]", "[[SRC-077-chat-design-review-of-m13]]"]
related: ["[[ISS-223-the-roadmap-does-not-say-when-the-save-conflict-is-rebuilt]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m13-edit-mode"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"}, {"to": "[[FR-160-write-the-model-in-one-versioned-format]]"}, {"to": "[[FR-145-report-the-gaps-of-a-scan-in-check]]"}, {"to": "[[FR-148-say-how-to-complete-a-scan]]"}, {"to": "[[FR-163-read-compiled-classes-over-mcp]]"}, {"to": "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"}, {"to": "[[FR-164-report-when-kotlin-is-read-with-another-version]]"}, {"to": "[[FR-150-open-a-project-in-edit-mode]]"}, {"to": "[[FR-157-show-the-architecture-on-every-scan]]"}, {"to": "[[FR-151-group-code-on-a-draft]]"}, {"to": "[[FR-153-save-the-draft-to-the-architecture-file]]"}, {"to": "[[FR-152-edit-rules-with-forms]]"}, {"to": "[[FR-154-accept-violations-in-edit-mode]]"}, {"to": "[[FR-155-rescan-in-edit-mode]]"}, {"to": "[[FR-158-review-changes-to-the-architecture-one-by-one]]"}, {"to": "[[FR-159-let-agents-edit-the-architecture-as-developers-do]]"}, {"to": "[[FR-156-make-the-viewer-read-only]]"}]
uses: []
---

# m13: edit mode

**Deliverable.** An architect shapes the architecture in the browser: `depviewer edit` opens a project, groups code, edits patterns and all six kinds of rules, shows the effect of each step and saves to the architecture file. Agents can do the same, and each side can review the other's changes. Every scan uses the project's toolchain, without `--trust-project`. The model has a versioned format. `check` fails when code was skipped, and depviewer says how to complete it. Kotlin is analysed with the project's Kotlin compiler. A plain scan shows the architecture it finds, and the viewer file becomes read-only. It ships after [[RDM-019-m12-viewer-redesign]] and before [[RDM-003-m7-more-languages]], although its number is higher: the keys of the planned releases stay ([[SRC-071-chat-edit-mode-and-a-read-only-viewer]]). When it is delivered, the maintainer tags it. The tag is planned as `v0.7.0`.

**Order.** Each requirement is a PR of its own, in the order of `targets:`. The maintainer put [[FR-147-use-the-project-s-toolchain-on-every-scan]] and [[FR-148-say-how-to-complete-a-scan]] first on 2026-12-23 ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]), because edit mode scans the project too and then never needs `--trust-project`. [[FR-160-write-the-model-in-one-versioned-format]] and [[FR-145-report-the-gaps-of-a-scan-in-check]] come between them: the format records what was skipped, [[FR-145-report-the-gaps-of-a-scan-in-check]] reports it, and [[FR-148-say-how-to-complete-a-scan]] extends that list. [[FR-163-read-compiled-classes-over-mcp]] follows, because agents need it for the advice of [[FR-148-say-how-to-complete-a-scan]] for Kotlin ([[SRC-073-chat-one-option-for-compiled-classes]]). [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] comes after it. The maintainer moved it here from [[RDM-003-m7-more-languages]] on 2026-12-24. [[FR-164-report-when-kotlin-is-read-with-another-version]] follows it, because it warns about the part of that analysis that depends on the machine ([[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]). [[FR-156-make-the-viewer-read-only]] comes last, because it removes editing from the viewer. [[FR-153-save-the-draft-to-the-architecture-file]] builds the comparison of two versions of the file, and [[FR-158-review-changes-to-the-architecture-one-by-one]] adds the commit as a base, the numbers and the command. [[QR-016-developers-and-agents-take-over-each-other-s-work-without-lo]] holds for the whole release.

**Design review.** After [[FR-156-make-the-viewer-read-only]] comes a design review, before the maintainer tags the release. It compares every screen of edit mode and the viewer with its design, in light, dark and on a phone. The maintainer decides for each difference: fix it, change the design, or write an Issue for a later release. The steps that were built before they had a design are reviewed first ([[SRC-077-chat-design-review-of-m13]]).
