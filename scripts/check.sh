#!/bin/sh
# Checks for depviewer. Run from anywhere:
#
#   scripts/check.sh               every step
#   scripts/check.sh <step>...     only the named steps, in the order of the list below
#   scripts/check.sh --list        the steps
#   scripts/check.sh --steps <part>   the names of the steps in a part, kotlin, output or rest: CI runs the
#                                  parts at the same time, scripts/check.sh $(scripts/check.sh --steps kotlin)
#
# Every run first compiles the jvm extractor (extractors/jvm, javac -Xlint:all -Werror), builds the Go
# core and joins the viewer from viewer/. A step builds the rest it needs itself, such as the
# fixture models, but runs no other step's checks: `scripts/check.sh ui` scans the fixture and runs
# the UI scenarios. Steps whose tool is missing (node, dart, Chrome, Playwright Test, ajv, the pinned
# golangci-lint, PyYAML for the wiki scripts) are
# skipped with a note; CI has all of them. The Kotlin compilers (scripts/kotlin-plugin.sh), and Lombok and an old
# TypeScript only for the tests, are downloaded at a pinned version into build/tools (scripts/check/precision.sh).
# Outputs go to build/ (git-ignored): build/fixture.html is handy for a manual look.
# The steps live in scripts/check/*.sh as functions step_<name> (a "-" in the name becomes "_"); they
# share the helpers defined here (QR-013 keeps each file at most 500 lines).
set -eu

cd "$(dirname "$0")/.."

# name|what it checks, in the order a run takes them
STEPS='go|vet, test and lint of the Go core
template|template markers, contrast and syntax of the viewer source
wiki|wiki IDs, links, sources, the links of the docs, the wiki scripts and the CI classifier
sizes|file sizes (QR-013)
same-data|test/checks/same_data.py on planted models
jvm|scan of the Java/Kotlin fixture, its model and the choice of the JDK
plain|Java and Kotlin files outside every src/<set>/{java,kotlin} folder
sets|classes several source sets of a module declare
java|the kinds of the dependencies in the head of a Java type
kotlin|Kotlin declarations and references
kotlin-exact|references between Kotlin and Java, each supported Kotlin compiler and the choice of one
kotlin-version|Kotlin code that another version read than the project declares
ts|scans of the TypeScript fixtures and the choice of TypeScript
dart|scan of the Dart fixture and the choice of the Dart SDK
golang|scan of the Go fixture and the choice of the go toolchain
classes|the dependencies of the compiled classes (--classes)
names|names with a line break in the log of a scan and in query
toolchain|the toolchain of the project, which every scan uses
format|the format of the model, older and newer models
gaps|what check says and does when a scan did not see everything
causes|why a scan is not complete and what to try
contract|the extractor contract
jdk|the JDK and the resources the core finds
build|scripts/build.sh, with and without a JDK
release|the release binary and the Homebrew formula
html|the generated HTML
arch|the architecture file, selectors and assignment precedence
rules|architecture rules and the check command
query|the query command
describe|the describe command
init|the init command
edit|edit mode, its server and how it ends
schema|the JSON Schemas of the architecture file and the reports
misuse|misuse of the command line
agents|the agent docs
mcp|the MCP server
review|the SARIF report and the check of changed files
action|the GitHub Action
browser|the viewer in headless Chrome, with the performance check
ui|the UI scenarios in test/ui
self|check.sh itself'
names=$(printf '%s\n' "$STEPS" | cut -d'|' -f1)

# The parts CI runs at the same time, of about the same duration. A step that neither list names is in the
# part rest, so CI runs a new step without a change here.
PART_KOTLIN='plain sets java kotlin kotlin-exact'
PART_OUTPUT='build release html arch rules query describe init edit schema misuse agents mcp review action browser ui'
part_steps() {
  case "$1" in
    kotlin) printf '%s\n' $PART_KOTLIN ;;
    output) printf '%s\n' $PART_OUTPUT ;;
    rest) printf '%s\n' "$names" | grep -vxF -e "$(printf '%s\n' $PART_KOTLIN $PART_OUTPUT)" ;;
    *) return 1 ;;
  esac
}

usage() { printf 'usage: scripts/check.sh [--list | --steps kotlin|output|rest] [step...]\n'; }
case "${1:-}" in
  --list) printf '%s\n' "$STEPS" | sed 's/|/	/'; exit 0 ;;
  --steps) part_steps "${2:-}" || { usage >&2; exit 2; }; exit 0 ;;
  -h|--help) usage; printf '\nSteps:\n'; printf '%s\n' "$STEPS" | sed 's/^/  /; s/|/	/'; exit 0 ;;
esac
for a in "$@"; do
  printf '%s\n' "$names" | grep -qxF -- "$a" || { usage >&2; echo "check.sh: unknown step '$a'; scripts/check.sh --list shows the steps" >&2; exit 2; }
done
WANT=$(if [ $# -eq 0 ]; then printf '%s\n' "$names"; else printf '%s\n' "$@"; fi)

OUT=build
mkdir -p "$OUT"
fail() { echo "FAIL: $*" >&2; exit 1; }
# One run per clone: the steps share build/, and a second run recompiles the classes and binaries the
# first one is using, which then fails in odd ways. A lock left by a killed run is taken over.
LOCK="$OUT/check.lock"
if ! mkdir "$LOCK" 2>/dev/null; then
  pid=$(cat "$LOCK/pid" 2>/dev/null || true)
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    fail "another scripts/check.sh (pid $pid) is running in this clone; wait for it, or run in a git worktree of its own"
  fi
  rm -rf "$LOCK"; mkdir "$LOCK"
fi
echo $$ > "$LOCK/pid"
trap 'rm -rf "$LOCK"' EXIT
trap 'exit 130' INT TERM   # so that the EXIT trap removes the lock
step() { printf '\n== %s\n' "$*"; STEP=${*%% (*}; }
. scripts/check/summary.sh

# On macOS /usr/bin/java is a stub that picks a JDK itself. dvenv would set JAVA_HOME=/usr from it, and
# the stub then spins forever instead of running the jvm extractor: use the JDK the stub would pick,
# first on the PATH, and stop when there is none of version 17 or later.
if [ "$(uname -s)" = Darwin ] && [ "$(command -v java)" = /usr/bin/java ]; then
  JDK=$(/usr/libexec/java_home 2>/dev/null) || JDK=
  spec=$( [ -z "$JDK" ] || "$JDK/bin/java" -XshowSettings:properties -version 2>&1 | sed -n 's/.*java.specification.version = //p')
  [ "${spec:-0}" -ge 17 ] 2>/dev/null \
    || fail "the java on the PATH is the macOS stub /usr/bin/java and there is no JDK 17 or later for it; install one, or put it first on the PATH"
  echo "java on the PATH is the macOS stub /usr/bin/java: using $JDK"
  PATH="$JDK/bin:$PATH"; export PATH
fi
# jdk_home: the JDK of the java on the PATH, as that java reports it. A version manager's shim (jenv,
# asdf) is a script that runs the JDK's java, so the folder above the shim is no JDK. DV_JAVA is its java.
jdk_home() { java -XshowSettings:properties -version 2>&1 | sed -n 's/^ *java\.home = //p'; }
DV_JDK=$(jdk_home)
[ -x "$DV_JDK/bin/java" ] || fail "no JDK: the java on the PATH ($(command -v java || echo none)) reports no java.home with a bin/java ('$DV_JDK')"
[ -x "$DV_JDK/bin/javac" ] || fail "no JDK: $DV_JDK, the java.home of the java on the PATH, has no bin/javac"
DV_JAVA="$DV_JDK/bin/java"

step "compile the jvm extractor"
javac -Xlint:all -Werror --release 17 -d "$OUT/classes" extractors/jvm/src/depviewer/*.java
# The steps that scan no Kotlin code do without its compiler, a download of 250 MB.
DV_KOTLIN=${DEPVIEWER_KOTLIN:-$(pwd -P)/$OUT/tools/kotlinc-2.4.0/kotlinc}   # scans Kotlin code, unless a case is about the choice (FR-052)
if printf '%s\n' "$WANT" | grep -qvxF -e go -e template -e wiki -e sizes -e same-data -e golang -e self; then
  scripts/kotlin-plugin.sh || fail "the Kotlin part of the jvm extractor could not be built (it needs three Kotlin compilers, see scripts/kotlin-plugin.sh)"
  rm -rf "$OUT/classes/kotlin" && mkdir "$OUT/classes/kotlin" && cp "$OUT"/kotlin/plugin-*.jar "$OUT/classes/kotlin/"
  [ -f "$DV_KOTLIN/lib/kotlin-compiler.jar" ] || fail "no Kotlin compiler in $DV_KOTLIN; delete build/kotlin to download it again"
fi
echo ok

step "build the Go core (spec/wiki/building-blocks/BB-016-go-scanner-core.md)"
# A clone needs Go (spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md).
GOLANGCI_VERSION=2.15.0   # for step go (QR-011); the same version as in .github/workflows/check.yml
command -v go >/dev/null 2>&1 || fail "go not installed: the scanner core is Go (see docs/quick-start.md)"
go build -o "$OUT/depviewer-go" ./cmd/depviewer
echo ok
DV_GO="$(pwd -P)/$OUT/depviewer-go"
# dvenv [VAR=value...] <command...>: runs a command in the environment of a scan in this clone, with
# DEPVIEWER_HOME set to the clone and the classes of the first step, or DV_JVM, as the jvm extractor. JAVA_HOME
# is the JDK of the java on the PATH, the last JDK candidate
# (spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md). A scan loads Go modules as the
# environment says (FR-109): here without downloads, toolchain switches and cgo, so that a model is the
# same on every machine. A case that is about them sets the variables. dv <arguments...> runs the core.
dvenv() {
  env DEPVIEWER_HOME="${DEPVIEWER_HOME:-$(pwd -P)}" DEPVIEWER_JVM_EXTRACTOR="${DV_JVM:-$(pwd -P)/$OUT/classes}" \
    JAVA_HOME="$DV_JDK" DEPVIEWER_KOTLIN="${DV_KOTLIN-}" GOPROXY="${GOPROXY:-off}" GOTOOLCHAIN="${GOTOOLCHAIN:-local}" CGO_ENABLED="${CGO_ENABLED:-0}" "$@"
}
dv() { dvenv "$DV_GO" "$@"; }
# goport <test> [VAR=value...]: runs the Go port of a fixture check in internal/arch (FR-073). It fails
# when the test skips, as it does when one of its environment variables is missing or misspelled.
goport() {
  t=$1; shift
  out=$(env "$@" go test ./internal/arch/ -run "$t" -count=1 -v 2>&1) && ! printf '%s\n' "$out" | grep -q -- '--- SKIP' \
    || { printf '%s\n' "$out"; return 1; }
}
# expect <exit code> <text in output> <check arguments...>: runs check and keeps its output in $OUT/check.log.
expect() {
  want=$1 text=$2; shift 2
  set +e; dv check "$@" > "$OUT/check.log" 2>&1; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$OUT/check.log"; fail "check $*: exit $got, expected $want"; }
  grep -q -- "$text" "$OUT/check.log" || { cat "$OUT/check.log"; fail "check $*: output lacks '$text'"; }
}

# The viewer as the core joins it from viewer/: the parts NN-name.html and NN-name.js, regular files,
# in byte order of their names (QR-013, viewerPart in internal/cli/cli.go).
VIEWER="$OUT/viewer.html"
python3 -I -c 'import os, re, sys; d = sys.argv[1]; p = [os.path.join(d, f) for f in sorted(os.listdir(d)) if re.fullmatch(r"[0-9]{2}-[a-z0-9-]+\.(html|js)", f)]; sys.stdout.buffer.write(b"".join(open(f, "rb").read() for f in p if os.path.isfile(f) and not os.path.islink(f)))' viewer > "$VIEWER"

# The optional toolchains. A step that needs one skips its cases without it.
NODE_BIN=${DEPVIEWER_NODE:-node}
HAVE_TS=; ! command -v "$NODE_BIN" >/dev/null 2>&1 || HAVE_TS=1
DART_BIN=${DEPVIEWER_DART:-dart}
HAVE_DART=; ! command -v "$DART_BIN" >/dev/null 2>&1 || HAVE_DART=1
GO_BIN=${DEPVIEWER_GO:-go}
HAVE_GO=; ! command -v "$GO_BIN" >/dev/null 2>&1 || HAVE_GO=1

. scripts/check/needs.sh
. scripts/check/basics.sh
. scripts/check/scan.sh
. scripts/check/plain.sh
. scripts/check/sets.sh
. scripts/check/kotlin.sh
. scripts/check/kotlin_names.sh
. scripts/check/kotlin_exact.sh
. scripts/check/kotlin_java.sh
. scripts/check/kotlin_version.sh
. scripts/check/kotlin_modules.sh
. scripts/check/java_types.sh
. scripts/check/golang.sh
. scripts/check/precision.sh
. scripts/check/toolchain.sh
. scripts/check/format.sh
. scripts/check/gaps.sh
. scripts/check/causes.sh
. scripts/check/core.sh
. scripts/check/build.sh
. scripts/check/rules.sh
. scripts/check/agents.sh
. scripts/check/init.sh
. scripts/check/edit.sh
. scripts/check/schema.sh
. scripts/check/review.sh
. scripts/check/viewer.sh
. scripts/check/self.sh

for n in $names; do
  f=step_$(printf %s "$n" | tr - _)
  command -v "$f" >/dev/null 2>&1 || fail "check.sh lists the step $n, but scripts/check/ defines no $f"
  # Not in an && list: there sh ignores set -e in the step's commands.
  if printf '%s\n' "$WANT" | grep -qxF -- "$n"; then "$f"; fi
done
finish_checks
