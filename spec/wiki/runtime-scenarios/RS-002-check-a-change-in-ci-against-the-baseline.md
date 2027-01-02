---
id: RS-002
type: runtime-scenario
title: Check a change in CI against the baseline
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-184-two-pages-do-not-mention-the-gaps-of-a-scan]]"]
tags: [runtime-scenario]
steps:
  - {from: "[[EIF-005-ci-pipeline]]", to: "[[BB-016-go-scanner-core]]", message: depviewer check --rules architecture.json --baseline baseline.json .}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[EIF-001-scanned-code-base]]", message: "scan as in RS-001, or read --model, then read the architecture file and baseline, resolve selectors, evaluate rules"}
  - {from: "[[BB-016-go-scanner-core]]", to: "[[EIF-005-ci-pipeline]]", message: "violations as text or JSON, exit code 0, 1 or 2"}
realizes: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]", "[[FR-039-accept-existing-violations-in-a-baseline]]"]
decisions: []
state: current
superseded-by:
---

# Check a change in CI against the baseline

> follows [[arc42]] (section 6)

## Notes

Baselined violations are reported but never fail. Entries no longer found are reported as resolved. An invalid file or model gives exit code 2 before any rule runs. When the scan skipped code, `check` writes the full report and then also exits 2, unless `--allow-incomplete` is given ([[FR-145-report-the-gaps-of-a-scan-in-check]]).
