---
id: ISS-183
type: issue
title: The text answers of query do not say that code was skipped
status: open
created: 2026-12-25
updated: 2026-12-25
sources: []
related: ["[[BB-014-query-commands]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The text answers of query do not say that code was skipped

**What's unresolved.** Should the text answer of `query` say that its model lacks code?

**Affects.** [[FR-045-query-dependents-dependencies-paths-and-cycles]], [[FR-148-say-how-to-complete-a-scan]], [[FR-081-ask-whether-a-dependency-is-allowed]], [[BB-014-query-commands]].

**Context / evidence.** Tested on 2026-12-25 at commit `053c293`. A project has a Go and a Dart module, and no Dart SDK is installed. The scan skips the Dart module and writes the model. Then:

- `query cycles --model p.json` prints only "no cycles at package level" and exits 1. Neither stdout nor stderr says that a module was skipped.
- `query cycles --model p.json --format json` has the module in `gaps`, with its cause.

[[FR-148-say-how-to-complete-a-scan]] asks for the gaps in the JSON reports only, so the code does what it says. Its rationale also fits the text: an agent can take an empty answer for proof. The loop in `docs/agents.md` runs `query` as text on a saved model, and the same page says that "the answers of `query` have the same `gaps`". When `query` scans by itself, the scan prints the causes.

**Options.**
1. Print one note on stderr when the model has skipped modules or errors, naming them. (Recommended: the text on stdout and the exit codes stay as they are.)
2. Print the gaps in the text answer, as `check` does. Scripts that read the text then see new lines.
3. Leave it, and say in `docs/agents.md` that only the JSON answers have `gaps`.

**Resolution.** Open.
