# Threat model

What depviewer protects, from whom, and where the trust boundaries are. The spec wiki holds the
summary as [[CC-010]](../spec/wiki/crosscutting-concepts/CC-010-threat-model.md); this page is the
detailed reference. Findings from the review that produced this model are tracked as spec issues
(ISS-204 to ISS-210).

## System overview

depviewer is a CLI tool plus a self-contained HTML viewer. It scans source code (Java, Kotlin,
TypeScript/JavaScript, Dart, Go), extracts a dependency graph, and renders it as an interactive HTML
page. It also provides an edit-mode HTTP server on localhost, an MCP server on stdio, and a GitHub
Action for CI.

## Assets

| Asset | Sensitivity | Where it lives |
|---|---|---|
| Scanned source code identifiers | High — embedded in shared HTML | Model JSON, viewer HTML |
| Architecture file (`architecture.json`) | High — rules, group names, selectors | Local disk, embedded in viewer |
| Edit-mode session key | Critical — authenticates the localhost server | URL query param, HTTP header |
| User's filesystem | High — read during scan, written in edit mode | Local disk |
| CI/CD pipeline (GitHub Action) | High — runs in workflows with repo access | GitHub runners |
| Toolchain executables (JDK, Node, Dart, Go) | Critical — executed by depviewer | System PATH, env vars |

## Threat actors

1. **Malicious source code author** — crafts class/method/package names to attack the viewer through
   the scanned model.
2. **Malicious model or views file sender** — sends a crafted `.json` file (drag-drop, `Open…` menu)
   or a `?data=` link that the viewer loads and renders.
3. **Network attacker** — targets the edit-mode localhost server (CSRF, DNS rebinding).
4. **Malicious website** — attempts cross-origin requests against the edit server from the user's
   browser.
5. **Supply chain attacker** — compromises extractors, toolchains, or action dependencies.
6. **Malicious MCP client** — sends crafted tool arguments to spawn arbitrary CLI commands.

## Trust boundaries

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

## Existing controls

- **JSON writer** (`internal/jsonv`): escapes `<`, `>` and `&` so embedded data cannot close the
  viewer's `<script>` element. `fillTemplate` also escapes `</` in embedded views.
- **Viewer `esc()`**: escapes `&`, `<`, `>`, `"` for HTML contexts. Applied to names from scanned
  code and user input before `innerHTML` insertion.
- **Edit server** (`internal/edit/server.go`): binds to `127.0.0.1` only; validates `Host` and
  `Origin` headers are loopback; constant-time session key comparison; CSP with
  `default-src 'none'`; `X-Content-Type-Options: nosniff`; `Cache-Control: no-store`.
- **Exclude globs** (`internal/discover/glob.go`): rejects absolute paths, empty segments, and
  `.`/`..` segments. Go's `regexp` (RE2) guarantees linear-time matching — no ReDoS.
- **GitHub Action** (`scripts/action.sh`): wraps scan output in `::stop-commands::` with a random
  token; JQ escaping for annotation values.
- **MCP server** (`internal/cli/mcptools.go`): rejects positional arguments starting with `-`;
  validates argument types before building the command line.
- **One-line output** (`jsonv.OneLine`): replaces line breaks in names so they cannot inject lines
  or workflow commands into text output.

## Findings

### Viewer and data handling

| ID | Finding | Severity | Spec issue |
|---|---|---|---|
| 1 | Viewer `icon()` interpolates node kind `k` into HTML without escaping — XSS via crafted model file | High | ISS-204 |
| 2 | `esc()` does not prevent CSS injection through group colors | Medium | ISS-205 |
| 3 | Save review dialog interpolates `c.what` without escaping | Low | ISS-206 |
| 4 | `Object.assign` with imported views can pollute the prototype | Low | ISS-207 |

### Agent security

| ID | Finding | Severity | Spec issue |
|---|---|---|---|
| 5 | MCP tool results return untrusted scanned code names — prompt injection risk | High | ISS-211 |
| 6 | Example hook script in docs/agents.md processes untrusted output with awk | Low | ISS-212 |
| 7 | MCP option values may start with `-` (relies on CLI parser, not explicit validation) | Low | ISS-208 |

### Server and protocol

| ID | Finding | Severity | Spec issue |
|---|---|---|---|
| 8 | Edit server session key travels in the URL query parameter | Low | ISS-209 |

### CI and supply chain

| ID | Finding | Severity | Spec issue |
|---|---|---|---|
| 9 | GitHub Action `annotate` output runs outside `::stop-commands::` | Info | ISS-210 |
| 10 | Check workflow executes pull request-controlled code | Low | ISS-213 |
| 11 | HOMEBREW_TAP_TOKEN compromise would enable supply chain attack | High | ISS-214 |
| 12 | Release build downloads Kotlin compilers — supply chain vector | Low | ISS-215 |

## Reviewed and found sound

- **ReDoS in glob/selector compilation**: Go's `regexp` (RE2) guarantees linear-time matching.
  Not vulnerable.
- **Path traversal in exclude globs**: `normalGlob()` rejects absolute paths and `..` segments;
  `matchOne()` checks the relative path stays below the base.
- **Edit server security**: loopback-only bind, Host/Origin validation, constant-time key
  comparison, strong CSP. Well-designed.
- **JSON writer XSS escaping**: `<`, `>`, `&` escaped as Unicode; `</` escaped in embedded views.
- **Toolchain execution from project**: by design (FR-147) — depviewer trusts the project's
  toolchain. Users should be aware that a malicious project can influence which executables run.
