# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a copy of the draft, and say which tests fail.

python3 faults.py FOLDER, where FOLDER is the armorer folder with motion-tokens.diff applied, and
`go` and the browser of the tests are those that mise.toml pins. Three faults run at once.
"""

import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

SOURCE = pathlib.Path(sys.argv[1])
PARTS = (
    "cmd",
    "internal",
    "scripts",
    "tokens",
    "go.mod",
    "go.sum",
    "CHANGELOG.md",
    "README.md",
)


def run(change):
    with tempfile.TemporaryDirectory() as folder:
        root = pathlib.Path(folder)
        for part in PARTS:
            if (SOURCE / part).is_dir():
                shutil.copytree(SOURCE / part, root / part)
            else:
                shutil.copy(SOURCE / part, root / part)
        change(root)
        done = subprocess.run(
            ["go", "test", "-trimpath", "./cmd/generate", "./tokens"],
            cwd=root,
            capture_output=True,
            text=True,
            env=os.environ | {"GOMAXPROCS": "4"},
        )
    said = done.stdout + done.stderr
    names = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
    if "build failed" in said or (done.returncode and not names):
        return "DOES NOT RUN: " + said[:400]
    if "panic:" in said:
        names.append("and a panic that hides the rest")
    return ", ".join(names) if len(names) < 9 else f"{len(names)} tests"


def J(name, change):
    def do(root):
        p = root / name
        d = json.loads(p.read_text())
        change(d)
        p.write_text(json.dumps(d, indent=2, ensure_ascii=False) + "\n")

    return do


def S(*pairs):
    def do(root):
        for name, a, b in pairs:
            p = root / name
            s = p.read_text()
            assert a in s, (name, a)
            p.write_text(s.replace(a, b, 1))

    return do


def both(*fs):
    def do(root):
        for f in fs:
            f(root)

    return do


C, ST, MO, RE, PR = (
    "tokens/motion/constant.tokens.json",
    "tokens/motion/still.tokens.json",
    "tokens/motion/moving.tokens.json",
    "tokens/armorer.resolver.json",
    "tokens/primitive.tokens.json",
)
MT = "tokens/motion_test.go"
TT = "tokens/tokens_test.go"
VT = "tokens/views_test.go"
G = "cmd/generate/main.go"


def put(path, value):
    def ch(d):
        o = d["motion"] if "motion" in d else d
        *head, last = path
        for k in head:
            o = o[k]
        if value is None:
            del o[last]
        else:
            o[last] = value

    return ch


ms = lambda v: {"unit": "ms", "value": v}
px = lambda v: {"unit": "px", "value": v}
F = {}
# a value alone
for name, f in (
    (C, "fade"),
    (ST, "arrive"),
    (ST, "leave"),
    (MO, "arrive"),
    (MO, "leave"),
):
    F[f"value alone: {name[14:20]} {f} duration"] = J(
        name, put([f, "$value", "duration"], ms(99))
    )
    F[f"value alone: {name[14:20]} {f} delay"] = J(
        name, put([f, "$value", "delay"], ms(1))
    )
for name, path in (
    (C, ["line", "rest", "1"]),
    (C, ["line", "rest", "2"]),
    (C, ["line", "rest", "3"]),
    (C, ["line", "width"]),
    (C, ["line", "clearance"]),
    (MO, ["line", "start", "1"]),
    (MO, ["line", "start", "2"]),
    (MO, ["line", "start", "3"]),
):
    F[f"value alone: {'.'.join(path)}"] = J(name, put(path + ["$value"], px(5)))
F["value alone: the curve"] = J(
    PR,
    lambda d: d["primitive"]["curve"]["arrive"].update(
        {"$value": [0.2, 0.7, 0.3, 1]}
    ),
)


# value and row together
def row(a, b):
    return S((MT, a, b))


F["with its row: arrive under 0"] = both(
    J(MO, put(["arrive", "$value", "duration"], ms(-1))),
    row("moving: lasting(240)", "moving: lasting(-1)"),
    J(MO, put(["leave", "$value", "duration"], ms(-1))),
    row("moving: lasting(160)", "moving: lasting(-1)"),
)
F["with its row: fade under 0"] = both(
    J(C, put(["fade", "$value", "duration"], ms(-1))),
    row(
        "still: lasting(100), moving: lasting(100)",
        "still: lasting(-1), moving: lasting(-1)",
    ),
)
F["with its row: arrive of 301"] = both(
    J(MO, put(["arrive", "$value", "duration"], ms(301))),
    row("lasting(240)", "lasting(301)"),
)
F["with its row: arrive of 300, allowed"] = both(
    J(MO, put(["arrive", "$value", "duration"], ms(300))),
    row("lasting(240)", "lasting(300)"),
)
F["with its row: fade of 201"] = both(
    J(C, put(["fade", "$value", "duration"], ms(201))),
    row(
        "still: lasting(100), moving: lasting(100)",
        "still: lasting(201), moving: lasting(201)",
    ),
)
F["with its row: leave slower by 1"] = both(
    J(MO, put(["leave", "$value", "duration"], ms(241))),
    row("lasting(160)", "lasting(241)"),
)
F["with its row: every wait of 1 ms"] = both(
    J(C, put(["fade", "$value", "delay"], ms(1))),
    J(ST, put(["arrive", "$value", "delay"], ms(1))),
    J(ST, put(["leave", "$value", "delay"], ms(1))),
    J(MO, put(["arrive", "$value", "delay"], ms(1))),
    J(MO, put(["leave", "$value", "delay"], ms(1))),
    row(
        "Duration:       milliseconds,",
        "Duration:       milliseconds, Delay: 1,",
    ),
)
F["with its row: nearest line rests at 2"] = both(
    J(C, put(["line", "rest", "1", "$value"], px(2))),
    row(
        '"motion.line.rest.1":    {still: pixels(1), moving: pixels(1)}',
        '"motion.line.rest.1":    {still: pixels(2), moving: pixels(2)}',
    ),
    row(
        "{still: pixels(1), moving: pixels(8)}",
        "{still: pixels(2), moving: pixels(8)}",
    ),
)
F["with its row: middle line rests at 6"] = both(
    J(C, put(["line", "rest", "2", "$value"], px(6))),
    row(
        '{still: pixels(4), moving: pixels(4)},\n\t\t"motion.line.rest.3"',
        '{still: pixels(6), moving: pixels(6)},\n\t\t"motion.line.rest.3"',
    ),
    row(
        "{still: pixels(4), moving: pixels(17)}",
        "{still: pixels(6), moving: pixels(17)}",
    ),
)
F["with its row: nearest line starts at 0.5"] = both(
    J(MO, put(["line", "start", "1", "$value"], px(0.5))),
    row("moving: pixels(8)", "moving: pixels(0.5)"),
)
F["with its row: middle line starts at 18"] = both(
    J(MO, put(["line", "start", "2", "$value"], px(18))),
    row("moving: pixels(17)", "moving: pixels(18)"),
)
F["with its row: width 0 and rest 0"] = both(
    J(C, put(["line", "width", "$value"], px(0))),
    J(C, put(["line", "rest", "1", "$value"], px(0))),
    row(
        '"motion.line.rest.1":    {still: pixels(1), moving: pixels(1)}',
        '"motion.line.rest.1":    {still: pixels(0), moving: pixels(0)}',
    ),
    row(
        "{still: pixels(1), moving: pixels(8)}",
        "{still: pixels(0), moving: pixels(8)}",
    ),
    row(
        '"motion.line.width":     {still: pixels(1), moving: pixels(1)}',
        '"motion.line.width":     {still: pixels(0), moving: pixels(0)}',
    ),
)
F["with its row: clearance of 2"] = both(
    J(C, put(["line", "clearance", "$value"], px(2))),
    row(
        '"motion.line.clearance": {still: pixels(4), moving: pixels(4)}',
        '"motion.line.clearance": {still: pixels(2), moving: pixels(2)}',
    ),
)
# the files
F["a still start as a number"] = J(
    ST, put(["line", "start", "1", "$value"], px(1))
)
F["a curve written by hand"] = J(
    MO, put(["arrive", "$value", "timingFunction"], [0.2, 0.7, 0.2, 1])
)
F["a token left out of moving"] = J(MO, put(["leave"], None))
F["a token left out of still"] = J(ST, put(["leave"], None))
F["a start left out of still"] = J(ST, put(["line", "start", "2"], None))
F["a token more in moving"] = J(
    MO,
    put(
        ["blink"],
        {
            "$description": "x",
            "$type": "transition",
            "$value": {
                "delay": ms(0),
                "duration": ms(10),
                "timingFunction": "{primitive.curve.arrive}",
            },
        },
    ),
)
F["no description"] = J(C, put(["fade", "$description"], None))
F["no type on the still starts"] = J(ST, put(["line", "$type"], None))
F["no type on arrive"] = J(MO, put(["arrive", "$type"], None))
F["no type on the curves"] = J(
    PR, lambda d: d["primitive"]["curve"].pop("$type")
)
F["a role in a file of motion"] = J(
    ST,
    lambda d: d.update(
        {
            "color": {
                "$type": "color",
                "state": {
                    "error": {
                        "$description": "x",
                        "$value": "{primitive.neutral.20}",
                    }
                },
            }
        }
    ),
)
F["a motion in a file of a theme"] = J(
    "tokens/theme/dark.tokens.json",
    lambda d: d.update(
        {
            "motion": {
                "fade": {
                    "$description": "x",
                    "$type": "transition",
                    "$value": {
                        "delay": ms(0),
                        "duration": ms(100),
                        "timingFunction": "{primitive.curve.arrive}",
                    },
                }
            }
        }
    ),
)
F["a description that names no token"] = J(
    C, put(["fade", "$description"], "As motion.fades.")
)
F["a unit s"] = J(
    MO, put(["arrive", "$value", "duration"], {"unit": "s", "value": 0.24})
)
# the document
ctx = lambda d: d["modifiers"]["context"]["contexts"]
F["evidence names no motion"] = J(RE, lambda d: ctx(d).update(evidence=[]))
F["product names no motion"] = J(RE, lambda d: ctx(d).update(product=[]))
F["brand names no motion"] = J(RE, lambda d: ctx(d)["brand"].pop())
F["brand takes the still dose"] = J(
    RE,
    lambda d: ctx(d)["brand"][-1].update({"$ref": "motion/still.tokens.json"}),
)
F["reduced is empty"] = J(
    RE, lambda d: d["modifiers"]["motion"]["contexts"].update(reduced=[])
)
F["reduced moves"] = J(
    RE,
    lambda d: d["modifiers"]["motion"]["contexts"].update(
        reduced=[{"$ref": "motion/moving.tokens.json"}]
    ),
)
F["reduced by default"] = J(
    RE, lambda d: d["modifiers"]["motion"].update(default="reduced")
)


def order(*names):
    def ch(d):
        d["resolutionOrder"] = [{"$ref": n} for n in names]

    return ch


P, K, TH, CX, ME, MN = (
    "#/sets/primitive",
    "#/sets/constant",
    "#/modifiers/theme",
    "#/modifiers/context",
    "#/modifiers/medium",
    "#/modifiers/motion",
)
F["motion before medium"] = J(RE, order(P, K, TH, CX, MN, ME))
F["motion before context"] = J(RE, order(P, K, TH, MN, CX, ME))
F["no choice motion"] = J(
    RE, lambda d: (d["modifiers"].pop("motion"), d["resolutionOrder"].pop())
)
F["a third value, none"] = J(
    RE, lambda d: d["modifiers"]["motion"]["contexts"].update(none=[])
)
F["the set not described"] = J(
    RE, lambda d: d["sets"]["constant"].pop("description")
)
# the generator
F["the sheet keeps the motions"] = S(
    (
        G,
        "sheetName: {primitivePrefix, motionPrefix}",
        "sheetName: {primitivePrefix}",
    )
)
F["the views keep the motions"] = S(
    (
        G,
        "viewsName: {primitivePrefix, motionPrefix}",
        "viewsName: {primitivePrefix}",
    )
)
F["a color of less motion, in the real files"] = both(
    F["a role in a file of motion"]
)
# the tests
F["the tests read no reduced view"] = S(
    (TT, '[]string{"full", "reduced"} {', '[]string{"full"} {')
)
F["the changelog loses a name"] = S(
    ("CHANGELOG.md", "`motion.line.clearance`", "the clearance")
)
F["the changelog loses a value"] = S(
    ("CHANGELOG.md", "or `reduced` for", "or reduced for")
)
F["the changelog names one that is not"] = S(
    ("CHANGELOG.md", "`motion.fade`;", "`motion.fade`, `motion.blink`;")
)
F["contrast takes the choice motion"] = J(
    "tokens/contrast.schema.json",
    lambda d: d["properties"]["rules"]["items"]["properties"]["when"]["items"][
        "properties"
    ].update(motion={"description": "x", "enum": ["full", "reduced"]}),
)


def newchoice(d):
    d["modifiers"]["density"] = {
        "default": "calm",
        "description": "x",
        "contexts": {"calm": [], "dense": []},
    }
    d["resolutionOrder"].insert(5, {"$ref": "#/modifiers/density"})


F["motion before medium"] = J(RE, order(P, K, TH, CX, MN, ME))
F["a new choice, density"] = J(RE, newchoice)
F["the trial medium does not move"] = S(
    (
        MT,
        'readFile(t, "motion/moving.tokens.json")["motion"]',
        'readFile(t, "motion/still.tokens.json")["motion"]',
    )
)
GUARD = {
    "the tokens are not compared": (
        " &&\n\t\t\t\treflect.DeepEqual(other.Tokens, permutation.Tokens)",
        " && reflect.DeepEqual(1, 1)",
    ),
    "the number of tokens alone": (
        "reflect.DeepEqual(other.Tokens, permutation.Tokens)",
        "reflect.DeepEqual(len(other.Tokens), len(permutation.Tokens))",
    ),
    "the inputs are not compared": (
        "maps.Equal(other.Input, input) &&",
        "len(input) > 0 &&",
    ),
    "every view is kept": (
        "if permutation.Input[name] == usual {",
        "if usual != name {",
    ),
    "the reduced views are kept": (
        "if permutation.Input[name] == usual {",
        'if (permutation.Input[name] == usual) == (usual == "") {',
    ),
    "the choice stays in input": ("\tdelete(input, name)\n", "\t_ = name\n"),
    "a prefix without its dot": (
        'motionPrefix       = "motion."',
        'motionPrefix       = "motion"',
    ),
    "the message names no view": (
        "name, errChoice, permutation.Input)",
        "name, errChoice, kept)",
    ),
}
for n, (a, b) in GUARD.items():
    F[f"the guard: {n}"] = S((G, a, b))
CALL = "\tpermutations, err = leaveOutChoice(document, permutations, motionName)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n"


def uncalled(views):
    def do(root):
        p = root / G
        s = p.read_text()
        assert s.count(CALL) == 2
        i = s.rindex(CALL) if views else s.index(CALL)
        s = s[:i] + s[i + len(CALL) :]
        if views:
            a = "permutations, err := resolveRoles(dir, viewsName)"
            s = s.replace("document, " + a, "_, " + a)
        p.write_text(s)

    return do


F["the sheet keeps the choice"] = uncalled(False)
F["the views keep the choice"] = uncalled(True)


def main():
    faults = {"no fault": lambda root: None} | F
    with ThreadPoolExecutor(3) as pool:
        for name, failed in zip(faults, pool.map(run, faults.values())):
            print(f"{name}: {failed or 'NO TEST FAILS'}", flush=True)


main()
