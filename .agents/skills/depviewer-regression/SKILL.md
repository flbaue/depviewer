---
name: depviewer-regression
description: Compare a committed scanner or behaviour change with the branch baseline.
---

# Compare real scans

From a clean checkout run scripts/compare-baseline.sh /absolute/path/to/project
on a stable larger codebase you may scan. Use the same installed toolchains for both
builds. Fetch enough history to find the merge base. Record both printed revisions.
The script compares parsed JSON ignoring generated. Investigate every difference,
justify intended ones with criteria and tests, and fix the rest. Never publish scan data.
