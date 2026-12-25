# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each value, condition, message and list that the ten families add, and name the tests that fail.

faults.py COPY BASE [PART PARTS [WORD]]

COPY is a scratch clone with the change committed, and BASE the commit before it. The faults of the code
come from its added lines, and BY_HAND has those that no pattern makes. `rule` changes each value of the
families and derives their file again, so that only the signed data can tell; `schema` changes and deletes
each keyword, and takes each end of a pattern away. With a WORD, only the faults whose name starts with it.
GO_BIN is the folder of the pinned go. Each run has 4 GB of memory and two minutes at the
most. The browser is left out: no fault here changes the style sheet.
"""

import copy
import json
import os
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve() / "armorer"
BASE = sys.argv[2]
PART, PARTS = (int(word) for word in (sys.argv[3:5] or ("0", "1")))
WORD = "".join(sys.argv[5:6])
MAIN, OPEN = "cmd/generate/main.go", "internal/dtcg/open.go"
CODE = [MAIN, OPEN, "internal/dtcg/dtcg.go"]
RULE, SCHEMA = (
    "tokens/rules/chromatic.json",
    "tokens/rules/chromatic.schema.json",
)
MADE = "tokens/generated/chromatic.tokens.json"
LIGHT, DARK = "tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json"
RESOLVER, SCRIPT = "tokens/armorer.resolver.json", "scripts/generate"
SIGNED, HEX = "tokens/chromatic_test.go", "tokens/views_test.go"
PRIMITIVE = "tokens/primitive.tokens.json"
GREY = """    "stray": {"$type": "color", "$description": "A grey.", "50": {
      "$description": "A grey.",
      "$value": {"colorSpace": "oklch", "components": [0.5, 0.01, 290]}
    }},
    "curve": {"""


def step(file, was, now):
    return file, f"primitive.chromatic.{was}", f"primitive.chromatic.{now}"


BY_HAND = [
    (
        "the neutrals read the families",
        [(MAIN, "neutralName, chromaticName)", "neutralName)")],
    ),
    (
        "the families read themselves",
        [(MAIN, "documentName, neutralName, chrom", "documentName, chrom")],
    ),
    (
        "each file leaves out itself alone",
        [
            (
                MAIN,
                "documentName, neutralName, chromaticName)",
                "documentName, name)",
            )
        ],
    ),
    (
        "nothing is left out",
        [(MAIN, "documentName, neutralName, chromaticName)", "documentName)")],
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
        "the neutrals take the words of the families",
        [
            (
                MAIN,
                "neutralRule, neutralDescription",
                "neutralRule, chromaticDescription",
            )
        ],
    ),
    (
        "the families are made from the rule of the neutrals",
        [
            (
                MAIN,
                "chromaticRule, chromaticDescription",
                "neutralRule, chromaticDescription",
            )
        ],
    ),
    (
        "the families are derived as neutrals",
        [
            (
                MAIN,
                "chromaticDescription, chromatics",
                "chromaticDescription, neutrals",
            )
        ],
    ),
    (
        "the file is not named by its writer",
        [(MAIN, "dtcg.Write(name, ", "dtcg.Write(neutralName, ")],
    ),
    (
        "the cause of a failure is lost",
        [
            (
                MAIN,
                'the steps of %s: %w", rule, err',
                'the steps of %s: %s", rule, err',
            )
        ],
    ),
    (
        "the usage forgets the families",
        [
            (
                MAIN,
                'chromaticName + ", " + sheetName',
                'sheetName + ", " + sheetName',
            )
        ],
    ),
    (
        "only the first file is left out",
        [
            (
                OPEN,
                "return slices.Contains(except, name)",
                "return name == except[0]",
            )
        ],
    ),
    (
        "only the last file is left out",
        [
            (
                OPEN,
                "return slices.Contains(except, name)",
                "return name == except[len(except)-1]",
            )
        ],
    ),
    (
        "only the first name is looked for",
        [(OPEN, "range except {", "range except[:1] {")],
    ),
    (
        "only the last name is looked for",
        [(OPEN, "range except {", "range except[len(except)-1:] {")],
    ),
    (
        "the refusal names the document as the file",
        [(OPEN, "Detail: left}", "Detail: document}")],
    ),
    (
        "the refusal names no file",
        [(OPEN, "File: document, Detail: left", 'File: "", Detail: left')],
    ),
    (
        "the script makes the families after the sheet",
        [
            (
                SCRIPT,
                "  generated/chromatic.tokens.json\n  generated/armorer.css\n",
                "  generated/armorer.css\n  generated/chromatic.tokens.json\n",
            )
        ],
    ),
    (
        "the script forgets the families",
        [(SCRIPT, "  generated/chromatic.tokens.json\n", "")],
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
        "a role takes a step that no role has",
        [step(LIGHT, "150.45", "150.38")],
    ),
    (
        "two roles swap their steps",
        [
            step(LIGHT, "80.45", "150.0"),
            step(LIGHT, "150.45", "80.45"),
            step(LIGHT, "150.0", "150.45"),
        ],
    ),
    ("a role takes a violet", [step(LIGHT, "27.47", "299.45")]),
    (
        "nine roles take the palest violet",
        [(DARK, "{primitive.neutral.95}", "{primitive.chromatic.299.94}")],
    ),
    (
        "nine roles take the palest copper",
        [(DARK, "{primitive.neutral.95}", "{primitive.chromatic.59.94}")],
    ),
    (
        "a role names no family",
        [step(LIGHT, "27.47", "99.45")],
    ),
    ("a grey by hand", [(PRIMITIVE, '    "curve": {', GREY)]),
    (
        "slate leaves the hue of Flux Blue with its row",
        [(RULE, "273.81", "273.9"), (SIGNED, "273.81", "273.9")],
    ),
    (
        "copper leaves the hue of the ember with its row",
        [(RULE, "58.81", "58.9"), (SIGNED, "hue: 58.81,", "hue: 58.9,")],
    ),
    (
        "violet as strong as the signal, with its row",
        [
            (RULE, "0.13,", "0.18,"),
            (
                SIGNED,
                "0.105, 0.125, 0.125, 0.105, 0.09, 0.075, 0.055",
                "0.12, 0.16, 0.16, 0.12, 0.09, 0.075, 0.055",
            ),
        ],
    ),
    (
        "moved: copper takes another name, with its row",
        [
            (RULE, "58.81", "61.2"),
            (SIGNED, '"59": {hue: 58.81, chromas', '"61": {hue: 61.2, chromas'),
        ],
    ),
    (
        "moved: slate takes another name, with its row",
        [
            (RULE, "273.81", "276.2"),
            (
                SIGNED,
                '"274": {hue: 273.81, chromas',
                '"276": {hue: 276.2, chromas',
            ),
        ],
    ),
    (
        "moved: violet takes another name, with its row, and nine roles take its palest step",
        [
            (RULE, "298.81", "301.2"),
            (
                SIGNED,
                '"299": {hue: 298.81, chromas',
                '"301": {hue: 301.2, chromas',
            ),
            (DARK, "{primitive.neutral.95}", "{primitive.chromatic.301.94}"),
        ],
    ),
    ("a file edited by hand", [(MADE, "0.045", "0.05")]),
    (
        "the words of Delete differ in dark",
        [(DARK, "two while pressed", "three while pressed")],
    ),
    (
        "the words of Delete are the old ones",
        [(LIGHT, ", where it is the same at rest", ", as it is at rest")],
    ),
    ("a limit at 76% of the violet", [(SIGNED, "0.75*signal", "0.76*signal")]),
    ("a limit at 74% of the violet", [(SIGNED, "0.75*signal", "0.74*signal")]),
    ("near is 14 degrees", [(SIGNED, "near   = 15", "near   = 14")]),
    ("near is 16 degrees", [(SIGNED, "near   = 15", "near   = 16")]),
    ("a grey ends at 0.031", [(SIGNED, "tinted = 0.03", "tinted = 0.031")]),
    ("a grey ends at 0.029", [(SIGNED, "tinted = 0.03", "tinted = 0.029")]),
    (
        "a step of the artwork passes by its name",
        [
            (
                SIGNED,
                "if isStep || color.Chroma",
                "if isStep && false || color.Chroma",
            )
        ],
    ),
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
        "a HEX of a brand color is lost",
        [(HEX, '		{"primitive.brand.accent", "#BF8557"},\n', "")],
    ),
    (
        "a HEX is wrong",
        [(HEX, '"primitive.neutral.24", "#1E', '"primitive.neutral.24", "#1F')],
    ),
]
CAGE = [
    *("systemd-run", "--user", "--scope", "-q"),
    *("-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "timeout", "120", "nice"),
]
ENV = {
    **os.environ,
    "PATH": f"{os.environ['GO_BIN']}:{os.environ['PATH']}",
    **{"GOFLAGS": "", "GOENV": "off", "GOWORK": "off", "GOMAXPROCS": "2"},
    "GOTOOLCHAIN": "local",
}
BUILT = ROOT.parent.parent / f"built-{ROOT.parent.name}"
COLORS = (
    "TestTokensAreTheSignedOnes|OfTheFamilies|OfABrandColor|Artwork|StrongColor|SignedHex"
    "|NamesSay|InsideSRGB|WrittenByHand|LimitsOfTheColors|ThemesDescribe|SameWords"
)
PACKAGES = {"tokens": "tokens", "generate": "cmd/generate"}


def run(words, folder=ROOT):
    return subprocess.run(
        [*CAGE, *words], cwd=folder, capture_output=True, text=True, env=ENV
    )


def names(done):
    said = done.stdout + done.stderr
    found = sorted(set(re.findall(r"^--- FAIL: (\S+)", said, re.M)))
    for word, sign in (
        ("DOES NOT BUILD", "[build failed]"),
        ("PANIC", "panic:"),
    ):
        if sign in said:
            found.append(word)
    if done.returncode in (124, 137):
        found.append("STOPPED BY THE CAGE")
    if done.returncode and not found:
        found.append(said.strip().split("\n")[-1])
    return found


def compiled(only):
    """The tests of the untouched code, on the changed data: the ones named first, then all."""
    words = ["-test.timeout", "60s", "-test.skip", "Browser"]
    found = names(
        run([str(BUILT / "tokens"), *words, "-test.run", only], ROOT / "tokens")
    )
    for name, folder in () if found else PACKAGES.items():
        found += names(run([str(BUILT / name), *words], ROOT / folder))
    return " ".join(found) or "NOTHING FAILED"


def built():
    """The tests compiled again, for a change to the code or to a test, the quick ones first."""
    words = ["go", "test", "-timeout", "60s", "-p", "2", "-skip", "Browser"]
    found = names(run([*words, "./internal/dtcg", "./cmd/generate"]))
    found += names(run([*words, "-run", COLORS, "./tokens"]))
    if not found:
        found = names(run([*words, "./tokens"]))
    return " ".join(found) or "NOTHING FAILED"


def added():
    said = subprocess.run(
        ["git", "diff", "-U0", BASE, "HEAD", "--", *CODE],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    file, number = "", 0
    for line in said.splitlines():
        if line.startswith("+++ b/armorer/"):
            file = line.removeprefix("+++ b/armorer/")
        elif start := re.match(r"@@ -\S+ \+(\d+)", line):
            number = int(start[1]) - 1
        elif line.startswith("+"):
            yield file, number, line[1:]
            number += 1


def code():
    for file, number, line in added():
        if not line.strip() or line.lstrip().startswith("//"):
            continue
        changed = [
            line[: found.start(1)] + "other " + line[found.start(1) :]
            for found in re.finditer(r'"([^"]+)"', line)
        ]
        if condition := re.match(r"(\s*)if (.*) \{$", line):
            changed += [
                f"{condition[1]}if {word} ({condition[2]}) {{"
                for word in ("true ||", "false &&")
            ]
        for now in changed:
            text = (ROOT / file).read_text().split("\n")
            text[number] = now
            yield (
                f"{file} {number + 1}: {line.strip()} -> {now.strip()}",
                {file: "\n".join(text)},
            )


def by_hand():
    for name, edits in BY_HAND:
        files = {}
        for file, was, now in edits:
            text = files.get(file) or (ROOT / file).read_text()
            if was not in text:
                raise SystemExit(f"{name}: {file} does not hold {was}")
            files[file] = text.replace(was, now)
        yield name, files


def written(content):
    return json.dumps(content, indent=2) + "\n"


def rule():
    whole = json.loads((ROOT / RULE).read_text())
    for index, family in enumerate(whole["families"]):
        word = family["description"].split(",")[0].strip(".")
        for name, at, values in (
            ("hue", (), (-1, -0.01, 0.01, 1)),
            ("chroma", ("peak",), (-0.005, -0.001, 0.001, 0.005)),
            ("lightness", ("peak",), (-0.05, -0.01, 0.01, 0.05)),
        ):
            for value in values:
                edited = copy.deepcopy(whole)
                part = edited["families"][index]
                for member in at:
                    part = part[member]
                part[name] = round(part[name] + value, 6)
                yield f"{word}: {name} {part[name]}", edited
        edited = copy.deepcopy(whole)
        edited["families"][index]["description"] = "Mint."
        yield f"{word}: the word is Mint", edited
        edited = copy.deepcopy(whole)
        del edited["families"][index]
        yield f"{word}: gone", edited
    for index, value in enumerate(whole["steps"]):
        for now in (None, value - 1, value + 1):
            edited = copy.deepcopy(whole)
            edited["steps"][index : index + 1] = [] if now is None else [now]
            yield f"step {value}: {now or 'gone'}", edited
    for name, value in (("chroma", 0.001), ("chroma", 0.01), ("hue", 0.1)):
        edited = copy.deepcopy(whole)
        edited["round"][name] = value
        yield f"round of {name} {value}", edited
    edited = copy.deepcopy(whole)
    edited["families"].reverse()
    yield "the families in another order", edited
    edited = copy.deepcopy(whole)
    edited["steps"].reverse()
    yield "the steps in another order", edited


def schema():
    whole = json.loads((ROOT / SCHEMA).read_text())

    def walk(node, path):
        for key, value in list(node.items()):
            yield [*path, key], value
            if isinstance(value, dict):
                yield from walk(value, [*path, key])

    for path, value in walk(whole, []):
        if path[-1] in ("$schema", "properties"):
            continue
        changes = [None]
        if isinstance(value, (int, float)) and not isinstance(value, bool):
            by = (
                1
                if isinstance(value, int) and value > 1
                else 0.02 * value or 0.001
            )
            changes += [value - by, value + by]
        if path[-1] == "pattern":
            changes += [value.removeprefix("^"), value.removesuffix("$")]
        for change in changes:
            edited = copy.deepcopy(whole)
            node = edited
            for part in path[:-1]:
                node = node[part]
            if change is None:
                del node[path[-1]]
            else:
                node[path[-1]] = change
            yield (
                f"schema {'/'.join(path)}: {change if change is not None else 'gone'}",
                edited,
            )
        if path[-1] == "required":
            for name in value:
                edited = copy.deepcopy(whole)
                node = edited
                for part in path[:-1]:
                    node = node[part]
                node["required"] = [word for word in value if word != name]
                yield f"schema {'/'.join(path)}: without {name}", edited


def derived():
    done = run([str(BUILT / "command"), "tokens", MADE.removeprefix("tokens/")])
    if done.returncode:
        return f"THE COMMAND REFUSES {done.stderr.strip()}"
    if done.stdout == (ROOT / MADE).read_text():
        return "THE SAME FILE"
    (ROOT / MADE).write_text(done.stdout)
    return ""


def trials():
    for name, files in code():
        yield name, files, built
    for name, files in by_hand():
        again = RULE in files
        yield (
            name,
            files,
            (lambda: (derived() or "") + built()) if again else built,
        )
    for name, content in rule():
        yield (
            name,
            {RULE: written(content)},
            lambda: derived() or compiled(COLORS),
        )
    for name, content in schema():
        yield (
            name,
            {SCHEMA: written(content)},
            lambda: compiled("TestChromaticSchema"),
        )


BUILT.mkdir(exist_ok=True)
for name, folder in PACKAGES.items():
    run(
        ["go", "test", "-c", "-o", str(BUILT / name), f"./{folder}"]
    ).check_returncode()
run(
    ["go", "build", "-o", str(BUILT / "command"), "./cmd/generate"]
).check_returncode()
if PART == 0:
    print(f"nothing: {built()} / {compiled(COLORS)} / {derived()}", flush=True)
chosen = [trial for trial in trials() if trial[0].startswith(WORD)]
for name, files, tried in chosen[PART::PARTS]:
    kept = {file: (ROOT / file).read_text() for file in {*files, MADE}}
    try:
        for file, text in files.items():
            (ROOT / file).write_text(text)
        print(f"{name.replace(chr(10), ' ')}: {tried()}", flush=True)
    finally:
        for file, text in kept.items():
            (ROOT / file).write_text(text)
