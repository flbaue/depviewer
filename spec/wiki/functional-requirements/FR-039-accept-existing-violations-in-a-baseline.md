---
id: FR-039
type: functional-requirement
title: Accept existing violations in a baseline
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: ["[[ISS-032-go-init-functions-in-one-file-can-share-a-fingerprint]]", "[[ISS-034-should-new-edges-inside-an-accepted-cycle-fail-a-check]]", "[[ISS-036-how-can-ci-catch-new-violations-in-unchanged-callers]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 4
goal: []
delivery: implemented
delivery-checked: "2026-12-24T02:16:03+00:00"
---

# Accept existing violations in a baseline

## Rationale

Legacy code must be adoptable: hold the team to "do not make it worse" and ratchet down from there.

## Requirement

`--update-baseline` writes the fingerprints of all current violations, sorted, as one JSON array meant to be committed, and exits 0, or 2 on invalid input. After a scan that skipped code it exits 2 and leaves the file as it is, unless `--allow-incomplete` is given ([[FR-145-report-the-gaps-of-a-scan-in-check]]). With `--baseline`, violations in it are reported as `baselined` and never fail. Baseline entries that no longer occur are reported as `resolved`. A cycle is accepted by its members, so a new dependency between members of an accepted cycle does not fail. `check --before` marks it for a reviewer ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]). [[FR-143-show-accepted-violations-apart-from-new-ones]] carries the mark into the viewer.

## Acceptance criteria

- [x] After `--update-baseline` the same check exits 0 with every violation `baselined`.
- [x] Removing the offending reference from a copy of the fixture reports it as `resolved`.

## Hierarchy

- **Parent:** [[FR-035-run-the-check-from-the-command-line-and-in-ci]]
- **Children:** none.
