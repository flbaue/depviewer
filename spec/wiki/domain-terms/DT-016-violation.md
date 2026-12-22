---
id: DT-016
type: domain-term
title: Violation
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]", "[[ISS-030-folding-nested-targets-can-lose-violation-references]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype: entity
parent: []
source-of-truth:
attributes: [{name: exact, type: boolean, multiplicity: "1", identifier: false}, {name: baselined, type: boolean, multiplicity: "1", identifier: false}]
relationships: [{to: "[[DT-015-rule]]", label: breaks, kind: association, multiplicity: "1"}, {to: "[[DT-003-dependency]]", label: caused by, kind: association, multiplicity: "1..*"}]
---

# Violation

**Definition.** One place where the code breaks a rule: one per rule and pair of innermost elements, with all its lines.

**In context.** Reported by `check` as text or JSON, embedded in the viewer, marked `exact` and `baselined` where that applies.

**Distinguish from.** A [[DT-027-place|place]], the pair of files the viewer counts. Also from an upward [[DT-004-arc]] in the viewer, which goes against a levelization but not necessarily against a rule.

**Identity.** Its [[DT-018-fingerprint]].

**Attributes.** Its severity and kind are those of its rule.

**Invariants / rules.**
- Every reference that breaks the rule is in exactly one violation of it, whatever the order of the dependencies in the model.
