---
id: ISS-026
type: issue
title: Entity domain terms lack their blocks, and four concepts have no page
status: resolved
created: 2026-12-11
updated: 2026-12-22
sources: []
related: ["[[DT-001-model]]", "[[DT-002-element]]", "[[DT-003-dependency]]", "[[DT-009-view]]", "[[DT-010-group]]", "[[DT-015-rule]]", "[[DT-016-violation]]", "[[DT-014-architecture-file]]", "[[DT-017-baseline]]", "[[FR-115-summarise-the-violations-by-rule]]", "[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]", "[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]", "[[DT-029-package]]", "[[DT-030-overlap]]", "[[DT-031-source-root]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Entity domain terms lack their blocks, and four concepts have no page

**What's unresolved.** The terms with `stereotype: entity` lack the blocks that their template requires. Four concepts that the requirements use as defined terms have no page, and some terms do not link the requirement that owns their file format.

**Affects.**
1. [[DT-001-model]], [[DT-002-element]], [[DT-003-dependency]], [[DT-009-view]], [[DT-010-group]], [[DT-015-rule]] and [[DT-016-violation]] have `stereotype: entity` and `attributes: []`. They lack the blocks **Identity**, **Attributes** and **Invariants / rules** of `_system/templates/en/template.domain-term.entity.md`.
2. Four concepts have no page:
   - **package**: the `P:` key, folder and dotted packages, package cycles. It is used on most requirement pages.
   - **overlap**: [[FR-025-declare-the-architecture-in-a-file]], [[FR-028-decide-each-elements-group-by-precedence]], [[FR-038-report-violations-as-versioned-json]] (`summary.overlaps`) and [[FR-115-summarise-the-violations-by-rule]].
   - **source root** and **plain source root**: [[FR-002-find-modules-by-their-build-markers]], [[FR-060-map-kotlin-declarations-to-model-elements]], [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]] and [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]. Their rules decide module names, and with them persisted keys.
   - **test source**: [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-019-show-or-hide-tests-externals-and-parent-dependencies]], [[FR-034-exempt-test-sources-by-default]] and [[FR-045-query-dependents-dependencies-paths-and-cycles]].
3. Links that the relationship inspection proposes:
   - [[DT-014-architecture-file]] to [[FR-026-read-the-architecture-file]]
   - [[DT-017-baseline]] to [[FR-039-accept-existing-violations-in-a-baseline]]
   - [[DT-009-view]] to [[FR-024-share-views-as-a-file]]

   Many pages also name defined terms without linking them, for example "architecture file" on 36 pages, "extractor" on 62 and "toolchain" on 38.

**Context / evidence.** Found by the inspect of 2026-12-11. The rule [[rule.structure-needs-stereotype]] holds: the terms without a stereotype have no attributes, relationships or parent. A `related:` pair with a delivered requirement would change that requirement's frontmatter and set off a drift check. A link in the term's body does not.

**Options.**
1. Add the entity blocks, capture package, overlap and source root as terms, and link the three requirements from the terms' bodies — recommended. Link term mentions only where a page depends on the term's definition.
2. Drop `stereotype: entity` where a term needs no identity or attributes, and capture only package and source root.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. The seven entity terms have their blocks. [[DT-029-package]], [[DT-030-overlap]] and [[DT-031-source-root]] are new, the last one also for the plain source root. [[DT-014-architecture-file]], [[DT-017-baseline]] and [[DT-009-view]] link the requirement of their format in their text. Test source gets no page: [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]] and the requirements of each language say what counts as one.
