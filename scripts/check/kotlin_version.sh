# Part of scripts/check.sh, which sources it with the clone as working folder: Kotlin code that another version
# read than its modules declare (FR-164), with the real compilers scripts/kotlin-plugin.sh downloads. The unit
# tests in internal/toolchain/kotlindeclared_test.go have every combination, here are the scans behind them.

step_kotlin_version() {
step "Kotlin read with another version (spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md)"
KV="$(pwd -P)/$OUT/kotlin-version"; rm -rf "$KV"; mkdir -p "$KV"
printf '{"views": [{"id": "v", "groups": [], "rules": [{"id": "c", "kind": "no-cycles", "level": "type"}]}]}\n' > "$KV/rules.json"
KV_JAVA_PATH=$(PATH="$DV_JDK/bin:/usr/bin:/bin"; without_kotlinc "$KV/path-without") KV_24="$(pwd -P)/$OUT/tools/kotlinc-2.4.0/kotlinc"
chmod +x "$KV_24/bin/kotlinc"   # jar, which unpacked it, drops this
version_path
version_override
version_patch
version_modules
version_nearest
version_unbuilt
version_unknown
version_range
version_none
echo ok
}

# kv_module <project> <module> <version>: a module with a Kotlin file that declares the version, none for "".
kv_module() {
  mkdir -p "$KV/$1/$2/src/main/kotlin/$2"
  : > "$KV/$1/settings.gradle.kts"
  printf 'plugins { kotlin("jvm")%s }\n' "${3:+ version \"$3\"}" > "$KV/$1/$2/build.gradle.kts"
  printf 'package %s\nclass A { fun f() = "" }\n' "$2" > "$KV/$1/$2/src/main/kotlin/$2/A.kt"
}

# kv_cache <version> <kotlinc>: the version in the Maven repository of $KV/home, as a build leaves it, from a kotlinc folder.
kv_cache() {
  r="$KV/home/.m2/repository/org/jetbrains/kotlin" deps=
  for a in kotlin-stdlib kotlin-script-runtime kotlin-reflect kotlin-daemon-client kotlinx-coroutines-core-jvm trove4j annotations-13.0; do
    [ -f "$2/lib/$a.jar" ] || continue
    mkdir -p "$r/$a/$1"; cp "$2/lib/$a.jar" "$r/$a/$1/$a-$1.jar"
    deps="$deps<dependency><groupId>org.jetbrains.kotlin</groupId><artifactId>$a</artifactId><version>$1</version></dependency>"
  done
  mkdir -p "$r/kotlin-compiler/$1"; cp "$2/lib/kotlin-compiler.jar" "$r/kotlin-compiler/$1/kotlin-compiler-$1.jar"
  printf '<project><dependencies>%s</dependencies></project>\n' "$deps" > "$r/kotlin-compiler/$1/kotlin-compiler-$1.pom"
}

# kv <kotlinc for the PATH or ""> <command...>: runs it with the cache of $KV/home and KV_OVERRIDE.
kv() { (DV_KOTLIN="${KV_OVERRIDE-}"; PATH="${1:+$1/bin:}$KV_JAVA_PATH"; HOME="$KV/home" USERPROFILE="$KV/home" GRADLE_USER_HOME= MAVEN_ARGS= MAVEN_OPTS=; export PATH HOME USERPROFILE GRADLE_USER_HOME MAVEN_ARGS MAVEN_OPTS; shift; "$@"); }

# kv_is <project> <kotlinc for the PATH or ""> <used version, or none> <entry...>: a check of the project exits 0 with
# --require-complete and has these entries, each <declared>|<source>|<modules>|<text of message and fix, or !text>.
kv_is() {
  p=$1 path=$2; shift 2
  kv "$path" dv check --require-complete --format json --rules "$KV/rules.json" "$KV/$p" > "$KV/$p.report" 2> "$KV/$p.log" \
    || { cat "$KV/$p.log"; fail "check of $p"; }
  python3 -I test/checks/versions.py is "$KV/$p.report" "$@" || { cat "$KV/$p.log"; fail "the versions in the report of $p"; }
}

# The kotlinc on the PATH is not the declared one: every report says so, also from the model.
version_path() {
kv_module path app 2.2.21
kv_is path "$KV_24" 2.4.0 '2.2.21|path|app|Build the project once'
E='app (kotlin): The project declares Kotlin 2.2.21, but its code was read with Kotlin 2.4.0 from the PATH. Build the project once'
kv "$KV_24" dv -o "$KV/path.json" "$KV/path" > "$KV/path.log" 2>&1 || { cat "$KV/path.log"; fail "scan"; }
[ "$(grep -cF "note: $E" "$KV/path.log")" = 1 ] || { cat "$KV/path.log"; fail "the scan does not name the version"; }
kv "$KV_24" expect 0 "gap  version  $E" --require-complete --rules "$KV/rules.json" "$KV/path"
kv "$KV_24" expect 0 "\"id\":\"version\"},\"level\":\"note\",\"message\":{\"text\":\"version $E" --format sarif --rules "$KV/rules.json" "$KV/path"
kv "" dv check --format json --rules "$KV/rules.json" --model "$KV/path.json" > "$KV/path-model.report"
dv query --format json --model "$KV/path.json" cycles > "$KV/path-query.report" || [ $? = 1 ]   # without a cycle
kv "$KV_24" dvenv python3 -I test/checks/versions.py mcp "$KV/path" "$KV/rules.json" "$KV/path-mcp.report" "$DV_GO"
for r in model query mcp; do python3 -I test/checks/versions.py same "$KV/path.report" "$KV/path-$r.report"; done
}

version_override() { (KV_OVERRIDE=$KV_24; kv_is path "" 2.4.0 '2.2.21|override|app|Unset DEPVIEWER_KOTLIN' '!|||Build'); }

# Another patch of the same minor version is not reported.
version_patch() {
kv_cache 2.2.0 "$(pwd -P)/$OUT/tools/kotlinc-2.2.0/kotlinc"
(KV_OVERRIDE="$(pwd -P)/$OUT/tools/kotlinc-2.2.0/kotlinc"; kv_is path "" 2.2.0)
}

# One compiler reads all modules: only the one that declares another version is listed.
version_modules() {
kv_cache 2.4.0 "$KV_24"
kv_module modules app 2.4.0; kv_module modules legacy 2.2.21
kv_is modules "" 2.4.0 '2.2.21|project|legacy|One compiler reads all modules' '!|||Build'
}

# The module's own version counts, not the newer one of the root. Both compilers are there.
version_nearest() {
kv_module nearest app 2.2.0
printf 'plugins { kotlin("jvm") version "2.4.0" apply false }\n' > "$KV/nearest/build.gradle.kts"
kv_is nearest "$KV_24" 2.2.0
}

# Only the older module's compiler is there: building the project brings the newer one.
version_unbuilt() {
kv_module unbuilt app 2.4.10; kv_module unbuilt legacy 2.2.0
kv_is unbuilt "$KV_24" 2.2.0 '2.4.10|project|app|Build the project once'
}

version_unknown() {
kv_module unknown app ""
mkdir -p "$KV/loose/.git/refs"; printf 'package p\nclass A\n' > "$KV/loose/A.kt"
for p in unknown loose; do kv_is $p "$KV_24" 2.4.0 '?|path|*|Set DEPVIEWER_KOTLIN'; done
(KV_OVERRIDE=$KV_24; kv_is unknown "" 2.4.0 '?|override|app|cannot compare the versions' '!|||Set ')
}

version_range() {
kv_module old app 2.1.21
kv_is old "$KV_24" 2.4.0 '2.1.21|path|app|depviewer supports Kotlin 2.2 to 2.5.' '!|||Build'
(KV_OVERRIDE=$KV_24; kv_is old "" 2.4.0 '2.1.21|override|app|depviewer supports Kotlin 2.2 to 2.5.' '!|||Unset')
}

# No version read the code: it was skipped, or there is none.
version_none() {
set +e; kv "" dv check --format json --rules "$KV/rules.json" "$KV/old" > "$KV/skipped.report" 2> "$KV/skipped.log"; got=$?; set -e
[ $got = 2 ] || { cat "$KV/skipped.log"; fail "check of skipped Kotlin code: exit $got"; }
python3 -I test/checks/versions.py is "$KV/skipped.report" none
mkdir -p "$KV/java/app/src/main/java/a"; printf 'package a; class A { }\n' > "$KV/java/app/src/main/java/a/A.java"
kv_is java "$KV_24" none
# Every file of a module is rejected before the compiler reads it.
kv_module rejected app 2.2.21; kv_module rejected bad 2.2.21
python3 -I -c 'print("package bad\nclass A " + "{ class A " * 20000 + "}" * 20000)' > "$KV/rejected/bad/src/main/kotlin/bad/A.kt"
kv "$KV_24" dv check --format json --rules "$KV/rules.json" "$KV/rejected" > "$KV/rejected.report" 2> "$KV/rejected.log" || { cat "$KV/rejected.log"; fail "check of rejected"; }
python3 -I test/checks/versions.py is "$KV/rejected.report" 2.4.0 '2.2.21|path|app|Build the project once'
}
