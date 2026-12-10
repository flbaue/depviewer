---
id: FR-081
type: functional-requirement
title: "Ask whether a dependency is allowed"
status: review
created: 2026-12-06
updated: 2026-12-07
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-047-serve-scan-query-and-check-over-mcp]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-014-query-commands]]", "[[BB-016-go-scanner-core]]"]
priority: Could
release: delivered
lane: backbone
order: 7
goal: []
delivery: implemented
delivery-checked: "2026-12-07T12:34:08Z"
---

# Ask whether a dependency is allowed

## Rationale

An agent should know before it writes a dependency whether the rules allow it. [[FR-045-query-dependents-dependencies-paths-and-cycles]] answers what exists, not what may exist. Today it has to read the rules or make the change and run `check`.

## Requirement

`query allowed <a> <b>` answers whether a dependency from what `<a>` selects to what `<b>` selects would break a rule, and names the rule and the groups. A dependency that would close or grow a cycle breaks `no-cycles`, so the answer reads the model too. It exits 0 for either answer, since both are answers, unlike the empty answers for which [[FR-045-query-dependents-dependencies-paths-and-cycles]] exits 1. It needs no change to the code. It reads the architecture file as `check` does, `--rules` or `architecture.json` in the first project folder, `--rules` with `--model`, and the rules of every view or of the one `--view` names, which must have rules. A dependency not written yet has no kind, so a rule with `edgeKinds` counts too. `no-ungrouped` is about elements and never breaks.

## Acceptance criteria

- [ ] On the fixture, `query allowed package:com.example.service package:com.example.infra` answers not allowed, names `layering` and `no-pkg-cycles`, and exits 0.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
