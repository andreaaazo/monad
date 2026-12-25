# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The third list of written faults: what the first two left open on five tests. Written before any
of them ran."""

from written import COVER, DROP, RESOLVER, SLIDE

GEN, README, SET = (
    "cmd/generate/main.go",
    "README.md",
    "tokens/primitive.tokens.json",
)
FILE = "\tfile := views.File{"

FAULTS = [
    (
        "X01",
        "TestViewsAreEveryChoiceOfTheDocument",
        "the generator writes the views in another order",
        True,
        [("text", GEN, FILE, "\tslices.Reverse(permutations)\n\n" + FILE)],
    ),
    (
        "X02",
        "TestViewsAreEveryChoiceOfTheDocument",
        "the generator writes a view that is no choice of the document",
        True,
        [
            (
                "text",
                GEN,
                FILE,
                '\tpermutations = append(permutations, dtcg.Permutation{\n\t\tInput:  dtcg.Input{"theme": "light", "context": "evidence", "medium": "print"},\n\t\tTokens: permutations[0].Tokens,\n\t})\n\n'
                + FILE,
            )
        ],
    ),
    (
        "X03",
        "TestEachCanvasWritesItsOwnMeasures",
        "every medium reads the ring from the file of the set, and the cover, whose ring is equal, forgets its own",
        True,
        [
            (
                "json",
                SET,
                ["mark"],
                {
                    "$type": "dimension",
                    "ring": {
                        "$description": "x",
                        "$value": {"unit": "px", "value": 4},
                    },
                },
            ),
            ("json", COVER, ["mark", "ring"], DROP),
        ],
    ),
    (
        "X04",
        "none: a rule of README",
        "`:root` leaves the rule of the selection",
        False,
        [("text", README, ":root ::selection {", "::selection {")],
    ),
    (
        "X05",
        "none: a rule of README",
        "the rule of a hovered fill comes after the one of a pressed fill",
        False,
        [
            (
                "text",
                README,
                ".filled:hover {\n  background-color: var(--color-action-primary-hover);\n}\n\n.filled:active {\n  background-color: var(--color-action-primary-pressed);\n}",
                ".filled:active {\n  background-color: var(--color-action-primary-pressed);\n}\n\n.filled:hover {\n  background-color: var(--color-action-primary-hover);\n}",
            )
        ],
    ),
    (
        "X06",
        "none: words of README",
        "README names a file of the tokens that is not there",
        False,
        [
            (
                "text",
                README,
                "[`tokens/generated/armorer.css`](tokens/generated/armorer.css) gives",
                "[`tokens/generated/armorer.css`](tokens/armorer.css) gives",
            )
        ],
    ),
]
