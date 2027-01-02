---
id: ISS-219
type: issue
title: The model contract does not say that the viewer refuses an unknown kind
status: resolved
created: 2026-12-31
updated: 2027-01-02
sources: []
related: ["[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The model contract does not say that the viewer refuses an unknown kind

**What's unresolved.** Since [PR 172](https://github.com/flbaue/depviewer/pull/172) the viewer refuses a whole model when one node has a kind it does not know. So a new kind has to raise `format`. Only an agent guide says so. Should the contract say it, and should `check` refuse such a model too?

**Affects.** [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[FR-160-write-the-model-in-one-versioned-format]], [[FR-020-open-a-model-in-the-viewer]].

**Context / evidence.** Read and tried on 2026-12-31 at commit `69bfdc5`.

- **The contract.** [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]] says that `format` "rises when an earlier reader would misread the model, not when an optional field joins". It gives a kind as `"k": "kind"`, lists no kinds, and does not say what a reader does with an unknown one. [[FR-160-write-the-model-in-one-versioned-format]] has the same rule and names a higher `format` as the only reason to refuse a model. `docs/usage.md`, section on the `.json` output, does too.
- **The code.** `checkFields()` refuses an unknown kind, and a count, line or lines of code that is no whole number ([`viewer/20-data.js`](https://github.com/flbaue/depviewer/blob/69bfdc50d7fc973ae815291f23ddbe29cd882b25/viewer/20-data.js#L51)). It closes [[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]].
- **The guide.** [`internal/AGENTS.md`](https://github.com/flbaue/depviewer/blob/69bfdc50d7fc973ae815291f23ddbe29cd882b25/internal/AGENTS.md) says "A new node kind raises `format`". The checklist for a new language in `extractors/AGENTS.md` does not mention it.
- **Two answers.** In a trial, a model with `format` 1 and one node of the kind `struct` passed `depviewer check --model` with exit code 0. *Open…* in the viewer refused it: "node 3 has the unknown kind "struct"".

No model depviewer writes today has such a kind. The rule matters when [[FR-054-analyse-c]], [[FR-055-analyse-python]] or [[FR-056-analyse-swift]] adds one: without a higher `format`, an older viewer refuses the file and does not advise a newer depviewer.

The delivered requirements are linked from this text only, because a back-link would set off a drift check.

**Options.**
1. List the node kinds in [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], say there that a new one raises `format` and that the viewer refuses an unknown one, and add the step to the checklist in `extractors/AGENTS.md`. `check` stays as it is. (Recommended: text only, and the reader of the contract finds the rule.) The page is `accepted`, so the edit sets it back to `review`.
2. Also let every command that reads a model refuse an unknown kind with exit code 2, so that both readers agree ([[GOAL-004-one-answer-in-every-interface]]). It changes behaviour, so it needs a capture first.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]] lists the kinds and the rule, and is in `review`. The checklist in `extractors/AGENTS.md` names the step. `check` stays as it is.
