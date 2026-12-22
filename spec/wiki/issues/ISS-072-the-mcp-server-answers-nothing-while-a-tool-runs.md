---
id: ISS-072
type: issue
title: The MCP server answers nothing while a tool runs
status: open
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[BB-015-mcp-server]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The MCP server answers nothing while a tool runs

**What's unresolved.** The MCP server handles one message after the other. Should it answer a ping and stop a tool while a scan runs?

**Affects.** [[BB-015-mcp-server]], [[FR-047-serve-scan-query-and-check-over-mcp]].

**Context / evidence.**
- `runMCP` reads the next line only after it has answered the last one (`internal/cli/mcp.go:67`), and a tool waits for its child process.
- Tested on 2026-12-22 at commit `787e015`: a `scan` call, its cancellation and a `ping`, sent at once. The scan ran to its end after 1.5 s and its result was sent. The answer to the ping came after it.
- On a large project a scan takes far longer. A client that sends pings can take the server for dead, and a scan the agent no longer needs keeps running.
- [[FR-047-serve-scan-query-and-check-over-mcp]] does not mention pings, cancellation or parallel calls.

**Options.**
1. Run each tool call on its own, answer pings at once and end the child process on `notifications/cancelled`. Run one scan at a time. (Recommended: small, because each tool is a child process already.)
2. Answer pings only. Cancelled scans still run to their end.
3. Keep it, and say in `docs/agents.md` that calls run one after the other.

**Resolution.** Open.
