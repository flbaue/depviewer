# Part of scripts/check.sh, which sources it with the clone as working folder: The extractor contract, the JDK and resources the core finds, the wrapper and the release binary.
# Each step is a function step_<name>; its body is not indented.

step_contract() {
need_pub
step "extractor contract (spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md)"
# Every extractor run of a scan, checked as DEPVIEWER_FRAGMENTS keeps it: request and raw fragment.
C="$OUT/contract"; rm -rf "$C"; mkdir -p "$C/frag"
DEPVIEWER_FRAGMENTS="$C/frag" ./depviewer -o "$C/all.json" test/fixture ${HAVE_TS:+test/fixture-ts} ${HAVE_DART:+test/fixture-dart} ${HAVE_GO:+test/fixture-go} > "$C/scan.log" 2>&1 \
  || { cat "$C/scan.log"; fail "scan with DEPVIEWER_FRAGMENTS failed"; }
runs=0
for r in "$C"/frag/*.request.json; do
  [ -e "$r" ] || break
  python3 -I test/checks/contract.py "$r" "${r%.request.json}.fragment.json"
  runs=$((runs + 1))
done
want=1; [ -n "$HAVE_TS" ] && want=$((want + 1)); [ -n "$HAVE_DART" ] && want=$((want + 1)); [ -n "$HAVE_GO" ] && want=$((want + 1))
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
}

step_jdk() {
need_model
need_javas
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
env -u DEPVIEWER_HOME DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$DV_GO" --template "$VIEWER" -o "$G/jvm-only.html" test/fixture 2>/dev/null || fail "Go core: no home, but --template: the scan failed"
# The core joins viewer/ as check.sh does for $VIEWER (QR-013), or the checks test another viewer.
env DEPVIEWER_HOME="$(pwd -P)" DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$DV_GO" -o "$G/joined.html" test/fixture 2>/dev/null || fail "Go core: the scan with viewer/ failed"
[ "$(sed 's/"generated":"[^"]*"//' "$G/joined.html")" = "$(sed 's/"generated":"[^"]*"//' "$G/jvm-only.html")" ] || fail "the core joins viewer/ differently from check.sh"
v=$(env -u DEPVIEWER_HOME "$DV_GO" --version) || fail "Go core: --version failed without a home"
# check --model needs no home and no language toolchain (FR-072, FR-074, CON-007): an empty environment.
set +e; env -i "$DV_GO" check --model "$OUT/fixture.json" --rules test/fixture-architecture.json > "$G/no-env.log" 2>&1; got=$?; set -e
[ "$got" = 1 ] && grep -q '  error  layering  dom -> svc' "$G/no-env.log" || { cat "$G/no-env.log"; fail "Go core: check --model in an empty environment: exit $got, expected 1 and the layering violation"; }
case $v in dev*) ;; *) fail "Go core: --version of a plain build printed '$v', expected dev" ;; esac
"$DV_GO" --help | grep -q '^Docs: docs/quick-start.md' || fail "Go core: --help of a plain build does not name docs/quick-start.md (FR-077)"
echo ok
}

step_wrapper() {
step "the wrapper in a clone (spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md)"
# A copy of the files the wrapper builds from, so a change to them stays out of the clone.
W="$(pwd -P)/$OUT/wrapper"; rm -rf "$W"; mkdir -p "$W/extractors/typescript"
cp -R depviewer go.mod files.go embed.go cmd internal src viewer "$W/"
cp extractors/typescript/extract.mjs extractors/typescript/package.json extractors/typescript/package-lock.json "$W/extractors/typescript/"
[ ! -d extractors/typescript/node_modules ] || ln -s "$(pwd -P)/extractors/typescript/node_modules" "$W/extractors/typescript/node_modules"
"$W/depviewer" -o "$W/before.json" test/fixture > "$W/before.log" 2>&1 || { cat "$W/before.log"; fail "wrapper: the scan in the copy failed"; }
python3 -I test/checks/jvm.py "$W/before.json" > /dev/null
# A Go file that changes the command line: the wrapper builds the binary again and runs it.
printf 'package main\n\nimport (\n\t"fmt"\n\t"os"\n)\n\nfunc init() {\n\tif len(os.Args) > 1 && os.Args[1] == "--wrapper-check" {\n\t\tfmt.Println("rebuilt")\n\t\tos.Exit(0)\n\t}\n}\n' > "$W/cmd/depviewer/wrapper_check.go"
[ "$("$W/depviewer" --wrapper-check 2>&1)" = rebuilt ] || fail "wrapper: a changed Go file did not rebuild the binary"
rm "$W/cmd/depviewer/wrapper_check.go"
[ "$("$W/depviewer" --wrapper-check 2>&1)" != rebuilt ] || fail "wrapper: a deleted Go file did not rebuild the binary"
# The viewer, the jvm extractor and the TypeScript extractor are read from the clone, changed or not.
echo '<!-- wrapper-check -->' >> "$W/viewer/50-end.html"
awk '{ print } /public static void main\(String\[\] args\)/ { print "        System.err.println(\"wrapper-check: jvm\");" }' src/depviewer/JvmExtractor.java > "$W/src/depviewer/JvmExtractor.java"
grep -q 'wrapper-check: jvm' "$W/src/depviewer/JvmExtractor.java" || fail "wrapper: could not change JvmExtractor.java"
# DEPVIEWER_JVM_EXTRACTOR names the unchanged classes: the wrapper must drop it.
DEPVIEWER_JVM_EXTRACTOR="$(pwd -P)/$OUT/classes" "$W/depviewer" -o "$W/after.html" test/fixture > "$W/after.log" 2>&1 || { cat "$W/after.log"; fail "wrapper: the scan after the changes failed"; }
grep -q '<!-- wrapper-check -->' "$W/after.html" || fail "wrapper: the changed viewer was not used"
grep -q '^wrapper-check: jvm' "$W/after.log" || { cat "$W/after.log"; fail "wrapper: the changed jvm extractor was not used"; }
if [ -n "${HAVE_TS:-}" ]; then
  { printf 'process.stderr.write("wrapper-check: typescript\\n");\n'; cat extractors/typescript/extract.mjs; } > "$W/extractors/typescript/extract.mjs"
  "$W/depviewer" -o "$W/ts.json" test/fixture-ts > "$W/ts.log" 2>&1 || { cat "$W/ts.log"; fail "wrapper: the TypeScript scan in the copy failed"; }
  grep -q 'wrapper-check: typescript' "$W/ts.log" || { cat "$W/ts.log"; fail "wrapper: the changed TypeScript extractor was not used"; }
else
  echo "TypeScript case skipped: node not installed"
fi
echo ok
}

step_release() {
need_pub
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
[ -z "$HAVE_GO" ] || ln -s "$(command -v "$GO_BIN")" "$X/tools/go"
# The user's npm and pub caches, so that npm ci and dart pub get need the network only the first time.
NPMC=$( [ -z "$REL_TS" ] || npm config get cache 2>/dev/null || true)
PUBC=${PUB_CACHE:-$HOME/.pub-cache}
# rel <cache> <folder> <args...>: the release binary in <folder> with an empty user cache in <cache>
# (macOS has it below HOME, so HOME moves there and the npm and pub caches are named)
rel() {
  c=$1 d=$2; shift 2
  set -- PATH="$X/tools:/usr/bin:/bin" "$REL" "$@"
  if [ "$(uname)" = Darwin ]; then set -- HOME="$c" npm_config_cache="$NPMC" PUB_CACHE="$PUBC" "$@"; else set -- XDG_CACHE_HOME="$c" "$@"; fi
  (cd "$d" && env -u DEPVIEWER_HOME -u DEPVIEWER_JVM_EXTRACTOR -u DEPVIEWER_TYPESCRIPT -u DEPVIEWER_DART -u DEPVIEWER_GO -u DEPVIEWER_NODE "$@")
}
root=$(pwd -P)
for p in fixture ${REL_TS:+fixture-ts} ${HAVE_DART:+fixture-dart} ${HAVE_GO:+fixture-go}; do
  rel "$X/cache" "$X" -o "$X/$p.json" "$root/test/$p" > "$X/$p.log" 2>&1 || { cat "$X/$p.log"; fail "release binary: scan of test/$p failed"; }
done
python3 -I test/checks/jvm.py "$X/fixture.json" >/dev/null
[ -z "$REL_TS" ] || python3 -I test/checks/typescript.py "$X/fixture-ts.json" >/dev/null
[ -z "$REL_TS" ] || grep -qF "(pinned: " "$X/fixture-ts.log" || { cat "$X/fixture-ts.log"; fail "release binary: the pinned TypeScript was not used"; }
[ -z "$HAVE_DART" ] || python3 -I test/checks/dart.py "$X/fixture-dart.json" >/dev/null
[ -z "$HAVE_GO" ] || python3 -I test/checks/go.py "$X/fixture-go.json" >/dev/null
# One folder in the cache, named by the hash of the embedded files, with no temporary folder left,
# and with Go the folder of the compiled Go extractor.
cdir="$X/cache/depviewer"; [ "$(uname)" != Darwin ] || cdir="$X/cache/Library/Caches/depviewer"
[ "$(ls -A "$cdir" | grep -c '^[0-9a-f]\{12\}$')" = 1 ] && [ "$(ls -A "$cdir" | grep -vc '^go$')" -eq 1 ] \
  || { find "$X/cache" -maxdepth 3; fail "release binary: expected one unpacked folder and no temporary folder in $cdir"; }
# Started in a clone, it uses its embedded files, not the clone's: a viewer with a marker and
# a TypeScript extractor that fails.
mkdir -p "$X/clone/extractors/typescript" && cp -R viewer "$X/clone/"
sed 's#</body>#<!--the clone viewer--></body>#' viewer/50-end.html > "$X/clone/viewer/50-end.html"
grep -q 'the clone viewer' "$X/clone/viewer/50-end.html" || fail "release binary: could not mark the clone's viewer"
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
}
