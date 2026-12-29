---
id: ISS-213
type: issue
title: Check workflow executes pull request-controlled code
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Check workflow executes pull request-controlled code

**What's unresolved.** The `check.yml` workflow runs on `pull_request` events and executes
`scripts/check.sh`, `scripts/ci-changes.sh`, and other scripts from the PR branch. A malicious PR
could modify these scripts to exfiltrate the `GITHUB_TOKEN`, compromise the runner, or pivot to
other systems. The workflow uses `pull_request` (not `pull_request_target`) and sets
`permissions: contents: read`, which limits the blast radius. GitHub also does not expose secrets
to fork PRs. Is the residual risk acceptable, or should sensitive steps run only on `main`?

**Affects.** [[BB-016-go-scanner-core]], [[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In `.github/workflows/check.yml`:

```yaml
on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read
```

The workflow checks out the PR merge commit and runs:

```yaml
- run: |
    steps=$(scripts/check.sh --steps "$PART")
    scripts/check.sh $steps
```

`scripts/check.sh` sources additional scripts from `scripts/check/*.sh`, all from the PR branch.
A malicious PR could replace any of these with arbitrary code.

Mitigations in place:
- `pull_request` (not `pull_request_target`): the workflow runs in the context of the PR branch,
  not the base branch, so secrets are not exposed.
- `permissions: contents: read`: the token can only read repository contents.
- No `secrets:` are referenced in the workflow.

The residual risk is runner compromise (cryptomining, lateral movement within the GitHub
infrastructure) and token abuse (read-only, so limited).

**Options.**
1. Accept the risk; the mitigations are standard and the token is read-only. (Recommended for an
   open-source project where CI on PRs is expected.)
2. Require maintainer approval before running CI on fork PRs (GitHub setting).
3. Split the workflow: run untrusted steps (build, test) on PRs but keep sensitive steps
   (release, deploy) on `main` only. (Already the case: `release.yml` triggers only on tags.)

**Resolution.** Option 1, decided on 2026-12-29: accept the risk. The workflow uses pull_request (not pull_request_target), sets permissions: contents: read, and references no secrets. The token is read-only and GitHub does not expose secrets to fork PRs. This is the standard setup for open-source CI on PRs. Sensitive steps (release) already run only on main/tags.