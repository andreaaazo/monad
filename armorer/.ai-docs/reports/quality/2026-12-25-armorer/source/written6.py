# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The sixth list of written faults: one for each test that stays while another test catches every
fault it had caught. Each aims at what the first asks and the second does not. Where a change is
signed, the tables of the pairs and of the gaps are signed again too: here they are skipped, since
who signs a change writes their new rows. Written before any of them ran, after the critic asked."""

from written import (
    CONTRAST,
    DARK,
    DROP,
    FAULTS as FIRST,
    LIGHT,
    PRIMITIVE,
    T,
    signed,
)

README, CSS, VALUES = (
    "README.md",
    "internal/css/css.go",
    "internal/css/values.go",
)
FONTS, RAMP, RULE = (
    "fonts/fonts_test.go",
    "internal/ramp/ramp.go",
    "internal/ramp/rule.go",
)
LC, LEAST, ORDERS = (
    f"internal/contrast/{name}.go" for name in ("contrast", "least", "orders")
)
OKLCH, VIEWS, VIEWST = (
    "internal/oklch/oklch.go",
    "internal/views/views.go",
    "tokens/views_test.go",
)
SCHEMAS, FORMAT = (
    "tokens/schemas_test.go",
    "tokens/testdata/dtcg-2025.10/format.json",
)
CONS, CONT, NEUT, VS = (
    f"tokens/{name}.schema.json"
    for name in ("constraints", "contrast", "rules/neutral", "armorer.views")
)
SUITE = "internal/dtcg/testdata/dtcg-2025.10.expected.json"


def skip(file, test):
    start = f"func {test}(t *testing.T) {{\n"
    return ("text", file, start, start + '\tt.Skip("signed again")\n')


AGAIN = [
    skip("tokens/contrast_test.go", "TestPairsAreTheSignedOnes"),
    skip("tokens/constraints_test.go", "TestGapsAreTheSignedOnes"),
]


def again(name):
    """The edits of a signed fault of the first list, with the tables signed again."""
    return [*next(fault[4] for fault in FIRST if fault[0] == name), *AGAIN]


FAULTS = [
    (
        "Q01",
        "TestEachFamilyHasItsLicense",
        "a family takes another version of its licence, recorded with its digest",
        False,
        [
            (
                "text",
                "fonts/barlow/OFL.txt",
                "Open Font License, Version 1.1.",
                "Open Font License, Version 1.0.",
            ),
            (
                "text",
                "fonts/fonts.json",
                "186d750eb496a4c17a76385f82be6aea2ac1cf2de074a811d63786cf374ea73f",
                "543589adace35472c7080b7fbd1bacc84629eeb1eb42eb3f74572628ec25e496",
            ),
        ],
    ),
    (
        "Q02",
        "TestFontsAreKnownByTheirContent",
        "the guard does not know a collection of fonts in base64",
        False,
        [("text", FONTS, ', "dHRjZ"}', "}")],
    ),
    (
        "Q03",
        "TestLcGivesTheValuesOfTheCards",
        "the shares of red and blue change place",
        False,
        [
            (
                "text",
                LC,
                "{redShare, greenShare, blueShare}",
                "{blueShare, greenShare, redShare}",
            )
        ],
    ),
    (
        "Q04",
        "TestLcComparesTheLuminanceAndNotTheGreen",
        "light on dark is told by the green alone",
        False,
        [("text", LC, "if over > under {", "if shape[1] > ground[1] {")],
    ),
    (
        "Q05",
        "TestLcIsNotRounded",
        "the contrast is rounded to two decimals",
        False,
        [
            (
                "text",
                LC,
                "return (difference - math.Copysign(offset, difference)) * hundred",
                "return math.Round((difference-math.Copysign(offset, difference))*hundred*hundred) / hundred",
            )
        ],
    ),
    (
        "Q06",
        "TestWhatIsNoTextTakesTheContrastOfTheFile",
        "what is no text gets a most",
        False,
        [
            (
                "text",
                LEAST,
                "return nontext, most, nil",
                "return nontext, largeMost, nil",
            )
        ],
    ),
    (
        "Q07",
        "TestReadConstraintsGivesEveryMember",
        "the reason of a gap is refused as unknown",
        False,
        [
            (
                "first",
                ORDERS,
                'Why    string   `json:"why"`',
                'Why    string   `json:"-"`',
            )
        ],
    ),
    (
        "Q08",
        "TestWriteDoesNotDependOnTheOrderOfTheViews",
        "the default context is that of the first view",
        False,
        [
            (
                "text",
                CSS,
                "\tmedia, err := sheet.read(permutations)",
                "\tif len(permutations) > 0 {\n\t\tsheet.Default = permutations[0].Input[sheet.Context]\n\t}\n\n\tmedia, err := sheet.read(permutations)",
            )
        ],
    ),
    (
        "Q09",
        "TestWriteTakesOneColorThatEachThemeNamesByAnotherToken",
        "a section compares the names of its colours, not the colours",
        False,
        [
            (
                "text",
                CSS,
                "maps.EqualFunc(shown[light], shown[dark], sameColor)",
                "maps.Equal(shown[light], shown[dark])",
            )
        ],
    ),
    (
        "Q10",
        "TestWriteRefusesADefaultMediumThatIsNoScreen",
        "paper may be the default medium",
        False,
        [
            (
                "text",
                CSS,
                'if sheet.Screen == "" || sheet.Screen == sheet.Paper {',
                'if sheet.Screen == "" {',
            )
        ],
    ),
    (
        "Q11",
        "TestWriteGivesAValueThatOneContextChangesInOneMedium",
        "a value is placed only when two media have it differ",
        False,
        [
            (
                "text",
                VALUES,
                "\tfor _, contexts := range held {\n\t\tfor _, shown := range contexts {\n\t\t\tif shown[name] != contexts[base][name] {\n\t\t\t\treturn true\n\t\t\t}\n\t\t}\n\t}\n\n\treturn false",
                "\tplaced := 0\n\tfor _, contexts := range held {\n\t\tfor _, shown := range contexts {\n\t\t\tif shown[name] != contexts[base][name] {\n\t\t\t\tplaced++\n\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t}\n\n\treturn placed > 1",
            )
        ],
    ),
    (
        "Q12",
        "TestWriteRefusesAFaultInEachView",
        "a value that follows the theme is refused in the default context alone",
        False,
        [
            (
                "text",
                VALUES,
                'if found && name != "" {',
                'if found && name != "" && context == sheet.Default {',
            )
        ],
    ),
    (
        "Q13",
        "TestWriteRefusesAColorOfItsOwnInEachNarrowView",
        "a narrow window is compared in the default context alone",
        False,
        [
            (
                "text",
                CSS,
                "!reflect.DeepEqual(media[sheet.Narrow], media[sheet.Screen])",
                "(len(media[sheet.Narrow]) != len(media[sheet.Screen]) ||\n\t\t!reflect.DeepEqual(media[sheet.Narrow][sheet.Default], media[sheet.Screen][sheet.Default]))",
            )
        ],
    ),
    (
        "Q14",
        "TestSuiteHasOneRowPerFixture",
        "a row names a fixture that is not there",
        False,
        [
            (
                "json",
                SUITE,
                ["format/negative/borders/none.json"],
                {"feature": "border", "kind": "Unsupported"},
            )
        ],
    ),
    (
        "Q15",
        "TestToRGBNeverClips",
        "a lightness that is no number is shown",
        False,
        [
            (
                "text",
                OKLCH,
                "\tif !InSRGB(color) {\n\t\treturn shown, false",
                "\tif !InSRGB(color) && !math.IsNaN(color.Lightness) {\n\t\treturn shown, false",
            )
        ],
    ),
    (
        "Q16",
        "TestHexWritesTwoCapitalDigitsForEachChannel",
        "the blue below 16 is written with one digit",
        True,
        [("text", OKLCH, "#%02X%02X%02X", "#%02X%02X%X")],
    ),
    (
        "Q17",
        "TestNewRefusesPeakAsVividAsTheDarkEnd",
        "the peak is compared with the light end alone",
        False,
        [("text", RAMP, "max(start.Chroma, end.Chroma)", "end.Chroma")],
    ),
    (
        "Q18",
        "TestNewRefusesSwappedEnds",
        "the two ends may change place",
        False,
        [
            (
                "text",
                RAMP,
                "rule.Peak.Lightness <= start.Lightness || rule.Peak.Lightness >= end.Lightness",
                "rule.Peak.Lightness <= min(start.Lightness, end.Lightness) ||\n\t\trule.Peak.Lightness >= max(start.Lightness, end.Lightness)",
            )
        ],
    ),
    (
        "Q19",
        "TestAtRefusesStepPastTheEnds",
        "a step past the light end is taken",
        False,
        [("text", RAMP, "lightness > ramp.end.Lightness", "lightness > 1")],
    ),
    (
        "Q20",
        "TestAtRoundsHalfAwayFromZero",
        "a half is rounded to the even digit",
        False,
        [
            (
                "text",
                RAMP,
                "math.Round(value*scale)",
                "math.RoundToEven(value*scale)",
            )
        ],
    ),
    (
        "Q21",
        "TestBetweenRoundsOnce",
        "a step is rounded twice on the way",
        False,
        [
            (
                "text",
                RAMP,
                "math.FMA(end.value-start.value, share, start.value)",
                "start.value + float64((end.value-start.value)*share)",
            )
        ],
    ),
    (
        "Q22",
        "TestReadGivesEveryMember",
        "the rule forgets the address of its schema",
        False,
        [
            (
                "text",
                RULE,
                "\treturn rule, nil",
                '\trule.Schema = ""\n\n\treturn rule, nil',
            )
        ],
    ),
    (
        "Q23",
        "TestReadRefusesRuleWithoutPaths",
        "an end that is there and empty is taken",
        False,
        [
            (
                "text",
                RULE,
                'if rule.To == "" {',
                'if rule.To == "" && !strings.Contains(string(content), `"to":""`) {',
            ),
            ("text", RULE, "import (\n", 'import (\n\t"strings"\n'),
        ],
    ),
    (
        "Q24",
        "TestReadRefusesWhatIsNotRule",
        "an unknown member of the rule is taken",
        False,
        [
            (
                "text",
                RULE,
                "json.Unmarshal(content, rule, json.RejectUnknownMembers(true))",
                "json.Unmarshal(content, rule)",
            )
        ],
    ),
    (
        "Q25",
        "TestWriteDoesNotDependOnTheOrderOfTheTokens",
        "a token that comes after a later name is left out",
        False,
        [
            (
                "text",
                VIEWS,
                "\tfor _, token := range permutation.Tokens {\n",
                '\tlast := ""\n\n\tfor _, token := range permutation.Tokens {\n\t\tif token.Path < last {\n\t\t\tcontinue\n\t\t}\n\n\t\tlast = token.Path\n',
            )
        ],
    ),
    (
        "Q26",
        "TestGapsHold",
        "in light the series is as strong as the text; signed in each table",
        True,
        again("D03"),
    ),
    (
        "Q27",
        "TestPairsHold",
        "a placeholder in light is too faint; signed in each table",
        True,
        again("D15"),
    ),
    (
        "Q28",
        "TestConstraintsSchemaTakesItsEdges",
        "the schema refuses the largest gap",
        False,
        [
            (
                "json",
                CONS,
                "properties fainter items properties least maximum".split(),
                99,
            )
        ],
    ),
    (
        "Q29",
        "TestContrastSchemaTakesItsEdges",
        "the schema refuses the largest contrast",
        False,
        [("json", CONT, "properties nontext maximum".split(), 99)],
    ),
    (
        "Q30",
        "TestContrastSchemaNamesTheChoicesOfTheDocument",
        "the schema takes a medium that the document does not have",
        False,
        [
            (
                "json",
                CONT,
                "properties rules items properties when items properties medium enum".split(),
                ["cover", "print", "sheet", "slide", "wide"],
            )
        ],
    ),
    (
        "Q31",
        "TestNeutralSchemaTakesItsEdges",
        "the schema refuses nine decimals of chroma",
        False,
        [
            (
                "json",
                NEUT,
                "properties round properties chroma maximum".split(),
                8,
            )
        ],
    ),
    (
        "Q32",
        "TestOfficialSchemasAreTheOnesPublished",
        "the official schema is edited by hand, in a title",
        False,
        [
            (
                "text",
                FORMAT,
                '"title": "DTCG Format Schema"',
                '"title": "DTCG Format"',
            )
        ],
    ),
    # The first two forms of Q33 changed nothing, since the part they edited is nested: this is the third.
    (
        "Q33",
        "TestOfficialSchemasTakeTheEdgeAndRefuseEachFault",
        "the library that checks a file takes the open end of a range as closed",
        False,
        [
            (
                "text",
                SCHEMAS,
                '\t\tdecodeFile(t, schemasFolder+"/"+name, schema)\n',
                '\t\tcontent, _ := os.ReadFile(schemasFolder + "/" + name)\n\t\t_ = schema.UnmarshalJSON([]byte(strings.ReplaceAll(string(content), `"exclusiveMaximum"`, `"maximum"`)))\n',
            ),
            ("text", SCHEMAS, '\t"slices"\n', '\t"slices"\n\t"strings"\n'),
        ],
    ),
    (
        "Q34",
        "TestOfficialSchemasTakeAnUnknownFlagOnlyBesideAReference",
        "the library that checks a file takes anything",
        False,
        [
            (
                "text",
                SCHEMAS,
                "schema.Resolve(nil)",
                "new(jsonschema.Schema).Resolve(nil)",
            )
        ],
    ),
    (
        "Q35",
        "TestOfficialSchemasTakeEachFile",
        "a primitive has a hue of 360",
        False,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.chromatic.27.42.$value.components".split("."),
                [0.42, 0.09, 360],
            )
        ],
    ),
    (
        "Q36",
        "TestReadmeGivesAPartTheInkOfTheSheet",
        "README gives the error of a part the ink of the ring, the same on paper",
        False,
        [
            (
                "text",
                README,
                "--color-state-error: var(--color-text-primary);",
                "--color-state-error: var(--color-mark-ring);",
            )
        ],
    ),
    (
        "Q37",
        "TestReadmeRulesHoldUnderTheseConditionsAlone",
        "a rule of README holds in a narrow window alone",
        False,
        [
            (
                "text",
                README,
                "@media screen and (forced-colors: active) {",
                "@media (width < 600px) {\n  a { color: red; }\n}\n\n@media screen and (forced-colors: active) {",
            )
        ],
    ),
    (
        "Q38",
        "TestBrandColorsServeOnlyTheRolesTheirCardsName",
        "the step of the data takes Signal Violet; signed in each table",
        True,
        again("D10"),
    ),
    (
        "Q39",
        "TestChromaticNamesSayHueAndLightness",
        "a step named 42 has a lightness of 0.43; signed in each table",
        True,
        again("D11"),
    ),
    (
        "Q40",
        "TestCanvasesKeepTheColorsOfTheScreen",
        "a slide prints its states in ink; signed in each table",
        True,
        again("D09"),
    ),
    (
        "Q41",
        "TestRoleNamesFollowTheGrammar",
        "the grammar takes a series numbered 0 or 10",
        False,
        [("text", T, r"(\.[1-9])?", r"(\.[0-9]+)?")],
    ),
    (
        "Q42",
        "TestNewestReleaseSaysWhichNamesStand",
        "the reader of the changelog takes a changed name for an added one",
        False,
        [
            (
                "text",
                T,
                'if kind != "### Added" && kind != "### Removed" {',
                'if kind != "### Added" && kind != "### Removed" && kind != "### Changed" {',
            )
        ],
    ),
    (
        "Q43",
        "TestRingIsTheGroundOnDarkAndInkOnPaper",
        "the ring on dark is not the ground; signed in each table",
        True,
        again("D01"),
    ),
    (
        "Q44",
        "TestRolesKeepTheOrderTheirDescriptionsSay",
        "in light the raised surface is darker than the page; signed in each table",
        True,
        again("D02"),
    ),
    (
        "Q45",
        "TestEachFileHoldsItsOwnKind",
        "a theme holds a measure, in both themes; signed and generated",
        True,
        [
            *next(fault[4] for fault in FIRST if fault[0] == "W08"),
            skip(T, "TestTokensAreTheSignedOnes"),
        ],
    ),
    (
        "Q46",
        "TestSignedColorsHaveTheirSignedHex",
        "a signed HEX is not that of its colour",
        False,
        [
            (
                "text",
                VIEWST,
                '{"primitive.brand.void", "#030306"}',
                '{"primitive.brand.void", "#030307"}',
            )
        ],
    ),
    (
        "Q47",
        "TestViewsSchemaRefusesEachFault",
        "the schema of the views takes a hue of 360",
        False,
        [("text", VS, '"exclusiveMaximum": 360', '"maximum": 360')],
    ),
    (
        "Q48",
        "TestViewsSchemaDescribesEveryMember",
        "the HEX of a colour has no description in the schema",
        False,
        [
            (
                "text",
                VS,
                '"description": "The same color in sRGB, red, green and blue, each rounded to 8 bits: for a reader that does not take OKLCH.",',
                "",
            )
        ],
    ),
    (
        "Q49",
        "TestViewsNameTheirSchema",
        "the file and its schema agree on an address where no schema is",
        True,
        [
            (
                "text",
                "cmd/generate/main.go",
                '"../armorer.views.schema.json"',
                '"../views.schema.json"',
            ),
            (
                "text",
                VS,
                '"const": "../armorer.views.schema.json"',
                '"const": "../views.schema.json"',
            ),
        ],
    ),
    (
        "Q50",
        "TestReadmeOfTheViewsLinksToWhatIsThere",
        "README and the text that a test signs link to a schema that is not there",
        False,
        [
            (
                "text",
                README,
                "](tokens/armorer.views.schema.json)",
                "](tokens/views.schema.json)",
            ),
            (
                "text",
                VIEWST,
                "](tokens/armorer.views.schema.json)",
                "](tokens/views.schema.json)",
            ),
        ],
    ),
]
