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
  can make a scan run its code through annotation processors on the classpath
  (a scan adds the jars in `lib/`, `libs/` and `target/dependency/` and the entries
  of `target/classpath.txt` by itself), its own TypeScript in
  `node_modules/typescript`, the Flutter SDK it names, or the toolchain its
  `go.mod` asks for. **Only scan projects you trust to execute code on your machine.**
  See [what a scan runs](../docs/usage.md#what-a-scan-runs).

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
- CI workflows use minimal permissions (`contents: read`). Only `release.yml`
  has `contents: write`, which it needs for the GitHub Release

## Known considerations

The [threat model](../spec/wiki/crosscutting-concepts/CC-010-threat-model.md) lists the open
findings and the accepted risks. Open is the supply chain through the Homebrew tap token (ISS-214).
