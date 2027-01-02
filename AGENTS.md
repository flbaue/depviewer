# Working on depviewer

## Mandatory workflow routes

Match the task to its row before any edit and follow the linked file step by
step. A session that cannot invoke skills by name reads the linked SKILL.md
directly all the same. The last two rows apply to every change.

| Trigger | Follow |
|---|---|
| The task names an ISS-NNN or asks to decide or work through open Issues | [sys42-resolve](spec/.agents/skills/sys42-resolve/SKILL.md) |
| A new idea or changed behaviour | [sys42-capture](spec/.agents/skills/sys42-capture/SKILL.md), then wait for selection |
| A selected requirement | [sys42-implement](spec/.agents/skills/sys42-implement/SKILL.md) |
| A bug or behaviour fix once selected | The failing test first (rule 1 under [Delivery rules](#delivery-rules)), then the fix |
| Before saying done | [depviewer-verify](.agents/skills/depviewer-verify/SKILL.md) |
| Before the PR | A fresh [depviewer-review](.agents/skills/depviewer-review/SKILL.md) |

Small fixes that restore specified behaviour and maintenance without
user-visible changes skip capture and implement, never verify and review.

Read this guide before editing. CLAUDE.md imports it. Read the affected area's AGENTS.md
unless already loaded. Use the same guide for the root files assigned below.

depviewer scans source dependencies and draws arcs beside a collapsible tree. It also
checks rules and exposes queries. Keep the binary self-contained and the Go core on
the standard library. Building needs Go and a JDK 17+ for Java and Kotlin, and downloads three Kotlin compilers once.

| Changes | Guide |
|---|---|
| Requirements, architecture and backlog | [spec](spec/AGENTS.md) |
| Go core, go.mod, cmd, schema, embedded assets and root Go files | [internal](internal/AGENTS.md) |
| Language extractors | [extractors](extractors/AGENTS.md), also [JVM](extractors/jvm/AGENTS.md) for Java and Kotlin |
| HTML template and interactions | [viewer](viewer/AGENTS.md) |
| Builds, CI, action.yml, lint and releases | [scripts](scripts/AGENTS.md) |
| Fixtures, model assertions and UI scenarios | [test](test/AGENTS.md) |
| Agent settings and shared skills | This guide and [evaluation](docs/agent-workflow.md) |

## Choose the workflow

Start from the relevant spec. Its [writing style](spec/_system/writing-style.md) covers
all text, including comments, UI and PRs. For wiki work read spec/AGENTS.md and
[local overrides](spec/custom/conventions.md). Run systems42 skills from spec/.
Keep shared skills in .agents/skills with Claude links. After a systems42 sync reapply
the local fixes in the overrides. Use direct lookups for known paths. Delegate broad
search only when a short answer saves context. Run commands directly and delegate
complex diagnosis only when needed.

Vibe Code trusts this folder to load [.vibe/config.toml](.vibe/config.toml), the
subagents in [.vibe/agents](.vibe/agents) (reviewer, check-runner, code-search, the
equivalents of [.claude/agents](.claude/agents)) and their prompts in
[.vibe/prompts](.vibe/prompts). Skills need no extra config: Vibe discovers
[.agents/skills](.agents/skills) on its own.

Every change, including wiki edits, goes on a feature branch in a PR the maintainer
merges. A harness-required branch name is fine. For feature or behaviour changes, outside
contributors open an issue first and link the maintainer's plan approval there in the PR
(see [CONTRIBUTING.md](CONTRIBUTING.md)).

- New or changed behaviour requires sys42-capture and its opening round. The human
  owns spec/raw. Wait for selection and merge to main before implementing.
- For a selected requirement run sys42-implement, including readiness, human plan
  approval, criterion evidence and delivery tracking. If an open PR edits the selected
  page ask which version to build. Wait for unmerged capture work.
- Small fixes restoring specified behaviour and maintenance without user-visible
  changes skip both skills. Wiki-only work follows its own skill, verification and review.

## Delivery rules

1. For behaviour and bugs turn each criterion or reproduction into a failing test first.
   Check why it failed. Never weaken a test. Mention corrected tests in the commit.
2. Implement until green. Follow [verification](.agents/skills/depviewer-verify/SKILL.md)
   for every change. Report skipped checks and limitations.
3. For product behaviour and scanner changes follow
   [regression comparison](.agents/skills/depviewer-regression/SKILL.md).
4. Update affected user docs, area guides, wiki and child requirements. Delivered
   requirements stay on the roadmap. Record delivery separately.
5. Commit everything, then get a fresh independent [review](.agents/skills/depviewer-review/SKILL.md)
   for every AI-assisted change before the PR. Only a pure inspect run skips it: its commit only
   raises or updates Issues, with their index lines and back-links, and marks delivery drift.
   Say so in the PR. Follow [delivery](.agents/skills/depviewer-deliver/SKILL.md)
   for commits, fixes and PR evidence. Never merge the PR yourself.

## Invariants that are easy to break

Each area's `AGENTS.md` lists its own. The ones a change anywhere can break:

- **Persisted view keys** (`R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`,
  `XP:<package>`, `XT:<qualified type>`, `T:<module>:<qualified name>`) and the exported view format: during the beta a better
  design may break saved views without a migration, but never silently. Say so in the PR and in the
  release notes ([CON-006](spec/wiki/constraints/CON-006-persisted-view-keys-keep-their-meaning.md)). Architecture
  files and baselines are not covered by this.
- **The model** the core writes and the viewer reads: parents come before children, and edges go
  from the innermost declaring element ([internal/AGENTS.md](internal/AGENTS.md)).
- **Names from scanned code are untrusted**: everything inserted with `innerHTML` goes through
  `esc()`, the core's JSON writer escapes `<`, `>` and `&`, and the GitHub Action keeps them from
  starting workflow commands.
- A scan uses the project's toolchain but never starts its build tool and never changes the project
  ([CON-015](spec/wiki/constraints/CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build.md)).

## Conventions

- Prefer small, focused changes; match the surrounding style; no new tooling or dependencies
  without asking the maintainer first.
- A file you write by hand has at most 500 lines ([QR-013](spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)).
  Split a file before it grows past that. A file in `test/checks/oversized.txt` may not grow: when
  you change it, move code out, and take it off the list once it has at most 500 lines.
- Do not commit generated output (`build/`, `deps.html`, `*.json` from scans) or data scanned from
  projects you do not own — the model contains their class and method names.
- Agent guidance for one area goes into that area's `AGENTS.md` (with a `CLAUDE.md` that imports
  it); this file keeps what most tasks need and points to the rest.
