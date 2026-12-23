# Edit mode and a read-only viewer

Source: chat between the maintainer and Claude Code on 2026-12-23. Drafted by the agent at the maintainer's request.

## The maintainer's idea

- An architect looks at the structure, drags it into the desired groups, defines the rules and saves them, so that agents and CI can use and enforce them.
- The viewer as a standalone HTML file is good for showing something around, but limits active work.
- The use cases of each mode must be defined well, and what the viewer needs.
- The normal scan generates the viewer. The command `edit` starts a web server in the Go binary that runs a web app to edit things.
- depviewer is still in beta and finding its shape, so breaking compatibility is no issue.

## Use cases of the viewer

It answers questions about the architecture. It needs only a browser and shows one scan.

1. Understand an unfamiliar code base.
2. Explain the architecture in a meeting, a ticket or a document.
3. Investigate a failed check with the file from CI.
4. Judge a change: see what a class or package is connected to.

## Use cases of edit mode

It changes the architecture. It needs the project, its toolchain and depviewer.

1. Start an architecture file for an existing project.
2. Design a target structure: group code, define rules and see what they break.
3. Maintain it: place new code, adjust patterns and rules, update the baseline.
4. Work with an agent: it moves the code, and the user rescans and watches the violations go down.

## What the agent found

- A plain scan of a project with an `architecture.json` shows no groups, rules or violations. `check --out` and `--views` do. The plain scan already reads the file's `exclude` list.
- `depviewer init` writes a `layers` and a `no-cycles` rule.
- `check --model` on a model of depviewer's own repository (3,636 nodes, 14,873 edges) with 2 rules took 0.04 seconds in all.

## Agents and developers

While the pages were written, the maintainer added: everything the developer can do in edit mode, an agent should also be able to do. When an agent makes edits, a developer should be able to review and edit them, and also the other way around.

What an agent can do today: edit groups, patterns and rules in `architecture.json`, check the effect and update the baseline, the last two also over MCP. Neither side can easily see what the other changed and what it means.

The maintainer then suggested: seamless work between humans and agents should be a quality requirement.
