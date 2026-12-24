---
id: ISS-102
type: issue
title: Reading an embedded Go field gives no edge
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-017-go-extractor]]"]
tags: [issue]
severity: major
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Reading an embedded Go field gives no edge

**What's unresolved.** Is reading an embedded field an access?

**Affects.** [[BB-017-go-extractor]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with Go 1.27.5, the main case twice. Package `svc` declares `type Store struct { *db.Conn; Name string }`. In package `ui`, `return s.Conn` gives no edge to `db` or to the field, while `return s.Name` gives an `access` edge. A rule `forbid ui -> db` passes. A key in a literal, `a.Wrap{Base: x}`, gives none either.

[[FR-111-map-go-declarations-to-model-elements]] says that an embedded field's only edge is the `extends` edge. [[FR-112-derive-go-dependencies-from-the-type-checker]] says that reading a field is an `access`. The code is in `extractors/go/edges.go:226-228`, and `extractors/go/model.go:124-128` gives embedded fields no key.

**Options.**
1. Give an `access` edge to the embedded field, and say in [[FR-111-map-go-declarations-to-model-elements]] that its sentence is about the declaration. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
