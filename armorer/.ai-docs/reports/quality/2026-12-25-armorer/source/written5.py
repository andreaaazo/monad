# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The fifth list of written faults: one for each of the last two tests that no fault had made fail,
the guards of the official suite of the format. Written before any of them ran."""

from written import DROP

DATA = "internal/dtcg/testdata/dtcg-2025.10"

FAULTS = [
    (
        "Z01",
        "TestSuiteHasOneRowPerFixture",
        "a fixture loses its row, so nobody runs it",
        False,
        [
            (
                "json",
                DATA + ".expected.json",
                ["format/negative/borders/border-missing-color.json"],
                DROP,
            )
        ],
    ),
    (
        "Z02",
        "TestSuiteIsTheOnePublished",
        "a file of the official suite is changed by hand",
        False,
        [
            (
                "text",
                DATA + "/format/manifest.json",
                '"version": "2025.10"',
                '"version": "2025.11"',
            )
        ],
    ),
]
