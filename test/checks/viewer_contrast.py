"""Contrast of text, arcs and control borders of the viewer in light and dark (spec/wiki/quality-requirements/QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen.md).

Reads the colour variables of the viewer and checks every pair of text colour and background the
viewer uses against WCAG AA (4.5:1), and every pair of control border and background and of arc and
row colour (3:1). The tint of a group's row depends on the colour a user picks, so it is checked with
the viewer's own colours for groups and with black and white. Also checks that the two dark blocks (prefers-color-scheme and
data-theme="dark") define the same colours.

Usage: python3 -I test/checks/viewer_contrast.py build/viewer.html   (as scripts/check.sh joins viewer/)
"""
import re
import sys

MIN = 4.5
MIN_CONTROL = 3.0   # borders of controls and arcs (WCAG 1.4.11)
html = open(sys.argv[1], encoding="utf-8").read()


def block(start, end):
    i = html.index(start)
    return dict(re.findall(r"--([\w-]+):\s*(#[0-9a-fA-F]{6})", html[i:html.index(end, i)]))


light = block(":root {", "}")
dark_media = block(':root:not([data-theme="light"]) {', "}")
dark = block(':root[data-theme="dark"] {', "}")


def lum(h):
    c = [int(h[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    c = [x / 12.92 if x <= 0.03928 else ((x + 0.055) / 1.055) ** 2.4 for x in c]
    return 0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]


def ratio(a, b):
    x, y = lum(a), lum(b)
    return (max(x, y) + 0.05) / (min(x, y) + 0.05)


# The tint of a group's row: this share of the group's colour mixed into the background.
share = int(re.search(r"\.row\.grp[^{]*\{ background: color-mix\(in srgb, var\(--gc\) (\d+)%, var\(--bg\)\)", html).group(1)) / 100
colors = re.findall(r"#[0-9a-f]{6}", re.search(r"const COLORS = \[([^\]]*)\]", html).group(1)) + ["#000000", "#ffffff"]
for theme in (light, dark, dark_media):
    for i, c in enumerate(colors):
        theme[f"tint{i}"] = "#" + "".join(f"{round(int(c[j:j + 2], 16) * share + int(theme['bg'][j:j + 2], 16) * (1 - share)):02x}" for j in (1, 3, 5))

rows = ["bg", "sel", "peer"] + [f"tint{i}" for i in range(len(colors))]
PAIRS = (
    # text in rows, the header, the toolbar and the details panel
    [(fg, bg) for fg in ("fg", "muted") for bg in rows + ["panel", "toolbar"]]
    + [("now-fg", "match"), ("cyc", "bg"), ("cyc", "panel")]
    + [("cyc", "toolbar")]                                   # "cycles: n" in the header
    # one-letter kind icons: a letter on a coloured badge
    + [("ic-fg", b) for b in ("mod", "pkg", "ext", "cls", "ifc", "enm", "rec", "obj",
                              "tal", "ns", "mix", "xtn", "ann")]
    # file icons: a coloured letter on the page background
    + [(f, "bg") for f in ("file", "kt", "ts", "jsf", "dart", "go")]
    # selected segment button and the cycle badge in the details
    + [("on-fg", "accent"), ("on-fg", "cyc")]
)
CONTROL_PAIRS = [("btn-b", b) for b in ("btn", "bg", "panel", "toolbar")] + [(a, b) for a in ("down", "up", "cyc", "nest", "down-f", "up-f", "nest-f") for b in rows]

failures = []
if dark_media != dark:
    diff = sorted(k for k in set(dark) | set(dark_media) if dark.get(k) != dark_media.get(k))
    failures.append(f"the two dark blocks differ in: {', '.join(diff)}")
for name, theme in (("light", light), ("dark", dark)):
    for fg, bg, least in [(*p, MIN) for p in PAIRS] + [(*p, MIN_CONTROL) for p in CONTROL_PAIRS]:
        if fg not in theme or bg not in theme:
            failures.append(f"{name}: --{fg} or --{bg} is not defined")
            continue
        r = ratio(theme[fg], theme[bg])
        if r < least:
            failures.append(f"{name}: --{fg} {theme[fg]} on --{bg} {theme[bg]} is {r:.2f}:1")

if failures:
    print(f"viewer contrast FAILED ({len(failures)}):")
    for f in failures:
        print("  - " + f)
    sys.exit(1)
print(f"viewer contrast ok ({len(PAIRS)} pairs at {MIN}:1, {len(CONTROL_PAIRS)} at {MIN_CONTROL}:1 in light and dark)")
