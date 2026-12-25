# Part of scripts/check.sh, which sources it with the clone as working folder: what check says and does
# when a scan did not see everything (FR-145). The unit tests in internal/cli/gaps_test.go have the
# combinations, here are the scans behind them.

step_gaps() {
step "the gaps of a scan in check (spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md)"
GP="$OUT/gaps"; rm -rf "$GP"; mkdir -p "$GP"
gaps_limits
if [ -n "$HAVE_DART" ]; then gaps_errors; else skip "case with errors skipped: dart not installed (set DEPVIEWER_DART)"; fi
if [ -z "$HAVE_GO" ]; then skip "cases with a skipped module skipped: go not installed (set DEPVIEWER_GO)"; echo ok; return 0; fi
gaps_skipped
gaps_baseline
gaps_go
python3 -I test/checks/gaps.py mcp "$P" "$GP/skipped.json" env PATH="$NODART" DEPVIEWER_DART= DEPVIEWER_HOME="$(pwd -P)" GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 "$DV_GO" mcp
echo ok
}

# gap_project <folder>: a Go module srv that uses os, a Dart package app, and an architecture file with
# an error rule against it. NODART is a PATH with go and without a Dart SDK.
gap_project() {
P=$1; mkdir -p "$P/srv" "$P/app/lib" "$P.bin"
printf 'module example.com/srv\n\ngo 1.21\n' > "$P/srv/go.mod"
printf 'package srv\n\nimport "os"\n\nfunc Home() string { return os.Getenv("HOME") }\n' > "$P/srv/srv.go"
printf 'name: shop\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n' > "$P/app/pubspec.yaml"
printf 'int one() => 1;\n' > "$P/app/lib/one.dart"
gap_rules os > "$P/architecture.json"
ln -sf "$(command -v "$GO_BIN")" "$P.bin/go"
NODART="$(cd "$P.bin" && pwd -P):/usr/bin:/bin"
}

# gap_rules <external package>: the Go module may not use it.
gap_rules() {
  printf '{"views": [{"id": "v", "groups": [{"id": "srv", "name": "S", "match": ["module:example.com/srv"]}], "rules": [{"id": "r", "kind": "forbid", "from": "srv", "to": "ext:%s"}]}]}\n' "$1"
}

# nodart <arguments of expect...>: runs expect without a Dart SDK.
nodart() { (export PATH="$NODART" DEPVIEWER_DART=; expect "$@"); }

# json_report <file> <exit code> <arguments of check...>: writes the JSON report.
json_report() {
  f=$1 want=$2; shift 2
  set +e; dv check --format json "$@" > "$f" 2> "$f.err"; got=$?; set -e
  [ "$got" = "$want" ] || { cat "$f.err"; fail "check --format json $*: exit $got, expected $want"; }
}

# no_gap <start of the gap's name> <case>: the last expect listed no such gap.
no_gap() { ! grep -q "^gap  $1" "$OUT/check.log" || { cat "$OUT/check.log"; fail "$2: a gap for code left out on purpose"; }; }

gaps_skipped() {
gap_project "$GP/two"
gap_rules fmt > "$GP/clean.json"
S='gap  skipped  shop (dart): no supported Dart SDK found'
nodart 2 "$S" "$P"
grep -q '  error  r  ' "$OUT/check.log" || { cat "$OUT/check.log"; fail "check: the violation is not in the report of an incomplete scan"; }
nodart 2 "$S" --rules "$GP/clean.json" "$P"
nodart 2 "$S" --fail-on never "$P"
nodart 1 "$S" --allow-incomplete "$P"
nodart 0 "$S" --allow-incomplete --rules "$GP/clean.json" "$P"
nodart 2 'exclude each other' --allow-incomplete --require-complete "$P"
nodart 2 '"id":"skipped"},"level":"error","message":{"text":"skipped shop (dart): no supported Dart SDK found' --format sarif "$P"
# The JSON report, and the same gaps from a model of the project.
(export PATH="$NODART" DEPVIEWER_DART=; json_report "$GP/skipped.json" 2 "$P"
 dv -o "$GP/two.json" "$P" > "$GP/two.log" 2>&1 || { cat "$GP/two.log"; fail "scan without a Dart SDK failed"; })
python3 -I test/checks/gaps.py report "$GP/skipped.json" \
  '{"skipped": [{"module": "shop", "language": "dart", "reason": "no supported Dart SDK found", "causes": [{"code": "toolchain-missing", "module": "shop", "message": "No supported toolchain was found. The module is not scanned.", "fix": "Install Dart 3.11 or later or set DEPVIEWER_DART."}]}], "empty": [], "errors": [], "limits": [{"language": "go", "kind": "side-effect imports"}], "versions": []}'
json_report "$GP/model-report.json" 2 --model "$GP/two.json" --rules "$P/architecture.json"
python3 -I test/checks/gaps.py same "$GP/skipped.json" "$GP/model-report.json"
python3 -I test/checks/format.py old "$GP/two.json" "$GP/old.json"
expect 2 'gap  skipped  unknown' --model "$GP/old.json" --rules "$GP/clean.json"
# A folder left out on purpose is no gap.
nodart 0 'errors: 0' --exclude app --require-complete --rules "$GP/clean.json" "$P"
no_gap 'skipped' "check --exclude"
# Neither is a manifest without anything to scan: its code excluded, only tests, no source file.
nodart 0 'errors: 0' --exclude app/lib --require-complete --rules "$GP/clean.json" "$P"
no_gap '[se][km]' "check --exclude app/lib"
mkdir -p "$P/tests/test" "$P/root"
printf 'name: onlytests\n' > "$P/tests/pubspec.yaml"; printf 'void main() {}\n' > "$P/tests/test/a_test.dart"
printf 'name: root\n' > "$P/root/pubspec.yaml"
nodart 0 'errors: 0' --exclude app/lib --no-tests --require-complete --rules "$GP/clean.json" "$P"
no_gap '[se][km]' "check of packages without code"
if [ -n "$HAVE_DART" ]; then
  expect 0 'errors: 0' --exclude app/lib --no-tests --require-complete --rules "$GP/clean.json" "$P"
  no_gap '[se][km]' "check of packages without code, with a Dart SDK"
fi
rm -r "$P/tests" "$P/root"
}

gaps_baseline() {
printf '["v|r|gone|gone"]' > "$GP/baseline.json"; cp "$GP/baseline.json" "$GP/before.json"
nodart 2 "$S" --baseline "$GP/baseline.json" --update-baseline "$P"
cmp "$GP/before.json" "$GP/baseline.json" || fail "check --update-baseline changed the baseline after an incomplete scan"
nodart 0 'wrote 1 fingerprints' --baseline "$GP/baseline.json" --update-baseline --allow-incomplete "$P"
}

# Errors are listed and fail the check only with --require-complete.
gaps_errors() {
cp -R test/fixture-dart "$GP/dart"; find "$GP/dart" -name .dart_tool -prune -exec rm -r {} +
printf '{"views": [{"id": "v", "groups": [], "rules": [{"id": "c", "kind": "no-cycles", "level": "package", "severity": "warning"}]}]}\n' > "$GP/dart/architecture.json"
expect 0 'gap  errors  dart: [1-9]' "$GP/dart"
expect 2 'errors in dart' --require-complete "$GP/dart"
}

# A side-effect import is a known limit, and a module whose build constraints leave out every file is named.
gaps_go() {
G="$GP/go"; mkdir -p "$G/a" "$G/b"
printf 'module example.com/srv\n\ngo 1.21\n' > "$G/a/go.mod"
printf 'package a\n\nimport _ "embed"\n\nfunc A() {}\n' > "$G/a/a.go"
gap_rules fmt > "$G/architecture.json"
expect 0 'gap  not recorded  go: side-effect imports' --require-complete "$G"
printf 'module example.com/tools\n\ngo 1.21\n' > "$G/b/go.mod"
printf '//go:build tools\n\npackage tools\n' > "$G/b/tools.go"
expect 0 'gap  empty  example.com/tools (go): ' --require-complete "$G"
}

# Each known limit holds: these files give no dependency of the kind. An extractor that learns one has
# to change knownLimits in internal/arch/gaps.go.
gaps_limits() {
L="$GP/limits"; mkdir -p "$L/go/a" "$L/go/b" "$L/ts/src" "$L/dart/lib" "$L/kotlin/src/main/kotlin/p"
printf 'module example.com/g\n\ngo 1.21\n' > "$L/go/go.mod"
printf 'package a\n\nimport _ "example.com/g/b"\n\nfunc A() {}\n' > "$L/go/a/a.go"
printf 'package b\n\nfunc B() {}\n' > "$L/go/b/b.go"
printf '{"name": "t"}\n' > "$L/ts/package.json"
printf 'export const x = 1;\n' > "$L/ts/src/a.ts"
printf 'import "./a";\n' > "$L/ts/src/side.ts"
printf 'export * from "./a";\nexport { x as y } from "./a";\n' > "$L/ts/src/reexport.ts"
printf 'name: d\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n' > "$L/dart/pubspec.yaml"
printf 'int one() => 1;\n' > "$L/dart/lib/a.dart"
printf "export 'a.dart';\n" > "$L/dart/lib/b.dart"
printf 'package p\n\nclass V(val n: Int) {\n    operator fun plus(o: V) = V(n + o.n)\n    infix fun join(o: V) = V(1)\n}\n' > "$L/kotlin/src/main/kotlin/p/V.kt"
printf 'package p\n\nclass B {\n    fun f(a: V, b: V) { a + b; a join b }\n}\n' > "$L/kotlin/src/main/kotlin/p/B.kt"
[ -z "$HAVE_GO" ] || gap_limit go a.go
[ -z "$HAVE_TS" ] || { need_ts; gap_limit ts side.ts; gap_limit ts reexport.ts; }
[ -z "$HAVE_DART" ] || gap_limit dart b.dart
# Operator and infix calls of Kotlin code were a limit until the Kotlin compiler read it (FR-052).
dv -o "$L/kotlin.json" "$L/kotlin" > "$L/kotlin.log" 2>&1 || { cat "$L/kotlin.log"; fail "scan of the kotlin example failed"; }
python3 -I -c '
import json, sys
d = json.load(open(sys.argv[1])); n = d["nodes"]
have = {n[e[1]].get("q") for e in d["edges"] if n[e[0]].get("q") == "p.B.f(V, V)"}
sys.exit(not {"p.V.plus(V)", "p.V.join(V)"} <= have and str(have))' "$L/kotlin.json" || fail "operator and infix calls of Kotlin code are lost"
gap_rules fmt > "$L/kotlin/architecture.json"
expect 0 'errors: 0' --require-complete "$L/kotlin"
no_gap 'not recorded' "check of Kotlin code"
}

# gap_limit <project> <file> [<target>...]: the file depends on nothing but the targets.
gap_limit() {
  l=$1; shift
  [ -f "$L/$l.json" ] || dv -o "$L/$l.json" "$L/$l" > "$L/$l.log" 2>&1 || { cat "$L/$l.log"; fail "scan of the $l example failed"; }
  python3 -I test/checks/gaps.py limit "$L/$l.json" "$@"
}
