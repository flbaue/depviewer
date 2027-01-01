---
id: CON-006
type: constraint
title: Persisted view keys keep their meaning
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[FR-107-carry-saved-views-over-to-the-renamed-android-module]]", "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]", "[[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]", "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]", "[[ISS-063-modules-with-the-same-name-lose-code]]", "[[ISS-177-delivered-requirements-miss-what-later-changes-replaced]]"]
tags: [constraint]
category: technical
---

# Persisted view keys keep their meaning

**Constraint.** The keys that assign elements to groups, `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`, `XT:<qualified type>` and `T:<module>:<qualified name>`, change meaning only when that makes the design better, and never silently. [[FR-132-group-types-independently-in-the-viewer]] extends the viewer to the existing project type key without rewriting older views.

**Rationale / origin.** Saved views in browsers, exported files and architecture files depend on them. A change that nobody announces breaks everyone's views silently. depviewer is in beta, so the maintainer decided on 2026-12-22, in the conversation that resolved the open Issues, that saved views may break to improve a design.

**Impact.** During the beta a change needs no migration ([[CC-003-persisted-view-keys]]), but its pull request and the release notes say what breaks. This covers exported views. Views saved in browsers until `v0.6` are ignored since [[FR-156-make-the-viewer-read-only]]. Architecture files and baselines, which teams commit, are not part of the decision.

**Earlier exceptions.** Two changes were made without a migration before that decision. The docs or the release notes say how to edit the views and files by hand:

- a key whose old value depended on where the scan started, because no migration can tell what it named: the module of a plain source root ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]])
- keys and selectors in an architecture file, as with the renamed Android modules ([[FR-107-carry-saved-views-over-to-the-renamed-android-module]])
