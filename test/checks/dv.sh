#!/bin/sh
# Runs one scan with the Java core and, when DV_GO names the Go core, with the Go core too, with the
# same arguments and environment (spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md).
# It records a different exit code, or different data in the -o file (test/checks/same_data.py), in
# build/parity-failures.log, and scripts/check.sh fails on that file at its next step. The wording of
# messages may differ, so stdout and stderr are not compared, except for `check`
# (spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md): its JSON report is compared
# as data, its text report on the lines that name violations (each violation, its references and the
# resolved fingerprints) and, unless it writes a file, once more with --format json as data, its --out
# file as HTML whatever its name, and with --update-baseline the baselines both cores write, as data.
# The Go core starts from the baseline the Java core read.
# It prints the Java core's stdout and stderr and exits with its code, so a check that ran the Java
# core reads the same output through this script, also one that expects the scan to fail.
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

out= prev= template=$ROOT/viewer.html check= format=text baseline= update=
[ "${1:-}" = check ] || { [ "${1:-}" = --template ] && [ "${3:-}" = check ]; } && check=1
for a in "$@"; do
  case $prev in -o|--out) out=$a ;; --template) template=$a ;; --format) format=$a ;; --baseline) baseline=$a ;; esac
  [ "$a" = --update-baseline ] && update=1
  prev=$a
done
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
[ -z "$out" ] || rm -f "$out"
# --update-baseline reads the baseline it rewrites: the Go core gets the one the Java core read.
[ -n "$check" ] && [ -n "$update" ] && [ -e "$baseline" ] && cp "$baseline" "$tmp/baseline.in"

"$JAVA" -cp "$CP" depviewer.DepScan --template "$ROOT/viewer.html" "$@" > "$tmp/java.out" 2> "$tmp/java.err"
code=$?

# report <java stdout> <go stdout>: the JSON reports as data; both empty (invalid input) is the same.
report() {
  [ ! -s "$tmp/$1" ] && [ ! -s "$tmp/$2" ] && return
  python3 -I "$ROOT/test/checks/same_data.py" json "$tmp/$1" "$tmp/$2" > "$tmp/data" 2>&1 \
    || { diffs="$diffs${diffs:+, }the JSON report"; sed 's/^/  /' "$tmp/data" >> "$tmp/diff"; }
}

if [ -n "${DV_GO:-}" ]; then
  [ -z "$out" ] || [ ! -e "$out" ] || mv "$out" "$tmp/java.file"
  if [ -n "$check" ] && [ -n "$update" ]; then
    [ ! -e "$baseline" ] || mv "$baseline" "$tmp/java.baseline"
    [ ! -e "$tmp/baseline.in" ] || cp "$tmp/baseline.in" "$baseline"
  fi
  jhome=$(dirname "$(dirname "$(readlink -f "$(command -v "$JAVA")")")")
  JAVA_HOME=$jhome DEPVIEWER_JVM_EXTRACTOR=${DV_JVM:-$ROOT/build/classes} "$DV_GO" "$@" > "$tmp/go.out" 2> "$tmp/go.err"
  gocode=$?
  diffs=
  : > "$tmp/diff"
  [ "$code" = "$gocode" ] || diffs="exit code $code (Java) and $gocode (Go)"
  if [ -n "$out" ]; then
    if [ -e "$tmp/java.file" ] && [ -e "$out" ]; then
      case $check:$out in
        :*.json) python3 -I "$ROOT/test/checks/same_data.py" json "$tmp/java.file" "$out" ;;
        *) python3 -I "$ROOT/test/checks/same_data.py" html "$template" "$tmp/java.file" "$out" ;;
      esac > "$tmp/data" 2>&1 || { diffs="$diffs${diffs:+, }$out"; sed 's/^/  /' "$tmp/data" >> "$tmp/diff"; }
    elif [ -e "$tmp/java.file" ] || [ -e "$out" ]; then
      diffs="$diffs${diffs:+, }only one core wrote $out"
    fi
    rm -f "$out"
    [ ! -e "$tmp/java.file" ] || mv "$tmp/java.file" "$out"
  fi
  if [ -n "$check" ] && [ -n "$update" ]; then
    if [ -e "$tmp/java.baseline" ] && [ -e "$baseline" ]; then
      python3 -I "$ROOT/test/checks/same_data.py" json "$tmp/java.baseline" "$baseline" > "$tmp/data" 2>&1 \
        || { diffs="$diffs${diffs:+, }$baseline"; sed 's/^/  /' "$tmp/data" >> "$tmp/diff"; }
    elif [ -e "$tmp/java.baseline" ] || [ -e "$baseline" ]; then
      diffs="$diffs${diffs:+, }only one core wrote $baseline"
    fi
    rm -f "$baseline"
    [ ! -e "$tmp/java.baseline" ] || mv "$tmp/java.baseline" "$baseline"
  fi
  if [ -n "$check" ] && [ "$format" = json ]; then
    report java.out go.out
  elif [ -n "$check" ]; then
    # The lines that name violations: a violation (file, severity, rule), a reference (indented) and a
    # resolved fingerprint. Messages such as overlaps, "no rules in" and the summary may be worded differently.
    for c in java go; do
      grep -E '^    |^resolved  |  (error|warning)  ' "$tmp/$c.out" | grep -v '^warning  overlap  ' > "$tmp/$c.report"
    done
    diff "$tmp/java.report" "$tmp/go.report" > "$tmp/data" 2>&1 \
      || { diffs="$diffs${diffs:+, }the text report"; sed 's/^/  /' "$tmp/data" >> "$tmp/diff"; }
    # The text report leaves out data (keys, exact, counts, the summary): the JSON report of the same run.
    if [ -z "$out" ] && [ -z "$update" ]; then
      "$JAVA" -cp "$CP" depviewer.DepScan --template "$ROOT/viewer.html" "$@" --format json > "$tmp/java.json" 2> /dev/null
      jj=$?
      JAVA_HOME=$jhome DEPVIEWER_JVM_EXTRACTOR=${DV_JVM:-$ROOT/build/classes} "$DV_GO" "$@" --format json > "$tmp/go.json" 2> /dev/null
      gj=$?
      [ "$jj" = "$gj" ] || diffs="$diffs${diffs:+, }exit code $jj (Java) and $gj (Go) with --format json"
      report java.json go.json
    fi
  fi
  if [ -n "$diffs" ]; then
    { echo "the Java and the Go core differ ($diffs): $*"; cat "$tmp/diff"; } >> "$ROOT/build/parity-failures.log"
  fi
fi

cat "$tmp/java.out"
cat "$tmp/java.err" >&2
exit "$code"
