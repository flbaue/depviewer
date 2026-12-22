---
id: ISS-045
type: issue
title: Dart assigns a shared field type only to the first field
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-065-map-dart-declarations-to-model-elements]]", "[[FR-066-derive-dart-dependencies-from-the-analyzer]]", "[[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Dart assigns a shared field type only to the first field

**What's unresolved.** Should splitting a shared field declaration change which fields depend on its type?

**Affects.** [[FR-065-map-dart-declarations-to-model-elements]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]].

**Context / evidence.** [Reviewed extractors/dart/bin/extract.dart](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/dart/bin/extract.dart#L183-L190). Scan `class Value {} class Store { late Value first, second; }` with analyzer 14.5.0. Both fields have nodes. Only Store.first has a `uses` edge to Value. The extractor assigns the common declaration to the first field.

**Options.**
1. Apply shared type references to each field and keep initializers separate. Compare two separate declarations and check top-level variables too.
2. Record one reference on the enclosing element and document the resulting gap in member queries.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-066-derive-dart-dependencies-from-the-analyzer]] states it. `test/checks/dart.py` tests fields and top-level variables.
