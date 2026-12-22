---
id: DT-002
type: domain-term
title: Element
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-010-viewer-reference]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: [node, row]
bounded-context: depviewer
agreed: false
stereotype: entity
parent: []
source-of-truth:
attributes: [{name: kind, type: string, multiplicity: "1", identifier: false}, {name: name, type: string, multiplicity: "1", identifier: false}, {name: qualified name, type: string, multiplicity: "0..1", identifier: false}, {name: path, type: string, multiplicity: "0..1", identifier: false}, {name: line, type: integer, multiplicity: "0..1", identifier: false}, {name: lines of code, type: integer, multiplicity: "0..1", identifier: false}, {name: visibility, type: string, multiplicity: "0..1", identifier: false}, {name: test, type: boolean, multiplicity: "1", identifier: false}]
relationships: []
---

# Element

**Definition.** One node of the model: a module, package, file, type, member or external package or type.

**In context.** Shown as a row in the viewer's tree. Package nodes exist per name segment and the viewer merges chains with a single child. Parents always come before their children in the model.

**Distinguish from.** A [[DT-009-view|view]]'s [[DT-010-group|group]], which is drawn as a row but is not part of the code.

**Identity.** Its [[DT-012-persisted-view-key]]: the module with the package, path or qualified type name. A member has no key and is found by its type and name.

**Attributes.** Only a file has a `path`. The compact names of the fields are in [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]].

**Invariants / rules.**
- Every element but a module or an external package has exactly one parent.
- A member always belongs to the group of its type.
