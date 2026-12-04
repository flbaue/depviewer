# Chat: decisions on the plan and the reviews of FR-074

Written down by the agent on 2026-12-04, in the session that builds FR-074 (`check` in the Go core), from the maintainer's answers on 2026-12-04. Item 1 is the approved plan, items 2 to 4 answer the second fresh-session review of the change.

1. The maintainer approved the plan, which decides what the FR-073 log left to FR-074: `test/checks/dv.sh` runs every `check` of `scripts/check.sh` with both cores, compares the JSON report as data and the text report on the lines that name violations (each violation, its references and the resolved fingerprints), the `--out` file as HTML and the baselines `--update-baseline` writes as data. Messages may be worded differently.
2. Told that a group with the id `""` decides check's exit code (the Java core treats it as a group, the Go core as no group, so `forbid` from `s` to `""` exits 1 in the Java core and 0 in the Go core), the maintainer chose "Validator rejects \"\" (Recommended)": both cores reject a group with the empty id as an invalid architecture file, exit 2. This resolves ISS-016.
3. Asked whether FR-074 lists three differences on odd input where the Go core's result is kept, each pinned by a Go unit test, the maintainer chose "List all three (Recommended)":
   - a checked view with the id `"null"` beside a view without an id: the Java core's reports show the second view's groups, the Go core's the checked view's;
   - text is ordered by its UTF-8 bytes, not by UTF-16 units, in baselines, resolved fingerprints and the order of the report;
   - a report that cannot be written to stdout exits 2 in the Go core, 1 in the Java core.
4. Told that a model whose file node has `"path": ""` gives different reports (the Java core treats `""` as a path, the Go core as none) and that a path that is not a string stops the Java core with exit 1, the maintainer chose "Reject as invalid (Recommended)": the model check of `check --model` rejects a file node whose `path` is present and not a non-empty string, exit 2 in both cores.
