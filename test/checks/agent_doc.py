"""Checks that an output sample of docs/agents.md matches the real output of its command.

Usage: agent_doc.py <page> <command> <output file>
       agent_doc.py <page> --all-run <file with the commands run, one per line>

The sample is the first fenced block after the block that holds the command, unless that block is
another `sh` block (then the page shows no output for the command). A `json` sample must equal one
of the JSON values in the output. Any other sample must have its lines, apart from `...` lines, as
lines of the output, in the same order. With --all-run, every line of every `sh` block of the page
must be one of the commands run.
"""
import json
import sys


def blocks(text):
    """Yields (language, lines) for each fenced block, in order."""
    lang, lines = None, None
    for line in text.splitlines():
        if line.startswith("```"):
            if lines is None:
                lang, lines = line[3:].strip(), []
            else:
                yield lang, lines
                lines = None
        elif lines is not None:
            lines.append(line)


def sample(text, command):
    found = False
    for lang, lines in blocks(text):
        if found:
            return None if lang == "sh" else (lang, lines)
        if command in lines:
            found = True
    if not found:
        sys.exit(f"the page does not show: {command}")
    return None


def values(text):
    dec, i, out = json.JSONDecoder(), 0, []
    while True:
        while i < len(text) and text[i].isspace():
            i += 1
        if i == len(text):
            return out
        v, i = dec.raw_decode(text, i)
        out.append(v)


def main():
    if sys.argv[2] == "--all-run":
        all_run(sys.argv[1], sys.argv[3])
        return
    page, command, output = sys.argv[1:4]
    s = sample(open(page, encoding="utf-8").read(), command)
    if s is None:
        return
    lang, lines = s
    got = open(output, encoding="utf-8").read()
    if lang == "json":
        want = json.loads("\n".join(lines))
        if want not in values(got):
            sys.exit(f"{command}: the page's JSON sample is not in the output:\n{got}")
        return
    rest = iter(got.splitlines())
    for line in lines:
        if line.strip() and line.strip() != "..." and line not in rest:
            sys.exit(f"{command}: the page shows a line the output does not have, or not in this order:\n{line}\noutput:\n{got}")


def all_run(page, ran_file):
    ran = set(open(ran_file, encoding="utf-8").read().splitlines())
    text = open(page, encoding="utf-8").read()
    missing = [line for lang, lines in blocks(text) if lang == "sh" for line in lines if line.strip() and line not in ran]
    if missing:
        sys.exit("commands of the page that the check does not run:\n" + "\n".join(missing))


if __name__ == "__main__":
    main()
