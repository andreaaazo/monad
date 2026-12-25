# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The verdict of each test that does not simply stay, with the faults that decide it."""

KEEP = "keep"
MERGE, REMOVE, REWRITE = "merge", "remove", "rewrite"
EDGES = "into the test that the schema takes its edges, which takes the file as it is first: "
WORDS = "keep, and write no other like it: a copy of words, red at a harmless rewording; "

UNIT = "it stays: it is the smallest test of this rule, and its failure names the function"

VERDICTS = {
    "tokens.TestEveryViewOfTheDocumentIsRead": (
        MERGE,
        "into TestTheViewsOfTheTestsAreEveryChoice, once it compares whole inputs: C01, C02, C04, C05",
    ),
    "tokens.TestTheViewsOfTheTestsAreEveryChoice": (
        REWRITE,
        "it compares whole inputs, so a new choice is seen: C01",
    ),
    "tokens.TestNeutralRuleGivesTheSignedSteps": (
        REMOVE,
        "TestGeneratedFilesAreInLine and TestTokensAreTheSignedOnes together say the same: D17, E10, E11",
    ),
    "tokens.TestNeutralSchemaTakesTheRule": (MERGE, EDGES + "E03"),
    "tokens.TestContrastSchemaTakesTheRules": (MERGE, EDGES + "E01"),
    "tokens.TestConstraintsSchemaTakesTheConstraints": (MERGE, EDGES + "E02"),
    "tokens.TestViewsSchemaTakesTheFile": (MERGE, EDGES + "E04, E06, E09, X02"),
    "fonts.TestSchemaTakesTheList": (MERGE, EDGES + "E05"),
    "tokens.TestReadersOfTheViewsAreToldEachChoice": (
        REWRITE,
        "a choice that the schema does not name is a failure, not a panic that hides others: C01",
    ),
    "tokens.TestReadmeRulesHoldUnderTheseConditionsAlone": (
        REWRITE,
        "it lists the selectors with a state too: R08, X04",
    ),
    "tokens.TestReadmeOfTheViewsLinksToWhatIsThere": (
        REWRITE,
        "it reads every link of README.md: E17, X06",
    ),
    "tokens.TestReadmeTellsAProgramWhatTheFileCannot": (
        KEEP,
        WORDS + "R01, H01",
    ),
    "tokens.TestViewsSchemaSaysHowAViewIsFound": (KEEP, WORDS + "R03, H02"),
    "tokens.TestReadersOfTheTokensAreToldTheThemeOfASheet": (
        KEEP,
        WORDS + "R04, H03",
    ),
    "tokens.TestReadmeOfPaperSaysWhatTheViewsSendTo": (
        KEEP,
        WORDS + "R05, H04",
    ),
    "tokens.TestEachCanvasWritesItsOwnMeasures": (
        KEEP,
        "others catch D12, D13 and X03 today; ADR 0078 leans on it once every medium reads a common file",
    ),
    "tokens.TestCanvasesKeepTheirShape": (
        KEEP,
        "it reads the signed table alone, and is the only one to see D07 and D08",
    ),
    "internal/contrast.TestLcIsNotRounded": (KEEP, UNIT),
    "internal/contrast.TestWhatIsNoTextTakesTheContrastOfTheFile": (KEEP, UNIT),
    "internal/oklch.TestHexWritesTwoCapitalDigitsForEachChannel": (KEEP, UNIT),
    "internal/css.TestWriteGivesTheWholeSheet": (KEEP, UNIT),
    "internal/views.TestWriteGivesTheWholeFile": (KEEP, UNIT),
}
