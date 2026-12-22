---
id: DT-015
type: domain-term
title: Rule
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: []
bounded-context: depviewer
agreed: false
stereotype: entity
parent: []
source-of-truth:
attributes: [{name: id, type: string, multiplicity: "0..1", identifier: true}, {name: kind, type: string, multiplicity: "1", identifier: false}, {name: severity, type: string, multiplicity: "0..1", identifier: false}, {name: description, type: string, multiplicity: "0..1", identifier: false}, {name: tests, type: boolean, multiplicity: "0..1", identifier: false}]
relationships: []
---

# Rule

**Definition.** A statement about allowed dependencies between groups of a view, with an id, a kind (`layers`, `forbid`, `allow-only`, `independent`, `no-cycles`, `no-ungrouped`) and a severity.

**In context.** Belongs to one view, because groups are per view. Test sources are exempt unless `tests` is true.

**Distinguish from.** A [[DT-016-violation]], which is one place where the code breaks a rule.

**Identity.** Its `id` in its view, or its kind when it has none.

**Attributes.** Each kind has fields of its own, such as `order` for `layers`.

**Invariants / rules.**
- It names only groups of its own view.
- Without a `severity` it is an error.
