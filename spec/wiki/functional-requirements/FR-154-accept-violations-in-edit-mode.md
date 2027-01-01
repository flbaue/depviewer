---
id: FR-154
type: functional-requirement
title: Accept violations in edit mode
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-077-chat-design-review-of-m13]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery: outdated
delivery-checked: 2026-12-31T21:46:47+00:00
---

# Accept violations in edit mode

## Rationale

A target structure breaks its own rules on the first day. Without a baseline, CI turns red with the first save.

## Requirement

With `--baseline <file>`, the app shows accepted violations apart from new ones ([[FR-143-show-accepted-violations-apart-from-new-ones]]). *Accept current violations* first shows how many violations it would newly accept and how many entries it would drop, and names what the scan skipped, then writes the file as `check --update-baseline` does ([[FR-039-accept-existing-violations-in-a-baseline]]). When the scan skipped code, the user confirms that too, and it writes as with `--allow-incomplete` ([[FR-145-report-the-gaps-of-a-scan-in-check]]).

It is a separate action, available only while the draft has no unsaved change, so the [[DT-017-baseline]] always fits the saved rules. Without `--baseline`, the app names the option instead.

While the numbers show, only the arcs of violations that would be newly accepted are red. Choosing one fades the other arcs, as in [[FR-158-review-changes-to-the-architecture-one-by-one]] ([[SRC-079-chat-the-differences-between-m13-and-its-design]]).

## Acceptance criteria

- [ ] After a save and *Accept current violations*, `depviewer check --baseline <file>` exits 0 in a project whose scan skipped nothing.
- [ ] The written file is byte-identical to the one `check --update-baseline` writes, with `--allow-incomplete` where the scan skipped code.
- [ ] With an unsaved change, the action is not available and says why.
- [ ] Cancelling after the numbers are shown writes nothing.
- [ ] With a baseline that accepts some violations of the fixture, only the arcs of the others are red while the numbers show.
- [ ] With `--baseline` naming a file that does not exist, edit mode opens and says so, all violations count as new, and no file is written before *Accept current violations* writes it.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
