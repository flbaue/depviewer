---
id: ISS-111
type: issue
title: Some Go references get the wrong edge kind
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Some Go references get the wrong edge kind

**What's unresolved.** Which edge kinds do local structs, elided literals and pointers to types give?

**Affects.** [[BB-017-go-extractor]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5.

- A struct declared inside a function that embeds `a.Base` gives `extends` from the function. [[FR-112-derive-go-dependencies-from-the-type-checker]] allows `extends` only from a type. The code is in `extractors/go/edges.go:315-322`.
- `[]a.Wrap{{}, {}}` gives `uses` and no `new`. `a.List{{...}}` has no edge to the element type.
- `new(*a.Wrap)` gives `new` to `Wrap`, although it allocates only a pointer.

Only rules and queries that filter by `edgeKinds` see the difference.

**Options.**
1. Give `uses`, `new` and `uses` in these three cases. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
