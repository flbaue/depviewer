# The jvm extractor in extractors/ and building depviewer yourself

Source: chat between the maintainer and Claude Code on 2026-12-09.

The maintainer asked: "capture a new spec: xleanup old java fodler and file structure. java/kotline
should be extractors like all others. the old src folder should be cleaned up since we migrated to
go. the old way to use via clone can also be deprecated in favor of the new release binaries.
building onssel should still be possible and documented"

## The grilling, one question at a time

The agent asked one question at a time, each with a recommended answer. The maintainer took every
recommendation.

1. The jvm extractor's sources move from `src/depviewer/` to `extractors/jvm/src/depviewer/`. The
   Java package stays `depviewer`, the root `src/` is deleted, and the core finds the extractor
   under `extractors/jvm/` like the others.
2. The `depviewer` wrapper script is deleted, not kept for contributors and not deprecated with a
   warning. Users take the release binary. Building it yourself builds a full release binary for
   this machine, and `scripts/check.sh` uses it.
3. A new `scripts/build.sh` without arguments builds the jar from `extractors/jvm/` and
   `build/depviewer` for this machine. `build-binaries.sh` shares its jar step. A section "Build it
   yourself" in `docs/quick-start.md` and `CONTRIBUTING.md` document it.
4. `DEPVIEWER_HOME` and `DEPVIEWER_JVM_EXTRACTOR` stay for development. The fallback for the jvm
   extractor becomes `DEPVIEWER_HOME/build/depviewer.jar`, which `scripts/build.sh` writes;
   `build/depviewer-classes` goes away.
5. The maintainer added: depviewer should also work without any JVM when the user reviews only
   TypeScript or another language. The agent noted that a project without Java or Kotlin already
   scans without a JDK, and that a mixed project without a JDK stops on purpose (FR-007, CC-002).
   - 5a. `scripts/build.sh` without a JDK prints a note and builds a binary without the jvm
     extractor. That binary stops with an error on a project with Java or Kotlin. A JDK is needed
     only for Java and Kotlin.
   - 5b. A mixed project without a JDK still stops. A `--skip-language` option is not captured now.
6. One new requirement under FR-071, priority Should, in release `m6-easy-start`.
7. The delivered FR-075, FR-076 and FR-072 keep their text; the new requirement names what it
   replaces. BB-001 and BB-011 get one sentence each now; the implement run updates them.

After the fresh-session review, the maintainer confirmed that item 1 means where the sources live
and item 4 where the compiled jar lives.
