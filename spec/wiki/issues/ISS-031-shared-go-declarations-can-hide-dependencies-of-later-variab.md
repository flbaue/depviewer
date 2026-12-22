---
id: ISS-031
type: issue
title: Shared Go declarations can hide dependencies of later variables
status: open
created: 2026-12-21
updated: 2026-12-21
sources: []
related: ["[[FR-111-map-go-declarations-to-model-elements]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]", "[[ISS-045-dart-assigns-a-shared-field-type-only-to-the-first-field]]"]
tags: [issue]
severity: minor
kind: ambiguity
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Shared Go declarations can hide dependencies of later variables

**What's unresolved.** Which variables own a shared type or initializer?

**Affects.** [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** [Static review of extractors/go/edges.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/extractors/go/edges.go#L98-L110). In `var a, b *storage.Repository`, only a gets the span covering the type. Compare separate declarations. Also check `var conn, err = database.Connect()`, where one call produces both values.

**Options.**
1. Give each variable its type dependency and represent a shared call once at declaration level.
2. Keep the first variable as representative and document the limits of member queries.

**Resolution.** Open.
