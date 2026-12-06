# A safe scan by default, a trusted build on request

Source: chat between the maintainer and Claude Code on 2026-12-06, during PR #54. The maintainer
asked whether depviewer should offer a sandbox mode with more safety and a full mode with more
precision, because FR-101 lets the core run build tools while CON-003 forbids network access.

## What the agent found

The dividing line is less the network than whether code of the scanned project runs. Maven
plugins, Gradle scripts and npm lifecycle scripts are arbitrary code. Scanning a foreign repository
with them, as an agent or a CI job on a pull request from a fork does, runs foreign code.

Today depviewer never runs project code: javac runs with `-proc:none` (no annotation processors),
the TypeScript compiler and the Dart analyzer only analyse, and the network is used only for the
one-time install of the extractors (CON-003). No page states this property.

What a build tool adds: Java sources are already exact. Maven module dependencies can be read from
`pom.xml` almost exactly (profiles, properties and BOMs are uncertain). Gradle module dependencies
need Gradle. The classpath for library types today needs `--cp`. Exact Kotlin needs compiled output
or the compiler (FR-052, FR-070).

## Recommendation of the agent

1. The default stays static: no project code, no network. A constraint states it.
2. A middle step: read what an existing build already wrote (`target/classes` as in FR-070, a
   classpath file from `mvn dependency:build-classpath`, a Gradle model) without running a build.
3. An explicit opt-in lets depviewer run the build tools. The output says so, and the provenance in
   the model records it, so a result shows whether it is static or came from a build.

A separate sandbox that isolates further (containers) is not needed while the default is safe.

## Decisions of the maintainer

- Capture it in PR #54.
- The opt-in is `--trust-project`, because it names the risk: the project's code may run.
- Under `--trust-project` the build tools may use the network: CON-003 gets that exception,
  announced on stderr.
- `--trust-project` also lets javac run annotation processors, so members that Lombok and similar
  processors generate resolve.
- FR-101 reads build files statically by default and runs the build tool only with the opt-in.
