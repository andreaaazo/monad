# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Whole pages of every real result: a slide and a cover of each, and an A4 page of each two.

Each result is once the first finding of a page and once the last, where the address and the name
stand too. python3 trials/every.py <new folder> <part> <parts>; then, in that folder, the pages are
judged by check.mjs as any other piece.
"""

import json
import sys
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(HERE))

from build import RESULTS, page

SHARED = ("fonts", "lib", "results.json", "system.css", "tokens", "works.json")


def pieces():
    real = sorted(key for key, one in RESULTS.items() if not one["invented"])
    for index, key in enumerate(real):
        base = {"work": "monados"}
        proof = {**base, "form": "proof", "of": key}
        after = real[(index + 1) % len(real)]
        yield f"slide-{index:02}", key, {**proof, "medium": "slide"}
        yield (
            f"cover-{index:02}",
            key,
            {**proof, "medium": "cover", "theme": "brand"},
        )
        yield (
            f"sheet-{index:02}",
            f"{key} + {after}",
            {
                **base,
                "findings": [{"of": key}, {"of": after}],
                "form": "sheet",
                "medium": "sheet",
                "title": "What was measured",
            },
        )


if __name__ == "__main__":
    out, part, parts = Path(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3])
    out.mkdir(parents=True, exist_ok=True)
    for name in SHARED:
        if not (out / name).exists():
            (out / name).symlink_to(HERE / name)
    count, built = Counter(), {}
    for index, (name, what, piece) in enumerate(pieces()):
        if index // 3 % parts != part:
            continue
        try:
            (out / f"{name}.html").write_text(page(piece, name))
        except ValueError as why:
            count[f"{piece['medium']} refused"] += 1
            print(f"REFUSED {name}: {what}: {why}")
        else:
            count[f"{piece['medium']} built"] += 1
            built[name] = piece
    (out / "pieces.json").write_text(json.dumps(built, ensure_ascii=False))
    print(
        ", ".join(f"{name} {number}" for name, number in sorted(count.items()))
    )
