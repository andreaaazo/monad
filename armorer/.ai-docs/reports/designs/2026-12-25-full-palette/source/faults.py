# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants one fault at a time in a scratch copy, prints the tests that caught it, and puts the files back.

faults.py COPY PART PARTS [WORDS]: COPY is the folder of a checkout of the repository with both increments, never the one of the user. It plants one part of the faults in PARTS, so that some copies share the work, and only those whose name holds one of the WORDS, when there are any. GO_BIN and CHROME_BIN are those of env.sh, beside this file. The browser is left out: no fault here changes the style sheet.
"""

import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
COPY, PART, PARTS = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
ROOT = pathlib.Path(COPY).resolve() / "armorer"
MADE = "tokens/generated/chromatic.tokens.json"
RULE, SCHEMA = (
    "tokens/rules/chromatic.json",
    "tokens/rules/chromatic.schema.json",
)
LIGHT, DARK = "tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json"
GENERATE, READ, RAMP = (
    f"internal/ramp/{name}.go" for name in ("generate", "rule", "ramp")
)
MAIN, OPEN = "cmd/generate/main.go", "internal/dtcg/open.go"
RESOLVER, SCRIPT = "tokens/armorer.resolver.json", "scripts/generate"
HEX, SIGNED = "tokens/views_test.go", "tokens/chromatic_test.go"


def step(file, was, now):
    return file, f"primitive.chromatic.{was}", f"primitive.chromatic.{now}"


def empty(text):
    return json.dumps({**json.loads(text), "families": []}, indent=2) + "\n"


FAULTS = [
    ("nothing", []),
    # The rule and the generated file.
    ("a weaker peak of the red", [(RULE, "0.128", "0.12")]),
    ("a peak of the red in another place", [(RULE, "0.58\n", "0.6\n")]),
    ("a hue a degree away", [(RULE, '"hue": 150', '"hue": 151')]),
    ("a step more in every family", [(RULE, "    94\n", "    94,\n    97\n")]),
    ("a step less in every family", [(RULE, "    89,\n", "")]),
    ("a finer round of the chroma", [(RULE, "0.005", "0.001")]),
    ("a file edited by hand", [(MADE, "0.045", "0.05")]),
    ("a violet nearly as strong as the signal", [(RULE, "0.13,", "0.15,")]),
    (
        "other words of a family, right or wrong",
        [(RULE, '"Green."', '"Mint."')],
    ),
    # The roles.
    ("a role takes a step that no role has", [step(LIGHT, "150.45", "150.38")]),
    (
        "a role takes a family that no role has",
        [step(LIGHT, "80.45", "340.45")],
    ),
    (
        "a role takes the violet of the artwork",
        [step(LIGHT, "27.47", "299.45")],
    ),
    (
        "nine roles take the palest violet, near a grey",
        [(DARK, "{primitive.neutral.95}", "{primitive.chromatic.299.94}")],
    ),
    (
        "nine roles take the palest copper, near a grey",
        [(DARK, "{primitive.neutral.95}", "{primitive.chromatic.59.94}")],
    ),
    (
        "a new family near the signal, taken by a role",
        [(RULE, '"hue": 340', '"hue": 290'), step(LIGHT, "27.47", "290.45")],
    ),
    (
        "a role names a family that does not exist",
        [step(LIGHT, "27.47", "99.45")],
    ),
    ("a color by hand, with its row in the signed table", "HAND"),
    # The generator.
    (
        "the hue of Slate leaves the one of Flux Blue, with its row",
        [(RULE, "273.81", "273.9"), (SIGNED, "273.81", "273.9")],
    ),
    (
        "a step rounded down",
        [(RAMP, "math.Round(value*parts)", "math.Floor(value*parts)")],
    ),
    # The limits, loosened.
    (
        "a color at 76% of the violet is no strong one",
        [(SIGNED, "0.75*signal", "0.76*signal")],
    ),
    (
        "a hue at 14 degrees is far from the artwork",
        [(SIGNED, "near   = 15", "near   = 14")],
    ),
    (
        "a hue at 16 degrees is near to the artwork",
        [(SIGNED, "near   = 15", "near   = 16")],
    ),
    (
        "a color under 0.031 of chroma is a grey",
        [(SIGNED, "tinted = 0.03", "tinted = 0.031")],
    ),
    (
        "a step of the artwork is no longer refused by its name",
        [
            (
                SIGNED,
                "if isStep || color.Chroma",
                "if isStep && false || color.Chroma",
            )
        ],
    ),
    (
        "a round under a billionth is taken",
        [(RAMP, "minRound    = 1e-9", "minRound    = 1e-10")],
    ),
    ("a rule with an empty list of families", [(RULE, None, empty)]),
    (
        "a HEX of a brand color is lost",
        [(HEX, '		{"primitive.brand.accent", "#BF8557"},\n', "")],
    ),
    (
        "a HEX of the other end is lost",
        [(HEX, '		{"primitive.brand.paper", "#FEFCFF"},\n', "")],
    ),
    (
        "a role is named in the words of a family",
        [(RULE, '"Red."', '"Red, the hue of an error."')],
    ),
    (
        "a brand color is named by the wrong family",
        [(RULE, '"Teal."', '"Teal, the hue of Flux Blue."')],
    ),
    (
        "a round over a tenth is taken",
        [(RAMP, "maxRound    = 0.1", "maxRound    = 0.9")],
    ),
    ("a round of 0 is taken", [(RAMP, "multiple >= minRound && ", "")]),
    (
        "a round that is no part of 1 is taken",
        [(RAMP, " && 1/math.Round(1/multiple) == multiple", "")],
    ),
    (
        "the round of the hue is not checked",
        [(RAMP, " || !isPartOfOne(rule.Round.Hue)", "")],
    ),
    (
        "the round of the chroma is not checked",
        [(RAMP, "!isPartOfOne(rule.Round.Chroma) || ", "")],
    ),
    (
        "the steps that roles name are lost",
        [(GENERATE, "append(steps, palette.Steps...)", "palette.Steps")],
    ),
    (
        "the steps are not put in order",
        [(GENERATE, "	slices.Sort(steps)\n", "")],
    ),
    ("a step comes twice", [(GENERATE, "slices.Compact(steps)", "steps")]),
    (
        "the hue of the dark end stays its own",
        [
            (
                GENERATE,
                "start.Hue, end.Hue = family.Hue, family.Hue",
                "end.Hue = family.Hue",
            )
        ],
    ),
    (
        "a refusal does not name its family",
        [(GENERATE, 'fmt.Errorf("%s: %w", rule.Group, refusal)', "refusal")],
    ),
    (
        "a step with a word for a name is passed over",
        [
            (
                GENERATE,
                "			return nil, refuse(ErrName, token.Alias)",
                "			continue",
            )
        ],
    ),
    (
        "a ramp with no step is taken",
        [(GENERATE, "	if len(steps) == 0 {", "	if len(steps) < 0 {")],
    ),
    (
        "a palette with no family is taken",
        [(READ, "len(palette.Families) == 0 || ", "")],
    ),
    (
        "a palette with no step is taken",
        [(READ, " || len(palette.Steps) == 0", "")],
    ),
    ("hue 0 is taken", [(READ, "family.Hue <= 0", "family.Hue < 0")]),
    (
        "a hue under 0 is taken",
        [(READ, "family.Hue <= 0 ||", "family.Hue == 0 ||")],
    ),
    ("a whole turn is taken", [(READ, "name >= fullTurn", "name > fullTurn")]),
    (
        "the turn ends a degree before",
        [(READ, "fullTurn = 360", "fullTurn = 359")],
    ),
    (
        "one name for two families is taken",
        [
            (
                READ,
                "|| slices.Contains(groups, group)",
                "|| slices.Contains(groups, group+group)",
            )
        ],
    ),
    (
        "a hue is named by its degree below",
        [(READ, "math.Round(family.Hue)", "math.Floor(family.Hue)")],
    ),
    (
        "a family with no words is taken",
        [(READ, '		if family.Description == "" {', "		if false {")],
    ),
    (
        "a palette with no path is taken",
        [
            (
                READ,
                "	err = checkPaths(palette.From, palette.Group, palette.To)",
                "	err = nil",
            )
        ],
    ),
    (
        "an unknown member is taken",
        [(READ, ", json.RejectUnknownMembers(true)", "")],
    ),
    # The command and what it reads.
    (
        "a file left out is read",
        [
            (
                OPEN,
                "		return slices.Contains(except, name)\n",
                "		return name == except[0]\n",
            )
        ],
    ),
    (
        "a file left out that no document names is taken",
        [
            (
                OPEN,
                "		if !slices.Contains(names, left) {",
                "		if false {",
            )
        ],
    ),
    (
        "the output is its own input",
        [
            (
                MAIN,
                "documentName, neutralName, chromaticName)",
                "documentName, neutralName)",
            )
        ],
    ),
    (
        "the neutrals read the families",
        [
            (
                MAIN,
                "documentName, neutralName, chromaticName)",
                "documentName, name)",
            )
        ],
    ),
    (
        "the families take the words of the neutrals",
        [
            (
                MAIN,
                "chromaticRule, chromaticDescription",
                "chromaticRule, neutralDescription",
            )
        ],
    ),
    (
        "the document does not name the families",
        [
            (
                RESOLVER,
                ',\n        {\n          "$ref": "generated/chromatic.tokens.json"\n        }',
                "",
            )
        ],
    ),
    (
        "the sheet is written before the families",
        [
            (
                SCRIPT,
                "  generated/chromatic.tokens.json\n  generated/armorer.css\n",
                "  generated/armorer.css\n  generated/chromatic.tokens.json\n",
            )
        ],
    ),
    # The tests that read less than before.
    (
        "a HEX that a role shows is lost",
        [
            (
                HEX,
                '{"primitive.chromatic.27.42", ',
                '{"primitive.chromatic.27.45", ',
            )
        ],
    ),
    (
        "a HEX that a role shows is wrong",
        [(HEX, '"primitive.neutral.24", "#1E', '"primitive.neutral.24", "#1F')],
    ),
    (
        "the text of Delete differs in dark",
        [(DARK, "two while pressed", "three while pressed")],
    ),
]


def go(*words):
    return subprocess.run(
        ["bash", str(HERE / "env.sh"), "go", *words],
        cwd=ROOT,
        capture_output=True,
        text=True,
    )


def caught():
    done = go(
        "test",
        "-skip",
        "Browser",
        "./cmd/generate",
        "./internal/...",
        "./tokens",
    )
    said = done.stdout + done.stderr
    names = sorted(set(re.findall(r"^--- FAIL: (\S+)", said, re.M)))
    if "[build failed]" in said:
        names.append("DOES NOT BUILD")
    if "panic:" in said:
        names.append("PANIC")
    return " ".join(names) or "NOTHING FAILED"


def by_hand():
    primitives = ROOT / "tokens/primitive.tokens.json"
    data = json.loads(primitives.read_text())
    red = json.loads((ROOT / MADE).read_text())["primitive"]["chromatic"]["27"][
        "59"
    ]
    data["primitive"]["accent"] = {
        "59": {"$type": "color", **red, "$description": "A red."}
    }
    primitives.write_text(json.dumps(data, indent=2) + "\n")
    table = ROOT / SIGNED
    row = '		"primitive.chromatic.27.42":  {'
    text = table.read_text()
    assert text.count(row) == 1
    table.write_text(
        text.replace(
            row,
            '		"primitive.accent.59": {Lightness: 0.59, Chroma: 0.125, Hue: 27},\n'
            + row,
        )
    )


def trial(name, edits):
    files = (
        {file for file, _, _ in edits}
        if edits != "HAND"
        else {"tokens/primitive.tokens.json", SIGNED}
    )
    kept = {file: (ROOT / file).read_text() for file in files | {MADE}}
    note = ""
    try:
        if edits == "HAND":
            by_hand()
        else:
            for file, was, now in edits:
                text = (ROOT / file).read_text()
                if was is None:
                    (ROOT / file).write_text(now(text))
                    continue
                if was not in text:
                    raise SystemExit(f"{name}: {file} does not hold {was}")
                (ROOT / file).write_text(
                    text.replace(was, now, 1 if file == MADE else -1)
                )
        if edits != "HAND" and any(file == RULE for file, _, _ in edits):
            out = go(
                "run",
                "./cmd/generate",
                "tokens",
                "generated/chromatic.tokens.json",
            )
            if out.returncode == 0:
                (ROOT / MADE).write_text(out.stdout)
            else:
                note = (
                    " (the generator refuses it: "
                    + out.stderr.splitlines()[0]
                    + ")"
                )
        print(f"{name}{note}: {caught()}", flush=True)
    finally:
        for file, text in kept.items():
            (ROOT / file).write_text(text)


ONLY = sys.argv[4:]
FAULTS = [
    fault
    for fault in FAULTS
    if not ONLY or any(word in fault[0] for word in ONLY)
]
for fault in FAULTS[PART::PARTS]:
    trial(*fault)
