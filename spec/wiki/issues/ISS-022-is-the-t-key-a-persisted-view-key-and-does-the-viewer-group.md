---
id: ISS-022
type: issue
title: Is the T key a persisted view key, and does the viewer group types as check does?
status: resolved
created: 2026-12-11
updated: 2026-12-22
sources: ["[[SRC-064-chat-group-types-in-the-viewer]]"]
related: ["[[DT-012-persisted-view-key]]", "[[CC-003-persisted-view-keys]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]"]
tags: [issue]
severity: major
kind: contradiction
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Is the T key a persisted view key, and does the viewer group types as check does?

**What's unresolved.** The pages disagree on whether the key `T:<module>:<qualified name>` exists. Also, no wiki page says how the viewer shows a type that an `assign` entry names by its `T:` key: `check` puts it in that group, but the viewer shows it with its file.

**Affects.** [[DT-012-persisted-view-key]], [[CC-003-persisted-view-keys]], [[FR-028-decide-each-elements-group-by-precedence]], [[FR-041-show-pattern-assignments-as-by-pattern]], [[CON-006-persisted-view-keys-keep-their-meaning]], and the list of persisted view keys in the root `AGENTS.md`.

**Context / evidence.**
- One side. DT-012 (line 19) and CC-003 (line 26) say "planned `T:<module>:<qualified name>`". CC-003 (line 28) builds keys "planned, in the core for the architecture file". The root `AGENTS.md` lists the keys without `T:`.
- The other side. The delivered FR-028 (line 31) says "Types can be assigned on their own, with `type:` selectors or the key `T:<module>:<qualified name>`". The core builds that key (`internal/arch/resolve.go:248-268`), `query` returns it, and `docs/usage.md:166` and `docs/agents.md:233` document it.
- The viewer builds no `T:` key (`viewer/20-data.js:43-44`), and `Embed` leaves types out of `matched` (`internal/arch/embed.go:32-35`). FR-041 (line 31) says that the viewer "shows the same groups as `check`" and that "a type selected on its own shows with its file". It does not say what happens to a type that an `assign` entry names by its `T:` key. `docs/usage.md:166-167` does: "`check` uses these, but the viewer places types with their file."

The delivered requirements are linked from this text only, not in `related:`, because a back-link on them would set off a drift check.

**Options.**
1. `T:` is a key of the architecture file and of `query`, not one the viewer stores. DT-012 and CC-003 say so, and FR-041 says that a type assigned by `T:` shows with its file in the viewer — recommended: it matches the code, and no saved view changes.
2. Make `T:` a persisted view key: the viewer builds it and shows assigned types in their group — a new requirement, and `AGENTS.md` and CON-006 list the key.

FR-028 and FR-041 are delivered, so either option sets off a drift check on the one it edits.

**Resolution.** The maintainer chose option 2 on 2026-12-22. A saved view must preserve type assignments so a developer sees the groups that `check` uses. [[FR-132-group-types-independently-in-the-viewer]] defines the change. The viewer still puts types with their file until that requirement ships.
