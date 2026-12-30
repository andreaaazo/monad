# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: veil.py <the folder armorer> <a scratch folder>

Lays the veil of piece 5 on a copy of armorer, in light, in dark and in Brand, and prints which of
the six tests that ask whether a value is a color are red: with the tests as they are today, then
with those of the patch beside this file. Then it takes the veil away, and lays one that breaks
the rule of each test. It wants the Go of mise.toml in PATH: mise exec -- python3 veil.py ...
"""

import json
import pathlib
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ARMORER, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
PATCH = pathlib.Path(__file__).resolve().parent / "alpha.patch"
SIX = [
    "TestEveryRoleHasPair",
    "TestOnlyTheColorsOfTheBrandAreWrittenByHand",
    "TestTokensAreDescribedAndInsideSRGB",
    "TestEachScreenKeepsTheColorsOfAWideWindow",
    "TestSignalVioletIsTheOnlyStrongColor",
    "TestNoRoleTakesAHueOfTheArtwork",
]
FOLLOW = ["contrast_test.go", "tokens_test.go", "chromatic_test.go"]
LIGHT = "theme/light.tokens.json"
PAGE = [0.96, 0.0053, 313.27]
SIGNED = {
    LIGHT: (PAGE, 0.75),
    "theme/dark.tokens.json": ([0.19, 0.0118, 277.88], 0.55),
    "context/brand.tokens.json": ([0.1015, 0.0087, 273.81], 0.55),
}
VEILS = {
    "no veil": {},
    "the veil of piece 5": SIGNED,
    "one outside sRGB": SIGNED | {LIGHT: ([0.96, 0.3, 313.27], 0.75)},
    "one of its own on a slide": SIGNED
    | {"medium/slide.tokens.json": (PAGE, 0.5)},
    "one as strong as Signal Violet": SIGNED | {LIGHT: ([0.6, 0.2, 150], 0.75)},
    "one of a hue of the artwork": SIGNED | {LIGHT: ([0.7, 0.12, 58.81], 0.75)},
    "no veil again": {},
}


def copy(folder, tests_of_today):
    shutil.rmtree(folder, ignore_errors=True)
    shutil.copytree(ARMORER, folder, ignore=shutil.ignore_patterns(".ai-docs"))
    with PATCH.open() as patch:
        subprocess.run(
            ["patch", "-p1", "-s"], cwd=folder, stdin=patch, check=True
        )
    for name in FOLLOW if tests_of_today else []:
        shutil.copy(ARMORER / "tokens" / name, folder / "tokens" / name)


def lay(folder, veil):
    for name, (components, alpha) in veil.items():
        path = folder / "tokens" / name
        tokens = json.loads(path.read_text())
        color = tokens.setdefault("color", {"$type": "color"})
        color.setdefault("surface", {})["veil"] = {
            "$description": "Over the page behind a dialog.",
            "$value": {
                "alpha": alpha,
                "colorSpace": "oklch",
                "components": components,
            },
        }
        path.write_text(json.dumps(tokens, indent=2) + "\n")


def red(folder):
    names = "^(" + "|".join(SIX) + ")$"
    said = subprocess.run(
        "go test -count=1 -timeout 60s -v ./tokens -run".split() + [names],
        cwd=folder,
        capture_output=True,
        text=True,
    ).stdout
    ends = {
        name: end
        for end, name in re.findall(r"^--- (PASS|FAIL): (\S+)", said, re.M)
    }
    if len(ends) != len(SIX):
        sys.exit(said[-2000:])
    return ", ".join(name for name in SIX if ends[name] == "FAIL") or "none"


def lane(tests):
    folder = SCRATCH / tests.replace(" ", "-")
    rows = []
    for what, veil in VEILS.items():
        copy(folder, tests == "of today")
        lay(folder, veil)
        rows.append(f"tests {tests:12} | {what:30} | {red(folder)}")
    return rows


with ThreadPoolExecutor(2) as lanes:
    for rows in lanes.map(lane, ("of today", "of the patch")):
        print("\n".join(rows))
