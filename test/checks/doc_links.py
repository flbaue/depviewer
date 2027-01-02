"""Relative Markdown links in the user docs, the guides and the wiki name a file and a heading that exist.

GitHub opens a link to a missing heading at the top of the page, so nobody sees that it is broken.
Checks `[text](target)`, `[text]: target`, `href="target"` and `src="target"` in every Markdown file Git tracks, apart from vendored
code, fixtures, raw sources and the files systems42 owns. The target must be tracked too, so that a
generated file does not count. Links in code are text. A web link is not checked. Wikilinks belong to
wiki_links.py. Not supported: underlined headings, emphasis with `_` or an anchor in a heading, links
with spaces or parentheses in the target, a title in single quotes, links from the root (`/docs/x.md`)
and links in an HTML comment. Code indented by four spaces is read as text, because the text of a
nested list is indented too: put an example with a link in a fence.

Usage: python3 -I test/checks/doc_links.py [work tree]   (default: .)
       python3 -I test/checks/doc_links.py --self-test   (it must catch planted errors)
"""
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from urllib.parse import unquote

EXCLUDED = re.compile(r"(^|/)(vendor|node_modules)/|^test/fixture|^spec/(raw|_system|docs|\.agents|\.claude)/")
# A fence ends at a line with at least as many of its own marks and nothing else, or with the page.
BLOCK = (r"^[ \t]*(?:(?:[-*+]|\d+[.)])[ \t]+)*(`{3,}(?=[^`\n]*$)|~{3,}(?!~))[^\n]*"
         r"(?:\n.*?^[ \t]*\1(?:(?<=`)`*|(?<=~)~*)[ \t]*$|.*\Z)")
CODE = re.compile(BLOCK + r"|(?<!`)(`+)(?!`).+?(?<!`)\2(?!`)", re.S | re.M)
FENCE = re.compile(BLOCK, re.S | re.M)
LINK = re.compile(r"\]\(\s*<?([^)\s>]+)>?(?:\s+\"[^\"]*\")?\s*\)|^[ ]{0,3}\[[^\]^]+\]:\s+<?([^\s>]+)|<[^>]*\s(?:href|src)=[\"']([^\"'>]+)[\"']", re.M)
HEADING = re.compile(r"^ {0,3}#{1,6}[ \t]+(.+?)(?:[ \t]+#+)?[ \t]*$", re.M)
ANCHOR = re.compile(r"<[^>]*\s(?:id|name)=[\"']([^\"']+)[\"']")
OUTSIDE = re.compile(r"^([a-z][a-z0-9+.-]*:|//)", re.I)


def anchors(text):
    """The anchors GitHub gives the headings of a page, and those set by hand."""
    seen, found = {}, set(ANCHOR.findall(CODE.sub("", text)))
    for title in HEADING.findall(FENCE.sub("", text)):
        title = re.sub(r"!?\[([^\]]*)\]\([^)]*\)", r"\1", title)
        slug = re.sub(r"[^\w\- ]", "", title.lower()).replace(" ", "-")
        n = seen.get(slug, 0)
        seen[slug] = n + 1
        found.add(f"{slug}-{n}" if n else slug)
    return found


def git(root, *args):
    """Git in root, also when a hook runs this check: its GIT_DIR and GIT_INDEX_FILE name another repository."""
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    return subprocess.run(["git", "-C", str(root), *args], capture_output=True, check=True, env=env).stdout


def tracked(root):
    """The paths Git tracks under root, and their folders."""
    names = {p for p in git(root, "ls-files", "-z").decode().split("\0") if p}
    return names | {folder.as_posix() for p in names for folder in Path(p).parents}


def check(root):
    """The errors of the tracked Markdown files under root, and the number of files and links."""
    errors, count, known = [], 0, {}
    paths = tracked(root)
    pages = sorted(p for p in paths if p.endswith(".md") and not EXCLUDED.search(p) and (root / p).is_file())
    for name in pages:
        page = root / name
        text = CODE.sub(lambda m: "\n" * m[0].count("\n"), page.read_text(encoding="utf-8"))
        for found in LINK.finditer(text):
            link = found[1] or found[2] or found[3]
            if OUTSIDE.match(link):
                continue
            count += 1
            line = text.count("\n", 0, found.start()) + 1
            path, _, heading = link.partition("#")
            path = path.partition("?")[0]
            target = page.parent / unquote(path) if path else page
            if Path(os.path.relpath(target, root)).as_posix() not in paths or not target.exists():
                errors.append(f"{name}:{line}: {link}: no such file")
            elif heading and target.suffix == ".md":
                key = target.resolve()
                if key not in known:
                    known[key] = anchors(target.read_text(encoding="utf-8"))
                if unquote(heading) not in known[key]:
                    errors.append(f"{name}:{line}: {link}: no such heading")
    return errors, len(pages), count


def self_test():
    """The check must pass good links and catch each kind of broken one."""
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        (root / "docs").mkdir()
        (root / "docs" / "b.md").write_text("# The `--x` option, and [more](../a.md)\n## Same\n## Same\n"
                                            "```\n# Not a heading\n<a id=\"fenced\"></a>\n```\n`<a id=\"inline\">` <a id=\"by-hand\"></a>\n")
        a = root / "a.md"
        a.write_text("# Top\n[1](docs/b.md) [2](docs/b.md#the---x-option-and-more) [3](docs/b.md#same-1) [4](#top)\n"
                     "[5](https://example.org/x#y) [6](docs) [7](docs/b.md#by-hand) `[8](gone.md)`\n"
                     "```\n[9](gone.md)\n```\n[10](docs/b.md?plain=1#same)\n"
                     "````md\n```\n[11](gone.md)\n````\n~~~\n```\n[12](gone.md)\n~~~\n- ```sh\n  [13](gone.md)\n  ```\n"
                     "```\n```~\n[14](gone.md)\n```\n[r]: docs/b.md#same\n<img alt=\"x\" src=\"docs/b.md\">\n")
        git(root, "init", "-q")
        git(root, "add", ".")
        (root / "generated.md").write_text("# Not tracked\n")
        if check(root)[0]:
            sys.exit(f"FAIL: doc_links.py rejects good links: {check(root)[0]}")
        a.write_text("1. ~~~\n   ~~~\n[1](gone.md)\n[2](docs/b.md#not-a-heading) [3](#gone)\n[r]: docs/b.md#same-2\n"
                     "<img src=\"gone.png\"> [4](generated.md)\n"
                     "````\n```\n# Gone\n````\n[5](docs/b.md#fenced) [6](docs/b.md#inline) [7](docs/b.md#not-a-heading)\n")
        errors = check(root)[0]
        wanted = ["a.md:3: gone.md: no such file", "a.md:4: docs/b.md#not-a-heading: no such heading",
                  "a.md:4: #gone: no such heading", "a.md:5: docs/b.md#same-2: no such heading",
                  "a.md:6: gone.png: no such file", "a.md:6: generated.md: no such file",
                  *(f"a.md:11: docs/b.md#{a}: no such heading" for a in ("fenced", "inline", "not-a-heading"))]
        if errors != wanted:
            sys.exit(f"FAIL: doc_links.py found {errors}, not {wanted}")
    print("ok (self-test)")


if __name__ == "__main__":
    if sys.argv[1:] == ["--self-test"]:
        self_test()
        sys.exit(0)
    found, pages, links = check(Path(sys.argv[1] if len(sys.argv) > 1 else "."))
    for e in found:
        print("FAIL:", e)
    if found:
        sys.exit(1)
    print(f"ok ({pages} files, {links} relative links)")
