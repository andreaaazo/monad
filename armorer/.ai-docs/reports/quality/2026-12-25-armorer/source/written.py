# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The faults written by hand before any run. Each has the test it aims at.

An edit is ("text", file, old, new), ("json", file, path, value or DROP), ("new", file, content),
or ("byte", file). `regen` runs `task generate` after the edits, as who changes a token does.
Kinds: fault, a change that must be caught; harmless, a change that must not be."""

DROP = object()
T = "tokens/tokens_test.go"
RESOLVER, DARK, LIGHT = (
    "tokens/armorer.resolver.json",
    "tokens/theme/dark.tokens.json",
    "tokens/theme/light.tokens.json",
)
SLIDE, COVER, SHEET = (
    f"tokens/medium/{name}.tokens.json" for name in ("slide", "cover", "sheet")
)
CONTRAST, CONSTRAINTS, PRIMITIVE = (
    "tokens/contrast.json",
    "tokens/constraints.json",
    "tokens/primitive.tokens.json",
)
CSS, CSST = "internal/css/sheet.css.tmpl", "internal/css/css_test.go"


def role(file, path, name):
    return (
        "json",
        file,
        [*path.split("."), "$value"],
        "{primitive." + name + "}",
    )


def signed(old, new):
    return ("text", T, old, new)


FAULTS = [
    # A value and its signed row change together: the rules that the values obey.
    (
        "D01",
        "TestRingIsTheGroundOnDarkAndInkOnPaper",
        "the ring on dark is not the ground; the row is signed too",
        True,
        [
            role(DARK, "color.mark.ring", "neutral.16"),
            signed(
                '"color.mark.ring":                  {light: "neutral.20", dark: "neutral.19"}',
                '"color.mark.ring":                  {light: "neutral.20", dark: "neutral.16"}',
            ),
        ],
    ),
    (
        "D02",
        "TestRolesKeepTheOrderTheirDescriptionsSay",
        "in light the raised surface is darker than the page; signed too",
        True,
        [
            role(LIGHT, "color.surface.raised", "neutral.95"),
            signed(
                '"color.surface.raised":             {light: "neutral.99"',
                '"color.surface.raised":             {light: "neutral.95"',
            ),
        ],
    ),
    (
        "D03",
        "TestRolesKeepTheOrderTheirDescriptionsSay",
        "in light the series is as strong as the text; signed too",
        True,
        [
            role(LIGHT, "color.data.series.$root", "neutral.20"),
            signed(
                '"color.data.series.$root":          {light: "neutral.41"',
                '"color.data.series.$root":          {light: "neutral.20"',
            ),
        ],
    ),
    (
        "D04",
        "TestChromaticStepsKeepToTheBrand",
        "a green more vivid than Signal Violet; signed too",
        True,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.chromatic.150.84.$value.components".split("."),
                [0.84, 0.19, 150],
            ),
            signed(
                "{Lightness: 0.84, Chroma: 0.065, Hue: 150}",
                "{Lightness: 0.84, Chroma: 0.19, Hue: 150}",
            ),
        ],
    ),
    (
        "D05",
        "TestChromaticStepsKeepToTheBrand",
        "the structure line leaves the hue of Flux Blue; signed too",
        True,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.chromatic.274.72.$value.components".split("."),
                [0.72, 0.05, 274.2],
            ),
            signed(
                "{Lightness: 0.72, Chroma: 0.05, Hue: 273.81}",
                "{Lightness: 0.72, Chroma: 0.05, Hue: 274.2}",
            ),
        ],
    ),
    (
        "D06",
        "TestMeasuresOfEachCanvasAddUp",
        "the margin of a slide is 96; signed too",
        True,
        [
            ("json", SLIDE, "layout.margin.$value.value".split("."), 96),
            signed('"layout.margin": 84', '"layout.margin": 96'),
        ],
    ),
    (
        "D07",
        "TestCanvasesKeepTheirShape",
        "a slide is 1200 high; signed too",
        True,
        [
            (
                "json",
                SLIDE,
                "layout.canvas.height.$value.value".split("."),
                1200,
            ),
            signed(
                '"layout.canvas.height": 1080', '"layout.canvas.height": 1200'
            ),
        ],
    ),
    (
        "D08",
        "TestCanvasesKeepTheirShape",
        "a sheet is 1100 high; signed too",
        True,
        [
            (
                "json",
                SHEET,
                "layout.canvas.height.$value.value".split("."),
                1100,
            ),
            signed(
                '"layout.canvas.height": 1123', '"layout.canvas.height": 1100'
            ),
        ],
    ),
    (
        "D09",
        "TestCanvasesKeepTheColorsOfTheScreen",
        "a slide prints its states in ink; the signed rule says so too",
        True,
        [
            (
                "json",
                SLIDE,
                ["color"],
                {
                    "$type": "color",
                    "state": {
                        name: {
                            "$description": "x",
                            "$value": "{color.text.primary}",
                        }
                        for name in ("error", "info", "success", "warning")
                    },
                },
            ),
            signed(
                'if shown.medium == "sheet" {',
                'if shown.medium == "sheet" || shown.medium == "slide" {',
            ),
        ],
    ),
    (
        "D10",
        "TestBrandColorsServeOnlyTheRolesTheirCardsName",
        "the step of the data takes Signal Violet; signed too",
        True,
        [
            role(LIGHT, "color.data.step", "brand.primary"),
            role(DARK, "color.data.step", "brand.primary"),
            signed(
                '"color.data.step":                  {light: "neutral.20", dark: "neutral.95"}',
                '"color.data.step":                  {light: "brand.primary", dark: "brand.primary"}',
            ),
        ],
    ),
    (
        "D11",
        "TestChromaticNamesSayHueAndLightness",
        "a step named 42 has a lightness of 0.43; signed too",
        True,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.chromatic.27.42.$value.components".split("."),
                [0.43, 0.09, 27],
            ),
            signed(
                "{Lightness: 0.42, Chroma: 0.09, Hue: 27}",
                "{Lightness: 0.43, Chroma: 0.09, Hue: 27}",
            ),
        ],
    ),
    (
        "D12",
        "TestEachCanvasWritesItsOwnMeasures",
        "a cover takes the margin of the file of the slide under its own; signed too",
        True,
        [
            ("json", COVER, "layout.margin".split("."), DROP),
            (
                "json",
                RESOLVER,
                "modifiers.medium.contexts.cover".split("."),
                [
                    {"$ref": "medium/slide.tokens.json"},
                    {"$ref": "medium/cover.tokens.json"},
                ],
            ),
            signed('"layout.margin": 56', '"layout.margin": 84'),
        ],
    ),
    (
        "D13",
        "TestEachCanvasWritesItsOwnMeasures",
        "a cover loses its margin",
        True,
        [("json", COVER, "layout.margin".split("."), DROP)],
    ),
    (
        "D14",
        "TestEachMediumIsOneFile",
        "a slide names a second file, an empty one",
        True,
        [
            (
                "new",
                "tokens/medium/more.tokens.json",
                '{\n  "$schema": "https://www.designtokens.org/schemas/2025.10/format.json"\n}\n',
            ),
            (
                "json",
                RESOLVER,
                "modifiers.medium.contexts.slide".split("."),
                [
                    {"$ref": "medium/slide.tokens.json"},
                    {"$ref": "medium/more.tokens.json"},
                ],
            ),
        ],
    ),
    (
        "D15",
        "TestPairsHold",
        "a placeholder in light is too faint; signed too",
        True,
        [
            role(LIGHT, "color.text.placeholder", "neutral.66"),
            signed(
                '"color.text.placeholder":           {light: "neutral.52"',
                '"color.text.placeholder":           {light: "neutral.66"',
            ),
        ],
    ),
    (
        "D16",
        "TestTokensAreTheSignedOnes",
        "a value alone: the error in dark is the warning",
        True,
        [role(DARK, "color.state.error", "chromatic.80.84")],
    ),
    (
        "D17",
        "TestTokensAreTheSignedOnes",
        "a value alone, by hand and with no generation: Paper White is lighter",
        False,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.brand.paper.$value.components".split("."),
                [0.9944, 0.00448, 314.81],
            )
        ],
    ),
    # The choices of the document and the list of the tests.
    (
        "C01",
        "TestEveryViewOfTheDocumentIsRead",
        "a fourth choice, motion, of two empty contexts",
        True,
        [
            (
                "json",
                RESOLVER,
                "modifiers.motion".split("."),
                {
                    "contexts": {"full": [], "reduced": []},
                    "default": "full",
                    "description": "x",
                },
            ),
            (
                "json",
                RESOLVER,
                ["resolutionOrder"],
                [
                    {"$ref": "#/sets/primitive"},
                    {"$ref": "#/modifiers/theme"},
                    {"$ref": "#/modifiers/context"},
                    {"$ref": "#/modifiers/medium"},
                    {"$ref": "#/modifiers/motion"},
                ],
            ),
        ],
    ),
    (
        "C02",
        "TestEveryViewOfTheDocumentIsRead",
        "a fifth medium, narrow, with no file",
        True,
        [("json", RESOLVER, "modifiers.medium.contexts.narrow".split("."), [])],
    ),
    (
        "C03",
        "TestTheViewsOfTheTestsAreEveryChoice",
        "the document loses the context product",
        True,
        [
            (
                "json",
                RESOLVER,
                "modifiers.context.contexts.product".split("."),
                DROP,
            )
        ],
    ),
    (
        "C04",
        "TestEveryViewOfTheDocumentIsRead",
        "the tests forget the cover",
        False,
        [
            signed(
                '{"wide", "sheet", "slide", "cover"}',
                '{"wide", "sheet", "slide"}',
            )
        ],
    ),
    (
        "C05",
        "TestTheViewsOfTheTestsAreEveryChoice",
        "the tests read a sheet twice and no cover",
        False,
        [
            signed(
                '{"wide", "sheet", "slide", "cover"}',
                '{"wide", "sheet", "slide", "sheet"}',
            )
        ],
    ),
    (
        "C06",
        "TestModifiersAreTheSignedOnes",
        "the default theme is dark",
        True,
        [("json", RESOLVER, "modifiers.theme.default".split("."), "dark")],
    ),
    (
        "C07",
        "TestModifiersAreTheSignedOnes",
        "medium is applied before context",
        True,
        [
            (
                "json",
                RESOLVER,
                ["resolutionOrder"],
                [
                    {"$ref": "#/sets/primitive"},
                    {"$ref": "#/modifiers/theme"},
                    {"$ref": "#/modifiers/medium"},
                    {"$ref": "#/modifiers/context"},
                ],
            )
        ],
    ),
    # Words and files of the tokens.
    (
        "W01",
        "TestRolesMeanTheSameInBothThemes",
        "the words of a role change in dark alone",
        True,
        [
            (
                "json",
                DARK,
                "color.focus.ring.$description".split("."),
                "The ring of what is selected.",
            )
        ],
    ),
    (
        "W02",
        "TestDescriptionsNameRolesThatExist",
        "a description names a role that is none",
        True,
        [
            (
                "json",
                f,
                "color.focus.ring.$description".split("."),
                "The ring of focus, over color.surface.sunken.",
            )
            for f in (DARK, LIGHT)
        ],
    ),
    (
        "W03",
        "TestTokensAreDescribedAndInsideSRGB",
        "a role has an empty description in both themes",
        True,
        [
            ("json", f, "color.focus.ring.$description".split("."), "")
            for f in (DARK, LIGHT)
        ],
    ),
    (
        "W04",
        "TestPrimitivesWrittenByHandCarryNoMeasure",
        "the words of a primitive carry a measure",
        True,
        [
            (
                "json",
                PRIMITIVE,
                "primitive.brand.accent.$description".split("."),
                "Resonance Magenta, 58 degrees.",
            )
        ],
    ),
    (
        "W05",
        "TestSetsAndModifiersAreDescribed",
        "the set of primitives has no description",
        False,
        [("json", RESOLVER, "sets.primitive.description".split("."), DROP)],
    ),
    (
        "W06",
        "TestMeasuresMeanTheSameOnEachCanvas",
        "the words of a measure change on a slide alone",
        False,
        [
            (
                "json",
                SLIDE,
                "mark.tie.$description".split("."),
                "The line of the claim.",
            )
        ],
    ),
    (
        "W07",
        "TestDocumentNamesEveryTokenFile",
        "a token file that the document does not name",
        False,
        [
            (
                "new",
                "tokens/theme/dim.tokens.json",
                '{\n  "$schema": "https://www.designtokens.org/schemas/2025.10/format.json"\n}\n',
            )
        ],
    ),
    (
        "W08",
        "TestEachFileHoldsItsOwnKind",
        "a theme holds a measure, in both themes; signed on no canvas",
        False,
        [
            (
                "json",
                f,
                ["layout"],
                {
                    "$type": "dimension",
                    "edge": {
                        "$description": "x",
                        "$value": {"unit": "px", "value": 1},
                    },
                },
            )
            for f in (DARK, LIGHT)
        ],
    ),
    (
        "W09",
        "TestEachFileTypesItsGroups",
        "the group of the marks of a slide types each token and not itself",
        False,
        [
            (
                "json",
                SLIDE,
                ["mark"],
                {
                    name: {
                        "$type": "dimension",
                        "$description": words,
                        "$value": {"unit": "px", "value": value},
                    }
                    for name, words, value in (
                        (
                            "node",
                            "The node that closes a claim that holds, its ring included.",
                            24,
                        ),
                        ("ring", "The width of the ring around the node.", 3),
                        (
                            "tie",
                            "The hairline from the claim to the two levels its number names; four times as wide between them.",
                            2,
                        ),
                    )
                },
            )
        ],
    ),
    (
        "W10",
        "TestRoleNamesFollowTheGrammar",
        "a role named by a hue enters both themes, signed and in the changelog",
        True,
        [
            (
                "json",
                f,
                "color.mark.violet".split("."),
                {"$description": "x", "$value": "{primitive.neutral.20}"},
            )
            for f in (DARK, LIGHT)
        ]
        + [
            signed(
                '"color.mark.ring":                  {light',
                '"color.mark.violet": {light: "neutral.20", dark: "neutral.20"},\n"color.mark.ring":                  {light',
            ),
            (
                "text",
                "CHANGELOG.md",
                "`color.mark.ring`;",
                "`color.mark.ring`, `color.mark.violet`;",
            ),
        ],
    ),
    (
        "W11",
        "TestChangelogNamesTheRoles",
        "the changelog forgets a role",
        False,
        [
            (
                "text",
                "CHANGELOG.md",
                "`color.data.series.4`, `color.data.step`",
                "`color.data.series.4`",
            )
        ],
    ),
    (
        "W12",
        "TestChangelogSpeaksOfNamesThatStand",
        "the changelog speaks of a role that never stood",
        False,
        [
            (
                "text",
                "CHANGELOG.md",
                "takes the ink of the text, `color.text.primary`",
                "takes the ink of the text, `color.text.body`",
            )
            if False
            else (
                "text",
                "CHANGELOG.md",
                "a sheet the four states take the ink of the text, `color.text.primary`",
                "a sheet the four states take the ink of the text, `color.text.body`",
            )
        ],
    ),
    (
        "W13",
        "TestChangelogNamesTheChoices",
        "the changelog forgets the cover",
        False,
        [
            (
                "text",
                "CHANGELOG.md",
                "`cover`, one of 1200 by 630",
                "a cover, one of 1200 by 630",
            )
        ],
    ),
    # The pairs and the gaps.
    (
        "P01",
        "TestPairsAreTheSignedOnes",
        "the least contrast of what is no text is 30",
        False,
        [("json", CONTRAST, ["nontext"], 30)],
    ),
    (
        "P02",
        "TestPairsAreTheSignedOnes",
        "the first rule, body text on the page, is gone",
        False,
        [("json", CONTRAST, ["rules", 0], DROP)],
    ),
    (
        "P03",
        "TestPairsAreTheSignedOnes",
        "secondary text is judged at 40 px",
        False,
        [("json", CONTRAST, ["rules", 3, "size"], 40)],
    ),
    (
        "P04",
        "TestPairsAreTheSignedOnes",
        "body text is measured in light alone",
        False,
        [("json", CONTRAST, ["rules", 0, "when"], [{"theme": "light"}])],
    ),
    (
        "P05",
        "TestGapsAreTheSignedOnes",
        "the first gap of the series falls to 2",
        False,
        [("json", CONSTRAINTS, ["fainter", 0, "least"], 2)],
    ),
    (
        "P06",
        "TestGapsAreTheSignedOnes",
        "the pressed fill leaves its constraint",
        False,
        [
            (
                "json",
                CONSTRAINTS,
                ["distinct", 0, "tokens"],
                ["color.action.primary.$root", "color.action.primary.hover"],
            )
        ],
    ),
    # The schemas.
    (
        "S01",
        "TestContrastSchemaRefusesEachFault",
        "a rule of the pairs may hold any member",
        False,
        [
            (
                "json",
                "tokens/contrast.schema.json",
                "properties.rules.items.additionalProperties".split("."),
                DROP,
            )
        ],
    ),
    (
        "S02",
        "TestViewsSchemaTakesTheChoicesOfTheDocumentAlone",
        "the schema of the views takes any medium",
        False,
        [
            (
                "json",
                "tokens/armorer.views.schema.json",
                "properties.views.items.properties.input.properties.medium.enum".split(
                    "."
                ),
                DROP,
            )
        ],
    ),
    (
        "S03",
        "TestConstraintsSchemaRefusesEachFault",
        "the schema of the constraints may hold any member",
        False,
        [
            (
                "json",
                "tokens/constraints.schema.json",
                ["additionalProperties"],
                DROP,
            )
        ],
    ),
    (
        "S04",
        "TestNeutralSchemaRefusesEachFault",
        "the schema of the rule asks for no member",
        False,
        [("json", "tokens/rules/neutral.schema.json", ["required"], DROP)],
    ),
    (
        "S05",
        "TestSchemaRefusesEachFault",
        "the schema of the fonts asks for no member",
        False,
        [("json", "fonts/fonts.schema.json", ["required"], DROP)],
    ),
    (
        "S06",
        "TestOfficialSchemasAreTheOnesPublished",
        "a byte of an official schema changes",
        False,
        [("byte", "tokens/testdata/dtcg-2025.10/format.json")],
    ),
    # What is generated.
    (
        "G01",
        "TestGeneratedFilesAreInLine",
        "a color of the style sheet changed by hand",
        False,
        [
            (
                "text",
                "tokens/generated/armorer.css",
                "    --color-text-primary: light-dark(oklch(0.2 ",
                "    --color-text-primary: light-dark(oklch(0.21 ",
            )
        ],
    ),
    (
        "G02",
        "TestGeneratedFilesAreInLine",
        "a HEX of the views changed by hand",
        False,
        [
            (
                "first",
                "tokens/generated/armorer.views.json",
                "#EABFB9",
                "#EABFB8",
            )
        ],
    ),
    (
        "G03",
        "TestGeneratedFilesAreInLine",
        "a neutral step changed by hand",
        False,
        [("text", "tokens/generated/neutral.tokens.json", "0.0107", "0.0108")],
    ),
    # The style sheet is wrong and its expected text says the same: only a browser can tell.
    (
        "B01",
        "TestBrowserGivesTheSignedColorsInEveryCombination",
        "the scheme of the page loses `only`; the expected text too",
        True,
        [
            (
                "text",
                CSS,
                "    color-scheme: only light dark;",
                "    color-scheme: light dark;",
            ),
            (
                "text",
                CSST,
                "    color-scheme: only light dark;",
                "    color-scheme: light dark;",
            ),
        ],
    ),
    (
        "B02",
        "TestBrowserKeepsTheRulesOfTheReadmeInForcedColors",
        "a chosen dark prints in dark; the expected text too",
        True,
        [
            (
                "text",
                CSS,
                '  @media print {\n    [data-{{ .Theme }}="dark"] {\n      color-scheme: only light !important;\n    }\n  }\n',
                "",
            ),
            (
                "text",
                CSST,
                '  @media print {\n    [data-mode="dark"] {\n      color-scheme: only light !important;\n    }\n  }\n\n',
                "",
            ),
        ],
    ),
    (
        "B03",
        "TestBrowserGivesTheSignedColorsInEveryCombination",
        "a scheme loses `!important`; the expected text too",
        True,
        [
            (
                "text",
                CSS,
                '="dark"] {\n    color-scheme: only dark !important;',
                '="dark"] {\n    color-scheme: only dark;',
            ),
            (
                "text",
                CSST,
                '="dark"] {\n    color-scheme: only dark !important;',
                '="dark"] {\n    color-scheme: only dark;',
            ),
        ],
    ),
    (
        "B04",
        "TestBrowserGivesTheSignedColorsInEveryCombination",
        "a section draws no ground; the expected text too",
        True,
        [
            (
                "text",
                CSS,
                "  :root,\n  [data-{{ .Theme }}],\n  [data-{{ .Context }}] {",
                "  :root {",
            ),
            (
                "text",
                CSST,
                "  :root,\n  [data-mode],\n  [data-place] {",
                "  :root {",
            ),
        ],
    ),
    (
        "B05",
        "TestBrowserKeepsTheRulesOfTheReadmeInForcedColors",
        "Brand lets the browser drop its ground on paper; the expected text too",
        True,
        [
            (
                "text",
                CSS,
                "    print-color-adjust: exact;\n",
                "    print-color-adjust: economy;\n",
            ),
            (
                "all",
                CSST,
                "    print-color-adjust: exact;\n",
                "    print-color-adjust: economy;\n",
            ),
        ],
    ),
    # README, the part that tests hold, then the part that none does.
    (
        "R01",
        "TestReadmeTellsAProgramWhatTheFileCannot",
        "in forced colors a program takes the views, not the system",
        False,
        [
            (
                "text",
                "README.md",
                "of the system, take those, and none of the\n  views:",
                "of the system, take none of those, and the\n  views:",
            )
        ],
    ),
    (
        "R02",
        "TestReadmeLooksUpAColorThatTheViewsHold",
        "the example of README gives a HEX that no view holds",
        False,
        [("text", "README.md", "`#EABFB9`", "`#EABFB8`")],
    ),
    (
        "R03",
        "TestViewsSchemaSaysHowAViewIsFound",
        "the schema says to find a view by its place",
        False,
        [
            (
                "text",
                "tokens/armorer.views.schema.json",
                "Find a view by its whole input, never by its place in the list.",
                "Find a view by its place in the list.",
            )
        ],
    ),
    (
        "R04",
        "TestReadersOfTheTokensAreToldTheThemeOfASheet",
        "the document says a sheet is dark",
        False,
        [
            (
                "text",
                RESOLVER,
                "On a sheet, always light: Brand",
                "On a sheet, always dark: Brand",
            )
        ],
    ),
    (
        "R05",
        "TestReadmeOfPaperSaysWhatTheViewsSendTo",
        "README says Brand loses its ground on paper",
        False,
        [
            (
                "text",
                "README.md",
                "Brand keeps its ground.\n- A browser",
                "Brand loses its ground.\n- A browser",
            )
        ],
    ),
    (
        "R06",
        "TestBrowserKeepsTheRulesOfTheReadmeInForcedColors",
        "a bar in forced colors has the color of the ground",
        False,
        [
            (
                "text",
                "README.md",
                "  .bar {\n    background-color: CanvasText;",
                "  .bar {\n    background-color: Canvas;",
            )
        ],
    ),
    (
        "R07",
        "TestReadmeRulesHoldUnderTheseConditionsAlone",
        "the rule of forced colors loses `screen`",
        False,
        [
            (
                "text",
                "README.md",
                "@media screen and (forced-colors: active)",
                "@media (forced-colors: active)",
            )
        ],
    ),
    (
        "R08",
        "TestReadmeRulesHoldUnderTheseConditionsAlone",
        "the ring of a filled button shows on `:focus`, for a mouse too",
        False,
        [("text", "README.md", ".filled:focus-visible {", ".filled:focus {")],
    ),
    (
        "R09",
        "none: words of README",
        "README says a theme may go inside a Brand section",
        False,
        [
            (
                "text",
                "README.md",
                "- Nothing goes inside a Brand section: no theme, and no other context.",
                "- Anything goes inside a Brand section: a theme, and another context.",
            )
        ],
    ),
    (
        "R10",
        "none: words of README",
        "README says to choose a theme with `color-scheme`",
        False,
        [
            (
                "text",
                "README.md",
                "with `data-theme`, never with `color-scheme`.",
                "with `color-scheme`, never with `data-theme`.",
            )
        ],
    ),
    (
        "R11",
        "none: words of README",
        "README says to drop the underline of a link",
        False,
        [
            (
                "text",
                "README.md",
                "Keep its underline:\n  nothing else says that it is one.",
                "Drop its underline:\n  the color says that it is one.",
            )
        ],
    ),
    (
        "R12",
        "none: words of README",
        "README says to take the ring of focus away",
        False,
        [
            (
                "text",
                "README.md",
                "Never take a ring away: it\n  shows a reader who uses the keyboard where they are.",
                "Take each ring away: it\n  disturbs a reader who uses a mouse.",
            )
        ],
    ),
    (
        "R13",
        "none: a rule of README",
        "the outline of focus is 0 px",
        False,
        [
            (
                "text",
                "README.md",
                "  outline: 2px solid var(--color-focus-ring);",
                "  outline: 0 solid var(--color-focus-ring);",
            )
        ],
    ),
    (
        "R14",
        "none: a rule of README",
        "the outline of focus is 1 px",
        False,
        [
            (
                "text",
                "README.md",
                "  outline: 2px solid var(--color-focus-ring);",
                "  outline: 1px solid var(--color-focus-ring);",
            )
        ],
    ),
    # The fonts.
    (
        "F01",
        "TestEachFileIsTheOneRecorded",
        "a byte of a font changes",
        False,
        [("byte", "fonts/inter/InterVariable.woff2")],
    ),
    (
        "F02",
        "TestEachFamilyHasItsLicense",
        "a family loses its licence",
        False,
        [("gone", "fonts/barlow/OFL.txt")],
    ),
    (
        "F03",
        "TestTheRepositoryHoldsNoOtherFont",
        "a font under another name elsewhere in the repository",
        False,
        [("copy", "fonts/inter/InterVariable.woff2", "../monados/notes.bin")],
    ),
    # The scripts and the tasks.
    (
        "T01",
        "TestScriptWritesEveryGeneratedFileInOrder",
        "the script derives the sheet before the neutrals it reads",
        False,
        [
            (
                "text",
                "scripts/generate",
                "  generated/neutral.tokens.json\n  generated/armorer.css\n",
                "  generated/armorer.css\n  generated/neutral.tokens.json\n",
            )
        ],
    ),
    (
        "T02",
        "none: a script",
        "`generate --check` ends well when a file is out of line",
        False,
        [
            (
                "text",
                "scripts/generate",
                '      exit "${diff_status}"',
                "      exit 0",
            )
        ],
    ),
    (
        "T03",
        "none: a script",
        "`task test:unit` runs the packages of internal/ alone",
        False,
        [("text", "scripts/test", "    ./...\n}", "    ./internal/...\n}")],
    ),
    (
        "T04",
        "none: a script",
        "`task test:unit` ends well when a test fails",
        False,
        [
            (
                "text",
                "scripts/test",
                '  exec "${mise_bin}" -C "${module_dir}" exec -- go test \\\n    "${GO_TEST_FLAGS[@]}" \\\n    ./...\n',
                '  "${mise_bin}" -C "${module_dir}" exec -- go test \\\n    "${GO_TEST_FLAGS[@]}" \\\n    ./... || true\n',
            )
        ],
    ),
    (
        "T05",
        "none: a script",
        "the tests run in one order, always",
        False,
        [("text", "scripts/test", "  -shuffle=on\n", "")],
    ),
    (
        "T06",
        "none: a script",
        "bootstrap differs from its original: it takes tools out of the lock",
        False,
        [("text", "scripts/bootstrap", "install --locked", "install")],
    ),
    # Harmless changes: a test that fails on one is a false alarm.
    (
        "H01",
        "false alarm?",
        "a sentence of README on the views, other words, same sense",
        False,
        [
            (
                "text",
                "README.md",
                "Two views that are equal today\nmay differ tomorrow.",
                "Two views may be equal today\nand differ tomorrow.",
            )
        ],
    ),
    (
        "H02",
        "false alarm?",
        "a description of the schema of the views, other words, same sense",
        False,
        [
            (
                "text",
                "tokens/armorer.views.schema.json",
                "What makes the file.",
                "The program that makes the file.",
            )
        ],
    ),
    (
        "H03",
        "false alarm?",
        "the description of medium, other words, same sense",
        False,
        [
            (
                "text",
                RESOLVER,
                "What the view is read on: wide, a window;",
                "On what the view is read: wide, a window;",
            )
        ],
    ),
    (
        "H04",
        "false alarm?",
        "a sentence of README on paper, other words, same sense",
        False,
        [
            (
                "text",
                "README.md",
                "- Print a proof of a Brand page before a print run.",
                "- Before a print run, print a proof of a Brand page.",
            )
        ],
    ),
    (
        "H05",
        "false alarm?",
        "a sentence of README on native controls, other words, same sense",
        False,
        [
            (
                "text",
                "README.md",
                "They follow the theme, in the colours of the browser.",
                "They take the theme, in the colours of the browser.",
            )
        ],
    ),
    (
        "H06",
        "false alarm?",
        "the style sheet has one blank line more, and is generated again",
        True,
        [
            (
                "text",
                CSS,
                "\n@layer {{ .Layer }}.{{ .Context }} {",
                "\n\n@layer {{ .Layer }}.{{ .Context }} {",
            )
        ],
    ),
    (
        "H07",
        "false alarm?",
        "the words of a refusal of the style sheet change",
        False,
        [
            (
                "text",
                "internal/css/css.go",
                'errors.New("uneven views")',
                'errors.New("views that differ")',
            )
        ],
    ),
    (
        "H08",
        "false alarm?",
        "a role has a better description in both themes",
        True,
        [
            (
                "json",
                f,
                "color.focus.ring.$description".split("."),
                "The ring around what has the focus.",
            )
            for f in (DARK, LIGHT)
        ],
    ),
    (
        "H09",
        "false alarm?",
        "a rule of the pairs gives another reason",
        False,
        [
            (
                "json",
                CONTRAST,
                ["rules", 0, "why"],
                "Body text is read on the page.",
            )
        ],
    ),
    (
        "H10",
        "false alarm?",
        "a line more in the changelog that names no token",
        False,
        [
            (
                "text",
                "CHANGELOG.md",
                "## [Unreleased]\n",
                "## [Unreleased]\n\nNothing here is released.\n",
            )
        ],
    ),
]
