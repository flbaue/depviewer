---
id: DT-012
type: domain-term
title: Persisted view key
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]"]
tags: [domain-term]
aliases: [view key]
bounded-context: depviewer
agreed: false
stereotype:
---

# Persisted view key

**Definition.** The string that identifies an element across scans in saved views: `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`, `XT:<qualified type>`, `T:<module>:<qualified name>`.

**In context.** The core already uses `T:` in architecture files and queries. [[FR-132-group-types-independently-in-the-viewer]] adds viewer support. View keys are used in the architecture file and exported views. Each key keeps its meaning ([[CON-006-persisted-view-keys-keep-their-meaning]]).

**Distinguish from.** The index of a node in the model, which changes with every scan.
