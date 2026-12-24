# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import difflib
import html
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent


def of_markdown(text: str) -> str:
    text = re.sub(r"<!--.*?-->", "", text, flags=re.S)
    text = re.sub(
        r"```mermaid.*?```",
        lambda m: f" DIAGRAM{m[0].count(chr(10)) - 1} ",
        text,
        flags=re.S,
    )
    text = re.sub(r"^\s*```\w*$", "", text, flags=re.M)
    text = re.sub(r"^\s*\|?[\s:|-]+\|?\s*$", "", text, flags=re.M)
    text = re.sub(r"^\s*(?:\d+\.|-)\s+", "", text, flags=re.M)
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    if "<h1" in text:
        text = re.sub(r"<[a-z/][^>]*>|•", "", text)
    return pressed(text)


def of_page(text: str) -> str:
    text = re.split(r"<main[^>]*>", text, maxsplit=1)[1].split("</main>", 1)[0]
    text = re.sub(
        r"A diagram stands here, (\d+) lines of Mermaid[^<]*",
        r" DIAGRAM\1 ",
        text,
    )
    text = re.sub(r"<(/?)(?:b|strong|a|code|em|span)\b[^>]*>", "", text)
    return pressed(html.unescape(re.sub(r"<[^>]+>", "", text)))


def pressed(text: str) -> str:
    return re.sub(r"[`*#|\\\s]", "", text)


status = 0
for name, source in (
    ("contributing", "CONTRIBUTING.md"),
    ("network", "network.md"),
):
    text = (ROOT / "copy" / source).read_text()
    if name == "network":
        text = "### 20".join(text.split("### 20")[:2])
    before = of_markdown(text)
    after = of_page((ROOT.parent / "out" / f"{name}.html").read_text())
    changes = [
        (tag, before[a:b], after[c:d])
        for tag, a, b, c, d in difflib.SequenceMatcher(
            None, before, after, autojunk=False
        ).get_opcodes()
        if tag != "equal"
    ]
    print(
        f"{name}: {len(before)} characters in the source, {len(after)} on the page"
    )
    for tag, old, new in changes:
        print(f"  {tag}: {old[:160]!r} ({len(old)}) -> {new[:400]!r}")
        status = status or int(tag != "insert")
sys.exit(status)
