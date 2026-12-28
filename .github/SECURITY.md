# Security

## Reporting a vulnerability

Please report security vulnerabilities **privately**, not as a public issue.

- **GitHub Security Advisories:** [open a private advisory](https://github.com/flbaue/depviewer/security/advisories/new)
- **Email:** contact the maintainer directly (see the GitHub profile)

Do not open a public issue for an unpatched vulnerability. Once a fix is released,
the finding is tracked in the [spec wiki](../spec/wiki/issues/) like any other issue.

## Supported versions

The latest tagged release (see [releases](https://github.com/flbaue/depviewer/releases))
is supported. Older releases do not receive security updates — upgrade to the
current release. The `main` branch may contain unreleased changes.

## Trust boundary: the scanned project

depviewer distinguishes between **data** and **code** from the scanned project:

- **Untrusted (data):** Names, identifiers, and file paths from scanned code.
  These flow into the viewer HTML and MCP tool results. They are escaped and
  treated as data, never as instructions. See
  [CC-004](../spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md).

- **Trusted (code):** The project's toolchain. depviewer runs the project's JDK,
  Node.js, Dart SDK, and Go toolchain to resolve references. A malicious project
  can influence which executables run — via `node_modules/.bin/`, project-local
  TypeScript installations, `go.mod` toolchain directives, or `DEPVIEWER_*` env
  vars. **Only scan projects you trust to execute code on your machine.**

The scanner never runs the project's build tool (Gradle, Maven, npm scripts) and
never modifies the project.

## Security model

The full threat model is documented in the spec wiki:

- **[CC-010](../spec/wiki/crosscutting-concepts/CC-010-threat-model.md)** — assets,
  threat actors, trust boundaries, existing controls, and open findings
  (safety-security crosscutting concept)

Key design decisions:

- The viewer is a **self-contained HTML file** — no server, no network at runtime
  (no CSP in the standalone file; CSP applies only in edit mode)
- The edit server binds to **127.0.0.1 only**, validates Host/Origin, requires
  a per-session key, and sets a restrictive CSP
- JSON output escapes `<`, `>`, `&` to prevent script-tag breakout
- CI workflows use minimal permissions (`contents: read`)

## Known considerations

Open security findings are tracked as spec issues (ISS-204 to ISS-215). Notable
ones:

- Viewer XSS via crafted model files (ISS-204, ISS-205)
- MCP prompt injection via scanned code names (ISS-211)
- Supply chain: Homebrew tap token and Kotlin compiler downloads (ISS-214, ISS-215)
