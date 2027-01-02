---
id: CC-010
type: crosscutting-concept
title: Threat model
status: draft
created: 2026-12-28
updated: 2027-01-02
sources: ["[[SRC-080-security-review-of-2026-12-28-and-the-maintainer-s-decisions]]"]
related: ["[[CC-004-names-from-scanned-code-are-untrusted]]", "[[QR-007-names-from-scanned-code-cannot-inject-markup]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]", "[[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]]", "[[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]]", "[[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]]", "[[ISS-207-object-assign-with-imported-views-can-pollute-prototype]]", "[[ISS-208-mcp-option-values-may-start-with-dash]]", "[[ISS-209-edit-server-session-key-travels-in-the-url]]", "[[ISS-210-action-annotate-output-runs-outside-stop-commands]]", "[[ISS-211-mcp-tool-results-return-untrusted-names-prompt-injection]]", "[[ISS-212-example-hook-script-processes-untrusted-output-with-awk]]", "[[ISS-213-check-workflow-executes-pr-controlled-code]]", "[[ISS-214-homebrew-tap-token-compromise-supply-chain]]", "[[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]", "[[ISS-220-the-threat-model-names-no-source]]", "[[ISS-224-the-architecture-pages-do-not-know-that-depviewer-runs-git]]"]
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
| Toolchain executables (JDK, Node, Dart, Go) and Git | Critical — executed by depviewer | System PATH, env vars |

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
- **Untrusted (configuration):** The Git configuration of the scanned repository. It can name programs
  that Git starts, such as hooks, a file system monitor or a pager. `depviewer changes` and
  `depviewer edit` run Git there ([[EIF-009-git]]).
- **Trusted (code):** The project's toolchain. depviewer runs the project's JDK, Node.js, Dart SDK,
  and Go toolchain to resolve references. This is intended
  ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). A malicious project can
  make a scan run its code through:
  - annotation processors on the classpath, which javac runs. A scan adds the jars in `lib/`, `libs/`
    and `target/dependency/` and the entries of `target/classpath.txt` by itself
  - the project's own TypeScript in `node_modules/typescript`
  - the Flutter SDK it names, in `.fvm/flutter_sdk` or as `flutterRoot` in `.dart_tool/package_config.json`
  - the toolchain that its `go.mod` asks for

  Only scan projects you trust to execute code on your machine.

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
- **Git** (`internal/cli/since.go`): reads objects only. Hooks, the file system monitor, the pager and every
  transfer are turned off for each call, so the repository's configuration starts no program.
  ([[FR-158-review-changes-to-the-architecture-one-by-one]])
- **Exclude globs** (`internal/discover/glob.go`): rejects absolute paths, empty segments, and
  `.`/`..` segments. Go's `regexp` (RE2) guarantees linear-time matching — no ReDoS.
- **GitHub Action** (`scripts/action.sh`): wraps scan output in `::stop-commands::` with a random
  token; JQ escaping for annotation values.
- **MCP server** (`internal/cli/mcptools.go`): rejects positional arguments starting with `-`;
  validates argument types before building the command line. Its instructions tell the agent that
  names in the results are untrusted data.
- **Model and views files**: `load()` in `viewer/20-data.js` refuses a model whose kinds are unknown or
  whose numbers are no whole numbers. `safeColor()` lets only a CSS colour into a `style` attribute.
- **One-line output** (`jsonv.OneLine`): replaces line breaks in names so they cannot inject lines
  or workflow commands into text output.

### Rules that follow from the model

- Everything the viewer inserts with `innerHTML` goes through `esc()` — including structural fields
  like node kind `k`, not only names. ([[CC-004-names-from-scanned-code-are-untrusted]])
- The scanner core's JSON writer escapes `<`, `>` and `&`; `fillTemplate` escapes `</` in views.
- The edit server listens on `127.0.0.1` only, validates `Host` and `Origin`, and requires the
  session key in constant time. ([[QR-015-edit-mode-answers-only-its-own-browser-tab]])
- Every call of Git goes through `gitIn` in `internal/cli/since.go`, which turns off what the repository's
  configuration could start.
- Exclude globs reject absolute paths and `..` segments; Go's `regexp` (RE2) prevents ReDoS.
- The GitHub Action stops workflow commands while it prints untrusted output.
- MCP tool arguments are type-checked and positional arguments may not start with `-`.

### Accepted risks

The maintainer accepted these on 2026-12-29 ([[SRC-080-security-review-of-2026-12-28-and-the-maintainer-s-decisions]]).

- The session key of the edit server is in the URL ([[ISS-209-edit-server-session-key-travels-in-the-url]]).
- CI runs the code of a pull request, with a read-only token and no secrets
  ([[ISS-213-check-workflow-executes-pr-controlled-code]]).
- The hashes of the Kotlin compilers are in the repository they protect
  ([[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]).

### Open findings

| Area | Issue | Finding | Severity |
|---|---|---|---|
| CI | [[ISS-214-homebrew-tap-token-compromise-supply-chain]] | HOMEBREW_TAP_TOKEN compromise enables supply chain attack | major |

### Reviewed and found sound

- **ReDoS in glob/selector compilation**: Go's `regexp` (RE2) guarantees linear-time matching.
- **Path traversal in exclude globs**: `normalGlob()` rejects absolute paths and `..` segments.
- **Edit server security**: loopback-only bind, Host/Origin validation, constant-time key
  comparison, strong CSP. Well-designed.
- **JSON writer XSS escaping**: `<`, `>`, `&` escaped as Unicode; `</` escaped in embedded views.
- **Toolchain execution from project**: by design — depviewer trusts the project's toolchain. Users
  should be aware that a malicious project can influence which executables run.
