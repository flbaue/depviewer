---
id: FR-083
type: functional-requirement
title: "Document agent hooks and a skill"
status: review
created: 2026-12-06
updated: 2026-12-07
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: []
priority: Could
release: delivered
lane: backbone
order: 9
goal: []
delivery: implemented
delivery-checked: "2026-12-07T12:42:43Z"
---

# Document agent hooks and a skill

## Rationale

The skills in the repository serve depviewer's own development. Users who want an agent to check its changes have to wire that up themselves.

## Requirement

`docs/agents.md` shows how to run `check` with a baseline from a hook after an agent edits code and from a pre-commit hook, and gives a skill an agent harness can load. It extends [[FR-046-document-depviewer-for-ai-agents]]. depviewer ships no plugin of its own.

## Acceptance criteria

- [ ] The hook recipe in `docs/agents.md` runs on a copy of the fixture and reports the violation the example change adds.
- [ ] Claude Code loads the skill from `docs/agents.md` and runs its check loop on a copy of the fixture.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
