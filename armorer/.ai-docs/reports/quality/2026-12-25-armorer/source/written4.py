# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The fourth list of written faults: one for each test, outside the Go code of `internal/`, that no
fault had made fail. Those on the guards of the fonts are in the helpers of the tests, where the
guard is. Written before any of them ran."""

from written import DROP

FONTS, CS = "fonts/fonts_test.go", "tokens/constraints.schema.json"

FAULTS = [
    (
        "Y01",
        "TestEachChangedFileIsFound",
        "the check of the digests lets a link pass",
        False,
        [
            (
                "text",
                FONTS,
                "err != nil || !entry.Mode().IsRegular()",
                "err != nil || entry.IsDir()",
            )
        ],
    ),
    (
        "Y02",
        "TestEachLicenseFaultIsFound",
        "the check of the licence takes any version of it",
        False,
        [("text", FONTS, "Version 1\\.1\\.\\n`", "Version 1.*\\n`")],
    ),
    (
        "Y03",
        "TestFilesOfOneNameStayApart",
        "two files of one name keep the last digest alone",
        False,
        [
            (
                "text",
                FONTS,
                "digests[place] = append(digests[place], digest)",
                "digests[place] = []string{digest}",
            )
        ],
    ),
    (
        "Y04",
        "TestEachStrayIsFound",
        "the guard reads only the files that git tracks",
        False,
        [
            (
                "text",
                FONTS,
                '"--cached", "--others", "--exclude-standard"',
                '"--cached"',
            )
        ],
    ),
    (
        "Y05",
        "TestGitSeesNothingOfTheMachine",
        "the guard hears the settings of the machine",
        False,
        [
            (
                "text",
                FONTS,
                'command.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}',
                "command.Env = os.Environ()",
            )
        ],
    ),
    (
        "Y06",
        "TestFontsAreKnownByTheirContent",
        "the guard does not know a WOFF2 in base64",
        False,
        [("text", FONTS, '"d09GM", ', "")],
    ),
    (
        "Y07",
        "TestSchemaDescribesEveryMember",
        "a member of the list of the fonts has no description",
        False,
        [
            (
                "json",
                "fonts/fonts.schema.json",
                ["properties", "families", "description"],
                DROP,
            )
        ],
    ),
    (
        "Y08",
        "TestConstraintsSchemaRefusesEachFaultOfAGroup",
        "a group of constraints may name one token",
        False,
        [
            (
                "json",
                CS,
                [
                    "properties",
                    "fainter",
                    "items",
                    "properties",
                    "tokens",
                    "minItems",
                ],
                1,
            )
        ],
    ),
    (
        "Y09",
        "TestConstraintsSchemaDescribesEveryMember",
        "a member of the constraints has no description",
        False,
        [("json", CS, ["properties", "distinct", "description"], DROP)],
    ),
    (
        "Y10",
        "TestNeutralSchemaDescribesEveryMember",
        "a member of the rule has no description",
        False,
        [
            (
                "json",
                "tokens/rules/neutral.schema.json",
                ["properties", "peak", "description"],
                DROP,
            )
        ],
    ),
    (
        "Y11",
        "TestViewsSchemaDescribesEveryMember",
        "a member of the views has no description",
        False,
        [
            (
                "json",
                "tokens/armorer.views.schema.json",
                [
                    "properties",
                    "views",
                    "items",
                    "properties",
                    "input",
                    "properties",
                    "theme",
                    "description",
                ],
                DROP,
            )
        ],
    ),
    (
        "Y12",
        "TestViewsSchemaSaysWhatAColorHolds",
        "the schema swaps the words of the chroma and of the hue",
        False,
        [
            (
                "text",
                "tokens/armorer.views.schema.json",
                "The chroma, 0 for a grey.",
                "The hue, 0 for a grey.",
            ),
            (
                "text",
                "tokens/armorer.views.schema.json",
                "The hue, in degrees.",
                "The chroma, in degrees.",
            ),
        ],
    ),
]
