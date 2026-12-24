# Part of scripts/check.sh, which sources it with the clone as working folder: why a scan is not complete
# (FR-148), with one scan behind each cause. internal/toolchain/causes_test.go has those that need a broken tool.

step_causes() {
step "the causes of an incomplete scan (spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)"
W="$OUT/causes"; rm -rf "$W"; mkdir -p "$W"
causes_java
if [ -n "$HAVE_GO" ]; then causes_go; else skip "Go cases skipped: go not installed (set DEPVIEWER_GO)"; fi
if [ -n "$HAVE_TS" ]; then causes_ts; else skip "TypeScript cases skipped: node not installed (set DEPVIEWER_NODE)"; fi
if [ -n "$HAVE_DART" ]; then causes_dart; else skip "Dart cases skipped: dart not installed (set DEPVIEWER_DART)"; fi
echo ok
}

# causes_of <name> <project> <language/code[/text]...>: a scan of the project has these causes in the reports
# of check and query, and one note for each in its messages.
causes_of() {
n=$1 p=$2; shift 2
dv -o "$W/$n.json" "$p" > "$W/$n.log" 2>&1 || { cat "$W/$n.log"; fail "scan of $n failed"; }
printf '{"views": [{"id": "v", "groups": [], "rules": [{"id": "r", "kind": "no-cycles", "level": "type"}]}]}\n' > "$W/rules.json"
dv check --format json --rules "$W/rules.json" --model "$W/$n.json" > "$W/$n.check.json" 2> /dev/null || [ -s "$W/$n.check.json" ] || fail "check of $n failed"
dv query cycles --format json --model "$W/$n.json" > "$W/$n.query.json" || [ $? = 1 ] || fail "query of $n failed" # 1: no cycle
for r in check query; do python3 -I test/checks/causes.py "$W/$n.$r.json" "$@"; done
for c; do
  code=${c#*/}; code=${code%%/*}
  [ "$(grep -c "^note: .*: $code: " "$W/$n.log")" -ge 1 ] || { cat "$W/$n.log"; fail "$n: no note names $code"; }
done
[ -n "$*" ] || ! grep '^note: ' "$W/$n.log" || fail "$n: a complete scan has a note"
}

causes_java() {
# The fixture has no JUnit jar, and its Java code refers to Kotlin.
causes_of fixture test/fixture java/java-library-missing/--cp java/java-library-missing/org.junit.jupiter.api java/java-kotlin-references
J="$W/java/src/main/java/p"; mkdir -p "$J/q" "$W/java/src/main/kotlin/p/k"
printf 'package p.k\n\nclass K\nobject O { @JvmField val N = 1 }\nfun top() = 1\n' > "$W/java/src/main/kotlin/p/k/K.kt"
printf 'package p\n\nclass Near\n' > "$W/java/src/main/kotlin/p/Near.kt"
printf 'package p;\n\nimport java.util.List;\n\npublic class Ok { List<String> l; }\n' > "$J/Ok.java"
causes_of complete "$W/java"
printf 'package p;\n\nimport p.k.K;\nimport p.k.*;\nimport static p.k.KKt.top;\nimport static p.k.O.*;\n\nclass A { K k; int t = top() + N; Near n; p.k.K q; }\n' > "$J/A.java"
causes_of kotlin "$W/java" java/java-kotlin-references
printf 'package p;\n\nimport org.lib.Thing;\nimport static org.other.Tool.run;\n\nclass B { Thing t; Object o = run(t); org.third.X x; }\n' > "$J/B.java"
causes_of library "$W/java" java/java-kotlin-references java/java-library-missing/org.lib java/java-library-missing/org.other java/java-library-missing/org.third
rm "$J/A.java" "$J/B.java"
# A mistake in the project's own code is neither.
printf 'package p;\n\nimport p.q.Gone;\n\nclass C { Gone g; int x = "s"; }\n' > "$J/C.java"
printf 'package p.q;\n\npublic class Here { }\n' > "$J/q/Here.java"
causes_of own "$W/java" java/other-errors
}

causes_go() {
(export GOPROXY=off GOTOOLCHAIN=local
 causes_of go test/fixture-go "go/go-module-missing/go mod download" go/go-module-missing/example.com/missing/thing go/go-too-old go/other-errors)
}

causes_ts() {
need_ts
T="$W/ts"; mkdir -p "$T/src" "$T/node_modules/there"
printf '{"name": "t"}\n' > "$T/package.json"
printf 'export const x = 1;\n' > "$T/src/ok.ts"
causes_of ts-complete "$T"
printf 'import { a } from "@scope/lib/sub";\nimport b from "plain";\nimport fs from "node:fs";\nexport const c: string = a(b, fs);\nexport const wrong: number = "s";\n' > "$T/src/a.ts"
causes_of ts-missing "$T" "typescript/npm-packages-missing/npm install" typescript/npm-packages-missing/@scope/lib typescript/npm-packages-missing/plain typescript/npm-packages-missing/@types/node
printf 'import { y } from "./gone";\nimport z from "there";\nimport w from "@/alias";\nexport const v = [y, z, w];\n' > "$T/src/a.ts"
causes_of ts-own "$T" typescript/other-errors
}

causes_dart() {
need_dart_errors
causes_of dart-got "$OUT/dart-errors"
cp -R test/fixture-dart "$W/dart"; find "$W/dart" -name .dart_tool -prune -exec rm -r {} +
causes_of dart "$W/dart" "dart/dart-packages-missing/dart pub get"
[ "$(grep -c 'dart pub get' "$W/dart.log")" = 1 ] || { cat "$W/dart.log"; fail "dart pub get is not suggested once for shop_app, the only package with errors"; }
mkdir -p "$W/typo/lib" "$W/typo/.dart_tool"
printf 'name: typo\nenvironment:\n  sdk: ">=3.0.0 <4.0.0"\n' > "$W/typo/pubspec.yaml"
printf '{"configVersion": 2, "packages": []}\n' > "$W/typo/.dart_tool/package_config.json"
printf 'int one() => "s";\n' > "$W/typo/lib/a.dart"
causes_of dart-typo "$W/typo" dart/other-errors
}
