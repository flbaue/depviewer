"""Checks that an output sample of docs/agents.md matches the real output of its command.

Usage: agent_doc.py <page> <command> <output file>
       agent_doc.py <page> --all-run <file with the commands run, one per line>
       agent_doc.py <page> --file <path> <output file>
       agent_doc.py <page> --functions <requirement page>

The sample is the first fenced block after the block that holds the command, unless that block is
another `sh` block or a file (then the page shows no output for the command). A file is a block
whose info string names it, as in ```sh file=.claude/hooks/check.sh; --file writes its text. A `json` sample must equal one
of the JSON values in the output. Any other sample must have its lines, apart from `...` lines, as
lines of the output, in the same order. With --all-run, every line of every `sh` block of the page
must be one of the commands run. With --functions, the page has a table row for each function of edit
mode that the table of the requirement (FR-159) names, with something in its second column.
"""
import json
import re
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
            return None if lang == "sh" or file_of(lang) else (lang, lines)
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


def file_of(info):
    """The file a block's info string names, or None."""
    for word in info.split()[1:]:
        if word.startswith("file="):
            return word[len("file="):]
    return None


def write_file(page, path, output):
    found = [lines for lang, lines in blocks(open(page, encoding="utf-8").read()) if file_of(lang) == path]
    if len(found) != 1:
        sys.exit(f"the page has {len(found)} blocks for the file {path}")
    open(output, "w", encoding="utf-8").write("\n".join(found[0]) + "\n")


def rows(path, header):
    """The rows of the table whose header starts with this cell: the first cell, without links in parentheses -> the second."""
    out, inside = {}, False
    for line in open(path, encoding="utf-8"):
        cells = [c.strip() for c in line.strip().strip("|").split("|")] if line.startswith("|") else []
        if not cells:
            inside = False
        elif inside:
            out[re.sub(r"\s*\(.*\)$", "", cells[0])] = cells[1] if len(cells) > 1 else ""
        elif cells[0] == header:
            inside = True
    out.pop("---", None)
    return out


def functions(page, requirement):
    header = "Developer in edit mode"
    want, got = rows(requirement, header), rows(page, header)
    if len(want) < 6:
        sys.exit(f"{requirement} names only {len(want)} functions of edit mode")
    missing = [f for f in want if not got.get(f)]
    if missing:
        sys.exit("functions of edit mode without a row for agents: " + ", ".join(missing))


def main():
    if sys.argv[2] == "--functions":
        functions(sys.argv[1], sys.argv[3])
        return
    if sys.argv[2] == "--all-run":
        all_run(sys.argv[1], sys.argv[3])
        return
    if sys.argv[2] == "--file":
        write_file(sys.argv[1], sys.argv[3], sys.argv[4])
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
