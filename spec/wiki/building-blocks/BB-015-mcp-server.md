---
id: BB-015
type: building-block
title: MCP server
status: review
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[ISS-072-the-mcp-server-answers-nothing-while-a-tool-runs]]", "[[ISS-201-mcp-tool-argument-type-assertion-could-panic]]", "[[ISS-208-mcp-option-values-may-start-with-dash]]", "[[ISS-211-mcp-tool-results-return-untrusted-names-prompt-injection]]", "[[ISS-225-building-blocks-miss-the-rescan-and-the-review-of-changes]]"]
tags: [building-block]
parent: "[[BB-016-go-scanner-core]]"
drivers: ["[[FR-047-serve-scan-query-and-check-over-mcp]]", "[[FR-163-read-compiled-classes-over-mcp]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]", "[[GOAL-004-one-answer-in-every-interface]]"]
decisions: []
uses: ["[[BB-016-go-scanner-core]]"]
location: internal/cli/mcp.go, internal/cli/mcptools.go
state: current
superseded-by:
---

# MCP server

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`depviewer mcp` exposes scan, check, the baseline, describe, the queries, the changes to the architecture file and `init` to agents over MCP on stdio. `mcp.go` reads one JSON-RPC message per line and answers `initialize`, `ping`, `tools/list` and `tools/call`. `mcptools.go` turns a tool's arguments into the command line of the same binary, which it runs as a child process without stdin, so the answers are the CLI's.

## Interfaces

- **Provides:** [[FR-047-serve-scan-query-and-check-over-mcp]], [[FR-163-read-compiled-classes-over-mcp]].
- **Needs:** its parent [[BB-016-go-scanner-core]], whose command line, [[BB-014-query-commands]] included, it runs.
