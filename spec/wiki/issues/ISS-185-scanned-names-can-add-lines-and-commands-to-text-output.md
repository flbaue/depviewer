---
id: ISS-185
type: issue
title: Scanned names can add lines and commands to text output
status: resolved
created: 2026-12-25
updated: 2026-12-25
sources: []
related: ["[[CC-004-names-from-scanned-code-are-untrusted]]"]
tags: [issue]
severity: minor
kind: gap
category: other
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
---

# Scanned names can add lines and commands to text output

**What's unresolved.** Folder and file names come from the scanned code. Some text output prints them as they are, so a name can add a line or start a workflow command of GitHub. Should depviewer prevent both in all its text output?

**Affects.** [[CC-004-names-from-scanned-code-are-untrusted]], the log of a scan, the text report of `check` and the text of `query`.

**Context / evidence.** Found on 2026-12-25 in the review of a fix for the text report of `check` and the notes on causes. There a line break in a name is a space now.

- **Line breaks.** A Java project in a folder with the name `j`, a line break and `::error::jm` has a line `::error::jm` in the log of its scan, after "Java/Kotlin: java … for j". Other lines of `internal/cli/scan.go` and `internal/toolchain/` and the text of `query` (`internal/query/`) print names the same way.
- **Workflow commands without a line break.** The first line of a violation starts with the path of the file. A file in the folder `::error::hi` gives the line `::error::hi/a.ts  error  u  module m is in no group`, which GitHub reads as a command. The lines of references below it (`    ::error::hi/b.ts#b() -> …`) and lines in the text of `query` start with a name too, and `scripts/action.sh` notes that GitHub also reads a command after spaces.
- **Who is affected.** Only CI jobs that run depviewer themselves. The action of depviewer stops the commands while it prints (`docs/code-review.md`).

**Options.**
1. Replace line breaks in all text output, and describe in `docs/code-review.md` how a job that runs depviewer itself stops workflow commands. (Recommended: the format of the reports stays the same.)
2. Do that, and also print a path or a name that starts a line with `::`, also after spaces, in another form, such as `./::error::hi/a.ts`. This changes the text of `check` and `query` for such names.
3. Leave it as it is and only describe it in the docs.

**Resolution.** Option 1, chosen by the maintainer on 2026-12-25. [[CC-004-names-from-scanned-code-are-untrusted]] has the rule and `docs/code-review.md` the steps for a job that runs depviewer itself. The format of the reports stays the same.
