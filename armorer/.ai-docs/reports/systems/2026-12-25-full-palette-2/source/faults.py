# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants one fault at a time in a scratch copy, says how many lines it changed and which tests caught it, and puts the files back.

faults.py now|later COPY PART PARTS: the faults of the first two increments, or of all four, in the copy that has them checked out; one part in PARTS, so that some copies share the work. The browser runs for the faults of the style sheet alone.
"""

import difflib
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).parent
WHEN, COPY, PART, PARTS = (
    sys.argv[1],
    sys.argv[2],
    int(sys.argv[3]),
    int(sys.argv[4]),
)
ROOT = HERE / COPY / "armorer"
FAMILIES, SHEET = "generated/chromatic.tokens.json", "generated/armorer.css"
LIGHT, DARK, RULE = (
    "tokens/theme/light.tokens.json",
    "tokens/theme/dark.tokens.json",
    "tokens/rules/chromatic.json",
)
GUARD, VISION = "internal/css/sheet.css.tmpl", "internal/vision/vision.go"
MARKER = r':has(> [data-marker="{{ .Marker }}"]:not([hidden]) > *)'
NAME = ":has(> [data-name]:not([hidden], :empty))"
EVERY = "{Typical, Deuteranopia, Protanopia, Tritanopia, None}"


def step(was, now):
    return f"primitive.chromatic.{was}", f"primitive.chromatic.{now}"


FAULTS = [
    ("nothing", [], None),
    ("the name is not asked for", [(GUARD, NAME, "")], SHEET),
    ("an empty name is enough", [(GUARD, ", :empty)", ")")], SHEET),
    (
        "a hidden name is enough",
        [(GUARD, "([hidden], :empty)", "(:empty)")],
        SHEET,
    ),
    ("the marker is not asked for", [(GUARD, MARKER, "")], SHEET),
    (
        "the marker of another is enough",
        [(GUARD, '[data-marker="{{ .Marker }}"]', "[data-marker]")],
        SHEET,
    ),
    (
        "a hidden marker is enough",
        [(GUARD, ":not([hidden]) > *", " > *")],
        SHEET,
    ),
    (
        "an empty marker is enough",
        [(GUARD, ":not([hidden]) > *", ":not([hidden])")],
        SHEET,
    ),
    (
        "a broken series is not drawn",
        [(GUARD, ": {{ .Printed }};", ": transparent;")],
        SHEET,
    ),
    (
        "a broken series is in ink, as a subject",
        [(GUARD, ": {{ .Printed }};", ": var({{ $.Ink }});")],
        SHEET,
    ),
    (
        "a colour outside every series is not drawn",
        [(GUARD, ": var({{ $.Ink }});", ": transparent;")],
        SHEET,
    ),
    (
        "a series inside another takes its colour",
        [(GUARD, '  [data-{{ $.Attribute }}="{{ .Place }}"] {', "  .none {")],
        SHEET,
    ),
    (
        "the hue stays on paper",
        [(GUARD, "@media screen {", "@media all {")],
        SHEET,
    ),
    (
        "the ink of the system on paper too",
        [(GUARD, "@media screen and (forced", "@media (forced")],
        SHEET,
    ),
    (
        "the hue stays in forced colours",
        [
            (
                GUARD,
                "{{ $.Peer }}: CanvasText !important;",
                "{{ $.Peer }}: {{ $.Peer }};",
            )
        ],
        SHEET,
    ),
    (
        "the name keeps its colour in forced colours",
        [(GUARD, "fill: CanvasText !important;", "fill: CanvasText;")],
        SHEET,
    ),
    (
        "the README swaps two markers",
        [("README.md", "| `2` | `square` |", "| `2` | `triangle` |")],
        None,
    ),
    ("a role takes a waiting step", [(LIGHT, *step("150.45", "150.38"))], None),
    (
        "a category takes the family of a state",
        [(LIGHT, *step("110.59", "150.59"))],
        None,
    ),
    (
        "a state takes the family of a series",
        [(DARK, *step("150.84", "195.84"))],
        None,
    ),
    (
        "two series that nobody tells with no colour, in dark",
        [(DARK, *step("340.79", "340.74"))],
        None,
    ),
    (
        "two series that nobody tells with no colour, in light",
        [(LIGHT, *step("110.59", "110.45"))],
        None,
    ),
    (
        "two series that a protanope alone cannot tell",
        [(LIGHT, *step("245.52", "245.38"))],
        None,
    ),
    (
        "two greys nearer than two differences",
        [(DARK, "primitive.neutral.81", "primitive.neutral.86")],
        None,
    ),
    (
        "a category too pale for the light page",
        [(LIGHT, *step("195.64", "195.74"))],
        None,
    ),
    (
        "a category takes the hue of an error",
        [(LIGHT, *step("340.45", "27.45"))],
        None,
    ),
    ("one matrix is another", [(VISION, "0.367322", "0.152286")], None),
    (
        "the least is over typical sight alone",
        [(VISION, EVERY, "{Typical}")],
        None,
    ),
    *(
        (
            f"the least forgets {kind.lower()}",
            [
                (
                    VISION,
                    EVERY,
                    EVERY.replace(f"{kind}, ", "").replace(f", {kind}", ""),
                )
            ],
            None,
        )
        for kind in ("Deuteranopia", "Protanopia", "Tritanopia", "None")
    ),
    (
        "a weaker peak of the red",
        [(RULE, '"chroma": 0.128', '"chroma": 0.12')],
        FAMILIES,
    ),
    ("a file edited by hand", [("tokens/" + FAMILIES, "0.045", "0.05")], None),
    (
        "a step more in every family",
        [(RULE, "    94\n", "    94,\n    97\n")],
        FAMILIES,
    ),
    (
        "a violet nearly as strong as the signal",
        [(RULE, '"chroma": 0.13,', '"chroma": 0.15,')],
        FAMILIES,
    ),
    (
        "a role takes a violet of the artwork",
        [(LIGHT, *step("27.47", "299.45"))],
        None,
    ),
    (
        "the error takes a violet a fifth of a degree from the signal",
        [(RULE, "298.81", "299"), (LIGHT, *step("27.47", "299.45"))],
        FAMILIES,
    ),
    (
        "a role names a family that does not exist",
        [(LIGHT, *step("27.47", "99.45"))],
        None,
    ),
    (
        "a step rounded down",
        [
            (
                "internal/ramp/ramp.go",
                "math.Round(value*parts)",
                "math.Floor(value*parts)",
            )
        ],
        None,
    ),
]


PALE = (("299", "violet"), ("59", "copper"))
NOW = [
    ("nothing", [], None),
    *(
        (
            f"nine dark roles take the palest {name}, near a grey",
            [
                (
                    DARK,
                    "{primitive.neutral.95}",
                    f"{{primitive.chromatic.{hue}.94}}",
                )
            ],
            None,
        )
        for hue, name in PALE
    ),
    (
        "the green says it is the hue of an error",
        [(RULE, "Green, the hue of a success.", "Green, the hue of an error.")],
        FAMILIES,
    ),
    (
        "the violet says that any page may use it",
        [
            (
                RULE,
                "Violet, the hue of Signal Violet. For artwork: no role takes it.",
                "Violet: any page may use it.",
            )
        ],
        FAMILIES,
    ),
    (
        "a family that says it has no role is taken",
        [(LIGHT, *step("80.45", "340.45"))],
        None,
    ),
]
AGAIN = (
    "a role takes a waiting step",
    "a weaker peak of the red",
    "a file edited by hand",
    "a step more in every family",
    "a violet nearly as strong as the signal",
    "a role takes a violet of the artwork",
    "the error takes a violet a fifth of a degree from the signal",
    "a role names a family that does not exist",
    "a step rounded down",
)
if WHEN == "now":
    FAULTS = NOW + [f for f in FAULTS if f[0] in AGAIN]
else:
    FAULTS += NOW[1:]


def go(*words):
    return subprocess.run(
        ["bash", str(HERE / "env.sh"), "go", *words],
        cwd=ROOT,
        capture_output=True,
        text=True,
    )


def caught(browser=False):
    packages = ["./cmd/generate", "./internal/...", "./tokens"]
    said = go(
        "test", *([] if browser else ["-skip", "Browser"]), *packages
    ).stdout
    return " ".join(
        sorted(set(re.findall(r"^--- FAIL: (\S+)", said, re.M)))
    ) or ("DOES NOT BUILD" if "[build failed]" in said else "NOTHING FAILED")


def trial(name, edits, made):
    kept = {
        f: (ROOT / f).read_text()
        for f in {
            *(f for f, _, _ in edits),
            *([f"tokens/{made}"] if made else []),
        }
    }
    changed = 0
    try:
        for file, was, now in edits:
            text = (ROOT / file).read_text()
            if was not in text:
                raise SystemExit(f"{name}: {file} does not hold {was}")
            new = text.replace(was, now, 1 if file.endswith(FAMILIES) else -1)
            changed += sum(
                line[0] in "+-"
                for line in list(
                    difflib.unified_diff(
                        text.splitlines(), new.splitlines(), n=0
                    )
                )[2:]
            )
            (ROOT / file).write_text(new)
        if made:
            out = go("run", "./cmd/generate", "tokens", made)
            if out.returncode == 0:
                (ROOT / "tokens" / made).write_text(out.stdout)
        print(
            f"{name} [{changed} lines]: {caught(made == SHEET or name == 'nothing' or any(f == 'README.md' for f, _, _ in edits))}",
            flush=True,
        )
    finally:
        for file, text in kept.items():
            (ROOT / file).write_text(text)


for fault in FAULTS[PART::PARTS]:
    trial(*fault)

if PART:
    raise SystemExit

# A colour with no role, in a group of another name, with its row in the table of the signed values.
primitives, table = (
    ROOT / "tokens/primitive.tokens.json",
    ROOT / "tokens/tokens_test.go",
)
kept = primitives.read_text(), table.read_text()
try:
    data = json.loads(kept[0])
    red = json.loads((ROOT / "tokens" / FAMILIES).read_text())["primitive"][
        "chromatic"
    ]["27"]["59"]
    data["primitive"]["accent"] = {
        "59": {"$type": "color", **red, "$description": "A red."}
    }
    primitives.write_text(json.dumps(data, indent=2) + "\n")
    row = '\t\t"primitive.brand.accent":    {'
    if kept[1].count(row) != 1:
        raise SystemExit("the table of the signed values has another form")
    table.write_text(
        kept[1].replace(
            row,
            '\t\t"primitive.accent.59": {Lightness: 0.59, Chroma: 0.125, Hue: 27},\n'
            + row,
        )
    )
    print(
        f"a red with no role, in a group of another name [2 files]: {caught()}"
    )
finally:
    primitives.write_text(kept[0])
    table.write_text(kept[1])
