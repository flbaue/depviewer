# Chat: decisions on the fourth review of the Go core capture

Continuation of the chats of SRC-037 to SRC-039 between the maintainer and Claude Code on 2026-11-29, written down by the agent at the maintainer's request. A fourth review in a fresh agent session found gaps; the agent put one fix for each to the maintainer, who answered "Apply all (Recommended)", and asked a second question.

## Fixes applied

1. A small package at the repository root (`embed.go`, build tag `release`) embeds named files only: `viewer.html`, `build/depviewer.jar`, `extractors/typescript/{extract.mjs,package.json,package-lock.json}`, `extractors/dart/{bin,pubspec.yaml,pubspec.lock}`. CI builds the jar first.
2. No default home: with `DEPVIEWER_HOME` unset, a release build uses its embedded files and a plain build stops with an error naming `DEPVIEWER_HOME`, never the current folder.
3. The jar unpacks into the same cache folder as the extractors, and the folder's hash is over all embedded files.
4. Unpacking goes to a temporary folder that is then renamed. `npm ci` and `dart pub get` run again until a done marker exists.
5. Dart runs `dart pub get` with the first Dart SDK tried; TypeScript runs `npm ci` when its pinned candidate is reached.
6. Slice 4 documents the download and the Homebrew tap.
7. Only the embed declaration is behind the `release` tag. Unpack and hash logic is untagged code working on an `fs.FS`, so linting and mutation testing cover it.
8. The Windows CI job compares its JSON with the Linux binary's.
9. FR-075 removes the Java checks of the core and updates `AGENTS.md`. Go fixtures and a future Go extractor get their own `go.mod`.

## JAVA_HOME

Question: should the Go core also look for a JDK in `JAVA_HOME`? Answer: "Yes, after the PATH (Recommended)": the order is `DEPVIEWER_JAVA`, `java` on the `PATH`, `$JAVA_HOME/bin/java`, recorded as `source: path`. A fourth intended difference from the Java core, checked on the Go core alone.
