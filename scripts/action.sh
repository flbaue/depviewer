#!/bin/sh
# The steps of the GitHub Action in action.yml
# (spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md):
#   scripts/action.sh install   installs the release binary VERSION (vX.Y.Z or latest) for the runner
#                               into $RUNNER_TEMP/depviewer/bin, checked against the release's
#                               SHA256SUMS, and adds that folder to $GITHUB_PATH
#   scripts/action.sh check     runs depviewer check with the inputs and writes the SARIF report to
#                               a new folder in $RUNNER_TEMP; exit-code and sarif go to $GITHUB_OUTPUT.
#                               skipped says whether the scan skipped code: such a report is not
#                               uploaded (FR-145). It fails only when check wrote no report.
#   scripts/action.sh result    lists the gaps of the scan and the violations of the report, these also
#                               as annotations when it was not uploaded, and fails when check failed
# action.yml passes the inputs as environment variables. DEPVIEWER_RELEASES replaces
# https://github.com/flbaue/depviewer/releases, for the test in scripts/check/review.sh.
set -eu

fail() { echo "depviewer action: $*" >&2; exit 1; }

# sha256 hashes from stdin: with a backslash in the file's path, as in RUNNER_TEMP on Windows, GNU
# sha256sum would start its line with a backslash.
sha256() { if command -v sha256sum >/dev/null 2>&1; then sha256sum < "$1"; else shasum -a 256 < "$1"; fi | cut -d' ' -f1; }

install() {
  case "$RUNNER_OS" in
    Linux) os=linux ;; macOS) os=darwin ;; Windows) os=windows ;;
    *) fail "no depviewer binary for the runner OS $RUNNER_OS" ;;
  esac
  case "$RUNNER_ARCH" in
    X64) arch=amd64 ;; ARM64) arch=arm64 ;;
    *) fail "no depviewer binary for the runner architecture $RUNNER_ARCH" ;;
  esac
  name=depviewer-$os-$arch exe=depviewer
  [ "$os" != windows ] || { name=$name.exe; exe=depviewer.exe; }
  releases=${DEPVIEWER_RELEASES:-https://github.com/flbaue/depviewer/releases}
  case "$VERSION" in
    latest) url=$releases/latest/download ;;
    v[0-9]*.[0-9]*.[0-9]*) url=$releases/download/$VERSION ;;
    *) fail "version must be latest or a release tag such as v1.2.3, not '$VERSION'" ;;
  esac
  dir=$RUNNER_TEMP/depviewer
  mkdir -p "$dir/bin"
  curl -fsSL --retry 3 -o "$dir/$name" "$url/$name"
  curl -fsSL --retry 3 -o "$dir/SHA256SUMS" "$url/SHA256SUMS"
  want=$(awk -v n="$name" '$2 == n || $2 == "*" n { print $1 }' "$dir/SHA256SUMS")
  [ -n "$want" ] || fail "the SHA256SUMS of $VERSION list no $name"
  got=$(sha256 "$dir/$name")
  [ "$got" = "$want" ] || fail "$name has the SHA-256 $got, but SHA256SUMS lists $want"
  mv "$dir/$name" "$dir/bin/$exe"
  chmod +x "$dir/bin/$exe"
  echo "$dir/bin" >> "$GITHUB_PATH"
  echo "depviewer $("$dir/bin/$exe" --version) for $os/$arch"
}

check() {
  tmp=$(mktemp -d "$RUNNER_TEMP/depviewer-check.XXXXXX") # its own folder: the action may run twice in a job
  out=$tmp/depviewer.sarif
  set -- check --format sarif --fail-on "${FAIL_ON:-error}"
  [ -z "${RULES:-}" ] || set -- "$@" --rules "$RULES"
  [ -z "${BASELINE:-}" ] || set -- "$@" --baseline "$BASELINE"
  [ "${ALLOW_INCOMPLETE:-false}" != true ] || set -- "$@" --allow-incomplete
  if [ "${CHANGED_ONLY:-false}" = true ]; then
    if [ -n "${BASE_SHA:-}" ] && [ "${UPLOAD:-true}" = true ]; then
      echo "::warning::changed-only with the upload: code scanning shows the alerts of the other files as fixed. Set upload: false, or leave changed-only off."
    fi
    if [ -n "${BASE_SHA:-}" ]; then
      # The files between the pull request's base and the checked out merge commit.
      git cat-file -e "$BASE_SHA^{commit}" 2>/dev/null || git fetch --quiet --no-tags --depth=1 origin "$BASE_SHA"
      # Not in a pipe: sh has no pipefail, and a failed diff must stop the step, not list no file.
      # Git quotes a name with a newline or a byte that is not ASCII, one line each, and check
      # --changed unquotes it.
      git -c core.quotePath=true diff --no-renames --name-only "$BASE_SHA" HEAD > "$tmp/changed.txt"
      echo "Checking the violations in the $(grep -c . "$tmp/changed.txt" || true) files the pull request changes"
      set -- "$@" --changed "$tmp/changed.txt"
    else
      echo "changed-only applies to pull requests: checking every file"
    fi
  fi
  set -f # args and projects are split at spaces, never expanded
  set -- "$@" ${ARGS:-} ${PROJECTS:-.}
  set +f
  dv=${DEPVIEWER:-depviewer}
  command -v "$dv" > /dev/null 2>&1 || fail "no depviewer binary: $dv"
  code=0
  t=$(token)
  echo "::stop-commands::$t" # the scan's messages name files of the scanned code, see result
  # The runner reads stdout and stderr apart and not in order: the messages go to stdout, so that
  # none comes before the stop or after the resume.
  "$dv" "$@" 2>&1 > "$out" || code=$?
  echo "::$t::"
  echo "exit-code=$code" >> "$GITHUB_OUTPUT"
  # Exit code 2 with a report is an incomplete scan, without one it is invalid input.
  case $code in
    0 | 1) ;;
    2) [ -s "$out" ] || exit 2 ;;
    *) exit "$code" ;;
  esac
  echo "sarif=$out" >> "$GITHUB_OUTPUT"
  # GitHub would show the alerts of the skipped code as fixed. The quotes of a name in the report are
  # escaped, so no scanned code can hold this text.
  skipped=false
  ! grep -q '"descriptor":{"id":"skipped"}' "$out" || skipped=true
  echo "skipped=$skipped" >> "$GITHUB_OUTPUT"
}

# The jq program of result. With $mode list, one line per violation, its control characters as "?";
# with $mode annotate, a workflow command per violation not in the baseline, its values escaped. A
# path is unescaped from the URI, as UTF-8.
# With $mode gaps, one line per gap of the scan.
JQ='
def hexval: ascii_downcase | explode | map(if . >= 97 then . - 87 else . - 48 end) | .[0] * 16 + .[1];
def utf8: reduce .[] as $b ({cps: [], need: 0, cp: 0};
  if .need > 0 then .cp = .cp * 64 + $b % 64 | .need -= 1 | if .need == 0 then .cps += [.cp] else . end
  elif $b < 128 then .cps += [$b]
  elif $b >= 240 then .cp = $b % 8 | .need = 3
  elif $b >= 224 then .cp = $b % 16 | .need = 2
  else .cp = $b % 32 | .need = 1 end) | .cps | implode;
def unescape: [scan("%[0-9A-Fa-f]{2}|.") | if length == 3 then .[1:] | hexval else explode[] end] | utf8;
def data: gsub("%"; "%25") | gsub("\r"; "%0D") | gsub("\n"; "%0A");
def prop: data | gsub(":"; "%3A") | gsub(","; "%2C");
.runs[0] as $run
| if $mode == "gaps" then
    ($run.invocations[0].toolExecutionNotifications // [])[] | "  gap  \(.message.text)" | gsub("[[:cntrl:]]"; "?")
  else $run.results[]
| ($run.tool.driver.rules[.ruleIndex].name // (.ruleId | split("/") | last)) as $rule
| (.locations[0].physicalLocation // {}) as $p
| ($p.artifactLocation.uri // "" | unescape) as $file
| ($p.region.startLine // 0) as $line
| (.baselineState == "unchanged") as $old
| if $mode == "list" then
    ("  " + (if $file == "" then "-" else "\($file):\($line)" end) + "  \(.level)  \(.message.text)"
     + (if $old then "  baselined" else "" end)) | gsub("[[:cntrl:]]"; "?")
  elif $old then empty
  else "::\(.level) " + ([if $file != "" then "file=\($file | prop),line=\($line)" else empty end,
                          "title=\($rule | prop)"] | join(",")) + "::\(.message.text | data)"
  end
  end
'

# token is a random token for ::stop-commands::, which no name in the scanned code can know.
token() { od -An -N16 -tx1 /dev/urandom | tr -d ' \n'; }

result() {
  if [ -n "${SARIF:-}" ] && [ -f "$SARIF" ]; then
    if command -v jq > /dev/null 2>&1; then
      # The runner reads a line that starts with :: as a workflow command, also after spaces, and
      # names from the scanned code could start one: the list is written with commands stopped.
      t=$(token)
      echo "::stop-commands::$t"
      st=0
      jq -r --arg mode gaps "$JQ" "$SARIF" || st=$?
      [ "$st" != 0 ] || jq -r --arg mode list "$JQ" "$SARIF" || st=$?
      echo "::$t::" # also when jq failed: else the commands of the job's later steps stay stopped
      [ "$st" = 0 ] || fail "$SARIF is no SARIF report jq can read"
      if [ "${SKIPPED:-false}" = true ] && [ "${UPLOAD:-true}" = true ]; then
        echo "The scan skipped code, so the report is not uploaded: code scanning would show the alerts of that code as fixed."
      fi
      [ "${UPLOAD:-true}" = true ] && [ "${SKIPPED:-false}" != true ] || jq -r --arg mode annotate "$JQ" "$SARIF"
    else
      echo "jq not found: the violations are in $SARIF"
    fi
  fi
  case "${CODE:-}" in
    0) echo "depviewer check: no failing violations" ;;
    1) fail "depviewer check found failing violations" ;;
    2) [ -n "${SARIF:-}" ] || fail "depviewer check could not run, its message is in the log of the step before"
      fail "the scan is incomplete, see the gaps above. Install what is missing, or set allow-incomplete: true if the scan skipped code on purpose" ;;
    *) fail "depviewer check ended with exit code '${CODE:-}'" ;;
  esac
}

case "${1:-}" in
  install | check | result) "$1" ;;
  *) echo "usage: scripts/action.sh install|check|result" >&2; exit 2 ;;
esac
