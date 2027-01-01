---
id: CON-005
type: constraint
title: Selectors are resolved only in the scanner core
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[FR-087-edit-patterns-in-the-viewer]]"]
tags: [constraint]
category: technical
---

# Selectors are resolved only in the scanner core

**Constraint.** Patterns (`match` selectors) are evaluated in one place, the scanner core. The viewer never matches patterns, it receives resolved assignments.

**Rationale / origin.** One implementation of matching keeps viewer and CLI from disagreeing ([[GOAL-004-one-answer-in-every-interface]]).

**Impact.** The scanner embeds the resolved pattern assignments ([[FR-041-show-pattern-assignments-as-by-pattern]]). In [[DT-032-edit-mode]] the page sends patterns as text, and the core resolves them ([[FR-087-edit-patterns-in-the-viewer]]). The page checks how a selector is written, but never resolves one.
