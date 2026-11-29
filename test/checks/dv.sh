#!/bin/sh
# Runs one scan with the Java core and, when DV_GO names the Go core, with the Go core too, with the
# same arguments and environment (spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md,
# FR-072). It records any difference in exit code, stdout, stderr or the -o file, apart from
# "generated", in build/parity-failures.log, and scripts/check.sh fails on that file at its next step.
# It prints the Java core's stdout and stderr and exits with its code, so a check that ran the Java
# core reads the same output through this script, also one that expects the scan to fail.
#
# What the comparison leaves out, because it is not the core's own output or may differ by design:
#   - the JVM's "Picked up ..." lines (the Java core is itself a JVM),
#   - the reason a JDK could not be run (a Java and a Go error message when it does not start, FR-072),
#   - the one-time "installing ... (npm ci, one time)" and "(dart pub get, one time)" lines: the
#     first core installs, so the second has nothing to install.
#
# Environment:
#   DV_GO        the Go core binary; empty: the Java core only
#   DV_JAVA      the java that runs the Java core (default: java on the PATH)
#   DV_JAVA_CP   the Java core's classpath (default: build/classes)
#   DV_JVM       DEPVIEWER_JVM_EXTRACTOR for the Go core (default: build/classes)
# DEPVIEWER_HOME defaults to the repository for both cores, as the wrapper sets it. The Go core gets
# JAVA_HOME set to the JDK that runs the Java core: that JDK is the Java core's last candidate, and
# JAVA_HOME is the Go core's (FR-072).
set -u
ROOT=$(cd "$(dirname "$0")/../.." && pwd -P)
JAVA=${DV_JAVA:-java}
CP=${DV_JAVA_CP:-$ROOT/build/classes}
DEPVIEWER_HOME=${DEPVIEWER_HOME:-$ROOT}
export DEPVIEWER_HOME

out= prev=
for a in "$@"; do
  case $prev in -o|--out) out=$a ;; esac
  prev=$a
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
[ -z "$out" ] || rm -f "$out"

"$JAVA" -cp "$CP" depviewer.DepScan --template "$ROOT/viewer.html" "$@" > "$tmp/java.out" 2> "$tmp/java.err"
code=$?

if [ -n "${DV_GO:-}" ]; then
  [ -z "$out" ] || [ ! -e "$out" ] || mv "$out" "$tmp/java.file"
  jhome=$(dirname "$(dirname "$(readlink -f "$(command -v "$JAVA")")")")
  JAVA_HOME=$jhome DEPVIEWER_JVM_EXTRACTOR=${DV_JVM:-$ROOT/build/classes} "$DV_GO" "$@" > "$tmp/go.out" 2> "$tmp/go.err"
  gocode=$?
  diffs=
  : > "$tmp/diff"
  [ "$code" = "$gocode" ] || diffs="exit code $code (Java) and $gocode (Go)"
  norm() {
    grep -v '^Picked up \|(npm ci, one time)\.\.\.$\|(dart pub get, one time)\.\.\.$' "$1" \
      | sed 's/^\(Java\/Kotlin: JDK ([a-z]*: [^)]*)\) could not be run: .*, trying the next one$/\1 could not be run: <reason>, trying the next one/' || true
  }
  for s in out err; do
    norm "$tmp/java.$s" > "$tmp/java.$s.n"
    norm "$tmp/go.$s" > "$tmp/go.$s.n"
    cmp -s "$tmp/java.$s.n" "$tmp/go.$s.n" || { diffs="$diffs${diffs:+, }std$s"; diff "$tmp/java.$s.n" "$tmp/go.$s.n" | sed 's/^/  /' | head -20 >> "$tmp/diff"; }
  done
  if [ -n "$out" ]; then
    if [ -e "$tmp/java.file" ] && [ -e "$out" ]; then
      for f in "$tmp/java.file" "$out"; do sed 's/"generated":"[^"]*"/"generated":""/' "$f" > "$f.n"; done
      cmp -s "$tmp/java.file.n" "$out.n" || diffs="$diffs${diffs:+, }$out"
      rm -f "$out.n"
    elif [ -e "$tmp/java.file" ] || [ -e "$out" ]; then
      diffs="$diffs${diffs:+, }only one core wrote $out"
    fi
    rm -f "$out"
    [ ! -e "$tmp/java.file" ] || mv "$tmp/java.file" "$out"
  fi
  if [ -n "$diffs" ]; then
    { echo "the Java and the Go core differ ($diffs): $*"; cat "$tmp/diff"; } >> "$ROOT/build/parity-failures.log"
  fi
fi

cat "$tmp/java.out"
cat "$tmp/java.err" >&2
exit "$code"
