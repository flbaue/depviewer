#!/bin/sh
# Builds the part of the jvm extractor that runs inside the Kotlin compiler (extractors/jvm/kotlin), once for
# each group of Kotlin versions it links with (spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md):
#   scripts/kotlin-plugin.sh   build/kotlin/plugin-2.2.jar, plugin-2.3.jar and plugin-2.4.jar
# The three compilers are pinned here with their SHA-256 and downloaded into build/tools once. The maintainer
# approved them (spec/wiki/constraints/CON-009-no-new-tooling-or-dependencies-without-the-maintainer.md).
# Exits 3 when one cannot be downloaded. JAVAC names the javac to use, else the one on the PATH. Jars that
# fit the sources are kept.
set -eu

cd "$(dirname "$0")/.."
# The oldest version of each group: what is built against it runs with the newer ones of the group.
compilers="2.2:2.2.0:1adb6f1a5845ba0aa5a59e412e44c8e405236b957de1a9683619f1dca3b16932
2.3:2.3.20:222ba516cdc4052ce0be9d2ec6adf3c5c64fc53156d7dd91d1f5317809431b98
2.4:2.4.0:ba1b9e6eb6ddc3275079224f2e9ea4a2b02eef7d59ce2d38404f04b22613c20a"
tools=$PWD/build/tools

# A tool next to javac; a javac linked alone into a folder has none there: from the PATH.
beside() { t=$(dirname "${JAVAC:-$(command -v javac)}")/$1; [ -x "$t" ] || t=$1; echo "$t"; }
JAVA=$(beside java) JAR=$(beside jar)
sha() { shasum -a 256 "$@" 2>/dev/null || sha256sum "$@"; }

sources=$(sha scripts/kotlin-plugin.sh extractors/jvm/kotlin/*/*.kt | sha)
if [ "$(cat build/kotlin/sources 2>/dev/null)" = "$sources" ]; then exit 0; fi
rm -rf build/kotlin
mkdir -p build/kotlin "$tools"

# download <version> <sha256>: the compiler, in build/tools/kotlinc-<version>/kotlinc. jar, which unpacks
# it, drops the executable bit of kotlinc, without which a scan does not find the compiler on the PATH.
download() {
  zip=$tools/kotlin-compiler-$1.zip
  if [ ! -f "$zip" ]; then
    curl -fsSL --retry 2 -o "$zip.$$" "https://github.com/JetBrains/kotlin/releases/download/v$1/kotlin-compiler-$1.zip" || { rm -f "$zip.$$"; return 3; }
    mv "$zip.$$" "$zip"
  fi
  got=$(sha "$zip")
  [ "${got%% *}" = "$2" ] || { rm -f "$zip"; echo "kotlin-plugin.sh: kotlin-compiler-$1.zip: SHA-256 ${got%% *}, expected $2" >&2; return 1; }
  if [ -f "$tools/kotlinc-$1/kotlinc/lib/kotlin-compiler.jar" ]; then chmod +x "$tools/kotlinc-$1/kotlinc/bin/kotlinc"; return; fi
  rm -rf "$tools/kotlinc-$1.$$" "$tools/kotlinc-$1" && mkdir -p "$tools/kotlinc-$1.$$"
  (cd "$tools/kotlinc-$1.$$" && "$JAR" xf "$zip" && chmod +x kotlinc/bin/kotlinc) && mv "$tools/kotlinc-$1.$$" "$tools/kotlinc-$1"
}

# compile <group> <version>: build/kotlin/plugin-<group>.jar.
compile() {
  out=build/kotlin/$1 home=build/tools/kotlinc-$2/kotlinc
  mkdir -p "$out/META-INF/services"
  "$JAVA" -cp "$home/lib/kotlin-compiler.jar" org.jetbrains.kotlin.cli.jvm.K2JVMCompiler -kotlin-home "$home" -no-reflect -nowarn \
    -Xcontext-parameters -jvm-target 17 -cp "$home/lib/kotlin-compiler.jar" -d "$out" extractors/jvm/kotlin/src "extractors/jvm/kotlin/v$1" > "$out.log" 2>&1 \
    || { cat "$out.log" >&2; return 1; }
  echo depviewer.kotlin.DepviewerRegistrar > "$out/META-INF/services/org.jetbrains.kotlin.compiler.plugin.CompilerPluginRegistrar"
  "$JAR" --create --file "build/kotlin/plugin-$1.jar" -C "$out" .
  rm -r "$out" "$out.log"
}

for c in $compilers; do
  v=${c#*:}
  download "${v%:*}" "${v#*:}" || exit $?
done
pids=
for c in $compilers; do
  v=${c#*:}
  compile "${c%%:*}" "${v%:*}" & pids="$pids $!"
done
for p in $pids; do wait "$p"; done   # set -e: a build that failed ends the script
echo "$sources" > build/kotlin/sources
