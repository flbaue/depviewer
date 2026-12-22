---
id: ISS-035
type: issue
title: Should external packages have distinct identities by ecosystem?
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: ["[[SRC-068-chat-external-packages-by-ecosystem]]"]
related: ["[[DT-006-external]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]"]
tags: [issue]
severity: minor
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Should external packages have distinct identities by ecosystem?

**What's unresolved.** Can a rule restrict Node’s os package without also restricting Go’s os package?

**Affects.** [[DT-006-external]], [[FR-112-derive-go-dependencies-from-the-type-checker]], [[CON-006-persisted-view-keys-keep-their-meaning]].

**Context / evidence.** [Static review of spec/wiki/functional-requirements/FR-112-derive-go-dependencies-from-the-type-checker.md](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/spec/wiki/functional-requirements/FR-112-derive-go-dependencies-from-the-type-checker.md). [[FR-112-derive-go-dependencies-from-the-type-checker]] explicitly gives both packages one external identity. Scan a mixed project, select os and check the matches before and after reloading a saved view.

**Options.**
1. Add ecosystem-qualified keys and retain existing unqualified selectors as matches across ecosystems.
2. Keep shared keys and document how to scope rules by source module where possible.

**Recommendation.** Option 1. Keeping saved views readable was the reason for shared keys, and the maintainer decided on 2026-12-22 that saved views may break during the beta ([[CON-006-persisted-view-keys-keep-their-meaning]]). It changes keys and selectors, so it needs a capture run.

**Resolution.** The maintainer chose option 1 on 2026-12-22 ([[SRC-068-chat-external-packages-by-ecosystem]]). [[FR-146-tell-external-packages-of-different-ecosystems-apart]] specifies it. Selectors and keys without an ecosystem keep matching every ecosystem.
