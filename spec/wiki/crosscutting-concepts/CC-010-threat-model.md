---
id: CC-010
type: crosscutting-concept
title: Threat model
status: draft
created: 2026-12-28
updated: 2026-12-28
sources: []
related: ["[[CC-004-names-from-scanned-code-are-untrusted]]", "[[QR-007-names-from-scanned-code-cannot-inject-markup]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]", "[[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]]", "[[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]]", "[[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]]", "[[ISS-207-object-assign-with-imported-views-can-pollute-prototype]]", "[[ISS-208-mcp-option-values-may-start-with-dash]]", "[[ISS-209-edit-server-session-key-travels-in-the-url]]", "[[ISS-210-action-annotate-output-runs-outside-stop-commands]]", "[[ISS-211-mcp-tool-results-return-untrusted-names-prompt-injection]]", "[[ISS-212-example-hook-script-processes-untrusted-output-with-awk]]", "[[ISS-213-check-workflow-executes-pr-controlled-code]]", "[[ISS-214-homebrew-tap-token-compromise-supply-chain]]", "[[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]"]
tags: [crosscutting-concept]
category: safety-security
applies-to: ["[[BB-013-viewer]]", "[[BB-015-mcp-server]]", "[[BB-016-go-scanner-core]]", "[[BB-018-edit-server]]"]
drivers: ["[[QR-007-names-from-scanned-code-cannot-inject-markup]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]"]
decisions: []
state: current
superseded-by:
---

# Threat model

> follows [[arc42]] (section 8)

## Concept

depviewer runs on the user's machine, scans untrusted source code, and renders the result as HTML
that is often shared. The threat model names the assets, the actors and the trust boundaries that
every building block must respect. The detailed reference is `docs/threat-model.md`.

**Assets.** Scanned code identifiers (embedded in shared HTML), the architecture file, the edit-mode
session key, the user's filesystem, the CI pipeline, and the toolchain executables depviewer runs.

**Actors.** A malicious source code author (crafts identifiers), a malicious model/views file sender
(crafted `.json` via drag-drop or `?data=`), a network attacker (targets the edit server), a
malicious website (cross-origin requests from the browser), a supply chain attacker (compromised
extractors or toolchains), and a malicious MCP client (crafted tool arguments).

**Trust boundaries.**

```
Scanned code ──→ Extractors ──→ Model JSON ──→ Viewer HTML (innerHTML)
CLI args ──→ Process exec (toolchains, extractors)
HTTP ──→ Edit server (127.0.0.1 + session key)
MCP stdin ──→ Child process (depviewer CLI)
```

**Rules that follow from the model.**

- Everything the viewer inserts with `innerHTML` goes through `esc()` — including structural fields
  like node kind `k`, not only names. ([[CC-004-names-from-scanned-code-are-untrusted]])
- The scanner core's JSON writer escapes `<`, `>` and `&`; `fillTemplate` escapes `</` in views.
- The edit server listens on `127.0.0.1` only, validates `Host` and `Origin`, and requires the
  session key in constant time. ([[QR-015-edit-mode-answers-only-its-own-browser-tab]])
- Exclude globs reject absolute paths and `..` segments; Go's `regexp` (RE2) prevents ReDoS.
- The GitHub Action stops workflow commands while it prints untrusted output.
- MCP tool arguments are type-checked and positional arguments may not start with `-`.

**Open findings.** ISS-204 to ISS-215 raise weaknesses found when this model was written; see
`docs/threat-model.md` for the full list. They cover viewer XSS (ISS-204, ISS-205), agent prompt
injection (ISS-211, ISS-212), CI and supply chain (ISS-213, ISS-214, ISS-215), and protocol
hardening (ISS-206 to ISS-210).
