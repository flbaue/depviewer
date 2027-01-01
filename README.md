# depviewer

See the real dependency structure of your code base, and check it against the architecture your
team intended.

depviewer scans a Java, Kotlin, TypeScript/JavaScript, Dart or Go project and turns it into a single
HTML page: your code as a tree (module › package › file › type › member) with every dependency
drawn as an arc. It orders the code by its dependencies, highlights cycles, and lets you draw your
architecture — layers, components, bounded contexts — as groups on top of the real code. Every
arc that goes against the order you defined stands out.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshot-dark.png">
  <img alt="depviewer showing a small example project in a user-defined Layers view: groups Application, Domain and Service with dependency arcs between files; a red arc labelled Breaks 3 rules leads from Domain back up to Service" src="docs/screenshot-light.png">
</picture>

*The bundled example in a "Layers" view: grey arcs point down, blue ones up. The red arc shows `Domain`
depending back on `Service`, which breaks three rules. The details on the right name them, with the line.*

## Why

- **Find what erodes the design:** cycles and layer violations at package, file, type or member
  level, down to the exact `file:line`.
- **Agree on the architecture:** draw it as views and groups in the browser, export them, commit
  them next to the code, and everyone opens the same picture.
- **Share without setup:** the result is one self-contained HTML file that works offline. No
  server, no account, no plugin. Scanning needs only the depviewer binary and your project's
  toolchain.

## Try it

Download the binary for your system from the [latest release](https://github.com/flbaue/depviewer/releases/latest),
or install it with `brew install flbaue/depviewer/depviewer`. It needs only the toolchain of your
project's language: a JDK for Java and Kotlin, Node.js for TypeScript, the Dart SDK for Dart, Go
for Go.

```sh
depviewer -o myproject.html path/to/your/project
open myproject.html
```

To build it yourself from a clone, see [build it yourself](docs/quick-start.md#build-it-yourself).

The **[quick start](docs/quick-start.md)** walks you through the example project, reading the arcs,
finding cycles and drawing your architecture as groups.

## Beta

depviewer is in beta. A new version may break saved and exported views when that makes the design
better. The release notes say so, and you may have to assign your groups again.

## Documentation

- [Quick start](docs/quick-start.md): from zero to your first architecture view.
- [Usage](docs/usage.md): command line, what gets scanned, classpath, output files.
- [Drafting an architecture file](docs/drafting.md): groups and rules proposed from your code.
- [Edit mode](docs/edit-mode.md): the project in the browser, with the architecture file.
- [Changes to the architecture](docs/architecture-changes.md): what you or an agent changed, and what it breaks.
- [JSON Schemas](docs/schemas.md): completion and checks for the architecture file in your editor.
- [Code review](docs/code-review.md): violations as SARIF annotations on pull requests, only for
  the files a change touches, with the GitHub Action.
- [Supported languages](docs/languages.md): how each language is analysed, toolchains and limits.
- [The viewer](docs/viewer.md): every feature of the viewer, views and groups.
- [Using depviewer from an AI agent](docs/agents.md): check your own change and explain a violation,
  from the command line, hooks, a skill or MCP.
- [Roadmap](docs/roadmap.md): what is shipped and what the next releases contain.
- [Requirements and architecture](spec/): the spec and the backlog, for contributors.

## AI notice

This project was written almost entirely by an AI coding agent
([Claude Code](https://claude.com/claude-code)) under the direction of its human maintainer.
Review it like any third-party code before you rely on it. [How it was built](docs/how-it-was-built.md).

## Contributing

Issues and pull requests are welcome, from humans and AI-assisted alike. See
[CONTRIBUTING.md](CONTRIBUTING.md) and the technical guide [AGENTS.md](AGENTS.md); run
`scripts/check.sh` before opening a pull request.

## License

Copyright (C) 2026 Florian Bauer. Licensed under the GNU Affero General Public License, version 3
or later (AGPL-3.0-or-later), see [LICENSE](LICENSE). The license covers depviewer's code, not the
dependency data of your project that a generated viewer contains.
