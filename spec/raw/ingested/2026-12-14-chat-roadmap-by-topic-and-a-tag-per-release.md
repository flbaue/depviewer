# Roadmap by topic, a tag per release, and structure over time

Source: chat between the maintainer and Claude Code on 2026-12-13 and 2026-12-14, on the branch
`claude/practical-brahmagupta-l6yu8t`. The maintainer's words are quoted, and the answers to the
agent's questions are given with the option the maintainer picked.

## Requests

1. "Assign all FRs to milestones and update the roadmap documentation. Milestones should be grouped
   by functionality / topic"
2. "Each mile stone schools be followed by a release (new tag)"
3. "Asked me all open points"

## What the agent proposed for 1 and 2

Every functional requirement of level `requirement` is on exactly one release entry, and each
entry holds one topic. Eight `shipped-` entries group the 74 delivered requirements by topic. The
planned releases keep their keys m6 to m9. A topic split out of a release keeps its number and
ships with it: mixed repositories (FR-116 to FR-119) with m6, scan speed and the cache (FR-096 to
FR-098) with m9. FR-113 to FR-115 become m10, answers at a glance. Each planned release ends with a
new tag that raises the minor version after v0.4.1: m6 v0.5.0, m7 v0.6.0, m8 v0.7.0, m9 v0.8.0,
m10 v0.9.0. Two releases with the same number share one tag, pushed once both are delivered. Only
the maintainer pushes a tag.

## Answers to the open points

- Place of m10 (FR-113 to FR-115): keep it after m9 (recommended option).
- ISS-025, the goals' horizons: give each goal the date of a tag (recommended option), namely the
  date of the tag that delivered it (recommended option).
- Record these requests as a source (recommended option).
- Patch tags: a fix-only tag such as v0.4.2 may come between planned releases at any time and does
  not shift the planned minor tags (recommended option).
- FR-058 and FR-059, until now ideas on no plan: "Les clearing them and turn them into scheduled
  plans", read as "Let's clarify them and turn them into scheduled plans".
- Open a pull request once the source record and ISS-025 are done (recommended option).

## Clarifying FR-058 and FR-059

- Metrics: the maintainer was not familiar with them and asked for advice. The agent explained
  coupling (Ca, Ce and instability Ce / (Ca + Ce) per module and package), cycles (number and size
  per level), ACD and NCCD (Lakos, one number that also grows with size) and violations per rule
  (overlaps FR-115), and advised coupling and cycles. The maintainer chose coupling and cycles for
  the first version (recommended option). ACD, NCCD and violations per rule stay out.
- Trend: compare with an earlier model, `depviewer metrics --before <model>`, showing each metric
  now, before and its change. Nothing is stored between scans. CI keeps the model of main as an
  artifact (recommended option).
- Diff, a dependency whose line only moved: not a change. Two dependencies are the same when they
  have the same two elements and the same kind, as with `check --before` (FR-080) (recommended
  option).
- Diff, `--since <git ref>`: no. `depviewer diff <before.json> <after.json>` takes two models, and
  depviewer runs no Git and checks out nothing (recommended option).
- Output of metrics and diff: on the command line as text and JSON, and also in the viewer (not the
  recommended option, which was the command line only).
