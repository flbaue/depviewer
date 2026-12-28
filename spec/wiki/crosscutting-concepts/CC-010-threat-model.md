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
that is often shared. This page is the canonical threat model: assets, actors, trust boundaries,
existing controls, and open findings. Every building block must respect it.

### System overview

depviewer is a CLI tool plus a self-contained HTML viewer. It scans source code (Java, Kotlin,
TypeScript/JavaScript, Dart, Go), extracts a dependency graph, and renders it as an interactive HTML
page. It also provides an edit-mode HTTP server on localhost, an MCP server on stdio, and a GitHub
Action for CI.

### Assets

| Asset | Sensitivity | Where it lives |
|---|---|---|
| Scanned source code identifiers | High — embedded in shared HTML | Model JSON, viewer HTML |
| Architecture file (`architecture.json`) | High — rules, group names, selectors | Local disk, embedded in viewer |
| Edit-mode session key | Critical — authenticates the localhost server | URL query param, HTTP header |
| User's filesystem | High — read during scan, written in edit mode | Local disk |
| CI/CD pipeline (GitHub Action) | High — runs in workflows with repo access | GitHub runners |
| Toolchain executables (JDK, Node, Dart, Go) | Critical — executed by depviewer | System PATH, env vars |

### Threat actors

1. **Malicious source code author** — crafts class/method/package names to attack the viewer through
   the scanned model.
2. **Malicious model or views file sender** — sends a crafted `.json` file (drag-drop, `Open…` menu)
   or a `?data=` link that the viewer loads and renders.
3. **Network attacker** — targets the edit-mode localhost server (CSRF, DNS rebinding).
4. **Malicious website** — attempts cross-origin requests against the edit server from the user's
   browser.
5. **Supply chain attacker** — compromises extractors, toolchains, or action dependencies.
6. **Malicious MCP client** — sends crafted tool arguments to spawn arbitrary CLI commands.

### Trust boundaries

```
Scanned code ──→ Extractors ──→ Model JSON ──→ Viewer HTML (innerHTML)
       │                                            │
       │          Architecture file ──→ Rules ──────┤
       │                                            │
CLI args ──→ Process exec (toolchains, extractors)  │
       │                                            │
HTTP ──→ Edit server (127.0.0.1 + session key) ─────┤
       │                                            │
MCP stdin ──→ Child process (depviewer CLI) ────────┘
```

### Trust boundary: data vs. code

- **Untrusted (data):** Names, identifiers, and file paths from scanned code. They flow into the
  viewer HTML and MCP tool results. They are escaped and treated as data, never as instructions.
  ([[CC-004-names-from-scanned-code-are-untrusted]])
- **Trusted (code):** The project's toolchain. depviewer runs the project's JDK, Node.js, Dart SDK,
  and Go toolchain to resolve references. A malicious project can influence which executables run
  (via `node_modules/.bin/`, project-local TypeScript, `go.mod` toolchain directives, or
  `DEPVIEWER_*` env vars). Only scan projects you trust to execute code on your machine.

### Existing controls

- **JSON writer** (`internal/jsonv`): escapes `<`, `>` and `&` so embedded data cannot close the
  viewer's `<script>` element. `fillTemplate` also escapes `</` in embedded views.
- **Viewer `esc()`**: escapes `&`, `<`, `>`, `"` for HTML contexts. Applied to names from scanned
  code and user input before `innerHTML` insertion.
- **Edit server** (`internal/edit/server.go`): binds to `127.0.0.1` only; validates `Host` and
  `Origin` headers are loopback; constant-time session key comparison; CSP with
  `default-src 'none'` (edit mode only — the standalone viewer HTML has no CSP);
  `X-Content-Type-Options: nosniff`; `Cache-Control: no-store`.
  ([[QR-015-edit-mode-answers-only-its-own-browser-tab]])
- **Exclude globs** (`internal/discover/glob.go`): rejects absolute paths, empty segments, and
  `.`/`..` segments. Go's `regexp` (RE2) guarantees linear-time matching — no ReDoS.
- **GitHub Action** (`scripts/action.sh`): wraps scan output in `::stop-commands::` with a random
  token; JQ escaping for annotation values.
- **MCP server** (`internal/cli/mcptools.go`): rejects positional arguments starting with `-`;
  validates argument types before building the command line.
- **One-line output** (`jsonv.OneLine`): replaces line breaks in names so they cannot inject lines
  or workflow commands into text output.

### Rules that follow from the model

- Everything the viewer inserts with `innerHTML` goes through `esc()` — including structural fields
  like node kind `k`, not only names. ([[CC-004-names-from-scanned-code-are-untrusted]])
- The scanner core's JSON writer escapes `<`, `>` and `&`; `fillTemplate` escapes `</` in views.
- The edit server listens on `127.0.0.1` only, validates `Host` and `Origin`, and requires the
  session key in constant time. ([[QR-015-edit-mode-answers-only-its-own-browser-tab]])
- Exclude globs reject absolute paths and `..` segments; Go's `regexp` (RE2) prevents ReDoS.
- The GitHub Action stops workflow commands while it prints untrusted output.
- MCP tool arguments are type-checked and positional arguments may not start with `-`.

### Open findings

| Area | Issue | Finding | Severity |
|---|---|---|---|
| Viewer | [[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]] | `icon()` interpolates node kind `k` without escaping — XSS | major |
| Viewer | [[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]] | `esc()` does not prevent CSS injection via group colors | major |
| Viewer | [[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]] | Save dialog interpolates `c.what` without escaping | minor |
| Viewer | [[ISS-207-object-assign-with-imported-views-can-pollute-prototype]] | `Object.assign` with imported views can pollute prototype | minor |
| Agent | [[ISS-211-mcp-tool-results-return-untrusted-names-prompt-injection]] | MCP tool results return untrusted names — prompt injection | major |
| Agent | [[ISS-212-example-hook-script-processes-untrusted-output-with-awk]] | Example hook script processes untrusted output with awk | minor (resolved — claim was incorrect) |
| Agent | [[ISS-208-mcp-option-values-may-start-with-dash]] | MCP option values may start with `-` | minor |
| Server | [[ISS-209-edit-server-session-key-travels-in-the-url]] | Edit server session key travels in the URL | minor |
| CI | [[ISS-210-action-annotate-output-runs-outside-stop-commands]] | Action `annotate` output outside `stop-commands` | minor |
| CI | [[ISS-213-check-workflow-executes-pr-controlled-code]] | Check workflow executes PR-controlled code | minor |
| CI | [[ISS-214-homebrew-tap-token-compromise-supply-chain]] | HOMEBREW_TAP_TOKEN compromise enables supply chain attack | major |
| CI | [[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]] | Release build downloads Kotlin compilers | minor |

### Reviewed and found sound

- **ReDoS in glob/selector compilation**: Go's `regexp` (RE2) guarantees linear-time matching.
- **Path traversal in exclude globs**: `normalGlob()` rejects absolute paths and `..` segments.
- **Edit server security**: loopback-only bind, Host/Origin validation, constant-time key
  comparison, strong CSP. Well-designed.
- **JSON writer XSS escaping**: `<`, `>`, `&` escaped as Unicode; `</` escaped in embedded views.
- **Toolchain execution from project**: by design — depviewer trusts the project's toolchain. Users
  should be aware that a malicious project can influence which executables run.
