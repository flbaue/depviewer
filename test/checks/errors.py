"""Checks the errors per language of a model (spec/wiki/functional-requirements/FR-119-count-errors-per-language-and-mark-incomplete-languages.md).

Usage: python3 -I test/checks/errors.py <deps.json> [<language>=<n>|<language>=+ ...]
       python3 -I test/checks/errors.py <deps.json> --against <deps.json> [<language>=<difference> ...]

They always add up to the model's errors. `+` is any number above 0. With --against, each language
has that many more errors than in the other model, and one that is not named as many.
"""
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from common import Checker  # noqa: E402


def per_language(c):
    out = {}
    for a in c.data.get("analysis") or []:
        out[a["language"]] = out.get(a["language"], 0) + a.get("errors", 0)
    return out


args = sys.argv[2:]
c = Checker(sys.argv[1])
got = per_language(c)
if args[:1] == ["--against"]:
    other = per_language(Checker(args[1]))
    want = dict.fromkeys(sorted(set(got) | set(other)), 0)
    want.update((k, int(v)) for k, v in (a.split("=") for a in args[2:]))
    for lang, more in want.items():
        c.check(lang in got and got[lang] - other.get(lang, 0) == more, f"{lang}: {got.get(lang)} errors, expected {more} more than {other.get(lang)}")
else:
    for lang, n in (a.split("=") for a in args):
        c.check(lang in got and (got[lang] > 0 if n == "+" else got[lang] == int(n)), f"{lang}: {got.get(lang)} errors, expected {n}")
c.finish("errors.py", skipped=None)   # a model of any project
