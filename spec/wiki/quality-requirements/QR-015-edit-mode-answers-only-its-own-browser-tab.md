---
id: QR-015
type: quality-requirement
title: Edit mode answers only its own browser tab
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[CC-010-threat-model]]", "[[ISS-209-edit-server-session-key-travels-in-the-url]]"]
tags: [quality-requirement]
dimensions: [secure]
priority: must
testable: true
---

# Edit mode answers only its own browser tab

**Q42 dimensions.** Secure.

The server of [[DT-032-edit-mode]] can write into the project, and every website open in the user's browser can send requests to `127.0.0.1`.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A website in the same browser, or a program on another machine.
- **Stimulus.** Sends requests to the server, also through a host name that it points to `127.0.0.1`.
- **Environment.** `depviewer edit` runs with a saved architecture file.
- **Response.** The server answers only requests that carry the secret of this session, made new at each start, and whose `Host`, and `Origin` where the browser sends one, name a loopback address with any port. The address the command prints carries the secret for the first page. It listens on the loopback address only.
- **Measure.** A request without the secret, with a wrong one, with a foreign `Host` or with a foreign `Origin` gets status 403, no data and no change, for every path that reads or changes something. A connection to another address of the machine is refused. In a whole session only the architecture file and the baseline named with `--baseline` change in the project.

**Applies to.** [[FR-150-open-a-project-in-edit-mode]], [[FR-153-save-the-draft-to-the-architecture-file]], [[FR-154-accept-violations-in-edit-mode]].
**Tensions.** Forwarding a port to a remote machine must still work, so the address the browser names can have another port.
