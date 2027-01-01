---
id: FR-047
type: functional-requirement
title: "Serve scan, query and check over MCP"
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-048-chat-the-cli-help-and-misuse-for-agents]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-081-ask-whether-a-dependency-is-allowed]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 5
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:24:42+00:00"
---

# Serve scan, query and check over MCP

## Rationale

Agents that speak MCP should not need to build command lines.

## Requirement

An MCP server exposes scan, query and check with the same results as the CLI. `depviewer mcp` serves MCP over stdio, one JSON-RPC message per line, with the tools `scan`, `check`, `update_baseline`, `describe`, `query_dependents`, `query_dependencies`, `query_path`, `query_cycles`, `is_allowed` ([[FR-081-ask-whether-a-dependency-is-allowed]]), `changes` ([[FR-158-review-changes-to-the-architecture-one-by-one]]) and `init` ([[FR-159-let-agents-edit-the-architecture-as-developers-do]]). Each tool runs the matching command line of the binary and returns what it prints. A run that fails, with exit 2 or for `scan` 1, is a tool error with its message. A `check` whose scan skipped code exits 2 too, but its report is the answer, with the gaps. `update_baseline` is an error then, unless `allowIncomplete` is set ([[FR-145-report-the-gaps-of-a-scan-in-check]]).

## Acceptance criteria

- [x] The MCP check of the fixture returns the same violations as `check --format json`.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
