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

step "template markers"
for m in '/\*DEPS_DATA\*/null' '/\*DEPS_VIEWS\*/null'; do
  n=$(grep -c "$m" viewer.html || true)
  [ "$n" = 1 ] || fail "viewer.html must contain $m exactly once (found $n)"
done
echo ok

step "viewer contrast (spec/wiki/quality-requirements/QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen.md)"
python3 -I test/checks/viewer_contrast.py viewer.html

step "wiki IDs (spec/AGENTS.md, Commit policy)"
# The check must catch a planted duplicate before it vouches for the real wiki.
D="$OUT/wiki-ids/wiki/functional-requirements"
rm -rf "$OUT/wiki-ids" && mkdir -p "$D"
printf -- '---\nid: FR-001\n---\n' > "$D/FR-001-a.md"
python3 -I test/checks/wiki_ids.py "$OUT/wiki-ids" >/dev/null || fail "wiki_ids.py rejects a single valid page"
printf -- '---\nid: FR-001\n---\n' > "$D/FR-001-b.md"
case $(python3 -I test/checks/wiki_ids.py "$OUT/wiki-ids" || true) in
  *"duplicate id FR-001"*) ;;
  *) fail "wiki_ids.py missed a planted duplicate ID" ;;
esac
python3 -I test/checks/wiki_ids.py spec

step "file sizes (spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)"
# The check must catch planted files in a repository of its own before it vouches for this one.
F="$OUT/file-sizes"; rm -rf "$F"; mkdir -p "$F/test/checks" "$F/test/fixture"
lines() { seq "$1" > "$F/$2"; }
sizes() { git -C "$F" add -A && python3 -I test/checks/file_sizes.py "$F" 2>&1 || true; }
git -C "$F" init -q; printf 'big.txt 502\n' > "$F/test/checks/oversized.txt"
lines 500 ok.txt; lines 502 big.txt; lines 600 test/fixture/A.java; lines 600 LICENSE
case $(sizes) in ok*) ;; *) fail "file_sizes.py rejects files within the limit or excluded: $(sizes)" ;; esac
lines 501 new.txt; case $(sizes) in *"new.txt has 501 lines"*) ;; *) fail "file_sizes.py missed a new file of 501 lines" ;; esac
rm "$F/new.txt"; lines 503 big.txt; case $(sizes) in *"big.txt has 503 lines"*) ;; *) fail "file_sizes.py missed a listed file that grew" ;; esac
lines 500 big.txt; case $(sizes) in *"big.txt has 500 lines"*) ;; *) fail "file_sizes.py kept a listed file that is small enough" ;; esac
python3 -I test/checks/file_sizes.py .

step "comparison of two models (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)"
# Rule 3 of AGENTS.md and the CI job on Windows compare models through test/checks/same_data.py: it
# must pass the same data in another format or order and catch a change.
S="$OUT/same-data"; rm -rf "$S"; mkdir -p "$S"
samedata() { python3 -I test/checks/same_data.py "$@" > "$S/out" 2>&1; }
printf '{"generated": "a", "n": [1.0, true, "x"], "o": {"a": 1, "b": null}}' > "$S/first.json"
printf '{"o":{"b":null,"a":1E0},"n":[1,true,"x"],"generated":"b"}' > "$S/second.json"
samedata json "$S/first.json" "$S/second.json" || fail "same_data.py: the same data in another format differs: $(cat "$S/out")"
printf '{"format": 1, "model": {"title": "t", "generated": "a"}}' > "$S/first.json"
printf '{"format": 1, "model": {"title": "t", "generated": "b"}}' > "$S/second.json"
samedata json "$S/first.json" "$S/second.json" || fail "same_data.py: a report differs in model.generated: $(cat "$S/out")"
printf '{"format": 1, "model": {"title": "u", "generated": "b"}}' > "$S/second.json"
! samedata json "$S/first.json" "$S/second.json" || fail "same_data.py missed a change in a report's model"
printf '{"generated": "a", "n": [1.0, true, "x"], "o": {"a": 1, "b": null}}' > "$S/first.json"
for changed in '{"n": [1, 1, "x"], "o": {"a": 1, "b": null}}' '{"n": [2, true, "x"], "o": {"a": 1, "b": null}}' \
  '{"n": [1, true, "y"], "o": {"a": 1, "b": null}}' '{"n": [1, true], "o": {"a": 1, "b": null}}' '{"n": [1, true, "x"], "o": {"a": 1}}'; do
  printf '%s' "$changed" > "$S/second.json"
  ! samedata json "$S/first.json" "$S/second.json" || fail "same_data.py missed a change: $changed"
done
m() { printf '{"generated": "%s", "edgeKinds": ["uses", "call"], "nodes": [%s], "edges": [%s]}' "$1" "$2" "$3"; }
N='{"n": "m", "k": "module"}, {"n": "A", "k": "class", "p": 0, "q": "A"}, {"n": "B", "k": "class", "p": 0, "q": "B"}, {"n": "C", "k": "class", "p": 0, "q": "C"}'
m a "$N" '[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]' > "$S/linux.json"
m b '{"n": "m", "k": "module"}, {"n": "C", "k": "class", "p": 0, "q": "C"}, {"n": "B", "k": "class", "p": 0, "q": "B"}, {"n": "A", "k": "class", "p": 0, "q": "A"}' \
  '[2, 1, 1, 2, [4, 5]], [3, 2, 0, 1, [3]]' > "$S/windows.json"
samedata json-unordered "$S/linux.json" "$S/windows.json" || fail "same_data.py json-unordered: the same model in another order differs: $(cat "$S/out")"
! samedata json "$S/linux.json" "$S/windows.json" || fail "same_data.py json: another order is the same"
for changed in "$N|[1, 3, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]" "$N|[1, 2, 1, 1, [3]], [2, 3, 1, 2, [4, 5]]" \
  "$N|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 6]]" "$N|[1, 2, 0, 1, [3]]" "${N%, \{\"n\": \"C\"*}, {\"n\": \"C\", \"k\": \"class\", \"p\": 2, \"q\": \"C\"}|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]" \
  "$N, {\"n\": \"C\", \"k\": \"class\", \"p\": 0, \"q\": \"C\"}|[1, 2, 0, 1, [3]], [2, 3, 1, 2, [4, 5]]"; do
  m b "${changed%%|*}" "${changed#*|}" > "$S/windows.json"
  ! samedata json-unordered "$S/linux.json" "$S/windows.json" || fail "same_data.py json-unordered missed a change: $changed"
done
m b "$N, {\"n\": \"C\", \"k\": \"class\", \"p\": 0, \"q\": \"C\"}" '[1, 2, 0, 1, [3]]' > "$S/windows.json"
! samedata json-unordered "$S/windows.json" "$S/windows.json" && grep -q "two nodes have the key" "$S/out" || fail "same_data.py json-unordered: no error on two nodes with one key"
echo ok

step "scan fixture"
./depviewer -o "$OUT/fixture.json" test/fixture
dv -o "$OUT/fixture.html" --views test/fixture-views.json test/fixture 2>/dev/null

step "model"
python3 -I test/checks/jvm.py "$OUT/fixture.json"
# Java and Kotlin run in the jvm extractor (spec/wiki/building-blocks/BB-011-jvm-extractor.md), whose JDK is chosen
# like any toolchain: a broken DEPVIEWER_JAVA is reported and the next candidate is used.
DEPVIEWER_JAVA="$OUT/no-such-java" dv -o "$OUT/fixture-java-next.json" test/fixture > "$OUT/fixture-java-next.log" 2>&1
grep -q "^Java/Kotlin: JDK (override: $OUT/no-such-java) could not be run: .*, trying the next one$" "$OUT/fixture-java-next.log" \
  || { cat "$OUT/fixture-java-next.log"; fail "a broken DEPVIEWER_JAVA is not reported"; }
python3 -I test/checks/jvm.py "$OUT/fixture-java-next.json" >/dev/null
# A working override is used and recorded as such.
J="$(cd "$(dirname "$(command -v java)")" && pwd -P)/java"
DEPVIEWER_JAVA="$J" dv -o "$OUT/fixture-java-override.json" test/fixture > "$OUT/fixture-java-override.log" 2>&1
grep -q "^Java/Kotlin: java [0-9.]* (override: .*) for fixture$" "$OUT/fixture-java-override.log" \
  || { cat "$OUT/fixture-java-override.log"; fail "DEPVIEWER_JAVA was not used"; }
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not [x for x in a if x["language"] == "java" and x["source"] == "override"])' \
  "$OUT/fixture-java-override.json" || fail "DEPVIEWER_JAVA is not recorded as source override"
# A java on the PATH that cannot run the extractor: reported with its reason, then the JDK in JAVA_HOME.
mkdir -p "$OUT/badjava" && printf '#!/bin/sh\necho "this java is broken" >&2\nexit 1\n' > "$OUT/badjava/java" && chmod +x "$OUT/badjava/java"
PATH="$(pwd -P)/$OUT/badjava:$PATH" dv -o "$OUT/fixture-badjava.json" test/fixture > "$OUT/fixture-badjava.log" 2>&1 \
  || { cat "$OUT/fixture-badjava.log"; fail "a broken java on the PATH stopped the scan"; }
grep -qF "could not be run: this java is broken, trying the next one" "$OUT/fixture-badjava.log" || { cat "$OUT/fixture-badjava.log"; fail "the broken java on the PATH is not reported"; }
python3 -I test/checks/jvm.py "$OUT/fixture-badjava.json" >/dev/null
# If the jvm extractor fails, there is no model and check does not pass: Java and Kotlin are not optional.
rm -rf "$OUT/fixture-badkt" && cp -R test/fixture "$OUT/fixture-badkt"
printf 'package com.example.notify\n\377\376 broken\n' > "$OUT/fixture-badkt/src/main/kotlin/com/example/notify/Broken.kt"
rm -f "$OUT/fixture-badkt.json"
if dv -o "$OUT/fixture-badkt.json" "$OUT/fixture-badkt" > "$OUT/fixture-badkt.log" 2>&1; then cat "$OUT/fixture-badkt.log"; fail "a failed jvm extractor still exits 0"; fi
grep -q "^depviewer: Java/Kotlin: extractor failed for fixture (exit code [0-9]*); no model written" "$OUT/fixture-badkt.log" || { cat "$OUT/fixture-badkt.log"; fail "a failed jvm extractor is not reported"; }
[ ! -e "$OUT/fixture-badkt.json" ] || fail "a model was written although the jvm extractor failed"
set +e; dv check --rules test/fixture-architecture.json "$OUT/fixture-badkt" > "$OUT/fixture-badkt-check.log" 2>&1; got=$?; set -e
[ "$got" = 2 ] || { cat "$OUT/fixture-badkt-check.log"; fail "check with a failed jvm extractor: exit $got, expected 2"; }
# Every other way the jvm extractor can fail stops the scan too: a stand-in as the jvm extractor.
javac -Xlint:all -Werror --release 17 -d "$OUT/fakejvm" test/checks/fakejvm/JvmExtractor.java
for c in "unsupported:no supported JDK found for fixture" "describe2:the extractor speaks another contract" \
         "contract2:the extractor printed contract 2, this depviewer reads contract 1; fixture" \
         "null:the extractor printed no fragment for fixture" "broken:the extractor printed a broken fragment for fixture (\"nodes\" is not a list)"; do
  mode=${c%%:*} text=${c#*:}
  rm -f "$OUT/fakejvm.json"
  set +e
  FAKE_JVM=$mode DV_JVM="$(pwd -P)/$OUT/fakejvm" dv -o "$OUT/fakejvm.json" test/fixture > "$OUT/fakejvm.log" 2>&1; scan=$?
  FAKE_JVM=$mode DV_JVM="$(pwd -P)/$OUT/fakejvm" dv check --rules test/fixture-architecture.json test/fixture > "$OUT/fakejvm-check.log" 2>&1; chk=$?
  set -e
  [ "$scan" = 1 ] && [ "$chk" = 2 ] && [ ! -e "$OUT/fakejvm.json" ] || { cat "$OUT/fakejvm.log" "$OUT/fakejvm-check.log"; fail "jvm $mode: scan exit $scan, check exit $chk, expected 1 and 2 with no model"; }
  grep -qF "Java/Kotlin: $text" "$OUT/fakejvm.log" && grep -qF "Java/Kotlin: $text" "$OUT/fakejvm-check.log" \
    || { cat "$OUT/fakejvm.log" "$OUT/fakejvm-check.log"; fail "jvm $mode: scan or check log lacks '$text'"; }
done
# A DEPVIEWER_JAVA that logs its arguments, for the step on the JDK the core finds.
printf '#!/bin/sh\necho "$@" >> "%s"\nexec "%s" "$@"\n' "$(pwd -P)/$OUT/java-args.log" "$J" > "$OUT/logjava" && chmod +x "$OUT/logjava"
# A JRE cannot compile Java: it is reported as not supported and the next JDK is used.
if command -v jlink >/dev/null 2>&1 && [ -d "$(dirname "$(dirname "$(readlink -f "$J")")")/jmods" ]; then
  [ -x "$OUT/jre/bin/java" ] || { rm -rf "$OUT/jre"; jlink --add-modules java.se --output "$OUT/jre" >/dev/null; }
  DEPVIEWER_JAVA="$(pwd -P)/$OUT/jre/bin/java" dv -o "$OUT/fixture-jre.json" test/fixture > "$OUT/fixture-jre.log" 2>&1 \
    || { cat "$OUT/fixture-jre.log"; fail "a JRE in DEPVIEWER_JAVA stopped the scan"; }
  grep -q "^Java/Kotlin: JDK [0-9.]* (override: .*) is not supported" "$OUT/fixture-jre.log" || { cat "$OUT/fixture-jre.log"; fail "the JRE is not reported"; }
  python3 -I test/checks/jvm.py "$OUT/fixture-jre.json" >/dev/null
else
  echo "JRE case skipped: no jlink or jmods"
fi

step "TypeScript/JavaScript (spec/wiki/functional-requirements/FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler.md)"
NODE_BIN=${DEPVIEWER_NODE:-node}
if command -v "$NODE_BIN" >/dev/null 2>&1; then
  dv -o "$OUT/fixture-ts.json" test/fixture-ts
  python3 -I test/checks/typescript.py "$OUT/fixture-ts.json"
  dv -o "$OUT/fixture-ts.html" test/fixture-ts 2>/dev/null
  HAVE_TS=1
else
  echo "skipped: node not installed (set DEPVIEWER_NODE)"
  HAVE_TS=
fi

step "TypeScript monorepo (spec/wiki/functional-requirements/FR-012-link-the-modules-of-a-monorepo.md)"
if [ -n "$HAVE_TS" ]; then
  # A copy with node_modules linking the workspace packages, as `npm install` would.
  rm -rf "$OUT/fixture-ts-mono" && cp -R test/fixture-ts-mono "$OUT/fixture-ts-mono"
  mkdir -p "$OUT/fixture-ts-mono/node_modules/@acme"
  for p in core app; do ln -s "../../packages/$p" "$OUT/fixture-ts-mono/node_modules/@acme/$p"; done
  dv -o "$OUT/fixture-ts-mono.json" "$OUT/fixture-ts-mono" 2> "$OUT/fixture-ts-mono.log" || { cat "$OUT/fixture-ts-mono.log"; fail "monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$OUT/fixture-ts-mono.json"
  [ "$(grep -c "^TypeScript/JavaScript: typescript .* for " "$OUT/fixture-ts-mono.log")" = 1 ] || { cat "$OUT/fixture-ts-mono.log"; fail "expected one extractor run for both packages"; }
  # pnpm links typescript into each package's own node_modules: still one run for both.
  M="$OUT/fixture-ts-pnpm"; rm -rf "$M" && cp -R "$OUT/fixture-ts-mono" "$M"
  mkdir -p "$M/node_modules/.pnpm/typescript@5.9.3/node_modules"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript" "$M/node_modules/.pnpm/typescript@5.9.3/node_modules/typescript"
  for p in core app; do
    mkdir -p "$M/packages/$p/node_modules"
    ln -s "../../../node_modules/.pnpm/typescript@5.9.3/node_modules/typescript" "$M/packages/$p/node_modules/typescript"
  done
  dv -o "$M.json" "$M" 2> "$M.log" || { cat "$M.log"; fail "pnpm monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$M.json"
  # One run: typescript_mono.py found the links between the packages and one analysis entry for both.
  for p in app core; do
    grep -qxF "TypeScript/JavaScript: typescript 5.9.3 (project: $(pwd -P)/$M/packages/$p/node_modules/typescript) for @acme/$p" "$M.log" \
      || { cat "$M.log"; fail "pnpm: the log does not name the TypeScript of @acme/$p"; }
  done
  # One package has its own TypeScript, the other finds the same one through the PATH: one run,
  # and each package's source is recorded (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
  M="$OUT/fixture-ts-mixed"; rm -rf "$M" "$M-bin" && cp -R "$OUT/fixture-ts-mono" "$M" && mkdir -p "$M/packages/core/node_modules" "$M-bin"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript" "$M/packages/core/node_modules/typescript"
  ln -s "$(pwd -P)/extractors/typescript/node_modules/typescript/bin/tsc" "$M-bin/tsc"
  PATH="$(pwd -P)/$M-bin:$PATH" dv -o "$M.json" "$M" 2> "$M.log" || { cat "$M.log"; fail "mixed monorepo scan failed"; }
  python3 -I test/checks/typescript_mono.py "$M.json" @acme/app=path @acme/core=project
  for want in "typescript 5.9.3 (path: $(pwd -P)/extractors/typescript/node_modules/typescript) for @acme/app" \
              "typescript 5.9.3 (project: $(pwd -P)/$M/packages/core/node_modules/typescript) for @acme/core"; do
    grep -qxF "TypeScript/JavaScript: $want" "$M.log" || { cat "$M.log"; fail "mixed monorepo: log lacks '$want'"; }
  done
  [ "$(grep -c "^typescript\|^TypeScript/JavaScript: typescript" "$M.log")" = 2 ] || { cat "$M.log"; fail "mixed monorepo: expected two log lines"; }
else
  echo "skipped: node not installed (set DEPVIEWER_NODE)"
fi

step "toolchain choice (spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)"
if [ -n "$HAVE_TS" ]; then
  T="$(pwd -P)/$OUT/toolchain"; rm -rf "$T"; mkdir -p "$T"
  PINNED="$(pwd -P)/extractors/typescript/node_modules/typescript"
  # tc <copy> <text in the log> [VAR=value...]: scan a copy of the TypeScript fixture, check its model and log
  tc() {
    name=$1 want=$2; shift 2
    dvenv "$@" "$DV_GO" -o "$T/$name.json" "$T/$name" > "$T/$name.log" 2>&1 || { cat "$T/$name.log"; fail "scan of $name failed"; }
    grep -qF -- "$want" "$T/$name.log" || { cat "$T/$name.log"; fail "$name: log lacks '$want'"; }
    python3 -I test/checks/typescript.py "$T/$name.json" >/dev/null
  }
  for c in plain project old; do cp -R test/fixture-ts "$T/$c"; done
  ln -s "$PINNED" "$T/project/node_modules/typescript"
  mkdir -p "$T/old/node_modules/typescript"
  printf '{"name": "typescript", "version": "3.9.7"}' > "$T/old/node_modules/typescript/package.json"
  # The project's own supported TypeScript is used.
  tc project "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web"
  # ... and recorded in the model (spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md).
  python3 -I -c 'import json, sys; a = json.load(open(sys.argv[1]))["analysis"]; sys.exit(not (len(a) == 1 and a[0]["source"] == "project" and a[0]["version"] == "5.9.3" and "path" not in a[0]))' \
    "$T/project.json" || fail "the project's TypeScript is not recorded as source project"
  # The pinned TypeScript is installed only when it is reached: with no pinned copy at all, the
  # project's own TypeScript is used and npm ci never runs.
  H="$T/no-pinned"; mkdir -p "$H/extractors/typescript"
  cp extractors/typescript/extract.mjs extractors/typescript/package.json "$H/extractors/typescript/"
  DEPVIEWER_HOME="$H" dv -o "$H.json" "$T/project" > "$H.log" 2>&1 \
    || { cat "$H.log"; fail "scan without a pinned TypeScript failed"; }
  grep -q "npm ci" "$H.log" && { cat "$H.log"; fail "npm ci ran although the project has a supported TypeScript"; }
  grep -qF "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web" "$H.log" || { cat "$H.log"; fail "no-pinned: the project's TypeScript was not used"; }
  [ ! -e "$H/extractors/typescript/node_modules" ] || fail "the pinned TypeScript was installed"
  # An unsupported project version is reported and the next candidate is tried.
  tc old "TypeScript 3.9.7 (project: $T/old/node_modules/typescript) is not supported (needs >=5.0.0 <7.0.0), trying the next one"
  grep "for shop-web" "$T/old.log" | grep -q "(project:" && fail "the unsupported project TypeScript was used"
  # The override comes first; an unsupported override is reported and the project's own is used.
  tc project "typescript 5.9.3 (override: $PINNED) for shop-web" DEPVIEWER_TYPESCRIPT="$PINNED"
  tc project "TypeScript 3.9.7 (override: $T/old/node_modules/typescript) is not supported" DEPVIEWER_TYPESCRIPT="$T/old/node_modules/typescript"
  grep -qF "typescript 5.9.3 (project: $T/project/node_modules/typescript) for shop-web" "$T/project.log" || fail "no fallback to the project's TypeScript"
  # Then the tsc on the PATH, then the extractor's pinned copy.
  mkdir -p "$T/bin" "$T/nobin"
  ln -s "$PINNED/bin/tsc" "$T/bin/tsc"
  tc plain "typescript 5.9.3 (path: $PINNED) for shop-web" PATH="$T/bin:$PATH"
  for tool in java javac node; do ln -s "$(command -v "$tool")" "$T/nobin/$tool"; done
  if PATH="$T/nobin:/usr/bin:/bin" sh -c 'command -v tsc' >/dev/null; then
    echo "pinned case skipped: /usr/bin or /bin has a tsc"
  else
    tc plain "typescript 5.9.3 (pinned: $PINNED) for shop-web" PATH="$T/nobin:/usr/bin:/bin"
  fi
  echo ok
else
  echo "skipped: node not installed (set DEPVIEWER_NODE)"
fi

step "Dart (spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md)"
DART_BIN=${DEPVIEWER_DART:-dart}
if command -v "$DART_BIN" >/dev/null 2>&1; then
  (cd test/fixture-dart && "$DART_BIN" pub get --offline >/dev/null)   # no dependencies: works offline
  dv -o "$OUT/fixture-dart.json" test/fixture-dart 2> "$OUT/fixture-dart.log" || { cat "$OUT/fixture-dart.log"; fail "Dart scan failed"; }
  cat "$OUT/fixture-dart.log"
  python3 -I test/checks/dart.py "$OUT/fixture-dart.json"
  grep -q "^Dart: dart [0-9.]* (\(override\|path\): .*) for shop_app, shop_core" "$OUT/fixture-dart.log" || fail "the chosen Dart SDK is not reported"
  # FR-010: a broken override is reported and the next candidate is tried.
  DEPVIEWER_DART="$OUT/no-such-dart" dv -o "$OUT/fixture-dart-next.json" test/fixture-dart > "$OUT/fixture-dart-next.log" 2>&1
  grep -qF "Dart: Dart SDK (override: $OUT/no-such-dart) could not be run, trying the next one" "$OUT/fixture-dart-next.log" \
    || { cat "$OUT/fixture-dart-next.log"; fail "a broken DEPVIEWER_DART is not reported"; }
  # An SDK below the analyzer's range, if one is given (CI has none): reported as not supported.
  if [ -n "${DEPVIEWER_OLD_DART:-}" ]; then
    DEPVIEWER_DART="$DEPVIEWER_OLD_DART" dv -o "$OUT/fixture-dart-old.json" test/fixture-dart > "$OUT/fixture-dart-old.log" 2>&1
    grep -q "^Dart: Dart SDK [0-9.]* (override: .*) is not supported (needs >=3.11.0 <4.0.0), trying the next one" "$OUT/fixture-dart-old.log" \
      || { cat "$OUT/fixture-dart-old.log"; fail "an unsupported DEPVIEWER_OLD_DART is not reported"; }
  fi
  # FR-067: one note per module for the files analysis_options.yaml excludes.
  for m in shop_app shop_core; do
    [ "$(grep -c "^dart: $m: 1 file(s) skipped - excluded" "$OUT/fixture-dart.log")" = 1 ] || fail "no exclude note for module $m"
  done
  dv -o "$OUT/fixture-dart.html" test/fixture-dart 2>/dev/null
  HAVE_DART=1
else
  echo "skipped: dart not installed (set DEPVIEWER_DART)"
  HAVE_DART=
fi

step "extractor contract (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md)"
# Every extractor run of a scan, checked as DEPVIEWER_FRAGMENTS keeps it: request and raw fragment.
C="$OUT/contract"; rm -rf "$C"; mkdir -p "$C/frag"
DEPVIEWER_FRAGMENTS="$C/frag" ./depviewer -o "$C/all.json" test/fixture ${HAVE_TS:+test/fixture-ts} ${HAVE_DART:+test/fixture-dart} > "$C/scan.log" 2>&1 \
  || { cat "$C/scan.log"; fail "scan with DEPVIEWER_FRAGMENTS failed"; }
runs=0
for r in "$C"/frag/*.request.json; do
  [ -e "$r" ] || break
  python3 -I test/checks/contract.py "$r" "${r%.request.json}.fragment.json"
  runs=$((runs + 1))
done
want=1; [ -n "$HAVE_TS" ] && want=$((want + 1)); [ -n "$HAVE_DART" ] && want=$((want + 1))
[ "$runs" -ge "$want" ] || fail "expected $want extractor runs in $C/frag, found $runs"
# The checker must catch a broken fragment before it vouches for the real ones.
if [ "$runs" -gt 0 ]; then
  for R in "$C"/frag/jvm-1.request.json $(ls "$C"/frag/*.request.json | grep -v /jvm- | head -1); do   # jvm and one other
  F="${R%.request.json}.fragment.json"
  broken() {   # broken <name> <text the checker must report> <python statement on the fragment f>
    python3 -I -c 'import json,sys; f=json.load(open(sys.argv[1])); exec(sys.argv[3]); json.dump(f,open(sys.argv[2],"w"))' "$F" "$C/$1.json" "$3"
    out=$(python3 -I test/checks/contract.py "$R" "$C/$1.json" || true)
    case $out in *"$2"*) ;; *) echo "$out"; fail "contract.py missed a fragment with $1" ;; esac
  }
  broken no-contract "contract None, expected 1" 'del f["contract"]'
  broken duplicate-id "duplicate id" 'f["nodes"].append(dict(f["nodes"][-1]))'
  broken child-first "missing or after its child" 'f["nodes"].reverse()'
  broken bad-package "package entry" 'f["nodes"].insert(0, {"kind": "package", "module": "nobody", "package": "x"})'
  broken bad-kind "is not allowed" 'next(n for n in f["nodes"] if n["kind"] not in ("file", "package"))["kind"] = "widget"'
  broken bad-endpoint "is neither a node nor an external" 'f["edges"][0]["to"] = "nowhere"'
  broken bad-edge-kind "kind 'imports'" 'f["edges"][0]["kind"] = "imports"'
  broken outside "outside its file" 'n = next(n for n in f["nodes"] if n["kind"] not in ("file", "package")); n["line"] = 100000'
  broken unknown-module "unknown module" 'next(n for n in f["nodes"] if n["kind"] == "file")["module"] = "nobody"'
  broken no-path "no path" 'next(n for n in f["nodes"] if n["kind"] == "file").pop("path")'
  broken bad-lines "is not a list" 'f["edges"][0]["lines"] = 7'
  done
fi
# An extractor that speaks another major version is rejected, and the scan goes on without it.
if [ -n "$HAVE_TS" ]; then
  H="$C/home"; mkdir -p "$H/extractors/typescript"
  cat > "$H/extractors/typescript/extract.mjs" <<'JS'
const v = +(process.env.FAKE_CONTRACT || 1), describe = process.argv[2] === "--describe";
if (!describe && process.env.FAKE_NULL) { console.log("null"); process.exit(0); }
if (!describe && process.env.FAKE_PARTIAL) {   // valid nodes, then edges that are broken or null
  console.log(JSON.stringify({ contract: 1, language: "typescript", errors: 0, externals: [], edges: process.env.FAKE_PARTIAL === "null" ? null : ["oops"],
    nodes: [{ id: "f", kind: "file", path: "src/model/cart.ts", package: "src/model", loc: 9 },
            { id: "g", kind: "class", name: "Ghost", parent: "f", line: 1, loc: 1 }] }));
  process.exit(0);
}
console.log(JSON.stringify(describe
  ? { name: "fake", version: "0", contract: describe && process.env.FAKE_DESCRIBE ? 2 : 1, languages: ["typescript"],
      toolchain: { tool: "typescript", version: "5.9.3", source: process.argv[4], path: process.argv[3], supported: true } }
  : { contract: v, language: "typescript", errors: 0, nodes: [], externals: [], edges: [] }));
JS
  printf '{"name": "fake", "version": "0"}' > "$H/extractors/typescript/package.json"
  # DEPVIEWER_TYPESCRIPT gives the fake a candidate on every machine; without it, a machine with no
  # tsc on the PATH would try the pinned copy, which the fake home lacks, and never reach the fake.
  fake() { rm -f "$C/fake.json"; dvenv DEPVIEWER_HOME="$H" DEPVIEWER_TYPESCRIPT="$H/extractors/typescript" "$@" "$DV_GO" -o "$C/fake.json" test/fixture-ts > "$C/fake.log" 2>&1 || true; }
  fake FAKE_CONTRACT=2
  grep -q "^TypeScript/JavaScript: the extractor printed contract 2, this depviewer reads contract 1; shop-web, skipped$" "$C/fake.log" \
    || { cat "$C/fake.log"; fail "a fragment of contract 2 was not rejected"; }
  fake FAKE_NULL=1   # a fragment that is no object skips the run, it does not stop the scan
  grep -q "^TypeScript/JavaScript: the extractor printed no fragment for shop-web, skipped$" "$C/fake.log" && [ -s "$C/fake.json" ] \
    || { cat "$C/fake.log"; fail "a fragment that is no object was not skipped"; }
  for partial in list null; do   # a broken fragment leaves nothing behind, not even its valid nodes
    fake FAKE_PARTIAL=$partial
    grep -q "^TypeScript/JavaScript: the extractor printed a broken fragment for shop-web (.*), skipped$" "$C/fake.log" && [ -s "$C/fake.json" ] \
      || { cat "$C/fake.log"; fail "a broken fragment ($partial) was not skipped"; }
    if grep -q '"Ghost"' "$C/fake.json"; then fail "a skipped fragment ($partial) left nodes in the model"; fi
  done
  fake FAKE_DESCRIBE=1
  grep -q "^TypeScript/JavaScript: extractor fake 0 speaks contract 2, this depviewer speaks contract 1; skipped$" "$C/fake.log" \
    || { cat "$C/fake.log"; fail "an extractor of contract 2 was not rejected"; }
  grep -q "npm ci\|for shop-web" "$C/fake.log" && { cat "$C/fake.log"; fail "after a contract mismatch no other toolchain may be tried"; }
fi
echo ok

step "the JDK and the resources the core finds (spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md)"
G="$(pwd -P)/$OUT/go"; rm -rf "$G"; mkdir -p "$G/empty"
JH=$(dirname "$(dirname "$(readlink -f "$DV_JAVA")")")
# goenv [VAR=value...] <command>: the Go core's environment in a clone, with no JDK chosen yet
goenv() { env -u DEPVIEWER_JAVA -u JAVA_HOME -u DEPVIEWER_JAVA_OPTS DEPVIEWER_HOME="$(pwd -P)" DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$@"; }
# a java that logs its name and runs the real one: logjdk <folder> <name>
logjdk() { mkdir -p "$1/bin" && printf '#!/bin/sh\necho %s >> "%s"\nexec "%s" "$@"\n' "$2" "$G/which-java.log" "$DV_JAVA" > "$1/bin/java" && chmod +x "$1/bin/java"; }
# With no java on the PATH, the JDK in JAVA_HOME is used, recorded as source path.
goenv PATH="$G/empty" JAVA_HOME="$JH" "$DV_GO" -o "$G/java-home.json" test/fixture > "$G/java-home.log" 2>&1 \
  || { cat "$G/java-home.log"; fail "Go core: no scan with the JDK in JAVA_HOME"; }
python3 -I test/checks/jvm.py "$G/java-home.json" >/dev/null
python3 -I -c 'import json,sys; a=json.load(open(sys.argv[1]))["analysis"]; sys.exit(not [x for x in a if x["language"] == "java" and x["source"] == "path"])' \
  "$G/java-home.json" || fail "Go core: the JDK in JAVA_HOME is not recorded as source path"
# A JDK on the PATH comes before the one in JAVA_HOME.
logjdk "$G/path-jdk" path-jdk && logjdk "$G/home-jdk" home-jdk && rm -f "$G/which-java.log"
goenv PATH="$G/path-jdk/bin" JAVA_HOME="$G/home-jdk" "$DV_GO" -o "$G/both.json" test/fixture > "$G/both.log" 2>&1 \
  || { cat "$G/both.log"; fail "Go core: scan with a JDK on the PATH and in JAVA_HOME failed"; }
[ "$(sort -u "$G/which-java.log")" = path-jdk ] || { cat "$G/which-java.log"; fail "Go core: the JDK in JAVA_HOME was used before the one on the PATH"; }
# A broken JDK reached both ways is reported once.
mkdir -p "$G/broken-home" && ln -s "$(pwd -P)/$OUT/badjava" "$G/broken-home/bin"
set +e; goenv PATH="$(pwd -P)/$OUT/badjava" JAVA_HOME="$G/broken-home" "$DV_GO" -o "$G/broken.json" test/fixture > "$G/broken.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && [ "$(grep -c "could not be run" "$G/broken.log")" = 1 ] || { cat "$G/broken.log"; fail "Go core: a broken JDK reached both ways: exit $got, expected 1 and one report"; }
# A broken java on the PATH and no other JDK: reported, then no JDK, exit 1 and no model.
set +e; goenv PATH="$(pwd -P)/$OUT/badjava" "$DV_GO" -o "$G/none.json" test/fixture > "$G/none.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && [ ! -e "$G/none.json" ] || { cat "$G/none.log"; fail "Go core: no JDK: exit $got, expected 1 and no model"; }
grep -qF "could not be run: this java is broken, trying the next one" "$G/none.log" && grep -qF "Java/Kotlin: no supported JDK found for fixture" "$G/none.log" \
  || { cat "$G/none.log"; fail "Go core: no JDK: the broken java or the missing JDK is not reported"; }
# DEPVIEWER_JAVA_OPTS goes, word by word, before -cp on the jvm extractor's command line.
rm -f "$OUT/java-args.log"
goenv DEPVIEWER_JAVA="$(pwd -P)/$OUT/logjava" DEPVIEWER_JAVA_OPTS="-Xmx300m -Xss4m -XX:+UseSerialGC" "$DV_GO" -o "$G/opts.json" test/fixture > "$G/opts.log" 2>&1 \
  || { cat "$G/opts.log"; fail "Go core: scan with DEPVIEWER_JAVA_OPTS failed"; }
grep -q -- "^-Xmx300m -Xss4m -XX:+UseSerialGC -cp .* depviewer.JvmExtractor [^-]" "$OUT/java-args.log" || { cat "$OUT/java-args.log"; fail "Go core: DEPVIEWER_JAVA_OPTS did not reach the jvm extractor"; }
# There is no default home: a plain build names DEPVIEWER_HOME when a scan needs a resource.
for o in json html; do
  set +e; env -u DEPVIEWER_HOME -u DEPVIEWER_JVM_EXTRACTOR "$DV_GO" -o "$G/no-home.$o" test/fixture > "$G/no-home.log" 2>&1; got=$?; set -e
  [ "$got" = 1 ] && [ ! -e "$G/no-home.$o" ] && grep -q DEPVIEWER_HOME "$G/no-home.log" || { cat "$G/no-home.log"; fail "Go core: no home, -o x.$o: exit $got, expected 1, no output and a note on DEPVIEWER_HOME"; }
done
set +e; env -u DEPVIEWER_HOME DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$DV_GO" -o "$G/no-home.html" test/fixture > "$G/no-home.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && grep -q DEPVIEWER_HOME "$G/no-home.log" || { cat "$G/no-home.log"; fail "Go core: no home and no --template: exit $got, expected 1 and a note on DEPVIEWER_HOME"; }
env -u DEPVIEWER_HOME DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$DV_GO" -o "$G/jvm-only.json" test/fixture 2>/dev/null || fail "Go core: no home, but DEPVIEWER_JVM_EXTRACTOR: the scan failed"
env -u DEPVIEWER_HOME DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$DV_GO" --template viewer.html -o "$G/jvm-only.html" test/fixture 2>/dev/null || fail "Go core: no home, but --template: the scan failed"
v=$(env -u DEPVIEWER_HOME "$DV_GO" --version) || fail "Go core: --version failed without a home"
# check --model needs no home and no language toolchain (FR-072, FR-074, CON-007): an empty environment.
set +e; env -i "$DV_GO" check --model "$OUT/fixture.json" --rules test/fixture-architecture.json > "$G/no-env.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && grep -q '  error  layering  dom -> svc' "$G/no-env.log" || { cat "$G/no-env.log"; fail "Go core: check --model in an empty environment: exit $got, expected 1 and the layering violation"; }
case $v in dev*) ;; *) fail "Go core: --version of a plain build printed '$v', expected dev" ;; esac
"$DV_GO" --help | grep -q '^Docs: docs/quick-start.md' || fail "Go core: --help of a plain build does not name docs/quick-start.md (FR-077)"
echo ok

step "the wrapper in a clone (spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md)"
# A copy of the files the wrapper builds from, so a change to them stays out of the clone.
W="$(pwd -P)/$OUT/wrapper"; rm -rf "$W"; mkdir -p "$W/extractors/typescript"
cp -R depviewer go.mod files.go embed.go cmd internal src viewer.html "$W/"
cp extractors/typescript/extract.mjs extractors/typescript/package.json extractors/typescript/package-lock.json "$W/extractors/typescript/"
[ ! -d extractors/typescript/node_modules ] || ln -s "$(pwd -P)/extractors/typescript/node_modules" "$W/extractors/typescript/node_modules"
"$W/depviewer" -o "$W/before.json" test/fixture > "$W/before.log" 2>&1 || { cat "$W/before.log"; fail "wrapper: the scan in the copy failed"; }
python3 -I test/checks/jvm.py "$W/before.json" > /dev/null
# A Go file that changes the command line: the wrapper builds the binary again and runs it.
printf 'package main\n\nimport (\n\t"fmt"\n\t"os"\n)\n\nfunc init() {\n\tif len(os.Args) > 1 && os.Args[1] == "--wrapper-check" {\n\t\tfmt.Println("rebuilt")\n\t\tos.Exit(0)\n\t}\n}\n' > "$W/cmd/depviewer/wrapper_check.go"
[ "$("$W/depviewer" --wrapper-check 2>&1)" = rebuilt ] || fail "wrapper: a changed Go file did not rebuild the binary"
rm "$W/cmd/depviewer/wrapper_check.go"
[ "$("$W/depviewer" --wrapper-check 2>&1)" != rebuilt ] || fail "wrapper: a deleted Go file did not rebuild the binary"
# viewer.html, the jvm extractor and the TypeScript extractor are read from the clone, changed or not.
echo '<!-- wrapper-check -->' >> "$W/viewer.html"
awk '{ print } /public static void main\(String\[\] args\)/ { print "        System.err.println(\"wrapper-check: jvm\");" }' src/depviewer/JvmExtractor.java > "$W/src/depviewer/JvmExtractor.java"
grep -q 'wrapper-check: jvm' "$W/src/depviewer/JvmExtractor.java" || fail "wrapper: could not change JvmExtractor.java"
# DEPVIEWER_JVM_EXTRACTOR names the unchanged classes: the wrapper must drop it.
DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$W/depviewer" -o "$W/after.html" test/fixture > "$W/after.log" 2>&1 || { cat "$W/after.log"; fail "wrapper: the scan after the changes failed"; }
grep -q '<!-- wrapper-check -->' "$W/after.html" || fail "wrapper: the changed viewer.html was not used"
grep -q '^wrapper-check: jvm' "$W/after.log" || { cat "$W/after.log"; fail "wrapper: the changed jvm extractor was not used"; }
if [ -n "${HAVE_TS:-}" ]; then
  { printf 'process.stderr.write("wrapper-check: typescript\\n");\n'; cat extractors/typescript/extract.mjs; } > "$W/extractors/typescript/extract.mjs"
  "$W/depviewer" -o "$W/ts.json" test/fixture-ts > "$W/ts.log" 2>&1 || { cat "$W/ts.log"; fail "wrapper: the TypeScript scan in the copy failed"; }
  grep -q 'wrapper-check: typescript' "$W/ts.log" || { cat "$W/ts.log"; fail "wrapper: the changed TypeScript extractor was not used"; }
else
  echo "TypeScript case skipped: node not installed"
fi
echo ok

step "release binary (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)"
# The release binary for this machine, copied outside the clone and run there with no
# DEPVIEWER_HOME: it finds the viewer and the extractors only in its embedded files.
X=$(mktemp -d "${TMPDIR:-/tmp}/depviewer-release.XXXXXX")
REL_VERSION=v0.0.0-check
scripts/build-binaries.sh "$X/bin" "$REL_VERSION" "$(go env GOOS)/$(go env GOARCH)" > "$OUT/release-build.log" 2>&1 \
  || { cat "$OUT/release-build.log"; fail "release build failed"; }
REL="$X/depviewer"; mv "$X/bin/depviewer-$(go env GOOS)-$(go env GOARCH)" "$REL"
[ "$("$REL" --version)" = "$REL_VERSION" ] || fail "the release binary prints '$("$REL" --version)' for --version, expected $REL_VERSION"
# Its help links the docs at its own tag and names no file of a clone (FR-077).
"$REL" --help > "$X/help.txt" || fail "release binary: --help failed"
for d in usage.md agents.md; do
  grep -qF "https://github.com/flbaue/depviewer/blob/$REL_VERSION/docs/$d" "$X/help.txt" || { cat "$X/help.txt"; fail "release binary: --help does not link $d at $REL_VERSION"; }
done
sed "s|https://github.com/flbaue/depviewer/blob/$REL_VERSION/docs/||g" "$X/help.txt" | grep -q 'docs/' && { cat "$X/help.txt"; fail "release binary: --help names a file of a clone"; }
# Only the toolchains on the PATH, no tsc, so the pinned TypeScript is installed in the cache.
mkdir -p "$X/tools"
ln -s "$DV_JAVA" "$X/tools/java"
REL_TS=
if [ -n "$HAVE_TS" ] && command -v npm >/dev/null 2>&1; then
  if PATH=/usr/bin:/bin sh -c 'command -v tsc' >/dev/null; then
    echo "TypeScript cases skipped: /usr/bin or /bin has a tsc, so the pinned TypeScript is never reached"
  else
    REL_TS=1
    ln -s "$(command -v "$NODE_BIN")" "$X/tools/node" && ln -s "$(command -v npm)" "$X/tools/npm"
  fi
fi
[ -z "$HAVE_DART" ] || ln -s "$(command -v "$DART_BIN")" "$X/tools/dart"
# The user's npm and pub caches, so that npm ci and dart pub get need the network only the first time.
NPMC=$( [ -z "$REL_TS" ] || npm config get cache 2>/dev/null || true)
PUBC=${PUB_CACHE:-$HOME/.pub-cache}
# rel <cache> <folder> <args...>: the release binary in <folder> with an empty user cache in <cache>
# (macOS has it below HOME, so HOME moves there and the npm and pub caches are named)
rel() {
  c=$1 d=$2; shift 2
  set -- PATH="$X/tools:/usr/bin:/bin" "$REL" "$@"
  if [ "$(uname)" = Darwin ]; then set -- HOME="$c" npm_config_cache="$NPMC" PUB_CACHE="$PUBC" "$@"; else set -- XDG_CACHE_HOME="$c" "$@"; fi
  (cd "$d" && env -u DEPVIEWER_HOME -u DEPVIEWER_JVM_EXTRACTOR -u DEPVIEWER_TYPESCRIPT -u DEPVIEWER_DART -u DEPVIEWER_NODE "$@")
}
root=$(pwd -P)
for p in fixture ${REL_TS:+fixture-ts} ${HAVE_DART:+fixture-dart}; do
  rel "$X/cache" "$X" -o "$X/$p.json" "$root/test/$p" > "$X/$p.log" 2>&1 || { cat "$X/$p.log"; fail "release binary: scan of test/$p failed"; }
done
python3 -I test/checks/jvm.py "$X/fixture.json" >/dev/null
[ -z "$REL_TS" ] || python3 -I test/checks/typescript.py "$X/fixture-ts.json" >/dev/null
[ -z "$REL_TS" ] || grep -qF "(pinned: " "$X/fixture-ts.log" || { cat "$X/fixture-ts.log"; fail "release binary: the pinned TypeScript was not used"; }
[ -z "$HAVE_DART" ] || python3 -I test/checks/dart.py "$X/fixture-dart.json" >/dev/null
# One folder in the cache, named by the hash of the embedded files, with no temporary folder left.
cdir="$X/cache/depviewer"; [ "$(uname)" != Darwin ] || cdir="$X/cache/Library/Caches/depviewer"
[ "$(ls -A "$cdir" | grep -c '^[0-9a-f]\{12\}$')" = 1 ] && [ "$(ls -A "$cdir" | wc -l)" -eq 1 ] \
  || { find "$X/cache" -maxdepth 3; fail "release binary: expected one unpacked folder and no temporary folder in $cdir"; }
# Started in a clone, it uses its embedded files, not the clone's: a viewer.html with a marker and
# a TypeScript extractor that fails.
mkdir -p "$X/clone/extractors/typescript"
sed 's#</body>#<!--the clone viewer--></body>#' viewer.html > "$X/clone/viewer.html"
grep -q 'the clone viewer' "$X/clone/viewer.html" || fail "release binary: could not mark the clone's viewer"
echo 'process.exit(3)' > "$X/clone/extractors/typescript/extract.mjs"
rel "$X/cache" "$X/clone" -o "$X/clone.html" "$root/test/fixture${REL_TS:+-ts}" > "$X/clone.log" 2>&1 || { cat "$X/clone.log"; fail "release binary: scan in a clone failed"; }
grep -q 'the clone viewer' "$X/clone.html" && fail "release binary: a scan in a clone used the clone's viewer"
# Two scans started at once on an empty cache both succeed, also when both install the pinned TypeScript.
rel "$X/cache2" "$X" -o "$X/once1.json" "$root/test/fixture${REL_TS:+-ts}" > "$X/once1.log" 2>&1 & p1=$!
rel "$X/cache2" "$X" -o "$X/once2.json" "$root/test/fixture${REL_TS:+-ts}" > "$X/once2.log" 2>&1 & p2=$!
wait "$p1" || { cat "$X/once1.log"; fail "release binary: the first of two scans at once failed"; }
wait "$p2" || { cat "$X/once2.log"; fail "release binary: the second of two scans at once failed"; }
[ "$(cat "$X/once1.log" "$X/once2.log" | grep -c "npm ci, one time")" -le 1 ] || fail "release binary: npm ci ran twice"
# The Homebrew formula takes its sums from SHA256SUMS and stops when a binary is missing there.
for f in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64 windows-amd64.exe windows-arm64.exe; do
  printf '%064d  depviewer-%s\n' "$(printf %s "$f" | cksum | cut -d' ' -f1)" "$f"
done > "$X/SHA256SUMS"
scripts/formula.sh v1.2.3 "$X/SHA256SUMS" > "$X/depviewer.rb" || fail "formula.sh failed"
for f in darwin-arm64 darwin-amd64 linux-arm64 linux-amd64; do
  s=$(awk -v f="depviewer-$f" '$2 == f { print $1 }' "$X/SHA256SUMS")
  grep -A1 "download/v1.2.3/depviewer-$f\"" "$X/depviewer.rb" | grep -q "sha256 \"$s\"" || fail "formula: no sum of $f from SHA256SUMS"
done
grep -qx '  version "1.2.3"' "$X/depviewer.rb" || fail "formula: no version 1.2.3"
! command -v ruby >/dev/null || ruby -c "$X/depviewer.rb" >/dev/null || fail "formula: not valid Ruby"
grep -v linux-arm64 "$X/SHA256SUMS" > "$X/SUMS-1"
scripts/formula.sh v1.2.3 "$X/SUMS-1" > /dev/null 2>&1 && fail "formula.sh: a binary missing from SHA256SUMS was not reported"
scripts/formula.sh 1.2.3 "$X/SHA256SUMS" > /dev/null 2>&1 && fail "formula.sh: a tag without v was accepted"
rm -rf "$X"
# A plain build prints dev and the commit it was built from.
if commit=$(git rev-parse --short=7 HEAD 2>/dev/null); then
  [ "$("$DV_GO" --version)" = "dev ($commit)" ] || fail "a plain build prints '$("$DV_GO" --version)' for --version, expected 'dev ($commit)'"
fi
echo ok

step "generated html"
grep -q '/\*DEPS_DATA\*/null' "$OUT/fixture.html" && fail "data was not embedded"
grep -q '/\*DEPS_VIEWS\*/null' "$OUT/fixture.html" && fail "views were not embedded"
grep -q '"name": "Layers"' "$OUT/fixture.html" || fail "views file content missing"
# CON-008: the first lines of every generated file name the license, the copyright holder and the
# repository, and say that the license does not cover the data.
for want in 'AGPL-3.0-or-later' 'Copyright (C) 2026 Florian Bauer' 'https://github.com/flbaue/depviewer' 'the AGPL does not apply to them'; do
  head -15 "$OUT/fixture.html" | grep -qF "$want" || fail "license notice: \"$want\" missing from the first lines"
done
echo ok

step "architecture file (spec/wiki/functional-requirements/FR-026-read-the-architecture-file.md)"
# expect <exit code> <text in output> <check arguments...>
expect() {
  want=$1 text=$2; shift 2
  set +e; dv check "$@" > "$OUT/check.log" 2>&1; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$OUT/check.log"; fail "check $*: exit $got, expected $want"; }
  grep -q -- "$text" "$OUT/check.log" || { cat "$OUT/check.log"; fail "check $*: output lacks '$text'"; }
}
A="$OUT/arch"; rm -rf "$A"; mkdir -p "$A/project"
expect 0 'no rules' --rules test/fixture-views.json test/fixture
cp test/fixture-views.json "$A/project/architecture.json"
expect 0 'no rules' "$A/project"
expect 2 'architecture.json' "$A"
expect 2 'needs --rules' --model "$OUT/fixture.json"
printf '{"version": 2, "views": []}' > "$A/v2.json"
expect 2 'version 2 is not supported' --rules "$A/v2.json" test/fixture
printf '{"version": 1, "future": {"x": 1}, "views": [{"id": "a", "name": "A", "groups": [], "assign": {}, "match": [], "rules": [], "later": true}]}' > "$A/unknown.json"
expect 0 'no rules' --rules "$A/unknown.json" test/fixture
printf '{"views": [{"id": "a", "rules": [{"kind": "layers"}]}]}' > "$A/rules.json"
expect 2 'view "a": rule 1: "id" is required' --rules "$A/rules.json" test/fixture
# A group with the empty id is invalid: "" in assign means "explicitly ungrouped" (ISS-016).
printf '{"views": [{"id": "v", "groups": [{"id": "", "match": ["package:com.example.domain.**"]}, {"id": "s"}], "rules": [{"id": "r", "kind": "forbid", "from": "s", "to": ""}]}]}' > "$A/empty-group.json"
expect 2 'a group id must not be empty' --rules "$A/empty-group.json" --model "$OUT/fixture.json"
printf '{"views": ' > "$A/broken.json"
expect 2 'invalid JSON' --rules "$A/broken.json" test/fixture
set +e; dv -o "$A/v2.html" --views "$A/v2.json" test/fixture > "$OUT/check.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && grep -q 'version 2 is not supported' "$OUT/check.log" || { cat "$OUT/check.log"; fail "--views accepted version 2"; }
# --views rejects an invalid architecture file as check does: exit 1 and no viewer (FR-073).
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "layer", "severity": "high"}]}]}' > "$A/rule-kind.json"
# A missing kind or level and a null in edgeKinds are reported like any wrong value.
printf '{"views": [{"id": "v", "rules": [{"id": "r"}]}]}' > "$A/no-kind.json"
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "no-cycles"}]}]}' > "$A/no-level.json"
printf '{"views": [{"id": "v", "rules": [{"id": "r", "kind": "no-cycles", "level": "package", "edgeKinds": [null]}]}]}' > "$A/null-kind.json"
expect 2 'rule "r": unknown kind "null"' --rules "$A/no-kind.json" test/fixture
expect 2 'rule "r": "level" must be package, file or type' --rules "$A/no-level.json" test/fixture
expect 2 'rule "r": unknown dependency kind "null" in "edgeKinds"' --rules "$A/null-kind.json" test/fixture
printf '{"views": [{"id": "L\366sung", "groups": []}]}' > "$A/latin1.json"
mkdir -p "$A/folder.json"
printf '{"views": [{"id": "v", "groups": [{"id": "one", "match": ["path:src/*/com/**", "path:*.java"]}, {"id": "main", "match": ["path:**/Main.java"]}]}]}' > "$A/globs.json"
# An unreadable file, unless run as root, which reads it anyway.
locked=; if [ "$(id -u)" != 0 ]; then printf '{"views": []}' > "$A/locked.json" && chmod 000 "$A/locked.json" && locked=locked; fi
for f in rule-kind no-kind no-level null-kind latin1 folder missing broken empty-group $locked; do
  rm -f "$A/$f.html"
  set +e; dv -o "$A/$f.html" --views "$A/$f.json" test/fixture > "$OUT/check.log" 2>&1; got=$?; set -e
  [ "$f" != locked ] || chmod 644 "$A/locked.json"   # an unreadable file in build/ stops tools that copy the tree, such as gremlins
  want=1; [ "$f" != missing ] || want=2   # a file that does not exist is an invalid argument (FR-078)
  [ "$got" = "$want" ] && [ ! -e "$A/$f.html" ] || { cat "$OUT/check.log"; fail "--views $f.json: exit $got, expected $want and no viewer"; }
done
[ -n "$locked" ] || echo "unreadable --views file skipped: root reads it anyway"
dv -o "$A/globs.html" --views "$A/globs.json" test/fixture > "$OUT/check.log" 2>&1 || { cat "$OUT/check.log"; fail "--views globs.json failed"; }
grep -q '"matched":{[^}]*Main.java":"main"' "$A/globs.html" || fail "--views: path:**/Main.java selected nothing"
echo ok

step "selectors (spec/wiki/functional-requirements/FR-027-select-code-by-patterns.md)"
# The selectors on the scanned fixture models (TestSelectorCheckFixture). go test runs in
# internal/arch, so the paths it gets are absolute.
if [ -n "$HAVE_TS" ]; then
  goport TestSelectorCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_MODEL_TS="$(pwd -P)/$OUT/fixture-ts.json" \
    || fail "the selectors on the fixture models failed"
else
  goport TestSelectorCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" || fail "the selectors on the fixture model failed"
  echo "folder-based packages skipped: node not installed"
fi
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", "klass:Foo"]}]}]}' > "$A/badsel.json"
expect 2 'group "g": unknown selector kind "klass"' --rules "$A/badsel.json" test/fixture
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": "package:com.**"}]}]}' > "$A/badmatch.json"
expect 2 '"match" must be an array of strings' --rules "$A/badmatch.json" test/fixture
printf '{"views": [{"id": "a", "groups": [{"id": "g", "match": ["package:com.**", "!type:**Test"]}]}]}' > "$A/goodsel.json"
expect 0 'no rules' --rules "$A/goodsel.json" test/fixture
echo ok

step "assignment precedence (spec/wiki/functional-requirements/FR-028-decide-each-elements-group-by-precedence.md)"
# Precedence and overlaps on the scanned fixture with its architecture file (TestAssignCheckFixture).
goport TestAssignCheckFixture DEPVIEWER_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_ARCH="$(pwd -P)/test/fixture-architecture.json" \
  || fail "the assignment precedence on the fixture failed"
expect 1 'layering' --rules test/fixture-architecture.json test/fixture
grep -q "warning  overlap" "$OUT/check.log" && { cat "$OUT/check.log"; fail "overlap reported for test/fixture-architecture.json"; }
# The viewer places every element where check does (FR-041): TestDecideCases writes 300 random views
# with the groups the core gives each element, and the viewer's decide() must agree.
goport TestDecideCases DEPVIEWER_DECIDE_MODEL="$(pwd -P)/$OUT/fixture.json" DEPVIEWER_DECIDE_OUT="$(pwd -P)/$OUT/decide-cases.json" \
  || fail "TestDecideCases failed"
if command -v node >/dev/null 2>&1; then
  node test/checks/viewer_decide.mjs viewer.html "$OUT/fixture.json" "$OUT/decide-cases.json"
else
  echo "viewer comparison skipped: node not installed"
fi
sed 's/@interface//' test/fixture-architecture.json > "$A/overlap.json"
expect 1 'warning  overlap  T:fixture:com.example.infra.InMemoryOrderRepository  selected by dom and by infra through F:fixture:src/main/java/com/example/infra/InMemoryOrderRepository.java, goes to dom (view layers)' --rules "$A/overlap.json" test/fixture
[ "$(grep -c "warning  overlap" "$OUT/check.log")" = 1 ] || { cat "$OUT/check.log"; fail "expected exactly one overlap warning"; }
expect 1 'goes to dom' --rules "$A/overlap.json" --model "$OUT/fixture.json"
echo ok

step "architecture rules (spec/wiki/functional-requirements/FR-029-check-the-code-against-architecture-rules.md)"
# variant <name>: a fresh copy of the fixture in $R/<name>, to add or change code for one case.
R="$OUT/rules"; rm -rf "$R"; mkdir -p "$R"
variant() { cp -R test/fixture "$R/$1"; }
# rules <file> <rules JSON>: test/fixture-architecture.json with its rules replaced.
rules() { python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a["views"][0]["rules"]=json.loads(sys.argv[2]); json.dump(a,open(sys.argv[1],"w"),indent=1)' "$1" "$2"; }
count() { grep -c -- "$1" "$OUT/check.log" || true; }
LAYER_LINE='src/main/java/com/example/domain/Order.java:25  error  layering  dom -> svc'

# FR-030: the only layering violation is Order.total() -> PriceCalculator.gross; ungrouped notify code
# (Notifications.kt -> Order, Main -> NotificationService) gives none in either direction.
expect 1 "$LAYER_LINE" --rules test/fixture-architecture.json test/fixture
[ "$(count '  layering  ')" = 1 ] || { cat "$OUT/check.log"; fail "FR-030: expected exactly one layering violation"; }
grep -A1 -- "$LAYER_LINE" "$OUT/check.log" | grep -q '^    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)$' \
  || { cat "$OUT/check.log"; fail "FR-037: reference line missing under the layering violation"; }
rules "$R/strict.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "strict": true}]'
expect 1 'InMemoryOrderRepository.java:[0-9]*  error  layering  infra -> dom' --rules "$R/strict.json" test/fixture
# Fields that a rule's kind does not use are ignored (FR-026), also when they hold no strings.
rules "$R/unused.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "from": [true], "groups": [1]}]'
expect 1 "$LAYER_LINE" --rules "$R/unused.json" test/fixture

# FR-031: domain-pure reports no JDK type; a non-java.* external from the domain gives one violation.
grep -q '  domain-pure  dom -> (external)' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-031: domain-pure reported a JDK type"; }
variant ext
printf 'package com.example.domain;\n\nclass Xml {\n    String ns() {\n        return javax.xml.XMLConstants.XML_NS_URI;\n    }\n}\n' > "$R/ext/src/main/java/com/example/domain/Xml.java"
expect 1 'Xml.java:5  error  domain-pure  dom -> (external)' --rules test/fixture-architecture.json "$R/ext"
[ "$(count '  domain-pure  dom -> (external)')" = 1 ] || { cat "$OUT/check.log"; fail "FR-031: expected one domain-pure violation for javax.xml"; }
rules "$R/forbid.json" '[{"id": "no-app-infra", "kind": "forbid", "from": "app", "to": "infra"}, {"id": "split", "kind": "independent", "groups": ["app", "infra"]}]'
expect 1 'Main.java:14  error  no-app-infra  app -> infra' --rules "$R/forbid.json" test/fixture
grep -q 'Main.java:14  error  split  app -> infra' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-031: independent missed app -> infra"; }

# FR-032: exactly one package cycle, domain and service.
expect 1 'no-pkg-cycles' --rules test/fixture-architecture.json test/fixture
[ "$(count '  no-pkg-cycles  ')" = 1 ] || { cat "$OUT/check.log"; fail "FR-032: expected exactly one package cycle"; }
grep -q '  error  no-pkg-cycles  cycle com.example.domain, com.example.service$' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-032: cycle members"; }

# FR-033: a new package without a group is reported.
variant misc
mkdir -p "$R/misc/src/main/java/com/example/misc"
printf 'package com.example.misc;\n\npublic class Util {\n}\n' > "$R/misc/src/main/java/com/example/misc/Util.java"
rules "$R/ungrouped.json" '[{"id": "all-grouped", "kind": "no-ungrouped"}]'
expect 1 'error  all-grouped  package com.example.misc is in no group' --rules "$R/ungrouped.json" "$R/misc"
rules "$R/ungrouped-scope.json" '[{"id": "all-grouped", "kind": "no-ungrouped", "scope": "package:com.example.notify.**"}]'
expect 1 'all-grouped  package com.example.notify is in no group' --rules "$R/ungrouped-scope.json" "$R/misc"
grep -q 'com.example.misc' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-033: scope ignored"; }

# FR-034: a violating reference in src/test/ is reported only with "tests": true.
variant tests
printf 'package com.example.domain;\n\nclass PriceTest {\n    double gross() {\n        return com.example.service.PriceCalculator.gross(1);\n    }\n}\n' > "$R/tests/src/test/java/com/example/domain/PriceTest.java"
expect 1 "$LAYER_LINE" --rules test/fixture-architecture.json "$R/tests"
grep -q 'PriceTest' "$OUT/check.log" && { cat "$OUT/check.log"; fail "FR-034: a test source was checked"; }
rules "$R/tests.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "tests": true}]'
expect 1 'src/test/java/com/example/domain/PriceTest.java:5  error  layering  dom -> svc' --rules "$R/tests.json" "$R/tests"

# FR-029: edgeKinds, severity and --fail-on.
rules "$R/kinds.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "edgeKinds": ["extends", "implements"]}]'
expect 0 'errors: 0,' --rules "$R/kinds.json" test/fixture
rules "$R/warn.json" '[{"id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"], "severity": "warning"}]'
expect 0 'Order.java:25  warning  layering  dom -> svc' --rules "$R/warn.json" test/fixture
expect 1 'warning  layering' --rules "$R/warn.json" --fail-on warning test/fixture
expect 0 'error  layering' --rules test/fixture-architecture.json --fail-on never test/fixture
rules "$R/badrule.json" '[{"id": "x", "kind": "layers", "order": ["app", "nope"]}]'
expect 2 'rule "x": unknown group "nope"' --rules "$R/badrule.json" test/fixture
rules "$R/badkind.json" '[{"id": "x", "kind": "sideways"}]'
expect 2 'rule "x": unknown kind "sideways"' --rules "$R/badkind.json" test/fixture
rules "$R/nokinds.json" '[{"id": "x", "kind": "forbid", "from": "app", "to": "dom", "edgeKinds": []}]'
expect 2 'rule "x": "edgeKinds" needs at least 1 entry' --rules "$R/nokinds.json" test/fixture
rules "$R/pipe.json" '[{"id": "a|b", "kind": "forbid", "from": "app", "to": "dom"}]'
expect 2 'must not contain "|"' --rules "$R/pipe.json" test/fixture
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); a["views"].append(a["views"][0]); json.dump(a,open(sys.argv[1],"w"))' "$R/dupview.json"
expect 2 'view id "layers" is used twice' --rules "$R/dupview.json" test/fixture

# --views embeds the violations check reports, for every rule option (FR-073): strict, tests (on
# the variant with a violating test), edgeKinds, severity, a no-ungrouped scope, and no-cycles at
# each level and within a group. The fixture has no file or type cycle, so the variant cycles adds
# one in domain.
variant cycles
printf 'package com.example.domain;\n\nclass CycA {\n    CycB b;\n}\n' > "$R/cycles/src/main/java/com/example/domain/CycA.java"
printf 'package com.example.domain;\n\nclass CycB {\n    CycA a;\n}\n' > "$R/cycles/src/main/java/com/example/domain/CycB.java"
rules "$R/options.json" '[{"id": "files", "kind": "no-cycles", "level": "file"}, {"id": "types", "kind": "no-cycles", "level": "type", "tests": true}, {"id": "in-dom", "kind": "no-cycles", "level": "type", "within": "dom"}, {"id": "calls", "kind": "forbid", "from": "dom", "to": "svc", "edgeKinds": ["call"], "severity": "warning"}]'
for c in strict:test/fixture unused:test/fixture tests:"$R/tests" kinds:test/fixture warn:test/fixture ungrouped-scope:test/fixture options:"$R/cycles"; do
  f=${c%%:*}; p=${c#*:}
  dv -o "$R/$f.html" --views "$R/$f.json" "$p" 2>/dev/null
  set +e; dv check --format json --rules "$R/$f.json" "$p" > "$R/$f-report.json" 2>/dev/null; set -e
  python3 -I test/checks/embedded_violations.py "$R/$f.html" "$R/$f-report.json" || fail "--views $f.json embeds other violations than check reports"
done
for r in files types in-dom calls; do
  grep -q "\"rule\":\"$r\"" "$R/options.html" || fail "--views: no violation of $r embedded"
done
grep -q 'PriceTest' "$R/tests-report.json" || fail "--views tests.json: the case has no violation in a test"
echo ok

step "check command (spec/wiki/functional-requirements/FR-035-run-the-check-from-the-command-line-and-in-ci.md)"
# FR-036: exit 1 on the fixture; architecture.json found in the project root; --view; invalid arguments.
expect 1 'layering' --rules test/fixture-architecture.json test/fixture
variant root
cp test/fixture-architecture.json "$R/root/architecture.json"
expect 1 "$LAYER_LINE" "$R/root"
expect 2 'needs --rules' --model "$OUT/fixture.json"
expect 1 'layering' --rules test/fixture-architecture.json --view layers --model "$OUT/fixture.json"
expect 2 'no view "nope"' --rules test/fixture-architecture.json --view nope --model "$OUT/fixture.json"
expect 2 'unknown option --nope' --rules test/fixture-architecture.json --nope test/fixture
expect 2 '--format must be text or json' --rules test/fixture-architecture.json --format xml test/fixture
expect 2 '--fail-on must be error, warning or never' --rules test/fixture-architecture.json --fail-on all test/fixture
# FR-036: a name-based error violation from Kotlin code fails the check; FR-038: exact is false for it.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; v["groups"].append({"id": "notify", "name": "Notify", "color": "#3a86ff", "match": ["package:com.example.notify.**"]}); v["rules"]=[{"id": "notify-no-domain", "kind": "forbid", "from": "notify", "to": "dom"}]; json.dump(a,open(sys.argv[1],"w"))' "$R/kotlin.json"
expect 1 'Notifications.kt:[0-9]*  error  notify-no-domain  notify -> dom' --rules "$R/kotlin.json" test/fixture
# json <out> <check arguments...>: the JSON report, which must exit 1 like the text one.
json() { o=$1; shift; set +e; dv check --format json "$@" > "$o" 2>/dev/null; got=$?; set -e; [ "$got" = 1 ] || fail "check --format json $*: exit $got, expected 1"; }
json "$R/kotlin-report.json" --rules "$R/kotlin.json" test/fixture
json "$R/dir.json" --rules test/fixture-architecture.json test/fixture
json "$R/model.json" --rules test/fixture-architecture.json --model "$OUT/fixture.json"
# FR-038: fingerprints ignore line numbers.
variant moved
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("    // Deliberate upward", "\n    // Deliberate upward"))' "$R/moved/src/main/java/com/example/domain/Order.java"
json "$R/moved.json" --rules test/fixture-architecture.json "$R/moved"
# FR-011: exact follows the model's provenance, here a Kotlin entry that claims exact resolution.
python3 -I -c 'import json,sys; m=json.load(open(sys.argv[1])); [a.update(exact=True) for a in m["analysis"] if a["language"] == "kotlin"]; json.dump(m,open(sys.argv[2],"w"))' "$OUT/fixture.json" "$R/kotlin-exact-model.json"
json "$R/kotlin-exact.json" --rules "$R/kotlin.json" --model "$R/kotlin-exact-model.json"
python3 -I test/checks/rules.py "$R/dir.json" "$R/model.json" "$R/moved.json" "$R/kotlin-report.json" "$R/kotlin-exact.json"
# FR-039: --update-baseline, then everything is baselined; a removed reference shows as resolved.
expect 0 'wrote 3 fingerprints' --rules test/fixture-architecture.json --baseline "$R/baseline.json" --update-baseline test/fixture
expect 0 'errors: 0, warnings: 0, baselined: 3, resolved: 0' --rules test/fixture-architecture.json --baseline "$R/baseline.json" test/fixture
grep -q '  error  layering  dom -> svc  baselined$' "$OUT/check.log" || { cat "$OUT/check.log"; fail "FR-039: layering violation not baselined"; }
variant fixed
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("return PriceCalculator.gross(net);", "return net;"))' "$R/fixed/src/main/java/com/example/domain/Order.java"
expect 0 'resolved  layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)' --rules test/fixture-architecture.json --baseline "$R/baseline.json" "$R/fixed"
expect 2 '--update-baseline needs --baseline' --rules test/fixture-architecture.json --update-baseline test/fixture
# A baseline holds all views: checking one view leaves the others' entries alone.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); w=json.loads(json.dumps(a["views"][0])); w["id"]="second"; a["views"].append(w); json.dump(a,open(sys.argv[1],"w"))' "$R/two.json"
expect 0 'wrote 6 fingerprints' --rules "$R/two.json" --baseline "$R/two-baseline.json" --update-baseline test/fixture
expect 0 'resolved: 0' --rules "$R/two.json" --view layers --baseline "$R/two-baseline.json" test/fixture
expect 0 'wrote 3 fingerprints' --rules "$R/two.json" --view layers --baseline "$R/two-baseline.json" --update-baseline test/fixture
[ "$(grep -c '"second|' "$R/two-baseline.json")" = 3 ] || { cat "$R/two-baseline.json"; fail "--update-baseline --view dropped another view's entries"; }
# FR-037: a violation with several lines lists them all.
rules "$R/lines.json" '[{"id": "svc-dom", "kind": "forbid", "from": "svc", "to": "dom"}]'
expect 1 'OrderService.java:17,18  error  svc-dom  svc -> dom' --rules "$R/lines.json" test/fixture
# A broken model is invalid input, not a failing check.
for m in '{"nodes":[{"n":"x"}],"edges":[]}' '{"nodes":["a"],"edges":[]}' '{"nodes":[{"n":"x","k":"module"}],"edges":[[0,5,0,1]]}' \
         '{"nodes":[{"n":"x","k":"module"},{"n":"f","k":"file","p":0,"path":""}],"edges":[]}' \
         '{"nodes":[{"n":"x","k":"module"},{"n":"f","k":"file","p":0,"path":5}],"edges":[]}' \
         '{"nodes":[{"n":"x","k":"module","q":5}],"edges":[]}' '{"nodes":[{"n":"x","k":"module"}],"edges":[],"edgeKinds":[1]}' \
         '{"nodes":[{"n":"x","k":"module"}],"edges":[],"edgeKinds":["uses","uses"]}'; do
  printf '%s' "$m" > "$R/bad-model.json"
  expect 2 'not a depviewer model' --rules test/fixture-architecture.json --model "$R/bad-model.json"
done
# --out writes the viewer with the resolved view and its violations.
expect 1 'layering' --rules test/fixture-architecture.json --out "$R/check.html" test/fixture
grep -q '"violations":\[{"rule":"layering"' "$R/check.html" || fail "--out: violations not embedded"
grep -q '"matched":{' "$R/check.html" || fail "--out: pattern assignments not embedded"
echo ok

step "query (spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)"
Q="$OUT/query"; rm -rf "$Q"; mkdir -p "$Q"
# qx <exit code> <file> <query arguments...>: runs a query, keeps its output in $Q/<file> and checks the exit code.
qx() {
  want=$1 name=$2; shift 2
  set +e; dv query "$@" > "$Q/$name" 2> "$Q/$name.err"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$Q/$name" "$Q/$name.err"; fail "query $*: exit $got, expected $want"; }
}
FM="$OUT/fixture.json"
D=package:com.example.domain
qx 0 path.json path $D package:com.example.service --model "$FM" --format json
qx 0 dependents.json dependents $D --model "$FM" --format json
qx 0 deps-notests.json dependencies $D --no-tests --model "$FM" --format json
qx 0 deps-scan-notests.json dependencies $D --no-tests --format json test/fixture
qx 0 deps.json dependencies $D --model "$FM" --format json
qx 0 deps-file.json dependencies $D --no-tests --level file --model "$FM" --format json
qx 0 collection.json dependents ext:java.util.Collection --model "$FM" --format json
qx 0 cycles.json cycles --level package --model "$FM" --format json
qx 1 nopath.json path package:com.example.service package:com.example.app --model "$FM" --format json
python3 -I test/checks/query.py "$Q"
qx 0 path.txt path $D package:com.example.service --model "$FM"
grep -qx 'com.example.domain -> com.example.service' "$Q/path.txt" \
  && grep -qx '  com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double)  call  src/main/java/com/example/domain/Order.java:[0-9]*' "$Q/path.txt" \
  || { cat "$Q/path.txt"; fail "query path: text output"; }
qx 1 nopath.txt path package:com.example.service package:com.example.app --model "$FM"
grep -qx 'no path from package:com.example.service to package:com.example.app' "$Q/nopath.txt" || { cat "$Q/nopath.txt"; fail "query path: no path text"; }
qx 2 nothing.txt dependents package:com.example.nothing --model "$FM"
grep -q 'selects nothing' "$Q/nothing.txt.err" || { cat "$Q/nothing.txt.err"; fail "query: a selector that selects nothing"; }
qx 2 cp.txt dependents $D --cp x.jar --model "$FM"
grep -q -- '--cp only applies when query scans project directories' "$Q/cp.txt.err" || { cat "$Q/cp.txt.err"; fail "query: --cp with --model"; }
# --no-tests on a model drops what only test code makes, as a scan with --no-tests does.
qx 0 junit.txt dependents ext:org.junit.jupiter.api --model "$FM"
for w in model scan; do
  if [ $w = model ]; then qx 2 junit-$w.txt dependents ext:org.junit.jupiter.api --no-tests --model "$FM"
  else qx 2 junit-$w.txt dependents ext:org.junit.jupiter.api --no-tests test/fixture; fi
  grep -q '"ext:org.junit.jupiter.api" selects nothing' "$Q/junit-$w.txt.err" || { cat "$Q/junit-$w.txt.err"; fail "query --no-tests on a $w: JUnit still selectable"; }
done
qx 2 broken.txt cycles --model "$Q/nothing.txt.err"
grep -q 'not a depviewer model\|cannot read\|invalid' "$Q/broken.txt.err" || { cat "$Q/broken.txt.err"; fail "query: a broken model"; }
echo ok

step "misuse of the command line (spec/wiki/functional-requirements/FR-078-reject-misuse-of-the-command-line-with-exit-code-2.md)"
M="$(pwd -P)/$OUT/misuse"; rm -rf "$M"; mkdir -p "$M/run" "$M/empty"; touch "$M/empty/README.md"
fx="$(pwd -P)/test/fixture"
# mx <exit code> <text> <arguments...>: runs the core in $M/run, which must stay empty unless it exits 0.
mx() {
  want=$1 text=$2; shift 2
  set +e; (DEPVIEWER_HOME="$(pwd -P)" DV_JVM="$(pwd -P)/$OUT/classes"; cd "$M/run" && dv "$@") > "$M/out.log" 2>&1; got=$?; set -e
  [ "$got" = "$want" ] && grep -qF -- "$text" "$M/out.log" || { cat "$M/out.log"; fail "depviewer $*: exit $got, expected $want and '$text'"; }
  [ "$want" = 0 ] || [ -z "$(ls -A "$M/run")" ] || { ls -A "$M/run"; fail "depviewer $*: wrote a file"; }
}
mx 2 'unknown option --bogus' --bogus "$fx"
mx 2 '-o needs a value' -o
mx 2 'unknown command "helpp" (check, query, or a folder to scan)' helpp
mx 2 'the output file must end in .html, .htm or .json' -o x.txt --no-tests "$fx"
mx 2 'not a directory: /nonexistent' "$fx" /nonexistent
mx 2 '--views /nonexistent.json: no such file' --views /nonexistent.json "$fx"
mx 2 '--template /nonexistent.html: no such file' --template /nonexistent.html "$fx"
mx 2 'the viewer file must end in .html or .htm' check --out report.json --rules "$(pwd -P)/test/fixture-architecture.json" "$fx"
mx 1 'no source files found' "$M/empty"
mx 1 'cannot write /nonexistent/x.html: ' -o /nonexistent/x.html --no-tests "$fx"
mx 0 '-> ' -o deps.JSON --no-tests "$fx"
head -c1 "$M/run/deps.JSON" | grep -q '{' || fail "-o deps.JSON did not write the model"
mx 0 '-> ' -o deps.htm --no-tests "$fx"
grep -q '<html' "$M/run/deps.htm" || fail "-o deps.htm did not write the viewer"
mx 0 '-> ' -o out.html --no-tests "$fx"
dv query dependents package:com.example.domain test/fixture > "$M/query.log" 2>&1 || { cat "$M/query.log"; fail "query on a scan failed"; }
grep -q '^[0-9]* types, [0-9]* members' "$M/query.log" || { cat "$M/query.log"; fail "query printed no summary of its scan"; }
grep -q 'depviewer-check\| -> /' "$M/query.log" && { cat "$M/query.log"; fail "query names its temporary model"; }
echo ok

step "agent docs (spec/wiki/functional-requirements/FR-046-document-depviewer-for-ai-agents.md)"
# The workflow of docs/agents.md on a copy of the fixture: a baseline before the change, a change
# that adds a dependency from service to infra, then check and query as the page shows them. Each
# command runs word for word as the page has it, with `depviewer` replaced by the core under test, and
# the output the page shows for it must match (test/checks/agent_doc.py).
AG="$OUT/agents"; rm -rf "$AG"; mkdir -p "$AG"
cp -R test/fixture "$AG/shop"; cp test/fixture-architecture.json "$AG/shop/architecture.json"
# page <want exit> <command>: fails unless docs/agents.md has the command on a line of its own, then
# runs it in the copy and checks its exit code and the page's sample of its output.
page() {
  want=$1 cmd=$2
  grep -qxF "$cmd" docs/agents.md || fail "docs/agents.md does not show: $cmd"
  case $cmd in depviewer\ *) run="dv ${cmd#depviewer }" ;; *) run=$cmd ;; esac
  # dvenv finds the clone from the current folder, so fix its paths before the cd.
  set +e; (DEPVIEWER_HOME="$(pwd -P)" DV_JVM="${DV_JVM:-$(pwd -P)/$OUT/classes}"; cd "$AG/shop" && eval "$run") > "$AG/out.txt" 2> "$AG/err.txt"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$AG/out.txt" "$AG/err.txt"; fail "docs/agents.md: $cmd: exit $got, expected $want"; }
  python3 -I test/checks/agent_doc.py docs/agents.md "$cmd" "$AG/out.txt" || fail "docs/agents.md: the output of $cmd"
  printf '%s\n' "$cmd" >> "$AG/ran.txt"
}
page 0 'depviewer check --baseline before.json --update-baseline .'
page 0 'depviewer -o deps.json .'
page 0 'cp deps.json deps-before.json'
page 1 'depviewer query path package:com.example.service package:com.example.infra --model deps.json'
grep -qx 'no path from package:com.example.service to package:com.example.infra' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: no path"; }
python3 -I -c 'import sys; p=sys.argv[1]; s=open(p).read(); open(p,"w").write(s.replace("        repository.save(order);\n", "        repository.save(order);\n        new com.example.infra.InMemoryOrderRepository().save(order);\n"))' "$AG/shop/src/main/java/com/example/service/OrderService.java"
page 0 'depviewer -o deps.json .'
page 1 'depviewer check --model deps.json --rules architecture.json --baseline before.json --format json > report.json'
python3 -I -c '
import json, sys
r = json.load(open(sys.argv[1]))
new = sorted((v["rule"], v.get("from", {}).get("key", "")) for v in r["violations"] if not v["baselined"])
want = [("layering", "T:fixture:com.example.service.OrderService"), ("no-pkg-cycles", "")]
assert new == want, new
assert r["summary"]["resolved"] == 1, r["summary"]
' "$AG/shop/report.json" || fail "docs/agents.md: the report does not show the added violations"
if command -v jq > /dev/null; then
  page 0 "jq '.violations[] | select(.baselined | not) | {rule, from: .from.q, to: .to.q, members: [.members[]?.q], path: .from.path, lines}' report.json"
  grep -q '"from": "com.example.service.OrderService.place(String)"' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: jq filter"; }
else
  [ -z "${CI:-}" ] || fail "jq is not installed, CI must run the jq line of docs/agents.md"
  echo "jq not installed: the jq line of docs/agents.md is not run"
  printf '%s\n' "$(grep -x "jq .*report.json" docs/agents.md)" >> "$AG/ran.txt"
fi
page 0 'depviewer query path type:com.example.service.OrderService type:com.example.infra.InMemoryOrderRepository --model deps.json'
grep -qx '  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order)  call  src/main/java/com/example/service/OrderService.java:21' "$AG/out.txt" \
  || { cat "$AG/out.txt"; fail "docs/agents.md: query path does not name the added dependency"; }
page 0 'depviewer query path package:com.example.domain package:com.example.infra --model deps.json'
grep -qx 'com.example.service -> com.example.infra' "$AG/out.txt" || { cat "$AG/out.txt"; fail "docs/agents.md: the cycle's path"; }
page 0 'depviewer query cycles --no-tests --model deps.json'
grep -qx 'cycle: com.example.domain, com.example.infra, com.example.service' "$AG/out.txt" \
  && grep -q '^  com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository  new  src/main/java/com/example/service/OrderService.java:21$' "$AG/out.txt" \
  || { cat "$AG/out.txt"; fail "docs/agents.md: query cycles"; }
page 0 'depviewer query cycles --no-tests --model deps-before.json'
grep -qx 'cycle: com.example.domain, com.example.service' "$AG/out.txt" && ! grep -q 'InMemoryOrderRepository' "$AG/out.txt" \
  || { cat "$AG/out.txt"; fail "docs/agents.md: query cycles before the change"; }
page 0 'depviewer query dependencies type:com.example.infra.InMemoryOrderRepository --model deps-before.json'
# The page's comparison: the dependencies only in the new cycle, without lines, are the added ones and
# those of infra, which joined the cycle, and the old model shows the infra ones.
for m in deps deps-before; do dv query cycles --no-tests --format json --model "$AG/shop/$m.json" > "$AG/cycles-$m.json"; done
python3 -I -c '
import json, sys
def deps(f):
    return {(d["from"]["q"], d["to"]["q"], d["kind"]) for c in json.load(open(f))["cycles"] for d in c["dependencies"]}
new = deps(sys.argv[1]) - deps(sys.argv[2])
mine = {d for d in new if d[0].startswith("com.example.service.OrderService.place")}
assert len(mine) == 3, new
old = new - mine
assert old and all(d[0].startswith("com.example.infra.") for d in old), old
before = open(sys.argv[3]).read()
for f, t, k in old:
    assert f"  {f} -> {t}  {k}  " in before, (f, t, k)
' "$AG/cycles-deps.json" "$AG/cycles-deps-before.json" "$AG/out.txt" || fail "docs/agents.md: comparing the cycles"
python3 -I test/checks/agent_doc.py docs/agents.md --all-run "$AG/ran.txt" || fail "docs/agents.md: a command the check does not run"
echo ok

step "viewer script syntax"
if command -v node >/dev/null 2>&1; then
  python3 -I -c 'import sys; s=open(sys.argv[1]).read(); a=s.index("<script>")+8; print(s[a:s.index("</script>")])' viewer.html > "$OUT/viewer.js"
  node --check "$OUT/viewer.js"
  echo ok
else
  echo "skipped: node not installed"
fi

step "viewer smoke test (headless browser)"
CHROME=""
for c in "${CHROME_BIN:-}" google-chrome google-chrome-stable chromium chromium-browser \
         "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
         "/Applications/Chromium.app/Contents/MacOS/Chromium"; do
  [ -n "$c" ] || continue
  if command -v "$c" >/dev/null 2>&1 || [ -x "$c" ]; then CHROME=$c; break; fi
done
if [ -n "$CHROME" ]; then
  url="file://$(pwd)/$OUT/fixture.html"
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "$url" > "$OUT/fixture.dom.html" 2>/dev/null
  body=$(grep -o '<body[^>]*>' "$OUT/fixture.dom.html" | head -1)
  rows=$(echo "$body" | sed -n 's/.*data-rows="\([0-9]*\)".*/\1/p')
  arcs=$(echo "$body" | sed -n 's/.*data-arcs="\([0-9]*\)".*/\1/p')
  view=$(echo "$body" | sed -n 's/.*data-view="\([^"]*\)".*/\1/p')
  [ -n "$rows" ] || fail "viewer did not render (script error?) - open $OUT/fixture.html and check the console"
  [ "$rows" -gt 5 ] || fail "viewer rendered only $rows rows"
  [ "$arcs" -gt 0 ] || fail "viewer drew no arcs"
  [ "$view" = "Layers" ] || fail "embedded view not active (got '$view')"
  for g in Application Core Service Domain Infrastructure; do
    grep -q "<span class=\"nm\">$g</span>" "$OUT/fixture.dom.html" || fail "group row '$g' missing"
  done
  # Service and Domain are subgroups of Core: one indentation level (16px) deeper than top-level groups.
  for g in Service:2a9d8f Domain:8e5cd9; do
    grep -q "padding-left:22px;--gc:#${g#*:}\"" "$OUT/fixture.dom.html" || fail "group '${g%%:*}' is not nested under Core"
  done
  # Kotlin in the viewer (spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md): "K" file icon, object kind; ?level=4 expands to members.
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "$url?level=4" > "$OUT/fixture-members.dom.html" 2>/dev/null
  grep -q 'class="ic k-file kt"' "$OUT/fixture-members.dom.html" || fail "Kotlin file icon missing"
  grep -q 'class="ic k-object"' "$OUT/fixture-members.dom.html" || fail "Kotlin object row missing (or ?level=4 not applied)"
  grep -Eq '<span class="nm[^"]*">Companion</span>' "$OUT/fixture-members.dom.html" || fail "companion object row missing"
  # Arcs stay out of the label area (spec/wiki/quality-requirements/QR-002-arcs-never-cover-the-labels.md); members give the longest arcs.
  python3 -I test/checks/viewer_arcs.py "$OUT/fixture-members.dom.html"
  echo "ok ($rows rows, $arcs arcs, view '$view'; Kotlin rows render)"
  # Performance on a large synthetic model (spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md); real time, no virtual time.
  python3 -I test/gen_large.py viewer.html "$OUT/large.html"
  "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
    --window-size=1400,1000 --dump-dom "file://$(pwd)/$OUT/large.html?bench" > "$OUT/large.dom.html" 2>/dev/null
  python3 -I test/checks/viewer_perf.py "$OUT/large.dom.html"
  if [ -n "$HAVE_TS" ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
      --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "file://$(pwd)/$OUT/fixture-ts.html?level=3" > "$OUT/fixture-ts.dom.html" 2>/dev/null
    grep -q '<span class="nm">features/payments</span>' "$OUT/fixture-ts.dom.html" || fail "folder packages must merge with '/' (features/payments)"
    grep -q 'class="ic k-file ts"' "$OUT/fixture-ts.dom.html" || fail "TypeScript file icon missing"
    grep -q 'class="ic k-file js"' "$OUT/fixture-ts.dom.html" || fail "JavaScript file icon missing"
    grep -q 'class="ic k-namespace"' "$OUT/fixture-ts.dom.html" || fail "namespace row missing"
    echo "ok (TypeScript fixture renders)"
  fi
  if [ -n "$HAVE_DART" ]; then
    "$CHROME" --headless=new --disable-gpu --no-sandbox --no-first-run --user-data-dir="$OUT/chrome-profile" \
      --window-size=1400,1000 --virtual-time-budget=5000 --dump-dom "file://$(pwd)/$OUT/fixture-dart.html?level=3" > "$OUT/fixture-dart.dom.html" 2>/dev/null
    grep -q 'class="ic k-file dart"' "$OUT/fixture-dart.dom.html" || fail "Dart file icon missing"
    grep -q 'class="ic k-mixin"' "$OUT/fixture-dart.dom.html" || fail "mixin row missing"
    grep -q 'class="ic k-extension"' "$OUT/fixture-dart.dom.html" || fail "extension row missing"
    echo "ok (Dart fixture renders)"
  fi
else
  echo "skipped: no Chrome/Chromium found (set CHROME_BIN)"
fi

# An element a group excludes with "!" does not inherit that group from a manually assigned ancestor,
# in check and in the viewer (the scanner embeds the exclusion).
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="dom"; v["rules"]=[{"id": "svc-dom", "kind": "forbid", "from": "svc", "to": "dom"}]; json.dump(a,open(sys.argv[1],"w"))' "$R/exclude.json"
expect 1 'svc-dom' --rules "$R/exclude.json" test/fixture
grep -q 'com.example.domain.Status\b' "$OUT/check.log" && { cat "$OUT/check.log"; fail "an excluded Status.java was checked as part of dom"; }

step "UI scenarios (spec/wiki/quality-requirements/QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario.md)"
dv -o "$OUT/fixture-arch.html" --views test/fixture-architecture.json test/fixture 2>/dev/null
dv -o "$OUT/fixture-forbid.html" --views "$R/forbid.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-exclude.html" --views "$R/exclude.json" test/fixture 2>/dev/null
dv -o "$OUT/fixture-ungrouped.html" --views "$R/ungrouped.json" test/fixture 2>/dev/null
# levels.html: com.example.domain assigned to svc by hand. Its subpackage event is still selected by dom's
# pattern, and Status.java, which dom excludes, inherits svc (FR-028), in check and in the viewer.
python3 -I -c 'import json,sys; a=json.load(open("test/fixture-architecture.json")); v=a["views"][0]; d=[g for g in v["groups"] if g["id"]=="dom"][0]; d["match"]=["package:com.example.domain.**", "!path:**/Status.java"]; v["assign"]["P:fixture:com.example.domain"]="svc"; v["rules"].append({"id": "app-svc", "kind": "forbid", "from": "app", "to": "svc"}); json.dump(a,open(sys.argv[1],"w"))' "$R/levels.json"
dv -o "$OUT/fixture-levels.html" --views "$R/levels.json" test/fixture 2>/dev/null
dv check --rules "$R/levels.json" --format json test/fixture > "$R/levels-report.json" 2>/dev/null || true
python3 -I -c '
import json,sys
r=json.load(open(sys.argv[1])); g={}
for v in r["violations"]:
    for e in (v.get("from"),v.get("to")):
        if e and "path" in e: g.setdefault(e["path"].rsplit("/",1)[-1], e.get("group"))
want={"OrderPlaced.java":"dom","Status.java":"svc"}
bad={k:(g.get(k),w) for k,w in want.items() if g.get(k)!=w}
sys.exit("check groups differ: %s" % bad if bad else 0)' "$R/levels-report.json"
grep -q '"matched":{' "$OUT/fixture-arch.html" || fail "--views: pattern assignments not embedded"
grep -q '"violations":\[{"rule":"layering"' "$OUT/fixture-arch.html" || fail "--views: violations not embedded"
if command -v node >/dev/null 2>&1 && [ -d test/ui/node_modules/@playwright/test ]; then
  B="$(pwd)/$OUT"
  (cd test/ui && DEPVIEWER_BUILD="$B" npx playwright test --output "$B/ui-results")
else
  echo "skipped: Playwright Test not installed (run 'npm ci' in test/ui)"
fi

printf '\nAll checks passed.\n'
