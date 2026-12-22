---
id: ISS-037
type: issue
title: Go methods in separate files can escape type cycle checks
status: resolved
created: 2026-12-21
updated: 2026-12-22
sources: []
related: ["[[FR-111-map-go-declarations-to-model-elements]]", "[[FR-032-report-cycles-as-violations]]"]
tags: [issue]
severity: major
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Go methods in separate files can escape type cycle checks

**What's unresolved.** Can a method keep its receiver as its semantic owner when another file declares it?

**Affects.** [[FR-111-map-go-declarations-to-model-elements]], [[FR-032-report-cycles-as-violations]].

**Context / evidence.** [Static review of extractors/go/model.go](https://github.com/flbaue/depviewer/blob/f17ecfdc7ce6299e9a49b64ad3ccc21351063fcd/extractors/go/model.go#L175-L182). A method in a different file has the file as its parent. In internal/arch/rules.go, unit walks parents to find a type. Move mutually calling A.Run and B.Run away from their receiver declarations and compare type cycles and file locations.

**Options.**
1. Record the receiver separately so the cycle survives the move and each reference keeps its file.
2. Keep tree ownership alone and document which type checks omit methods.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. The core finds the type by the method's qualified name, so the model and the extractor contract stay as they are. [[FR-111-map-go-declarations-to-model-elements]] states it, and `TestTypeUnitOfGoMethod` tests it.
