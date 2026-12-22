---
id: DT-009
type: domain-term
title: View
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype: entity
parent: []
source-of-truth:
attributes: [{name: id, type: string, multiplicity: "1", identifier: true}, {name: name, type: string, multiplicity: "1", identifier: false}]
relationships: [{to: "[[DT-010-group]]", label: has, kind: composition, multiplicity: "0..*"}, {to: "[[DT-015-rule]]", label: has, kind: composition, multiplicity: "0..*"}]
---

# View

**Definition.** An independent set of groups that regroups the code into a structure of its own, such as layers or bounded contexts, without changing the code.

**In context.** Kept in the browser per project title, exported as JSON and, with rules, the main content of the [[DT-014-architecture-file]].

**Distinguish from.** The tree of the code itself, which every view shares.

[[FR-024-share-views-as-a-file]] defines the exported file.

**Identity.** Its `id`, unique in one file or browser storage.

**Attributes.** `assign` maps a [[DT-012-persisted-view-key]] to a group.

**Invariants / rules.**
- An element is in at most one group of a view.
