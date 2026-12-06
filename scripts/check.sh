#!/bin/sh
# Checks for depviewer. Run from anywhere: scripts/check.sh
#
#  1. the jvm extractor (src/depviewer) compiles warning-free (javac -Xlint:all -Werror), and the
#     Go core vets, builds, tests and lints
#  2. scanning test/fixture produces the expected model (test/checks/jvm.py)
#  3. the generated HTML has its data and views embedded
#  4. the viewer script parses (node --check), if node is installed
#  5. the generated viewer runs in headless Chrome and renders rows, arcs and the
#     embedded "Layers" view, if Chrome/Chromium is installed
#  6. the UI scenarios in test/ui click through the viewer, if Playwright Test is installed there
#
# Steps 4 to 6 are skipped with a note when the tool is missing; CI runs all of them.
# Outputs go to build/ (git-ignored): build/fixture.html is handy for a manual look.
# The steps after the Go core live in scripts/check/*.sh, sourced in the order below; they share the
# helpers defined here (QR-013 keeps each file at most 500 lines).
set -eu

cd "$(dirname "$0")/.."
OUT=build
mkdir -p "$OUT"
fail() { echo "FAIL: $*" >&2; exit 1; }
step() { printf '\n== %s\n' "$*"; }

step "compile the jvm extractor"
javac -Xlint:all -Werror --release 17 -d "$OUT/classes" src/depviewer/*.java
echo ok

step "Go core (spec/wiki/building-blocks/BB-016-go-scanner-core.md)"
# A clone needs Go (spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md).
GOLANGCI_VERSION=2.15.0   # QR-011; the same version as in .github/workflows/check.yml
command -v go >/dev/null 2>&1 || fail "go not installed: the scanner core is Go (see docs/quick-start.md)"
go vet ./...
go build -o "$OUT/depviewer-go" ./cmd/depviewer
go test ./...
# The linter reads the export data of the Go that runs the build, so it must be built with a Go of
# the same minor version or a newer one: install it with
# `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$GOLANGCI_VERSION`.
# Its release binaries are built with an older Go than go.mod names.
minor() { sed -n 's/^go\([0-9]*\.[0-9]*\).*/\1/p'; }
built=$(golangci-lint version 2>/dev/null | sed -n "s/.*version $GOLANGCI_VERSION built with \(go[0-9.]*\).*/\1/p" | minor)
need=$(go env GOVERSION | minor)
if [ -n "$built" ] && [ "$(printf '%s\n%s\n' "$need" "$built" | sort -V | head -1)" = "$need" ]; then
  golangci-lint run ./...
else
  echo "lint skipped: golangci-lint $GOLANGCI_VERSION built with $(go env GOVERSION) or newer not installed (spec/wiki/quality-requirements/QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10.md)"
fi
DV_GO="$(pwd -P)/$OUT/depviewer-go"
DV_JAVA="$(cd "$(dirname "$(command -v java)")" && pwd -P)/java"
# dvenv [VAR=value...] <command...>: runs a command in the environment of a scan in this clone, as the
# wrapper sets it, but with the classes of the first step, or DV_JVM, as the jvm extractor. JAVA_HOME
# is the JDK of the java on the PATH, the last JDK candidate
# (spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md). dv <arguments...> runs the core.
dvenv() {
  env DEPVIEWER_HOME="${DEPVIEWER_HOME:-$(pwd -P)}" DEPVIEWER_JVM_EXTRACTOR="${DV_JVM:-$(pwd -P)/$OUT/classes}" \
    JAVA_HOME="$(dirname "$(dirname "$(readlink -f "$DV_JAVA")")")" "$@"
}
dv() { dvenv "$DV_GO" "$@"; }
# goport <test> [VAR=value...]: runs the Go port of a fixture check in internal/arch (FR-073). It fails
# when the test skips, as it does when one of its environment variables is missing or misspelled.
goport() {
  t=$1; shift
  out=$(env "$@" go test ./internal/arch/ -run "$t" -count=1 -v 2>&1) && ! printf '%s\n' "$out" | grep -q -- '--- SKIP' \
    || { printf '%s\n' "$out"; return 1; }
}

# The viewer as the core joins it from viewer/: the parts NN-name.html and NN-name.js, regular files,
# in byte order of their names (QR-013, viewerPart in internal/cli/cli.go).
VIEWER="$OUT/viewer.html"
python3 -I -c 'import os, re, sys; d = sys.argv[1]; p = [os.path.join(d, f) for f in sorted(os.listdir(d)) if re.fullmatch(r"[0-9]{2}-[a-z0-9-]+\.(html|js)", f)]; sys.stdout.buffer.write(b"".join(open(f, "rb").read() for f in p if os.path.isfile(f) and not os.path.islink(f)))' viewer > "$VIEWER"

. scripts/check/basics.sh
. scripts/check/scan.sh
. scripts/check/core.sh
. scripts/check/rules.sh
. scripts/check/agents.sh
. scripts/check/viewer.sh

printf '\nAll checks passed.\n'
