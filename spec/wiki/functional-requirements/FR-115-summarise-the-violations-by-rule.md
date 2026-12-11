---
id: FR-115
type: functional-requirement
title: "Summarise the violations by rule"
status: draft
created: 2026-12-09
updated: 2026-12-11
sources: ["[[SRC-057-chat-query-and-check-output-an-agent-can-read-at-a-glance]]"]
related: ["[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 5
goal: ["[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery:
delivery-checked:
---

# Summarise the violations by rule

## Rationale

`check` on depviewer's own extractor before a fix printed 51 KB for 27 errors. The first thing an agent needs is which rules break between which groups, and how often.

## Requirement

`check` takes `--summary`. It then prints, in place of the violations of [[FR-037-report-violations-as-text]], one line per:

- rule between groups (`layers`, `forbid`, `allow-only`, `independent`), severity and pair of groups: the number of violations, e.g. `25  error  layering  scanners -> entry`. Where `allow-only` reaches no group, the target is `(ungrouped)` or the external package.
- `no-cycles` rule: the number of cycles.
- `no-ungrouped` rule: the number of elements.

Baselined violations ([[FR-039-accept-existing-violations-in-a-baseline]]) count apart from the others. The last line (errors, warnings, baselined, resolved, overlaps) and the exit codes stay as they are.

With `--format json` the report keeps the fields of [[FR-038-report-violations-as-versioned-json]] and `format: 1`, leaves out `violations` and adds `counts`, one entry per line above: `rule`, `view`, `severity`, `kind`, `from` and `to` (a group or a selector, absent for `no-cycles` and `no-ungrouped`), `count` and `baselined`. The MCP check tool ([[FR-047-serve-scan-query-and-check-over-mcp]]) takes `summary: true` and gives the CLI's answer. `--summary` with `--format sarif` exits 2 ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]): a SARIF report needs one result per violation ([[FR-049-report-violations-as-sarif]]).

## Acceptance criteria

- [ ] `check --rules test/fixture-architecture.json --summary` on the fixture prints exactly three lines before the last one: 1 `error` `domain-pure` `dom -> svc`, 1 `error` `layering` `dom -> svc` and 1 cycle for `no-pkg-cycles`, and exits 1.
- [ ] After `--update-baseline`, the same check with `--baseline` and `--summary` counts the three violations as baselined and exits 0.
- [ ] The same check with `--format json --summary` has `summary` as before, `counts` with the fields named above and no `violations`.
- [ ] The MCP check tool with `summary: true` returns the same answer as the CLI.
- [ ] `check --rules test/fixture-architecture.json --format sarif --summary` on the fixture exits 2.

## Hierarchy

- **Parent:** [[FR-035-run-the-check-from-the-command-line-and-in-ci]]
- **Children:** none.
