---
id: FR-047
type: functional-requirement
title: "Serve scan, query and check over MCP"
status: review
created: 2026-11-27
updated: 2026-12-07
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-048-chat-the-cli-help-and-misuse-for-agents]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-081-ask-whether-a-dependency-is-allowed]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-015-mcp-server]]"]
priority: Could
release: delivered
lane: backbone
order: 5
goal: []
delivery: implemented
delivery-checked: "2026-12-07T12:34:08Z"
---

# Serve scan, query and check over MCP

## Rationale

Agents that speak MCP should not need to build command lines.

## Requirement

An MCP server exposes scan, query and check with the same results as the CLI. `depviewer mcp` serves MCP over stdio, one JSON-RPC message per line, with the tools `scan`, `check`, `update_baseline`, `describe`, `query_dependents`, `query_dependencies`, `query_path`, `query_cycles` and `is_allowed` ([[FR-081-ask-whether-a-dependency-is-allowed]]). Each tool runs the matching command line of the binary and returns what it prints. A run that fails, with exit 2 or for `scan` 1, is a tool error with its message.

## Acceptance criteria

- [ ] The MCP check of the fixture returns the same violations as `check --format json`.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
