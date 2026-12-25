# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed the faults of the review, one at a time, each in its own copy of a folder.

python3 seed.py FOLDER: FOLDER is armorer/ with motion-tokens.diff laid on it, or with
fixes.diff after it. Each line is a fault and the tests that fail.
"""

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

SOURCE = Path(sys.argv[1])
README, CHANGELOG = "README.md", "CHANGELOG.md"
RESOLVER, MAIN = "tokens/armorer.resolver.json", "cmd/generate/main.go"
STILL, MOVING = (
    "tokens/motion/still.tokens.json",
    "tokens/motion/moving.tokens.json",
)
CONSTANT, TEST = "tokens/motion/constant.tokens.json", "tokens/motion_test.go"
FIXED = "func isInTime(" in (SOURCE / TEST).read_text()
SAME = r"reflect\.DeepEqual\((\w+)\.Tokens, permutation\.Tokens\)"
Edit = Callable[[Path], None]


class NotSeededError(Exception):
    """The text a fault changes is not there."""


def swap(name: str, old: str, new: str) -> Edit:
    def edit(root: Path) -> None:
        text = (root / name).read_text()
        words = re.compile(
            r"\s+".join(re.escape(word) for word in old.split(" "))
        )
        if len(words.findall(text)) != 1:
            raise NotSeededError(old)
        (root / name).write_text(words.sub(lambda _: new, text))

    return edit


def regex(name: str, old: str, new: str) -> Edit:
    def edit(root: Path) -> None:
        text, count = re.subn(old, new, (root / name).read_text(), count=1)
        if not count:
            raise NotSeededError(old)
        (root / name).write_text(text)

    return edit


def limit(fixed: tuple[str, str], draft: tuple[str, str]) -> Edit:
    return regex(TEST, *(fixed if FIXED else draft))


def both(*edits: Edit) -> Edit:
    def edit(root: Path) -> None:
        for each in edits:
            each(root)

    return edit


def lasts(name: str, motion: str, old: int, new: int) -> Edit:
    """Change a time in its file and in its row of the signed table."""

    def edit(root: Path) -> None:
        tokens = json.loads((root / name).read_text())
        time = tokens["motion"][motion]["$value"]["duration"]
        if time["value"] != old:
            raise NotSeededError(motion)
        time["value"] = new
        (root / name).write_text(json.dumps(tokens, indent=2) + "\n")

        text = (root / TEST).read_text()
        start = text.index(
            f'"motion.{motion}"', text.index("func signedDoses()")
        )
        end = text.find('"motion.', start + 1)
        times = list(re.finditer(rf"\b{old}\b", text[start:end]))
        place = times[0 if name == STILL else -1]
        row = (
            text[start : start + place.start()]
            + str(new)
            + text[start + place.end() : end]
        )
        (root / TEST).write_text(text[:start] + row + text[end:])

    return edit


def wait(value: int) -> Edit:
    """Add a token of a time alone, with its row, its name and its line of the README."""

    def edit(root: Path) -> None:
        tokens = json.loads((root / CONSTANT).read_text())
        tokens["motion"]["wait"] = {
            "$type": "duration",
            "$description": "A wait.",
            "$value": {"value": value, "unit": "ms"},
        }
        (root / CONSTANT).write_text(json.dumps(tokens, indent=2) + "\n")
        swap(CHANGELOG, "`motion.fade`;", "`motion.fade`, `motion.wait`;")(root)
        swap(README, "`motion.fade`", "`motion.fade` and `motion.wait`")(root)
        if FIXED:
            told = "`motion.fade` how"
            swap(TEST, told, "`motion.fade` and `motion.wait` how")(root)
        regex(
            TEST,
            r"\treturn tokens\n",
            '\ttokens["motion.wait"] = dtcg.Token{Path: "motion.wait", '
            f"Value: dtcg.Duration({value})}}\n\n\treturn tokens\n",
        )(root)

    return edit


def guard(field: str) -> Edit:
    return regex(
        MAIN,
        SAME,
        r"slices.EqualFunc(\1.Tokens, permutation.Tokens, func(a, b dtcg.Token) bool { "
        f"a.{field}, b.{field} = ``, ``; return reflect.DeepEqual(a, b) }})",
    )


FAULTS: dict[str, Edit] = {
    "none": lambda _: None,
    "a time alone of -50 ms, with its row": wait(-50),
    "a time alone of 5000 ms, with its row": wait(5000),
    "a time alone of 200 ms, with its row (allowed)": wait(200),
    "still: arrive and leave of 200 ms, with their rows": both(
        lasts(STILL, "arrive", 0, 200), lasts(STILL, "leave", 0, 200)
    ),
    "moving: arrive and leave of 0 ms, with their rows": both(
        lasts(MOVING, "arrive", 240, 0), lasts(MOVING, "leave", 160, 0)
    ),
    "the test: the limit under zero cut": limit(
        (r" && motion\.Duration >= 0", ""), (r"motion\.Duration < 0 \|\| ", "")
    ),
    "the test: the limit at the top moved": limit(
        ("Duration <= most", "Duration <= 10*most"),
        ("Duration > most", "Duration > 10*most"),
    ),
    "the test: the limit of the wait cut": limit(
        (r"motion\.Delay == 0 && ", ""), (r"motion\.Delay != 0 \|\| ", "")
    ),
    "the test: a slower leave taken": limit(
        ("leave <= arrive", "leave <= 10*arrive"),
        (
            "leave.Duration > arrive.Duration",
            "leave.Duration > 10*arrive.Duration",
        ),
    ),
    "the test: even gaps taken": limit(
        ("far > near", "far >= near"), ("far <= near", "far < near")
    ),
    "the test: any curve taken": regex(TEST, r'"\{primitive\.curve\."', '""'),
    "the test: no token found with no type": regex(
        "tokens/tokens_test.go", r"return \[\]members\{group\}", "return nil"
    ),
    "the guard reads no alias": guard("Alias"),
    "the guard reads no words": guard("Description"),
    "README: less motion takes full": swap(
        README, "`reduced` of `motion`", "`full` of `motion`"
    ),
    "README: every context has the values of Product": swap(
        README,
        "the values of Evidence. A printed",
        "the values of Product. A printed",
    ),
    "README: a slide moves": swap(README, "a cover never move", "a cover move"),
    "README: Evidence moves": swap(
        README,
        "Product and Brand move. Evidence is",
        "Evidence and Brand move. Product is",
    ),
    "README: a name written wrong": swap(
        README, "`motion.leave`", "`motion.leaves`"
    ),
    "README: a name cut": swap(
        README, "`motion.line.clearance`", "the clearance"
    ),
    "resolver: reduced takes the moving dose": swap(
        RESOLVER, "takes the still dose", "takes the moving dose"
    ),
    "resolver: the order told wrong": swap(
        RESOLVER,
        "then the medium, then the preference for less motion",
        "then the preference for less motion, then the medium",
    ),
    "CHANGELOG: with none made, reduced": swap(
        CHANGELOG, "none made, full.", "none made, reduced."
    ),
    "CHANGELOG: the sheet holds them": swap(
        CHANGELOG,
        "do not hold it yet, nor the choice",
        "hold it, and the choice",
    ),
}


def run(name: str) -> str:
    with tempfile.TemporaryDirectory() as folder:
        root = Path(folder)
        for each in ("cmd", "internal", "scripts", "tokens"):
            shutil.copytree(SOURCE / each, root / each)
        for each in ("go.mod", "go.sum", README, CHANGELOG):
            shutil.copy(SOURCE / each, root / each)
        try:
            FAULTS[name](root)
        except NotSeededError as missing:
            return f"{name}: NOT SEEDED, {missing}"
        tests = subprocess.run(  # noqa: S603
            ["go", "test", "./cmd/generate", "./tokens"],  # noqa: S607
            cwd=root,
            capture_output=True,
            check=False,
            env=os.environ | {"GOMAXPROCS": "4"},
            text=True,
        )
    failed = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", tests.stdout, re.MULTILINE))
    )
    if failed:
        return f"{name}: {', '.join(failed)}"
    return f"{name}: " + (
        "no test fails" if tests.returncode == 0 else "DOES NOT BUILD"
    )


with ThreadPoolExecutor(3) as pool:
    for line in pool.map(run, FAULTS):
        print(line, flush=True)  # noqa: T201
