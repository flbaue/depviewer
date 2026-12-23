---
id: SRC-071
type: source
title: "Chat: Edit mode and a read-only viewer"
status: ingested
created: 2026-12-23
updated: 2026-12-23
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-23-edit-mode-and-a-read-only-viewer.md"
captured: "2026-12-23"
sha256: 3381e33277857511627ea66d21c5c3ad67f9159fc8a720b583372c234159ff5e
ingested-pages: ["[[DT-032-edit-mode]]", "[[DT-033-draft]]", "[[FR-149-shape-the-architecture-in-edit-mode]]", "[[FR-150-open-a-project-in-edit-mode]]", "[[FR-151-group-code-on-a-draft]]", "[[FR-152-edit-rules-with-forms]]", "[[FR-153-save-the-draft-to-the-architecture-file]]", "[[FR-154-accept-violations-in-edit-mode]]", "[[FR-155-rescan-in-edit-mode]]", "[[FR-156-make-the-viewer-read-only]]", "[[FR-157-show-the-architecture-on-every-scan]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]", "[[DR-003-viewing-and-editing-are-two-modes-of-one-viewer]]", "[[BB-018-edit-server]]", "[[RS-005-shape-an-architecture-in-edit-mode]]", "[[RDM-020-m13-edit-mode]]", "[[RDM-003-m7-more-languages]]", "[[RDM-004-m8-explore-and-share]]", "[[RDM-005-m9-build-and-speed]]", "[[RDM-015-m9-scan-speed-and-the-cache]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[RDM-017-m11-structure-over-time]]"]
---

# Chat: Edit mode and a read-only viewer

The maintainer's decision to edit the architecture in a local web app and make the viewer file read-only.

## Closing round
1. Who can use a running edit mode? → One person on the same machine. The server listens on `127.0.0.1` only (recommended option).
2. What happens without an architecture file? → The app offers the draft of `init` or an empty start, and writes nothing before a save (recommended option).
3. What happens when code or the file changes meanwhile? → A Rescan button, no watching. The draft is kept, and the user chooses between the file's version and the draft. No merge (recommended option).
4. What does the read-only viewer show and store? → All rules with their number of violations. It stores only that the guide was closed. The plain scan has no baseline option (recommended option).
5. When do existing pages change? → In the PRs that build this (recommended option).
6. Priority and release? → Should, as a release of its own right after the redesign. The planned tags of the later releases move by one (recommended option).

## Decisions in the opening round
- Where does editing happen? → Only in edit mode. The viewer becomes read-only.
- Must saved views and formats stay compatible? → No, depviewer is in beta.
- When does a change reach the architecture file? → On Save. Changes are made on a draft with undo (recommended option).
- Which rules can be edited? → All six kinds, each with a small form (recommended option).
- May edit mode write the baseline? → Yes, as a separate action (recommended option).
- Does a plain scan read `architecture.json`? → Yes, and `--views` becomes `--rules` (recommended option).
