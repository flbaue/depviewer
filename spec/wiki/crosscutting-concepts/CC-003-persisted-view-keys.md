---
id: CC-003
type: crosscutting-concept
title: Persisted view keys
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]"]
related: ["[[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]"]
tags: [crosscutting-concept]
category: domain
applies-to: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
drivers: ["[[CON-006-persisted-view-keys-keep-their-meaning]]"]
decisions: []
state: current
superseded-by:
---

# Persisted view keys

> follows [[arc42]] (section 8)

## Concept


Elements are assigned to groups by key, never by model index: `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`, `XT:<qualified type>`, `T:<module>:<qualified name>`.

- Keys are built in one place each in the viewer and the core.
- The core builds `T:` for project types. Under [[FR-132-group-types-independently-in-the-viewer]] the viewer uses the same key in `assign`. In the pattern results `matched` and `excluded`, copies of a type that share a key are told apart by `#<index>`, their index in the model of this scan. Only explicit assignments persist in `assign`. The scanner recomputes pattern results.
- A change to how a key is built is announced in the release notes and needs no migration in `loadViews()` during the beta ([[CON-006-persisted-view-keys-keep-their-meaning]]).
- `""` as a group means explicitly ungrouped. A missing parent or a parent loop degrades to a top-level group, `inGroup()` guards the walks.
