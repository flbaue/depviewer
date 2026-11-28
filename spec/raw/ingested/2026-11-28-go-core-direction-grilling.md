# Chat: grilling the direction of the Go core rewrite

Continuation of the chats of SRC-037 and SRC-038 between the maintainer and Claude Code on 2026-11-28, written down by the agent at the maintainer's request. A third review in a fresh agent session had found more gaps. The maintainer's statements and answers are restated faithfully; recommendations are the agent's.

## Questions (maintainer)

1. "will the go switch make the tool better for users? Will it be easier to use? Especially for non Java users? Or is the current approach better?" Agent: yes for Dart, TypeScript and Windows users (no JDK, no POSIX shell, one download); little change for Java users; costs are the rewrite, two languages to maintain, a release pipeline and unsigned binaries. A release zip would remove the clone and compile step but not the JDK.
2. "Why does the Java extractor stay in Java?" Agent: javac's Trees API attributes the code exactly and runs only on a JVM; Go has nothing comparable; Kotlin stays with Java for mixed-project links (FR-062) and the planned Kotlin compiler (FR-052).
3. "Could we use Javac and other toolings from go?" Agent: the core already runs them as child processes; the CLI, bytecode, cgo/JNI and LSP routes each fall short; reading compiled classes in Go is FR-070.

## Grilling round

Maintainer: "Grill me with recommendations". Answers:

1. Users of all languages count equally, not Java teams first (recommended).
2. Windows: release binaries plus one CI job on Windows that scans `test/fixture` and `test/fixture-ts` with the binary; `check.sh` stays POSIX (recommended).
3. No interim release zip; go straight to the Go core (recommended).
4. Unsigned binaries: document the Gatekeeper and SmartScreen workaround, and also publish a Homebrew formula in a tap repository for macOS and Linux (not the recommended option, which only documented the workaround and parked signing).
5. The release workflow updates the tap, with a fine-grained token limited to the tap repository stored as a secret (recommended).
6. `go.mod` at the repository root, the core in `cmd/depviewer` and `internal/`. A build tag `release` embeds `viewer.html`, `extractors/` and the jar; a plain `go build` embeds nothing and needs the working tree. Only CI builds with the tag (recommended).
7. Each resource is looked up on its own: the viewer from `--template`, else `DEPVIEWER_HOME/viewer.html`, else embedded; each extractor from `DEPVIEWER_HOME/extractors/<language>` if present, else embedded; the jvm extractor from `DEPVIEWER_JVM_EXTRACTOR` (a jar or a classes folder, no longer test-only), else `DEPVIEWER_HOME/build/depviewer-classes`, else embedded (recommended).
8. The unpacked extractors go to `<user cache>/depviewer/<first 12 hex digits of the sha256 of the embedded extractors>/`; old folders are left alone (recommended).
9. `check.sh` requires Go from slice 5. CON-013's library and `go vet` rules bind Go code from its first commit; its release-binary sentence applies from slice 4 (recommended).
10. The slice 5 PR updates the pages that rest on QR-005 and CON-001 (recommended).
11. `DEPVIEWER_JAVA_OPTS`: every word, split at spaces, is passed before `-cp`; no quoting (recommended).
