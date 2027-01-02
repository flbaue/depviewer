---
id: ISS-071
type: issue
title: Projects with the same title share saved views
status: resolved
created: 2026-12-22
updated: 2027-01-02
sources: []
related: ["[[CC-008-themes-and-browser-storage-in-the-viewer]]", "[[BB-013-viewer]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Projects with the same title share saved views

**What's unresolved.** The viewer stores views under the project title alone. How do two projects with one title keep their views apart?

**Affects.** [[CC-008-themes-and-browser-storage-in-the-viewer]], [[BB-013-viewer]], [[FR-022-create-views-and-nested-groups]].

**Context / evidence.**
- The storage key is `depviewer:views:<title>` (`viewer/20-data.js:96`). [[CC-008-themes-and-browser-storage-in-the-viewer]] describes this, with `--title` as the way to choose the views.
- The title is the name of the scanned folder unless `--title` sets it, so two folders named `app` have one title.
- Tested on 2026-12-22 at commit `787e015` in Chromium: two viewers of different projects in `p1/app` and `p2/app`, opened from `file://`. A view stored for the first was selected when the second opened. Other browsers were not tested.
- Since [[FR-156-make-the-viewer-read-only]] (2027-01-01) the viewer stores no views, so projects share none. The maintainer can close this Issue.

**Options.**
1. Add the address of the viewer file to the storage key. (Recommended: it separates projects and puts no local path into the model.) A viewer that is moved or downloaded under another name starts without its stored views, and views stored before the change have to be exported first.
2. Add the names of the modules to the key. It works at any address, but a new or renamed module hides the stored views.
3. Keep the key, and point to `--title` in `docs/viewer.md`.

**Resolution.** Closed by the maintainer on 2027-01-02. Since [[FR-156-make-the-viewer-read-only]] the viewer stores no views, so projects share none. None of the options was needed.
