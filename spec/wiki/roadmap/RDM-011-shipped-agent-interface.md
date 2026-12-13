---
id: RDM-011
type: roadmap-entry
title: "shipped: agent interface"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "shipped-agent-interface"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-045-query-dependents-dependencies-paths-and-cycles]]"}, {"to": "[[FR-046-document-depviewer-for-ai-agents]]"}, {"to": "[[FR-047-serve-scan-query-and-check-over-mcp]]"}, {"to": "[[FR-077-explain-each-command-in-its-help]]"}, {"to": "[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]"}, {"to": "[[FR-081-ask-whether-a-dependency-is-allowed]]"}, {"to": "[[FR-082-describe-the-architecture-in-a-few-lines]]"}, {"to": "[[FR-083-document-agent-hooks-and-a-skill]]"}]
uses: []
---

# shipped: agent interface

**Deliverable.** AI agents query dependents, dependencies, paths and cycles, ask whether a dependency is allowed before they write it, see which dependencies of a change grew a cycle and get the architecture in a few lines. depviewer documents itself for agents, explains each command in its help, gives hooks and a skill to copy and serves scan, query and check over MCP.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
