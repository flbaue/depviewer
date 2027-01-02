---
id: CC-001
type: crosscutting-concept
title: The model as the contract between scanner and viewer
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[GOAL-004-one-answer-in-every-interface]]", "[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-160-write-the-model-in-one-versioned-format]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[ISS-219-the-model-contract-does-not-say-that-the-viewer-refuses-an-u]]"]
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
{ "format": 1, "title": "…", "generated": "yyyy-MM-dd HH:mm", "errors": 0, "analysis": […],
  "skipped": [ { "module": "name", "language": "dart", "reason": "…", "causes": […] } ],
  "edgeKinds": ["uses", "extends", "implements", "call", "new", "access"],
  "nodes": [ { "n": "name", "k": "kind", "p": parentIndex, "l": line, "loc": lines,
               "t": 1, "s": 1, "v": "+|#|-|~", "q": "qualified.name", "path": "src/…/X.java",
               "key": "F:module:src/…/X.java", "lang": "java", "eco": ["jvm"] } ],
  "edges": [ [fromIndex, toIndex, kindIndex, count, [line, …]] ] }
```

- `format` is the version of this document ([[FR-160-write-the-model-in-one-versioned-format]]). It rises when an earlier reader would misread the model, not when an optional field joins. A reader refuses a higher one. A model without it is from an earlier version. Its readers work out keys and languages from names and do not know what was skipped.
- `k` is the kind of a node: `module`, `package`, `file`, a type (`class`, `interface`, `enum`, `record`, `annotation`, `object`, `typealias`, `namespace`, `mixin`, `extension`), a member (`ctor`, `method`, `field`, `enumconst`) or an external (`ext-root`, `ext-package`, `ext-type`). The viewer refuses a whole model with a kind it does not know, so a new kind raises `format`. An older viewer then asks for a newer depviewer. `check` does not test the kinds.
- `skipped` lists each module that was not scanned, with the reason. A module without any file to scan, because it is excluded, has only tests in a scan without them, or has none, is neither here nor in `analysis`. It is there when it is empty. No reason names a local path. A module that was scanned but lost every file, for example to build constraints, cgo or a syntax error, is not listed. It is in `analysis` without a file, which `check` reports ([[FR-145-report-the-gaps-of-a-scan-in-check]]).
- `causes`, in the entries of `skipped` and in those of `analysis` with errors, say why and what to try: `code`, `module`, `message` and `fix` ([[FR-148-say-how-to-complete-a-scan]]). A model of an earlier version has none.
- `declared`, in the entry of `analysis` for Kotlin, lists the Kotlin versions that the modules declare ([[FR-164-report-when-kotlin-is-read-with-another-version]]). It is left out when they are not read.
- `key` is the [[DT-012-persisted-view-key]]. The core writes it on every element except members, and all readers take it from there.
- `lang` is the language a file was scanned as. `eco` is the list of ecosystems an external package or type is from: `jvm`, `npm`, `go`, `dart`. Two ecosystems with one name share the element until [[FR-146-tell-external-packages-of-different-ecosystems-apart]].
- Parents always come before children. The viewer relies on it.
- Edges go from the innermost declaring element to the most specific target in the model: member, then type, then external top-level type.
- Optional fields are omitted when empty. Folder-based packages (TypeScript, Dart, Go) carry `"sep": "/"`.
- `/*DEPS_DATA*/null`, `/*DEPS_VIEWS*/null` and `/*DEPS_EDIT*/null`, which only `depviewer edit` replaces, appear exactly once in the viewer's parts in `viewer/`. `scripts/check.sh` enforces it.
- The model records provenance in `analysis` ([[FR-011-record-the-provenance-of-every-language-and-module]]). The separate views JSON contains each view’s resolved assignments and violations ([[FR-041-show-pattern-assignments-as-by-pattern]], [[FR-042-mark-arcs-that-violate-a-rule]]). A violation the baseline accepts carries `baselined` ([[FR-143-show-accepted-violations-apart-from-new-ones]]).
