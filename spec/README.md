# depviewer spec

The requirements and architecture of depviewer as a [systems42](https://systems42.org) wiki: one
spec in plain markdown, structured by req42 (requirements) and arc42 (architecture), that humans
review and AI agents read before they change code.

| Section | Folder |
|---|---|
| R1 Vision & Goals | `wiki/goals/` |
| R2 Functional Requirements | `wiki/functional-requirements/` (prose stereotype: features and requirements with acceptance criteria) |
| R3 Supporting Models | `wiki/diagrams/` |
| R5 Roadmap | `wiki/roadmap/`: one entry per release, which targets its requirements |
| A1 Solution Strategy | `wiki/solution-strategy/` |
| A2 Building Block View | `wiki/building-blocks/` |
| A3 Deployment View | `wiki/deployment-nodes/` |
| A4 Runtime View | `wiki/runtime-scenarios/` |
| A5 Crosscutting Concepts | `wiki/crosscutting-concepts/` |
| C1 Scope & Context | `wiki/context/`, `wiki/external-interfaces/` |
| C2 Quality Requirements | `wiki/quality-requirements/` |
| C3 Constraints | `wiki/constraints/` |
| C4 Stakeholders | `wiki/stakeholders/` |
| C5 Domain Terms | `wiki/domain-terms/` |
| C6 Decisions | `wiki/decisions/` |
| C7 Risks & Assumptions | `wiki/issues/` |

R4 (resources and teams) is project management and not captured. Roadmap entries target pages of
level `requirement`; a feature is planned through its requirements. Every requirement is on
exactly one release entry, except [FR-121](wiki/functional-requirements/FR-121-further-structure-metrics.md), which waits for the
maintainer, and each release holds one topic. The `shipped-` releases hold what is
delivered, grouped by topic. The `m` releases are planned, numbered in the order they are
planned to be built, and two with the same number ship together. Releases with the same number share one
new tag, pushed once all of them are delivered (`custom/conventions.md`). The `delivery` field, not the release, says whether a requirement is built.

- Start at `_system/index.md`, the catalog of every page. `_system/log.md` records how the wiki was
  filled until 2026-12-10 and is frozen since; commits and PRs are the trail now.
  `_system/retired-ids.md` lists the IDs of deleted pages.
- Every page was captured from the existing documentation on 2026-11-27 and is `draft` until the
  maintainer promotes it. Open questions are in `wiki/issues/`.
- `raw/sources/` records where each statement came from. Paths there are relative to this folder.
- Browse it with the systems42 dashboard: `./dashboard.sh up` (Docker) or `./dashboard.sh uv`.
  It reads the pinned version from `_system/wiki.yaml` and never writes to the wiki.
- Agents: `AGENTS.md` in this folder is the schema for working on the wiki, with the loops as the
  `sys42-*` skills in `.agents/skills/`. The project's own rules are in `custom/conventions.md`. The method files come from
  [systems42 meta](https://github.com/systems42-org/meta) @ bd92a6e (metamodel 0.7, dashboard 0.25.0).
