"""Why a scan is not complete, in the reports of check and query
(spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md).

  causes.py <report.json> <language>/<code>...            the gaps name exactly these causes, each with a
                                                          message, and a fix unless the code needs none
  causes.py <report.json> <language>/<code>/<text>...     the message and the fix also contain the text
"""
import json
import sys

with open(sys.argv[1], encoding="utf-8") as f:
    gaps = json.load(f)["gaps"]
found = {}
for entry in (gaps["skipped"] or []) + gaps["errors"]:
    for c in entry["causes"]:
        if not c["message"] or (c["fix"] is None) != (c["code"] == "java-kotlin-references"):
            sys.exit(f"FAIL causes: {sys.argv[1]}: a cause without message or fix: {c}")
        found.setdefault(f"{entry['language']}/{c['code']}", []).append(f"{c['message']} {c['fix']}")
want = {}
for arg in sys.argv[2:]:
    language, code, *text = arg.split("/", 2)
    want.setdefault(f"{language}/{code}", []).extend(text)
if set(found) != set(want):
    sys.exit(f"FAIL causes: {sys.argv[1]}: {found}, expected {sorted(want)}")
for key, texts in want.items():
    for t in texts:
        if not any(t in m for m in found[key]):
            sys.exit(f"FAIL causes: {sys.argv[1]}: {key} does not say {t!r}: {found[key]}")
