---
id: FR-057
type: functional-requirement
title: Measure and compare structure over time
status: review
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: []
priority: Could
lane: backbone
order: 11
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Measure and compare structure over time

## Rationale

Erosion is easier to stop when it shows as a trend.

## Requirement

Metrics such as coupling and cycles with their change against an earlier scan, and a diff of two scans or branches, on the command line and in the viewer, and limits on them in `check`. ACD, NCCD and the violations per rule are not part of it: the maintainer chose coupling, cycles and three measures of the Modularity Maturity Index, and the violations per rule are [[FR-115-summarise-the-violations-by-rule]] ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
