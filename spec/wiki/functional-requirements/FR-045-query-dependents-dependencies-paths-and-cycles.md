---
id: FR-045
type: functional-requirement
title: "Query dependents, dependencies, paths and cycles"
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-014-query-commands]]"]
priority: Should
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Query dependents, dependencies, paths and cycles

## Rationale

An agent asks "may I depend on X from here?" and "why does A depend on B?".

## Requirement

`depviewer query <command>` answers from project directories or a saved model (`--model deps.json`), with the scan options `--cp`, `--no-tests` and `--title`:

- `dependents <selector>`: the elements that depend on the selected ones.
- `dependencies <selector>`: the elements the selected ones depend on, externals and `(unresolved)` included ([[DT-006-external]]).
- `path <a> <b>`: one shortest chain from any element `<a>` selects to any element `<b>` selects, at the finer of the two levels. The same input always gives the same chain.
- `cycles [--level package|file|type]`: one cycle per set of elements that depend on each other, as the `no-cycles` rule finds them ([[FR-032-report-cycles-as-violations]]). The level defaults to `package`.

Elements are named by selectors ([[FR-027-select-code-by-patterns]]). A selected package stands for its own files: `.**` takes in its subpackages. Results are elements at the selector's level (`module:` at module level, `package:` and `ext:` at package level, `path:` at file level, `type:` at type level), and `--level module|package|file|type` overrides it for `dependents`, `dependencies` and `path`. A coarser level only groups the results: dependencies still start or end in the selected elements, and the element that contains the selection is listed like any other. `path` searches the dependencies grouped at its level. When everything `<b>` selects lies in the element `<a>` is in, there is no path. At module and file level, an external stays at package level. Members appear only inside dependencies. Each element carries its [[DT-003-dependency|dependencies]] (from and to member, kind, file and line), and dependencies inside the selection are left out. A selector that selects nothing exits 2.

An element or dependency that comes only from test code is marked `test`. With `--model`, `--no-tests` drops the model's test elements.

The output is text. `--format json` prints a versioned document like the report of `check` ([[FR-038-report-violations-as-versioned-json]]): `format: 1`, `title`, `generated`, `analysis`, the `gaps` of the scan ([[FR-148-say-how-to-complete-a-scan]]) and the answer. An element has `key`, `q`, `path`, `kind`, `test` and its `dependencies`. A dependency has `from` and `to` (`q`, `path`), `kind`, `lines`, `count`, `exact` and `test`. A path is its hops in order, each with `from` and `to` (elements) and `dependencies`. A cycle has `members` and the `dependencies` that close it.

Exit codes: 0 when there is an answer, 1 when it is empty (no dependent, no dependency, no path, no cycle), 2 on an error, as for `check`.

**Changed since delivery.** [[FR-070-read-dependencies-from-compiled-classes]] added the scan option `--classes` and [[FR-105-run-the-projects-build-only-when-trusted]] added `--trust-project`, which [[FR-147-use-the-project-s-toolchain-on-every-scan]] removed. [[FR-116-exclude-folders-from-a-scan]] added `--exclude`, and [[FR-081-ask-whether-a-dependency-is-allowed]] added the command `allowed`.

## Acceptance criteria

- [x] `path package:com.example.domain package:com.example.service` on the fixture returns one hop, `com.example.domain` → `com.example.service`, whose dependencies include the `call` `Order.total()` → `PriceCalculator.gross(double)`.
- [x] `dependents package:com.example.domain` on the fixture lists exactly the packages `com.example.app`, `com.example.domain.event`, `com.example.infra`, `com.example.notify` and `com.example.service`.
- [x] `dependencies package:com.example.domain --no-tests` on the fixture lists exactly `com.example.service`, `java.lang` and `java.util`. Without `--no-tests`, it also lists `(unresolved)`, marked `test`.
- [x] `dependencies package:com.example.domain --no-tests --level file` on the fixture lists exactly `src/main/java/com/example/service/PriceCalculator.java`, `java.lang` and `java.util`.
- [x] `dependents ext:java.util.Collection` on the fixture lists exactly the package `com.example.service`, although `com.example.domain` and `com.example.infra` use other types of `java.util`.
- [x] `cycles --level package` on the fixture reports exactly one cycle, of `com.example.domain` and `com.example.service`.
- [x] `path package:com.example.service package:com.example.app` on the fixture exits 1.
- [x] Each command's `--format json` output has `format: 1`, `title`, `generated` and `analysis`, and its elements and dependencies have the fields named above.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
