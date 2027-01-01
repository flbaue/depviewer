---
id: CC-003
type: crosscutting-concept
title: Persisted view keys
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-160-write-the-model-in-one-versioned-format]]"]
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

- The core builds the keys and writes them into the model. The viewer and the resolver read them there ([[FR-160-write-the-model-in-one-versioned-format]]). Only for a model without `format` do both build them from names.
- The core builds `T:` for project types. Under [[FR-132-group-types-independently-in-the-viewer]] the viewer uses the same key in `assign`. In the pattern results `matched` and `excluded`, copies of a type that share a key are told apart by `#<index>`, their index in the model of this scan. Only explicit assignments persist in `assign`. The scanner recomputes pattern results.
- A change to how a key is built is announced in the release notes and needs no migration during the beta ([[CON-006-persisted-view-keys-keep-their-meaning]]).
- `""` as a group means explicitly ungrouped. A missing parent or a parent loop degrades to a top-level group, `inGroup()` guards the walks.
