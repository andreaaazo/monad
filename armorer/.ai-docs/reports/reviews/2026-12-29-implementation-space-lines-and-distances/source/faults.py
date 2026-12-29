# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <a scratch folder> [a word of a name]...

Plants each fault alone in a copy of armorer, the signed row with the value where the name says
so, runs the tests of tokens/ that can see it, and prints the ones that fail. It wants the Go and
the browser of mise.toml in PATH, and the generated files in line.
"""

import json
import os
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
OURS = "io.github.andreaaazo.armorer"
SPACE, MARK = "tokens/space.tokens.json", "tokens/mark.tokens.json"
SHEET, SLIDE, COVER, NARROW = (
    f"tokens/medium/{m}.tokens.json"
    for m in ("sheet", "slide", "cover", "narrow")
)
DARK, TYPE = "tokens/theme/dark.tokens.json", "tokens/type.tokens.json"
README, LOG = "README.md", "CHANGELOG.md"
SIGNED, DATA, NAMES = (
    f"tokens/{t}_test.go" for t in ("space", "data", "tokens")
)
NODE = "and marks no choice"
CHOSEN = "the name of a part inside a part, and the name of what is chosen"


def number(file, path, value):
    return file, (*path.split("."), "$value", "value"), value


def unit(file, path, value):
    return file, (*path.split("."), "$value", "unit"), value


def row(path, old, new):
    return SIGNED, f'"{path}": "{old}"', f'"{path}": "{new}"'


FAULTS = {
    "none": [],
    "row: edge.pressed 4": [
        number(SPACE, "edge.pressed", 4),
        row("edge.pressed", "3px", "4px"),
    ],
    "row: edge.current 3": [
        number(SPACE, "edge.current", 3),
        row("edge.current", "4px", "3px"),
    ],
    "row: edge.attention 1": [
        number(SPACE, "edge.attention", 1),
        row("edge.attention", "2px", "1px"),
    ],
    "row: edge.rest 1.5": [
        number(SPACE, "edge.rest", 1.5),
        row("edge.rest", "1px", "1.5px"),
    ],
    "row: edge.pressed in rem": [
        unit(SPACE, "edge.pressed", "rem"),
        row("edge.pressed", "3px", "3rem"),
    ],
    "row: within-small 0.5": [
        number(SPACE, "space.within-small", 0.5),
        row("space.within-small", "0.4375rem", "0.5rem"),
    ],
    "row: within-small in px": [
        unit(SPACE, "space.within-small", "px"),
        row("space.within-small", "0.4375rem", "0.4375px"),
    ],
    "row: read-row 0.3": [
        number(SPACE, "space.read-row", 0.3),
        row("space.read-row", "0.25rem", "0.3rem"),
    ],
    "row: read-row in px": [
        unit(SPACE, "space.read-row", "px"),
        row("space.read-row", "0.25rem", "0.25px"),
    ],
    "row: read-row 3.572 on A4": [
        number(SHEET, "space.read-row", 3.572),
        row("space.read-row", "3.571px", "3.572px"),
    ],
    "row: target.least 2.5": [
        number(SPACE, "target.least", 2.5),
        row("target.least", "2.75rem", "2.5rem"),
    ],
    "row: mark.choice 1.25": [
        number(MARK, "mark.choice", 1.25),
        row("mark.choice", "1.5rem", "1.25rem"),
    ],
    "row: edge.gap 1": [
        number(SPACE, "edge.gap", 1),
        row("edge.gap", "2px", "1px"),
    ],
    "row: edge.current 5": [
        number(SPACE, "edge.current", 5),
        row("edge.current", "4px", "5px"),
    ],
    "mark.choice 1.25": [number(MARK, "mark.choice", 1.25)],
    "mark.choice not for A4": [
        (
            MARK,
            ("mark", "choice", "$extensions", OURS, "media"),
            ["wide", "narrow"],
        )
    ],
    "mark.choice for all": [(DATA, r"|mark\.choice)$", r"|mark\.choices)$")],
    "edge.disabled dotted": [(SPACE, ("edge", "disabled", "$value"), "dotted")],
    "within-small not on A4": [(SHEET, ("space", "within-small"), None)],
    "edge.active kept": [(SPACE, '"attention": {', '"active": {')],
    "words: read-row on a slide": [
        (SLIDE, ("space", "read-row", "$description"), "Above and under a row.")
    ],
    "words: strong on a cover": [
        (COVER, CHOSEN, "the name of a part inside a part")
    ],
    "words: name in a narrow window": [(NARROW, "once it is chosen", "always")],
    "words: a name that is not there": [
        (SPACE, "takes target.least.", "takes target.most.")
    ],
    "words: destructive in dark": [
        (DARK, "of edge.pressed while", "of edge.press while")
    ],
    "words: the node in dark": [(DARK, NODE, "and marks a choice")],
    "words: a pressed row in dark": [
        (DARK, "A row keeps its ground,", "A row changes ground,")
    ],
    "grammar: edge.off": [
        (NAMES, "gap|pressed|rest)", "gap|off|pressed|rest)")
    ],
    "readme: no quarter": [
        (README, "| `--space-within-small`, `--space", "| `--space")
    ],
    "readme: a third for a quarter": [
        (README, "things: a quarter of", "things: a third of")
    ],
    "readme: the words in another order": [
        (
            README,
            "two to another group, four to",
            "four to another group, two to",
        )
    ],
    "readme: no current": [
        (
            README,
            "`--edge-pressed`, `--edge-current` | The",
            "`--edge-pressed` | The",
        ),
        (
            README,
            "The lines of `--edge-pressed` and\n  `--edge-current` are",
            "These are",
        ),
    ],
    "readme: a choice on a canvas": [
        (
            README,
            "there are\n  `mark.node`",
            "there are\n  `mark.choice`, `mark.node`",
        )
    ],
    "readme: no media of a choice": [
        (README, "`page.*` and `mark.choice` are", "`page.*` is")
    ],
    "readme: media of the node": [
        (
            README,
            "and `mark.choice` are for",
            "`mark.choice` and `mark.node` are for",
        )
    ],
    "readme: media of a margin": [
        (
            README,
            "`page.*` and `mark.choice` are",
            "`page.*`, `layout.margin` and `mark.choice` are",
        )
    ],
    "readme: media of a group": [
        (
            README,
            "`page.*` and `mark.choice` are",
            "`page.*`, `layout.*` and `mark.choice` are",
        )
    ],
    "readme: no media of the step": [
        (
            README,
            "  `data.step.thickness`, `data.plot.height`",
            "  `data.plot.height`",
        )
    ],
    "readme: the gap by hand": [
        (README, "offset: var(--edge-gap)", "offset: 2px")
    ],
    "readme: the dashes by hand": [
        (README, "var(--edge-disabled) var", "dashed var")
    ],
    "readme: thin": [
        (README, "border: var(--edge-rest) solid", "border: thin solid")
    ],
    "readme: 0.0625rem": [
        (README, "border: var(--edge-rest) solid", "border: 0.0625rem solid")
    ],
    "readme: a width more": [
        (README, ".button:active {", ".button:active {\n  border-width: 3px;")
    ],
    "readme: the gap for the ring": [
        (README, "outline: var(--edge-attention)", "outline: var(--edge-gap)")
    ],
    "readme: the ring for the gap": [
        (README, "offset: var(--edge-gap)", "offset: var(--edge-attention)")
    ],
    "changelog: no media of a choice": [
        (LOG, "`page.widest`, `mark.choice`;", "`page.widest`;")
    ],
    "changelog: media of a canvas": [
        (
            LOG,
            "`page.widest`, `mark.choice`;",
            "`page.widest`, `mark.choice`, `layout.thing`;",
        )
    ],
    "changelog: media of a line": [
        (
            LOG,
            "`page.widest`, `mark.choice`;",
            "`page.widest`, `mark.choice`, `motion.line.rest.1`;",
        )
    ],
    "changelog: an old name": [
        (LOG, "`edge.rest`, `edge.attention`", "`edge.rest`, `edge.active`")
    ],
    "changelog: nothing removed": [
        (LOG, "- `edge.active` and `edge.off`: ", "- Two names: ")
    ],
    "browser: a ring of 3": [
        (
            README,
            "outline: var(--edge-attention)",
            "outline: var(--edge-pressed)",
        )
    ],
    "browser: a border of 2": [
        (
            README,
            "border: var(--edge-rest) solid",
            "border: var(--edge-attention) solid",
        )
    ],
    "browser: a gap of 1": [
        (README, "offset: var(--edge-gap)", "offset: var(--edge-rest)")
    ],
    "browser: disabled solid": [
        (README, "var(--edge-disabled) var", "solid var")
    ],
    "browser: an old name": [
        (README, "var(--edge-disabled) var", "var(--edge-off) var")
    ],
}
TESTS = (
    "SignedOnes|RoleNames|Changelog|SheetHolds|AreCountedInLines$|ARow|ALine|LengthsMean|Readme|"
    "TestThe|Descriptions|RolesMean|StylesMean"
)


def change(copy, file, old, new):
    path = copy / file
    kept = path.read_text()
    if isinstance(old, str):
        assert kept.count(old) >= 1, (file, old)
        path.write_text(kept.replace(old, new, 1))
        return
    tree = json.loads(kept)
    part = tree
    for key in old[:-1]:
        part = part[key]
    if new is None:
        del part[old[-1]]
    else:
        assert part[old[-1]] != new, (file, old)
        part[old[-1]] = new
    path.write_text(json.dumps(tree, ensure_ascii=False, indent=2) + "\n")


def judge(name, changes):
    root = SCRATCH / re.sub(r"[^a-z0-9.]+", "-", name)
    root.mkdir(parents=True)
    for beside in SOURCE.parent.iterdir():
        if beside.name not in (SOURCE.name, ".git"):
            (root / beside.name).symlink_to(beside)
    copy = root / SOURCE.name
    shutil.copytree(SOURCE, copy, ignore=shutil.ignore_patterns(".*"))
    for one in changes:
        change(copy, *one)
    tests = "Browser" if name.startswith("browser") else TESTS
    shown = subprocess.run(
        [
            "go",
            "test",
            "-count=1",
            "-timeout=100s",
            f"-run={tests}",
            "./tokens/",
        ],
        cwd=copy,
        capture_output=True,
        text=True,
        env=dict(os.environ, GOFLAGS="-buildvcs=false"),
        check=False,
    )
    failed = sorted(
        set(re.findall(r"^--- FAIL: (\S+)", shown.stdout, re.MULTILINE))
    )
    said = ", ".join(failed) or (
        "survives" if shown.returncode == 0 else shown.stdout[-300:]
    )
    shutil.rmtree(root)
    return f"{name}: {said}"


for name, changes in FAULTS.items():
    if len(sys.argv) == 3 or any(word in name for word in sys.argv[3:]):
        print(judge(name, changes), flush=True)
