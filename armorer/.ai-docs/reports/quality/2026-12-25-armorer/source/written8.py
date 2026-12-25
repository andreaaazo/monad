# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The eighth list of written faults: a second one for five of the eight tests that the sixth list
did not tell from another. Written before any of them ran, and after the sixth had."""

from written import LIGHT, PRIMITIVE, T, role, signed
from written6 import AGAIN, CSS, RAMP, README, skip

FAULTS = [
    (
        "Q51",
        "TestWriteRefusesADefaultMediumThatIsNoScreen",
        "a refusal of the views comes with bytes beside it",
        False,
        [
            (
                "text",
                CSS,
                "\tmedia, err := sheet.read(permutations)\n\tif err != nil {\n\t\treturn nil, err",
                "\tmedia, err := sheet.read(permutations)\n\tif err != nil {\n\t\treturn []byte(source), err",
            )
        ],
    ),
    (
        "Q52",
        "TestAtRefusesStepPastTheEnds",
        "a step of 0 or below is taken",
        False,
        [
            (
                "text",
                RAMP,
                "if lightness < ramp.start.Lightness ||",
                "if step > 0 && lightness < ramp.start.Lightness ||",
            )
        ],
    ),
    (
        "Q53",
        "TestReadmeGivesAPartTheInkOfTheSheet",
        "README gives a part the ink of a state that the sheet does not have",
        False,
        [
            (
                "text",
                README,
                "      --color-state-error: var(--color-text-primary);",
                "      --color-state-busy: var(--color-text-primary);\n      --color-state-error: var(--color-text-primary);",
            )
        ],
    ),
    (
        "Q54",
        "TestBrandColorsServeOnlyTheRolesTheirCardsName",
        "in light the text is Void Black; signed in each table",
        True,
        [
            role(LIGHT, "color.text.primary", "brand.void"),
            signed(
                '"color.text.primary":               {light: "neutral.20"',
                '"color.text.primary":               {light: "brand.void"',
            ),
            *AGAIN,
        ],
    ),
    (
        "Q55",
        "TestEachFileHoldsItsOwnKind",
        "a role stands in the file of the primitives; signed and generated",
        True,
        [
            (
                "json",
                PRIMITIVE,
                ["color"],
                {
                    "$type": "color",
                    "text": {
                        "extra": {
                            "$description": "x",
                            "$value": "{primitive.neutral.20}",
                        }
                    },
                },
            ),
            skip(T, "TestTokensAreTheSignedOnes"),
        ],
    ),
]
