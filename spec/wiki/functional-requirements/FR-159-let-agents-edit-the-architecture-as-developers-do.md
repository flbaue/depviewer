---
id: FR-159
type: functional-requirement
title: Let agents edit the architecture as developers do
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-015-mcp-server]]", "[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery: implemented
delivery-checked: "2027-01-01T06:24:34+00:00"
---

# Let agents edit the architecture as developers do

## Rationale

What a developer can do in the app, an agent must be able to do too, or the two cannot take over each other's work ([[QR-016-developers-and-agents-take-over-each-other-s-work-without-lo]]).

## Requirement

An agent needs no browser and no running edit mode. It works on the files, and every step of edit mode has a way for it:

| Developer in edit mode | Agent |
|---|---|
| Start a file ([[FR-150-open-a-project-in-edit-mode]]) | `depviewer init`, new as an MCP tool |
| Groups, patterns and rules ([[FR-151-group-code-on-a-draft]], [[FR-152-edit-rules-with-forms]]) | Edit the architecture file, validated by its JSON Schema ([[FR-086-validate-the-architecture-file-with-a-json-schema]]) |
| See the effect before saving | `check --rules <draft file>`, with `--model` without a new scan |
| Accept violations ([[FR-154-accept-violations-in-edit-mode]]) | `check --update-baseline` or the MCP tool `update_baseline` |
| Rescan ([[FR-155-rescan-in-edit-mode]]) | `scan` or `check` |
| Review the other's changes ([[FR-158-review-changes-to-the-architecture-one-by-one]]) | `depviewer changes` or its MCP tool |

`docs/agents.md` describes the loop: read the changes, edit, check the effect, and leave the commit to the developer unless told otherwise, for example when it works on a branch of its own. It tells an agent to say why in the `description` of a rule it adds, and not to accept violations on its own. A later function of edit mode is delivered only with its row in this table.

## Acceptance criteria

- [ ] The MCP tool for `init` writes the file `depviewer init` writes, and refuses an existing file as it does.
- [ ] Using only MCP tools and file edits, a test starts a file, adds a group and a rule, reads the effect from a draft file without a new scan, and updates the baseline. Edit mode then opens the result.
- [ ] A check fails when `docs/agents.md` lacks a row for a function of edit mode that this table names.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
