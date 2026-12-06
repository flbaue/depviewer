# Strategic product review

Source: chat between the maintainer and Claude Code on 2026-12-06. The maintainer asked for a
strategic product review: the top 5 features a product like this must have, whether depviewer
meets them, what is missing, where a v2 could go, how to improve UX and DX, and whether depviewer
already offers everything for agentic coding. The agent answered from the README, `docs/` and the
state of the 78 FRs in `spec/wiki/`, compared with Sonargraph, Structure101, Lattix, ArchUnit,
dependency-cruiser, Deptrac, import-linter and Nx module boundaries. No users were asked. The
maintainer then said: "Füge alles hinzu" (add all of it).

## Top 5 must-haves and how depviewer meets them

1. **Exact, fine-grained dependency extraction in several languages**, down to member and line.
   Met: Java exact (javac), TypeScript (type checker), Dart (analyzer). Kotlin only by name, which
   hurts because Kotlin shops are a core audience (FR-052, FR-070 open).
2. **Visualising the structure:** cycles, levelization, zooming between levels. Met: arcs,
   roll-up, levelize, cycles, virtualisation. Missing: an overview (DSM or graph) and an image
   export.
3. **Architecture as code, enforced in CI.** Met in substance: `architecture.json`, six rule
   kinds, baseline, text and JSON reports, exit codes. CI integration is manual: no GitHub Action,
   no SARIF, no annotations on the pull request.
4. **Change awareness: what does this pull request change in the structure?** Not met: FR-048,
   FR-049, FR-050 and FR-059 are unscheduled. A baseline exists, but no diff of two scans or
   branches, no check of only the changed files, no inline review comments. Biggest gap.
5. **Metrics and trends** (ACD, NCCD, coupling, instability, cycle size over time). Not met:
   FR-057 and FR-058 are ideas, not planned.

## Further gaps, by impact

1. Diff mode: `depviewer diff before.json after.json` or `--since origin/main`, and the viewer
   colours added and removed arcs.
2. SARIF and a ready-made GitHub Action: violations as annotations at the line in the pull
   request.
3. The viewer cannot edit patterns and rules. Views made by drag and drop in the browser and
   `match`/`rules` in the file are two worlds, and views stored in the browser win over the file
   (docs/viewer.md: delete the view in the browser to see the file's version).
4. No bootstrapping: `architecture.json` is written by hand. A `depviewer init` could propose a
   draft from the package structure or the levelization.
5. No JSON Schema for `architecture.json` and the reports, so no completion or validation in
   editors.
6. The viewer shows `file:line` but does not link into the IDE (`vscode://`, `idea://`).
7. No what-if: move a class virtually and see whether the cycle goes away.

## Direction for v2

Thesis: from showing dependencies to an architecture guardrail for humans and agents.

- v2 change review: plan FR-048 to FR-050 and FR-059: a diff of two models, `check` on changed
  files, SARIF, a GitHub Action, a diff in the viewer.
- v2.x editing the architecture: edit patterns and rules in the viewer, export them as
  `architecture.json`, resolve the conflict with the browser's storage; propose groups and layers
  from the levelization.
- v3 trends: metrics per scan, a history from Git tags, a trend chart in the viewer.
- Languages: exact Kotlin (FR-052 or FR-070 via bytecode) before Go, Python, C# or Swift.

## UX and DX

Viewer:
- A first-run guide in the page when no view exists.
- An overview: mini-map or DSM showing where the cycles are.
- Shareable deep links: selection, expanded rows and view in the URL hash, to link to an arc
  from a review comment.
- Export the current picture as SVG or PNG for decision records and slides.

Command line:
- `depviewer init`, a JSON Schema, `check` without arguments as the standard workflow.
- A scan cache or incremental scan: every change means a full rescan today.
- `depviewer serve` or `--watch`: rescan and reload the viewer.
- Remove old cache folders after an update (today by hand).
- Document a pre-commit hook and a GitHub Action as ready-made building blocks.

## Agentic coding

Already there: versioned JSON reports, fixed exit codes, `query` (dependents, dependencies, path,
cycles), the baseline loop, `docs/agents.md` checked against real output.

Missing:

| Gap | Why it matters to agents | Proposal |
|---|---|---|
| MCP server (FR-047 draft, transport and tools open) | Agents want tools, not command lines with `jq` | `depviewer mcp` (stdio) with the tools `check`, `query_*`, `is_allowed` |
| No "is this dependency allowed?" | `agents.md` says: read the rules or try it. Agents need the answer before writing | `query allowed <a> <b>`: allowed or not, with rule and reason |
| No compact architecture context | Agents have to load the architecture into their context | `depviewer describe`: groups, layer order and rules in a few lines of text |
| A grown cycle does not mark its new edges | Stated in `agents.md`; the agent has to guess | `new: true` on refs against the baseline or the earlier model (the diff above) |
| Full rescan after every change | Agents iterate in tight loops | Incremental scan or cache, `check` on changed files |
| No agent integrations shipped for users | The skills in the repository serve depviewer's own development | Ship a Claude Code skill or plugin and a hook recipe (after edits, `check` with baseline) |
| No draft of an architecture | Agents could propose an `architecture.json` for an existing project | `init`/`suggest`, plus guidance in `agents.md` |

## Recommended order

1. Diff and change review (FR-059, FR-050, FR-049, GitHub Action).
2. Agent package: `query allowed`, `describe`, MCP server (refine FR-047), shipped skill and hook.
3. Onboarding: `init`, JSON Schema, editing patterns and rules in the viewer.
4. Exact Kotlin, then more languages.
5. Metrics and trends.
