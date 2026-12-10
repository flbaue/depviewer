---
id: FR-114
type: functional-requirement
title: "Show cycles in short"
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-057-chat-query-and-check-output-an-agent-can-read-at-a-glance]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-014-query-commands]]", "[[BB-015-mcp-server]]"]
priority: Could
release: unscheduled
lane: backbone
order: 11
goal: ["[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery:
delivery-checked:
---

# Show cycles in short

## Rationale

A [[DT-008-cycle|cycle]] of seven files on depviewer's own extractor printed more than 40 lines of references. Its cause, five files using one nested type, showed only after the agent grouped them with a script.

## Requirement

`query cycles` takes `--summary`. Each cycle then lists its members, then one line per pair of members with a dependency between them, in the format of [[FR-113-summarise-dependencies-between-elements]]: the pair, the number of references and the distinct targets one level finer.

Without `--summary` the answer stays as [[FR-045-query-dependents-dependencies-paths-and-cycles]] specifies.

With `--format json` a cycle keeps `members` and has `pairs` (as in FR-113) in place of `dependencies`, under `format: 1`. The MCP tool for `query cycles` ([[FR-047-serve-scan-query-and-check-over-mcp]]) takes `summary: true` and gives the CLI's answer.

## Acceptance criteria

- [ ] `query cycles --summary` on the fixture prints the cycle of `com.example.domain` and `com.example.service` and exactly two pairs: `com.example.domain` → `com.example.service` with 2 references and the target `src/main/java/com/example/service/PriceCalculator.java`, and `com.example.service` → `com.example.domain` with 14 references and the targets `Order.java`, `OrderRepository.java` and `Status.java` in `src/main/java/com/example/domain/`.
- [ ] The same command with `--format json` has a cycle with `members` and `pairs` and no `dependencies`.
- [ ] The MCP tool for `query cycles` with `summary: true` returns the same answer as the CLI.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
