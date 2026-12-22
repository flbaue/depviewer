---
id: CC-005
type: crosscutting-concept
title: "Spec first, then test-driven"
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-035-how-depviewer-was-built]]", "[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-006-contributing-guide]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-053-chat-ci-runs-what-a-change-can-affect]]"]
related: ["[[ISS-014-does-this-wiki-replace-docs-specs-and-docs-adr]]", "[[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]", "[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]", "[[ISS-024-small-contradictions-between-pages]]"]
tags: [crosscutting-concept]
category: development
applies-to: []
drivers: ["[[QR-006-internal-refactors-do-not-change-the-output]]", "[[QR-004-no-dependency-is-invented]]"]
decisions: []
state: current
superseded-by:
---

# Spec first, then test-driven

> follows [[arc42]] (section 8)

## Concept


Every feature and behaviour change runs in this order (AGENTS.md):

1. Write or update the requirement in this wiki (`spec/`): goal, constraints, behaviour as checkable statements, out of scope.
2. Turn the statements into checks: fixture code plus assertions in `test/checks/<fixture>.py`, viewer checks in `scripts/check.sh`. Watch them fail.
3. Implement until green, then run the whole `scripts/check.sh` (javac `-Xlint:all -Werror` for the jvm extractor, vet, unit tests and lint of the Go core, model checks, HTML checks, headless Chrome smoke test). It fails without Go ([[FR-075-replace-the-java-core-with-the-binary]]).
4. Rescan a larger project with the previous and the new version and compare the JSON, ignoring `generated` ([[QR-006-internal-refactors-do-not-change-the-output]]).
5. Set `delivery` and update the user docs in `docs/`. Only the human promotes a page's status.

For a feature or behaviour change, an outside contributor opens a GitHub issue first. The maintainer turns it into requirements, selects one and approves the plan in the issue, and the PR links that approval. An AI-assisted change gets a review in a fresh agent session before the PR, except a pure inspect run, as delivery rule 5 of the root `AGENTS.md` defines it.

Each language has a fixture with a deliberate cycle and some unresolvable or external references. CI runs every check with every toolchain on `main`, nothing skipped. On a pull request it runs the jobs the changed files can affect, and a change only to the wiki runs the wiki checks ([[SRC-053-chat-ci-runs-what-a-change-can-affect]]). A test that was wrong is fixed and the commit says so. A test is never weakened to make an implementation pass.

This wiki replaced `docs/specs/` and `docs/adr/` ([[ISS-014-does-this-wiki-replace-docs-specs-and-docs-adr]]). The viewer's interactive parts were first tried by hand, not by automated UI tests ([[SRC-035-how-depviewer-was-built]]). Now every delivered viewer requirement has a UI scenario ([[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]), written with Playwright Test, pinned in `test/ui/` with its own `package.json` and `package-lock.json`. They run in Chromium, which CI installs with Playwright. `check.sh` runs them when Node and Playwright Test in `test/ui/` are installed and says so when it skips them. CI never skips them in the full check. How things look is still tried by hand in light, dark and at phone width.
