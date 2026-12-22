---
name: depviewer-review
description: Independently review an initial or incremental depviewer change before a PR.
---

# Review a committed change

Use a fresh session without inherited conversation. Give it the repository, risk and
requirement IDs, never implementation reasoning or the evidence table. For follow-ups
also pass the last reviewed SHA and findings. Read the root guide. Record git rev-parse HEAD.
Choose scope before opening any diff.

- Initial review runs git fetch origin main and uses origin/main...HEAD.
- Follow-up requires the previous SHA to be an ancestor of HEAD. Use only <sha>..HEAD.
  If missing or invalid request a fresh initial review. Verify each fix and check nearby
  regressions. Expand only for newly affected invariants and explain why.

Read git diff --stat for the chosen range, then its patch by area, applicable guides,
criteria and enough surrounding code to verify it. Light reviews check accuracy, links
and unintended changes. Standard reviews also trace affected behaviour and tests.
Deep reviews use high reasoning effort and probe compatibility, contracts and trust
boundaries. Use a lower-cost independent model for routine work where supported.

Report reviewed SHA, scope, risk, coverage and limitations. For each actionable finding
give severity, path and line, trigger, wrong result and evidence. Check correctness,
invariants, exit codes, data changes, unmet criteria, weak tests and stale docs.
Skip style and resolved findings. State when none remain. Do not edit files.
