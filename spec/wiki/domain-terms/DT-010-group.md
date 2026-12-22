---
id: DT-010
type: domain-term
title: Group
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: [layer, component, bounded context]
bounded-context: depviewer
agreed: false
stereotype: entity
parent: []
source-of-truth:
attributes: [{name: id, type: string, multiplicity: "1", identifier: true}, {name: name, type: string, multiplicity: "1", identifier: false}, {name: color, type: string, multiplicity: "1", identifier: false}, {name: match, type: selector, multiplicity: "0..*", identifier: false}]
relationships: [{to: "[[DT-010-group]]", label: parent, kind: aggregation, multiplicity: "0..1"}]
---

# Group

**Definition.** A named, coloured part of a view, such as a layer, that elements are assigned to. A group can be nested in another with `parent`.

**In context.** In a rule a group stands for itself and all its subgroups. A missing parent or a parent loop makes it a top-level group.

**Distinguish from.** A [[DT-005-module]] or package, which come from the code.

**Identity.** Its `id`, unique in its view.

**Attributes.** `match` holds the [[DT-013-selector|selectors]] that assign code to it.

**Invariants / rules.**
- Its `id` is not empty.
- A group that is its own ancestor counts as a top-level group.
