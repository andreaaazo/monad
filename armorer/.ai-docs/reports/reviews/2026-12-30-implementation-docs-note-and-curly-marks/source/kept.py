# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import subprocess
from pathlib import Path

NOTE = ".ai-docs/code/docs.md"
BEFORE = "d3f26e47"


def flat(text):
    return re.sub(r"\s+", " ", re.sub(r"(?m)^\s*- ", "", text.split("-->", 1)[1]))


shown = subprocess.run(
    ["git", "show", f"{BEFORE}:./{NOTE}"], check=True, capture_output=True, text=True
)
old = flat(shown.stdout)
files = [Path(NOTE), *sorted(Path(".ai-docs/code/docs").glob("*.md"))]
new = [flat(file.read_text()) for file in files]
pieces = [piece for piece in re.split(r"(?<=[.:;])\s+", old) if piece.strip()]
lost = [piece for piece in pieces if not any(piece in text for text in new)]
twice = [
    piece
    for piece in pieces
    if len(piece) > 40 and sum(text.count(piece) for text in new) > old.count(piece)
]
print(f"{len(pieces)} pieces, {len(lost)} not word for word, {len(twice)} twice")
print("\n".join(lost + twice))
