# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: port.py <the signed pages, built> <their src> <a folder with fonts/ and tokens/generated/>

Writes the signed pages again with the classes of the style sheet in the place of their own styles of
text. The layout stays that of the signed pages; a size, a face, a line, a spacing or an ink comes
from armorer.css alone.
"""

import re
import sys
from pathlib import Path

SIGNED, SRC, BUILT = (Path(a) for a in sys.argv[1:4])
ROLES = "name title heading voice proof body strong label data code claim-2 claim-3 claim-4".split()
OURS = r"^\s*(role|font-size|font-variant-numeric|font-variant-ligatures|text-box|word-spacing|letter-spacing|line-height|text-wrap|overflow-wrap|color: var\(--color-text-(?!secondary|disabled|inverse)[a-z]+\)).*;\n"

css = (SRC / "page.css").read_text()
css = re.sub(OURS, "", css, flags=re.MULTILINE)
css = re.sub(r"code \{\n  font-family[^}]*\}", "", css)
css = re.sub(r"\.(figures|words) td::before", r".\1 td > .of", css)
css = re.sub(r"\n\s*content: attr\(data-of\)[^;]*;", "", css)
css += "\ntd > .of { display: none; }\n@container page (width < 75rem) { .words td > .of { display: block; } }\n"
css += "@container page (max-width: 23rem) { .figures td > .of { display: inline; } }\n"
css += ".claim { white-space: nowrap; }\n@container page (width < 75rem) { .claim { white-space: normal; } }\n"
(BUILT / "page.css").write_text(css)


def named(match):
    names = match[1].split()
    own = [name for name in names if name in ROLES]
    kept = [
        name
        for name in names
        if name != "data" or "figures" in names or "words" in names
    ]
    return f'class="{" ".join([*(kept or names), *(f"type-{name}" for name in own[:1])])}"'


for page in SIGNED.glob("*.html"):
    text = page.read_text()
    text = re.sub(
        r'<link rel="stylesheet" href="fonts.css">.*?</head>',
        '<link rel="stylesheet" href="fonts/fonts.css"><link rel="stylesheet" href="tokens/generated/armorer.css">'
        '<link rel="stylesheet" href="page.css"></head>',
        text,
        flags=re.DOTALL,
    )
    text = re.sub(r'class="([^"]*)"', named, text)
    text = re.sub(r"<code>", '<code class="type-code">', text)
    text = text.replace('<body class="', '<body class="type-body ')
    text = re.sub(
        r'(<td role="cell" data-of="([^"]*)">)',
        r'\1<span class="of secondary type-label" aria-hidden="true">\2</span>',
        text,
    )
    (BUILT / page.name).write_text(text)
