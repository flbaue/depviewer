---
id: RS-003
type: runtime-scenario
title: An agent checks its own change and explains a violation
status: accepted
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: []
tags: [runtime-scenario]
steps:
  - {from: "[[STK-003-ai-coding-agents]]", to: "[[BB-016-go-scanner-core]]", message: depviewer check --format json --baseline baseline.json .}
  - {from: "[[STK-003-ai-coding-agents]]", to: "[[BB-016-go-scanner-core]]", message: "depviewer query path <selector> <selector> --model deps.json"}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[BB-014-query-commands]]", message: find the dependency path in the model}
realizes: ["[[FR-045-query-dependents-dependencies-paths-and-cycles]]", "[[FR-038-report-violations-as-versioned-json]]", "[[FR-046-document-depviewer-for-ai-agents]]"]
decisions: []
state: current
superseded-by:
---

# An agent checks its own change and explains a violation

> follows [[arc42]] (section 6)

## Notes

The agent reads `fingerprint` and `baselined` to see which violations its change added, then asks for the path to explain it ([[GOAL-003-ai-agents-check-and-explain-their-own-changes]]).
