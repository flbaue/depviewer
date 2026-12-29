#!/usr/bin/env python3
"""ISS-210: Feed a SARIF report with hostile names through the annotate JQ program of
scripts/action.sh and assert that no unexpected workflow command is emitted.

The annotate mode intentionally emits ::error/::warning workflow commands. Its safety rests on
the JQ escaping functions (data, prop) neutralising %, \\r, \\n, : and ,. This test verifies that
a scanned name containing ::, newlines, % and other metacharacters cannot inject a workflow
command the action did not mean.

Run: python3 -I test/checks/annotate_hostile.py
"""
import json
import re
import subprocess
import sys

# The JQ program of result in scripts/action.sh, $mode annotate branch.
JQ_ANNOTATE = r'''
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
| $run.results[]
| ($run.tool.driver.rules[.ruleIndex].name // (.ruleId | split("/") | last)) as $rule
| (.locations[0].physicalLocation // {}) as $p
| ($p.artifactLocation.uri // "" | unescape) as $file
| ($p.region.startLine // 0) as $line
| (.baselineState == "unchanged") as $old
| if $old then empty
  else "::\(.level) " + ([if $file != "" then "file=\($file | prop),line=\($line)" else empty end,
                          "title=\($rule | prop)"] | join(",")) + "::\(.message.text | data)"
  end
'''

# A workflow command the action means to emit: ::error|warning with file/line/title properties
# (file and line are omitted when the violation has no file), then ::message.
# Values must have no unescaped : or , (they are %-escaped by the JQ prop function).
ANNOTATION = re.compile(r"::(error|warning) (file=[^,:\n]*,line=[0-9]+,)?title=[^,:\n]*::")


def fail(msg):
    print("FAIL: " + msg, file=sys.stderr)
    sys.exit(1)


def hostile_sarif():
    """A SARIF report whose names try to inject workflow commands."""
    evil_file = "foo::error::x.java"  # :: in the file name
    evil_rule = "my:rule,with:colons"  # : and , in the rule name
    evil_message = "line1\n::error file=evil.java,line=1,title=injected::pwned"  # newline + command
    evil_message_pct = "100% ::warning::done"  # % before a command
    evil_message_cr = "a\r::error::cr"  # carriage return

    def result(rule_idx, uri, line, message, level="error"):
        return {
            "ruleIndex": rule_idx,
            "level": level,
            "message": {"text": message},
            "locations": [{"physicalLocation": {
                "artifactLocation": {"uri": uri},
                "region": {"startLine": line},
            }}],
        }

    return {
        "runs": [{
            "tool": {"driver": {"rules": [
                {"name": evil_rule},
                {"name": "normal-rule"},
            ]}},
            "results": [
                result(0, evil_file, 1, "normal message"),
                result(1, "src/File.java", 42, evil_message),
                result(1, "src/File.java", 43, evil_message_pct),
                result(1, "src/File.java", 44, evil_message_cr),
                result(1, "", 0, "no file at all\n::error::injected"),
            ],
        }],
    }


def main():
    sarif = hostile_sarif()
    proc = subprocess.run(
        ["jq", "-r", "--arg", "mode", "annotate", JQ_ANNOTATE],
        input=json.dumps(sarif),
        capture_output=True, text=True,
    )
    if proc.returncode != 0:
        fail(f"jq failed: {proc.stderr}")

    output = proc.stdout
    annotations = 0
    for line in output.splitlines():
        s = line.lstrip()
        if not s.startswith("::"):
            continue
        # A line starting with :: is read as a workflow command by the runner.
        # It must be one the action means: an annotation with escaped values.
        if ANNOTATION.match(s):
            annotations += 1
        else:
            fail(f"a workflow command the action did not mean: {line!r}")

    # We expect 5 annotations (one per result, none baselined).
    # The hostile names are neutralised: newlines become %0A (literal text, not a line break),
    # so a name containing ::error cannot start a new line that the runner reads as a command.
    if annotations != 5:
        fail(f"expected 5 annotations, got {annotations}:\n{output}")

    # Verify the escaping actually neutralised the hostile content.
    if "%0A" not in output:
        fail("newline was not escaped to %0A")
    if "%25" not in output:
        fail("% was not escaped to %25")

    print(f"ok ({annotations} annotations, hostile names neutralised)")


if __name__ == "__main__":
    main()
