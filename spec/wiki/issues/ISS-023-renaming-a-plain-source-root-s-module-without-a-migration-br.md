---
id: ISS-023
type: issue
title: Renaming a plain source root's module without a migration breaks CON-006
status: resolved
created: 2026-12-11
updated: 2026-12-21
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[CC-003-persisted-view-keys]]", "[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]"]
tags: [issue]
severity: major
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-21
---

# Renaming a plain source root's module without a migration breaks CON-006

**What's unresolved.** [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] renames the module of a plain source root, and plans no migration of saved views. [[CON-006-persisted-view-keys-keep-their-meaning]] requires a migration for any unavoidable change of a persisted key, and names no exception.

**Affects.** FR-118, CON-006, [[CC-003-persisted-view-keys]], and indirectly [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]], which creates more plain roots.

**Context / evidence.**
- FR-118, line 43: "Saved views and rules on such modules need editing by hand, and the release notes say so. No migration is planned, because the old name depended on where the scan started."
- CON-006, line 20: "Any unavoidable change needs a migration in `loadViews()` ([[CC-003-persisted-view-keys]])."
- [[FR-069-give-native-platform-modules-of-flutter-apps-useful-names]] renamed modules, and [[FR-107-carry-saved-views-over-to-the-renamed-android-module]] migrates saved views for that rename. FR-107 (line 31) does not migrate the architecture file: "The architecture file that `check` reads is not migrated; the docs say how to change it." So CON-006 already has one change without a migration.
- The maintainer decided, in the capture of SRC-058 (`_system/log.md`, 2026-12-10): "Changed `R:`, `P:` and `F:` keys and `module:` selectors get no migration." FR-118 does not link CON-006, and the source record does not mention the decision.

**Options.**
1. Keep the decision. Add an exception to CON-006 for keys whose old value depended on where the scan started, name FR-107's architecture file as the earlier case, and link CON-006 from FR-118 — recommended: it records a choice the maintainer has already made.
2. Give FR-118 a migration of saved views, as FR-107 gives one for FR-069 — only possible where the old name can be worked out from the saved view.

**Resolution.** The maintainer chose option 1 on 2026-12-21, with the approval of the plan for FR-117 and FR-118. [[CON-006-persisted-view-keys-keep-their-meaning]] now names two exceptions: keys whose old value depended on where the scan started, and the architecture file, for which [[FR-107-carry-saved-views-over-to-the-renamed-android-module]] is the earlier case. [[FR-118-name-a-plain-source-roots-module-after-its-project-folder]] links CON-006. CON-006 goes back to `review`.
