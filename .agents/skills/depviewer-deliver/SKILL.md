---
name: depviewer-deliver
description: Prepare depviewer commits and PR evidence and handle review findings.
---

# Deliver

Review after rules 1 through 4 and the criterion check in sys42-implement step 5.
A pure inspect run, as rule 5 defines it, skips the review and says so in the PR.
Fix findings with tests for bugs or explain why declined. Renew human approval and
update the criterion table first when the approved outcome changes. Verify fixes,
commit and request incremental review of changes. If independent review is unavailable
disclose that in the PR. Never label self-review independent.

## Commits and pull requests

- One logical change per commit, imperative subject line, body explains *why*. A commit of a
  `sys42-*` skill run starts its subject with the operation, as the skill says
  (`Capture: …`, `Implement: FR-NNN …`, `Inspect: …`, `Resolve: …`, `Sync: …`).
- Disclose AI assistance with a trailer, e.g. `Co-Authored-By: <Model name> <noreply@…>` or
  `Assisted-by: <tool>` — see CONTRIBUTING.md.
- PR description: what changed, why, how it was verified (paste the `check.sh` result; say what you
  tried by hand in the browser and what you did not), and the fresh-session review: each finding
  and whether it was fixed or why not. For a requirement, it also holds what `sys42-implement`
  asks for (the approved plan and the criterion table).

Include risk, tested SHA, commands and results, skips, manual checks, baseline SHA and
comparison outcome when applicable, reviewed SHA and remaining limitations. Use the
compact report, never paste the full log. Include Implements: trailers as required.
