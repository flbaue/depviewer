---
id: CC-001
type: crosscutting-concept
title: The model as the contract between scanner and viewer
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: ["[[GOAL-004-one-answer-in-every-interface]]", "[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]"]
tags: [crosscutting-concept]
category: domain
applies-to: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-014-query-commands]]"]
drivers: []
decisions: []
state: current
superseded-by:
---

# The model as the contract between scanner and viewer

> follows [[arc42]] (section 8)

## Concept


The model is one JSON document:

```jsonc
{ "title": "…", "generated": "yyyy-MM-dd HH:mm", "errors": 0, "analysis": […],
  "edgeKinds": ["uses", "extends", "implements", "call", "new", "access"],
  "nodes": [ { "n": "name", "k": "kind", "p": parentIndex, "l": line, "loc": lines,
               "t": 1, "s": 1, "v": "+|#|-|~", "q": "qualified.name", "path": "src/…/X.java" } ],
  "edges": [ [fromIndex, toIndex, kindIndex, count, [line, …]] ] }
```

- Parents always come before children. The viewer relies on it.
- Edges go from the innermost declaring element to the most specific target in the model: member, then type, then external top-level type.
- Optional fields are omitted when empty. Folder-based packages (TypeScript, Dart, Go) carry `"sep": "/"`.
- `/*DEPS_DATA*/null` and `/*DEPS_VIEWS*/null` appear exactly once in the viewer's parts in `viewer/`. `scripts/check.sh` enforces it.
- The model records provenance in `analysis` ([[FR-011-record-the-provenance-of-every-language-and-module]]). The separate views JSON contains each view’s resolved assignments and violations ([[FR-041-show-pattern-assignments-as-by-pattern]], [[FR-042-mark-arcs-that-violate-a-rule]]). A violation the baseline accepts carries `baselined` ([[FR-143-show-accepted-violations-apart-from-new-ones]]).
