---
id: ISS-058
type: issue
title: The + Group button saves an event as the group's parent
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: []
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# The + Group button saves an event as the group's parent

**What's unresolved.** How should a group created with **+ Group** be named and saved?

**Affects.** [[FR-022-create-views-and-nested-groups]], [[FR-024-share-views-as-a-file]], [[FR-086-validate-the-architecture-file-with-a-json-schema]].

**Context / evidence.** Found by the review of [[FR-094-guide-first-time-users-in-the-viewer]]. Click **+ Group** in a viewer without views. The name field says "Subgroup 1", not "Group 1". The saved and exported group has `"parent": {"isTrusted": true}`, although a `parent` is a group ID. The button passes its click event to `addGroup(parentId)`. The viewer shows the group at the top level all the same, and `--views` reads the exported file. A strict schema would reject it.

**Options.**
1. Call `addGroup()` without the event, and test the name and the export. Saved views with such a parent keep working as before. Also drop a parent that is no string when views are loaded, and test it with a saved view. Otherwise views saved before the fix keep exporting it.
2. Leave it. Exports keep a value that the format does not allow.

**Recommendation.** Option 1, before [[FR-086-validate-the-architecture-file-with-a-json-schema]].

**Resolution.** The maintainer chose the fix of option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. The button adds a top-level group named *Group 1*, and `test/ui/guide.spec.js` tests its name and what is stored. A broken parent in a view saved before is not cleaned up, because saved views need no migration during the beta ([[CON-006-persisted-view-keys-keep-their-meaning]]). It still counts as no parent.
