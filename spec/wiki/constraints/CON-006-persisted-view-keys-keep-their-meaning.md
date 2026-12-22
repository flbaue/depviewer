---
id: CON-006
type: constraint
title: Persisted view keys keep their meaning
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]"]
related: ["[[FR-107-carry-saved-views-over-to-the-renamed-android-module]]", "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]", "[[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]"]
tags: [constraint]
category: technical
---

# Persisted view keys keep their meaning

**Constraint.** The keys that assign elements to groups, `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`, `XT:<qualified type>` and `T:<module>:<qualified name>`, never change meaning. [[FR-132-group-types-independently-in-the-viewer]] extends the viewer to the existing project type key without rewriting older views.

**Rationale / origin.** Saved views in browsers, exported files and architecture files depend on them. A change breaks everyone's views silently.

**Impact.** Any unavoidable change needs a migration in `loadViews()` ([[CC-003-persisted-view-keys]]).

**Exceptions.** Two changes need no migration, but the docs or the release notes say how to edit the views and files by hand:

- a key whose old value depended on where the scan started, because no migration can tell what it named: the module of a plain source root ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]])
- keys and selectors in an architecture file, as with the renamed Android modules ([[FR-107-carry-saved-views-over-to-the-renamed-android-module]])
