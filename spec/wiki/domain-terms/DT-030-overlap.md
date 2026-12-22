---
id: DT-030
type: domain-term
title: Overlap
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [domain-term]
aliases: []
translations: {}
bounded-context: depviewer
agreed: false
stereotype:
---

# Overlap

**Definition.** An element that the patterns of two groups of one view select, or that a pattern moves out of the group an ancestor's pattern gives it.

**In context.** `check` warns about it and names the element and both groups. The first group listed gets the element, and a pattern on the element wins over one on an ancestor ([[FR-028-decide-each-elements-group-by-precedence]]). An overlap is a warning about the [[DT-014-architecture-file]], so it never fails the check.

**Distinguish from.** A [[DT-016-violation]], which is about the code. Nested groups do not overlap when one inherits from the other.
