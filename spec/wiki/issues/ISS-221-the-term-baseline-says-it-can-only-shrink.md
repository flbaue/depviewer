---
id: ISS-221
type: issue
title: The term Baseline says it can only shrink
status: resolved
created: 2027-01-01
updated: 2027-01-02
sources: []
related: ["[[DT-017-baseline]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The term Baseline says it can only shrink

**What's unresolved.** [[DT-017-baseline]] says that "the baseline can only shrink (ratchet)". A baseline can also grow. Should the term say who decides that it grows?

**Affects.** [[DT-017-baseline]], [[FR-039-accept-existing-violations-in-a-baseline]], [[FR-154-accept-violations-in-edit-mode]], `docs/usage.md`.

**Context / evidence.** Read and tried on 2027-01-01 at commit `7d0b898`.

- **The term.** "Entries that no longer occur are reported as resolved, so the baseline can only shrink (ratchet)." [`docs/usage.md`](https://github.com/flbaue/depviewer/blob/7d0b898/docs/usage.md), section Baseline, says "so the baseline only shrinks".
- **The requirements.** [[FR-039-accept-existing-violations-in-a-baseline]] lets `--update-baseline` write "all current violations". [[FR-154-accept-violations-in-edit-mode]], delivered on 2026-12-31, shows how many violations *Accept current violations* "would newly accept".
- **Trial.** A baseline of `test/fixture` with `test/fixture-architecture.json` was cut from 3 entries to 1. `check --update-baseline --allow-incomplete` wrote 3 again and exited 0.
- [[SOL-004-architecture-as-code-with-a-ratchet]] says only that the baseline "can shrink", which is right.

The delivered requirements are linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Say in the term and in `docs/usage.md` that `check` never adds an entry by itself, and that a new baseline drops what is gone and accepts what is new, so its Git diff needs a review. (Recommended: text only, and it warns a team that a baseline can hide new violations.)
2. Keep the promise and let `--update-baseline` and edit mode refuse new entries without a further confirmation. This changes delivered behaviour and needs a capture.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[DT-017-baseline]] and `docs/usage.md` say that `check` never adds an entry by itself, and that a new baseline also accepts what is new.
