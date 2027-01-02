---
id: DT-017
type: domain-term
title: Baseline
status: review
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]", "[[ISS-221-the-term-baseline-says-it-can-only-shrink]]"]
tags: [domain-term]
aliases: [ratchet]
bounded-context: depviewer
agreed: false
stereotype:
---

# Baseline

**Definition.** A committed, sorted JSON list of the fingerprints of violations a team accepts for now.

**In context.** Baselined violations never fail the check. Entries that no longer occur are reported as resolved. `check` never adds an entry by itself. Writing a new baseline drops what is gone and also accepts what is new, so its Git diff needs a review.

[[FR-039-accept-existing-violations-in-a-baseline]] defines how `check` uses it.

**Distinguish from.** The [[DT-014-architecture-file]], which holds the intended architecture.
