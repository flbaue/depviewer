"""Relative Markdown links in the user docs, the guides and the wiki name a file and a heading that exist.

GitHub opens a link to a missing heading at the top of the page, so nobody sees that it is broken.
Checks `[text](target)` and `[text]: target` in every Markdown file Git tracks, apart from vendored
code, fixtures, raw sources and the files systems42 owns. Links in code are text. A web link is
not checked. Wikilinks belong to wiki_links.py.

Usage: python3 -I test/checks/doc_links.py [work tree]   (default: .)
       python3 -I test/checks/doc_links.py --self-test   (it must catch planted errors)
"""
import re
import subprocess
import sys
import tempfile
from pathlib import Path
from urllib.parse import unquote

EXCLUDED = re.compile(r"(^|/)(vendor|node_modules)/|^test/fixture|^spec/(raw|_system|docs|\.agents|\.claude)/")
CODE = re.compile(r"^[ \t]*(```|~~~).*?^[ \t]*\1[^\n]*$|(?<!`)(`+)(?!`).+?(?<!`)\2(?!`)", re.S | re.M)
FENCE = re.compile(r"^[ \t]*(```|~~~).*?^[ \t]*\1[^\n]*$", re.S | re.M)
LINK = re.compile(r"\]\(\s*<?([^)\s>]+)>?(?:\s+\"[^\"]*\")?\s*\)|^[ ]{0,3}\[[^\]^]+\]:\s+<?([^\s>]+)", re.M)
HEADING = re.compile(r"^ {0,3}#{1,6}[ \t]+(.+?)(?:[ \t]+#+)?[ \t]*$", re.M)
ANCHOR = re.compile(r"<[^>]*\s(?:id|name)=[\"']([^\"']+)[\"']")
OUTSIDE = re.compile(r"^([a-z][a-z0-9+.-]*:|//)", re.I)


def anchors(text):
    """The anchors GitHub gives the headings of a page, and those set by hand."""
    text, seen, found = FENCE.sub("", text), {}, set(ANCHOR.findall(text))
    for title in HEADING.findall(text):
        title = re.sub(r"!?\[([^\]]*)\]\([^)]*\)", r"\1", title)
        slug = re.sub(r"[^\w\- ]", "", title.lower()).replace(" ", "-")
        n = seen.get(slug, 0)
        seen[slug] = n + 1
        found.add(f"{slug}-{n}" if n else slug)
    return found


def files(root):
    out = subprocess.run(["git", "-C", str(root), "ls-files", "-z", "*.md"], capture_output=True, check=True)
    return [p for p in out.stdout.decode().split("\0") if p and not EXCLUDED.search(p) and (root / p).is_file()]


def check(root):
    """The errors of the tracked Markdown files under root, and the number of files and links."""
    errors, count, known = [], 0, {}
    pages = files(root)
    for name in pages:
        page = root / name
        text = CODE.sub(lambda m: "\n" * m[0].count("\n"), page.read_text(encoding="utf-8"))
        for found in LINK.finditer(text):
            link = found[1] or found[2]
            if OUTSIDE.match(link):
                continue
            count += 1
            line = text.count("\n", 0, found.start()) + 1
            path, _, heading = link.partition("#")
            target = page.parent / unquote(path) if path else page
            if not target.exists():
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
                                            "```\n# Not a heading\n```\n<a id=\"by-hand\"></a>\n")
        a = root / "a.md"
        a.write_text("# Top\n[1](docs/b.md) [2](docs/b.md#the---x-option-and-more) [3](docs/b.md#same-1) [4](#top)\n"
                     "[5](https://example.org/x#y) [6](docs) [7](docs/b.md#by-hand) `[8](gone.md)`\n"
                     "```\n[9](gone.md)\n```\n[r]: docs/b.md#same\n")
        subprocess.run(["git", "init", "-q", tmp], check=True)
        subprocess.run(["git", "-C", tmp, "add", "."], check=True)
        if check(root)[0]:
            sys.exit(f"FAIL: doc_links.py rejects good links: {check(root)[0]}")
        a.write_text("# Top\n[1](gone.md)\n[2](docs/b.md#not-a-heading) [3](#gone)\n[r]: docs/b.md#same-2\n")
        errors = check(root)[0]
        wanted = ["a.md:2: gone.md: no such file", "a.md:3: docs/b.md#not-a-heading: no such heading",
                  "a.md:3: #gone: no such heading", "a.md:4: docs/b.md#same-2: no such heading"]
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
