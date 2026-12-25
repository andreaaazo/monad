# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What the families give to the roles that a full system has and Armorer lacks: contrast, and what tells two of them apart."""

import itertools
import json
import pathlib

from apart import MADE
from colour import KINDS, contrast, lab, np, shown
from compare import ROOT, leaves
from search import GROUND


def read(path, prefix):
    return {
        k.removeprefix(prefix): shown(v)
        for k, v in leaves(json.loads(pathlib.Path(path).read_text()))
        if k.startswith(prefix)
    }


S = read(MADE, "primitive.chromatic.")
N = read(
    ROOT / "armorer/tokens/generated/neutral.tokens.json", "primitive.neutral."
)
INK = {"light": N["20"], "dark": N["95"]}
STATE = {
    "light": ("27.47", "80.45", "150.45"),
    "dark": ("27.84", "80.84", "150.84"),
}
least = lambda a, grounds: min(
    abs(float(contrast(a, shown(g)))) for g in grounds
)


def main():
    print(
        "Code, on the page and the raised surface: 90 for words at weight 400, 70 at weight 500"
    )
    for theme, steps in (
        ("light", (31, 38, 45, 52)),
        ("dark", (79, 84, 89, 94)),
    ):
        for s in steps:
            print(
                f"  {theme:5} step {s}",
                " ".join(
                    f"{h} {least(S[f'{h}.{s}'], GROUND[theme]):.1f}"
                    for h in (110, 195, 245, 340)
                ),
            )
    print(
        "Grounds: the body ink on them (90), the ground against the page (45 to carry a meaning alone), today's word of the state (70)"
    )
    for theme, steps in (("light", (89, 94)), ("dark", (24, 31))):
        page = shown(GROUND[theme][0])
        for s in steps:
            for h, word in (
                (27, STATE[theme][0]),
                (80, STATE[theme][1]),
                (150, STATE[theme][2]),
                (195, None),
                (340, None),
            ):
                g = S[f"{h}.{s}"]
                print(
                    f"  {theme:5} {h}.{s}: ink {abs(contrast(INK[theme], g)):.1f}, against the page {abs(contrast(g, page)):.1f}",
                    f", {word} on it {abs(contrast(S[word], g)):.1f}"
                    if word
                    else "",
                )
    print(
        "Two grounds of one lightness, for added and removed: the least distance over the kinds of vision"
    )
    for theme, s in (("light", 94), ("dark", 24), ("dark", 31)):
        for a, b in ((150, 27), (195, 340)):
            d = {
                k: float(
                    np.linalg.norm(
                        lab(S[f"{a}.{s}"], k) - lab(S[f"{b}.{s}"], k)
                    )
                )
                for k in KINDS
            }
            print(
                f"  {theme:5} {a}.{s} and {b}.{s}",
                " ".join(f"{k} {v:.3f}" for k, v in d.items()),
            )
    print(
        "Heat map: one hue, and the least distance between two neighbours over every kind of vision; the better of the two inks on each cell"
    )
    for h in (245, 195, 274):
        for theme, steps in (
            ("light", (94, 84, 74, 64, 52, 38, 24)),
            ("dark", (24, 38, 52, 64, 74, 84, 94)),
        ):
            cells = [S[f"{h}.{s}"] for s in steps]
            near = min(
                float(np.linalg.norm(lab(a, k) - lab(b, k)))
                for k in KINDS
                for a, b in itertools.pairwise(cells)
            )
            inks = [
                max(abs(float(contrast(i, c))) for i in (N["20"], N["99"]))
                for c in cells
            ]
            print(
                f"  {h} {theme:5} neighbours {near:.3f}, ink on cell",
                " ".join(f"{s}:{v:.0f}" for s, v in zip(steps, inks)),
            )


if __name__ == "__main__":
    main()
