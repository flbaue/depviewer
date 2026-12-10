---
id: FR-113
type: functional-requirement
title: "Summarise dependencies between elements"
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
order: 10
goal: ["[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery:
delivery-checked:
---

# Summarise dependencies between elements

## Rationale

An agent's first question on unknown code is which element uses which, and how much. Today's answer of [[FR-045-query-dependents-dependencies-paths-and-cycles]] lists every reference, so the agent writes a script to count them.

## Requirement

`query dependencies` and `query dependents` take `--summary`. The answer then has one line per pair of elements, at the level the answer has without the option: the pair, the number of references between them and the distinct targets one level finer (module: packages, package: files, file: types, type: members; an external package: its types). A pair whose references all come from test code is marked `test`.

Without `--summary` the answer stays as [[FR-045-query-dependents-dependencies-paths-and-cycles]] specifies.

With `--format json` the answer keeps `format: 1`, `title`, `generated` and `analysis` and lists `pairs` in place of elements with dependencies. A pair has `from` and `to` (`key`, `q`, `path`, `kind`), `count`, `targets` (the same fields) and `test`. The MCP tools for both commands ([[FR-047-serve-scan-query-and-check-over-mcp]]) take `summary: true` and give the CLI's answer. Exit codes stay those of FR-045. `query path` and `query allowed` reject `--summary` with exit 2 ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]): their answers are short already.

## Acceptance criteria

- [ ] `query dependencies package:com.example.domain --no-tests --level file --summary` on the fixture prints exactly three pairs from `src/main/java/com/example/domain/Order.java`: to `java.lang` with 2 references and the target `java.lang.String`, to `java.util` with 3 and the targets `java.util.ArrayList` and `java.util.List`, and to `src/main/java/com/example/service/PriceCalculator.java` with 2 and the target `com.example.service.PriceCalculator`.
- [ ] `query dependents package:com.example.domain --summary` on the fixture prints one pair to `com.example.domain` from each of `com.example.app`, `com.example.domain.event`, `com.example.infra`, `com.example.notify` and `com.example.service`.
- [ ] The same commands with `--format json` have `format: 1`, `title`, `generated`, `analysis` and `pairs` with the fields named above, and no element with `dependencies`.
- [ ] The MCP query tool with `summary: true` returns the same answer as the CLI.
- [ ] `query path package:com.example.domain package:com.example.service --summary` on the fixture exits 2.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
