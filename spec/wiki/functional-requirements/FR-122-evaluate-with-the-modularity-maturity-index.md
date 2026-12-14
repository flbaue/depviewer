---
id: FR-122
type: functional-requirement
title: Evaluate with the Modularity Maturity Index
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]", "[[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]", "[[SRC-062-blog-the-modularity-maturity-index-kmaxat]]", "[[SRC-063-research-doc-modularity-maturity-index-how-it-works-in-pract]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 5
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the Modularity Maturity Index

## Rationale

Carola Lilienthal's Modularity Maturity Index (MMI) rates from 0 to 10 how well a code base keeps its building blocks apart. From 8 to 10 its technical debt is low, from 4 to 8 it needs refactoring, and below 4 refactoring must be weighed against replacing it. It combines measured values with a reviewer's judgment, under the principles modularity, hierarchy and pattern consistency ([[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]). depviewer can measure most of its criteria from the scan ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]], [[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]).

## Requirement

`depviewer evaluate mmi [--reviewer <file>]` ([[FR-123-evaluate-the-architecture-with-an-evaluation-model]]) gives one block for the architecture file: each criterion with its value and its score from 0 to 10, each sub-category and category with its score, and the MMI with its range ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]).

**Roles.** A view of the architecture file may say `"role": "domain"` (its groups are domain modules), `"role": "layers"` (technical layers) or `"role": "patterns"` (pattern groups such as repositories or services). Two views with the same role exit 2. A group of the `domain` view may list in `"interface"` the selectors of the elements other groups may use.

**Terms.**
- *A group's lines* are the lines (`loc`) of the project's files whose top-level elements are all in that innermost group. A file whose top-level elements are in different groups counts for none.
- *Assigned code* of a view is the lines of all its innermost groups divided by the lines of all the project's files.
- *Size ratio* of a view is the lines of its largest innermost group divided by those of its smallest, divided by the number of its innermost groups with lines.
- *Type pairs* are the pairs of a type of the project and another type, of the project or external, with a dependency from the one to the other, each pair counted once. A member belongs to its innermost type, and code outside any type to its file, which then stands in for a type. A pair where one element contains the other, such as a nested type and the type around it, does not count.
- *Violation share* of a view is the type pairs with a dependency that `check` reports as a violation of a rule of that view, divided by all type pairs. `no-cycles`, `no-growth` and `no-ungrouped` do not count.

**Criteria**, in the sub-categories of the MMI with their weights in the total ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]):

- **1 Modularity (45%)**
  - **1.1 Domain and technical modularity (25%):** 1.1.1 assigned code of the `domain` view, 1.1.2 of the `layers` view, 1.1.3 size ratio of the `domain` view, 1.1.4 of the `layers` view, 1.1.5 clear responsibilities (reviewer), 1.1.6 mapping of the architecture onto the code (reviewer).
  - **1.2 Interfaces (10%):** 1.2.1 the type pairs from one group of the `domain` view into another that has an `interface`, where the target is not in that interface, divided by all type pairs into such groups. 1.2.2 interfaces mapped to the architecture (reviewer).
  - **1.3 Proportions (10%):** 1.3.1 the share of lines in types of 300 lines or more, 1.3.2 in methods of 50 lines or more, 1.3.3 the share of types in packages with 30 types or more, 1.3.4 the share of methods with a cyclomatic complexity of 10 or more.
- **2 Hierarchy (30%)**
  - **2.1 Layering (15%):** 2.1.1 violation share of the `layers` view, 2.1.2 of the `domain` view.
  - **2.2 Cycles (15%):** 2.2.1 the share of the project's types in a cycle of types, 2.2.2 the share of the packages that hold files in a cycle of packages, 2.2.3 the largest cycle of types, 2.2.4 the largest cycle of packages, cycles found as `no-cycles` finds them.
- **3 Pattern consistency (25%):** 3.1 assigned code of the `patterns` view, 3.2 violation share of the `patterns` view, 3.3 patterns mapped explicitly (reviewer), 3.4 domain and technical code kept apart (reviewer).

**Scores.** A measured value gets the highest score whose threshold it passes, and 0 when it passes none ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]):

| Criterion | Score 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
|---|---|---|---|---|---|---|---|---|---|---|
| 1.1.1 domain-assigned code (%) | >54 | >58 | >62 | >66 | >70 | >74 | >78 | >82 | >86 | >90 |
| 1.1.2 layer-assigned code (%) | >75 | >77.5 | >80 | >82.5 | >85 | >87.5 | >90 | >92.5 | >95 | >97.5 |
| 1.1.3 domain size ratio | <7.5 | <5 | <3.5 | <2.5 | <2 | <1.5 | <1.1 | <0.85 | <0.65 | <0.5 |
| 1.1.4 layer size ratio | <16.5 | <11 | <7.5 | <5 | <3.5 | <2.5 | <2 | <1.5 | <1.1 | <0.85 |
| 1.2.1 interface violations (%) | <6.5 | <4 | <2.5 | <1.5 | <1 | <0.65 | <0.4 | <0.25 | <0.15 | <0.1 |
| 1.3.1, 1.3.2, 1.3.3 (%) | <23 | <18 | <13.5 | <10.5 | <8 | <6 | <4.75 | <3.5 | <2.75 | <2 |
| 1.3.4 complex methods (%) | <3.6 | <2.6 | <1.9 | <1.4 | <1 | <0.75 | <0.5 | <0.4 | <0.3 | <0.2 |
| 2.1.1 layer violations (%) | <6.5 | <4 | <2.5 | <1.5 | <1 | <0.65 | <0.4 | <0.25 | <0.15 | <0.1 |
| 2.1.2 domain violations (%) | <14 | <9.6 | <6.5 | <4.5 | <3.2 | <2.25 | <1.5 | <1.1 | <0.75 | <0.5 |
| 2.2.1 types in cycles (%) | <25 | <22.5 | <20 | <17.5 | <15 | <12.5 | <10 | <7.5 | <5 | <2.5 |
| 2.2.2 packages in cycles (%) | <50 | <45 | <40 | <35 | <30 | <25 | <20 | <15 | <10 | <5 |
| 2.2.3 largest type cycle | <106 | <82 | <62 | <48 | <37 | <29 | <22 | <17 | <13 | <10 |
| 2.2.4 largest package cycle | <37 | <30 | <24 | <19 | <15 | <12 | <10 | <8 | <6 | <5 |
| 3.1 pattern-assigned code (%) | >54.5 | >59 | >63.5 | >68 | >72.5 | >77 | >81.5 | >86 | >90.5 | >95 |
| 3.2 pattern violations (%) | <7.5 | <5 | <3.5 | <2.5 | <2 | <1.5 | <1.1 | <0.85 | <0.65 | <0.5 |

A reviewer criterion takes 0, 5 or 10 from the `--reviewer` file, such as `{"1.1.5": 10}`, and 5 when the file does not name it, which the report marks as a default. Another value or an unknown criterion exits 2. A measured criterion without a value, because no view has its role, no group has an `interface` or the model lacks the lines or complexity of [[FR-130-record-the-lines-and-the-complexity-of-types-and-members]], has no score, is left out of its sub-category's average, and the report names it. A sub-category's score is the average of its criteria's scores. The MMI is the sum of the sub-categories' scores times their weights, and a category's score that sum over its own sub-categories divided by its weight.

> [!assumption] The criteria, thresholds and weights come from the mmi-analyzer skill, which says it follows Carola Lilienthal's table ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]). Her book confirms the scale, the ranges and the three principles ([[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]), and a summary of her GSAS 2022 talk the category weights and the split of hierarchy ([[SRC-063-research-doc-modularity-maturity-index-how-it-works-in-pract]]). The split of modularity and all thresholds rest on the skill alone. Chapter 11 of the 4th edition (2024) holds the full calculation, and the maintainer will check the table against it before this is built. One summary describes 2.2 as the share of code in cycles, while this page keeps the skill's types and packages, for which its thresholds were set. The definitions of the terms above, 3.2 as the violation share of the `patterns` view and the 300, 50, 30 and 10 of 1.3, the latter taken from the skill, are the agent's proposals.

## Acceptance criteria

The fixture's architecture file with `"role": "layers"` added to the view `layers`:

- [ ] `evaluate mmi` gives 1.1.2 as 138 of 204 lines (67.65%, score 0): the 66 lines of `com.example.notify` are in no group. It gives 1.1.4 as 56 (`dom`) / 17 (`infra`) / 4 groups = 0.82 (score 10).
- [ ] It gives 1.3.3 as 0% (score 10), 2.1.1 as 1 of 46 type pairs (2.17%, score 3), because `Order` → `PriceCalculator` breaks `layering` and `domain-pure` and counts once, 2.2.1 as 0% (score 10), 2.2.2 as 2 of 6 packages (33.33%, score 4), 2.2.3 as 0 (score 10) and 2.2.4 as 2 (score 10).
- [ ] It names 1.1.1, 1.1.3, 1.2.1, 1.3.1, 1.3.2, 1.3.4, 2.1.2, 3.1 and 3.2 as without a value, and the five reviewer criteria as default 5.
- [ ] It gives the sub-categories 5, 5, 10, 3, 8.5 and 5, the categories modularity 6.11, hierarchy 5.75 and pattern consistency 5, and the MMI 5.73 in the range from 4 to 8.
- [ ] With `--reviewer` a file holding `{"1.1.5": 10}`, sub-category 1.1 is 6.25 and the MMI 6.04. A file holding `{"1.1.5": 7}` exits 2.
- [ ] With `--tests`, 1.1.2 is 152 of 232 lines and 2.1.1 is 1 of 54 type pairs.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `--before <model of the unchanged fixture>` shows 2.1.1 go from 1 of 46 to 2 of 47 (score 3 to 1), 2.2.2 from 2 to 3 of 6 packages (score 4 to 0), 2.2.4 from 2 to 3, and the MMI from 5.73 to 5.28.
- [ ] A second view with `"role": "layers"` exits 2.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
