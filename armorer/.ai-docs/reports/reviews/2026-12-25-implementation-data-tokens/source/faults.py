# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in the measures of a result, and name the tests that fail.

WORKERS=2 python3 faults.py ARMORER BIN BROWSER [START], as the script of the space, whose
way to seed, to run and to judge this one takes: here are the faults alone. It copies
results/ too, which README.md links to since.
"""

import re
import shutil
import sys
from collections.abc import Callable, Iterator
from pathlib import Path

sys.path.insert(
    0,
    str(
        Path(__file__).resolve().parents[2]
        / "2026-12-25-implementation-space-tokens/source"
    ),
)

import faults as space  # noqa: E402

swap, data = space.swap, space.data
MAIN, CSS = space.MAIN, "internal/css/css.go"
TABLE = "tokens/data_test.go"
WINDOW, NODE = "data.tokens.json", "mark.tokens.json"
SLIDE, COVER = "medium/slide.tokens.json", "medium/cover.tokens.json"
PAPER = "medium/sheet.tokens.json"
space.GROUPS = ("data", "mark")
space.FILES = (WINDOW, NODE, PAPER, SLIDE, COVER)
space.QUICK = space.QUICK.replace("Test(", "Test(A|Heights|Marks|")


def seed_document() -> Iterator[tuple[str, space.Edit]]:
    own = {"$ref": "#/sets/data"}

    def move(file: dict) -> None:
        file["resolutionOrder"].remove(own)
        file["resolutionOrder"].insert(6, own)

    yield (
        "document: the data after the medium",
        data(space.RESOLVER, move),
    )
    yield (
        "document: no words of the set",
        data(
            space.RESOLVER, lambda file: file["sets"]["data"].pop("description")
        ),
    )


def seed_words() -> Iterator[tuple[str, space.Edit]]:
    for name in ("README.md", "CHANGELOG.md"):
        text = (space.ROOT / name).read_text()
        seen: dict[str, int] = {}
        for found in re.findall(
            r"`(?:--(?:data|mark)-|(?:data|mark)\.)[a-z.*-]+`", text
        ):
            place = seen.get(found, 0)
            seen[found] = place + 1
            for what, new in (("gone", "it"), ("misspelt", found[:-1] + "s`")):
                yield (
                    f"words: {name}: {found} {place + 1} {what}",
                    swap(name, found, new, place),
                )
    media = "for `wide`, `narrow` and `sheet`"
    for name in ("README.md", "CHANGELOG.md"):
        for new in ("for `wide` and `sheet`", "for `slide` and `cover`"):
            yield f"words: {name}: the data {new}", swap(name, media, new, 1)
    for name in ("README.md", "CHANGELOG.md"):
        yield (
            f"words: {name}: a window has the tie",
            swap(name, "and `mark.ring` alone", "and `mark.tie` alone"),
        )
    for name, old, new in (
        ("a link to another file", "(tokens/data.t", "(tokens/space.t"),
        (
            "a context changes a row",
            "No context changes one.",
            "A context changes `--data-row-height` alone, in product.",
        ),
        (
            "a context changes each",
            "No context changes",
            "Each context changes",
        ),
    ):
        yield f"words: README.md: {name}", swap("README.md", old, new, 0)
    yield (
        "words: README.md: the plot in every medium",
        swap(
            "README.md",
            "`data.step.thickness`, `data.plot.height`,",
            "`data.step.thickness`,",
        ),
    )


def seed_sheet() -> Iterator[tuple[str, space.Edit]]:
    for name, edit in space.seed_sheet():
        if "--data-" in name or "--mark-" in name:
            yield name, edit


def seed_code() -> Iterator[tuple[str, space.Edit]]:
    for group in space.GROUPS:
        for new in ("", f'"{group}",', f'"{group}.a",'):
            yield (
                f"code: views, {group}. to {new.strip() or 'nothing'}",
                swap(MAIN, f'"{group}.",', new),
            )
    for new in (
        '"mark."',
        '"mark.tier"',
        '"mark.node"',
        '"marks."',
        '"mark.ti"',
    ):
        yield f"code: a canvas leaves out {new}", swap(MAIN, '"mark.tie"', new)
    yield "code: a canvas keeps its tie", swap(MAIN, ', "mark.tie")', ")")
    yield "code: a canvas keeps its layout", swap(MAIN, '"layout.", ', "")
    names = "`^[a-z0-9]+([.-][a-z0-9]+)*$`"
    for new in (
        "`^[a-z0-9]+([.][a-z0-9]+)*$`",
        "`^[a-z0-9]+([-][a-z0-9]+)*$`",
        "`^[a-z0-9]+([._-][a-z0-9]+)*$`",
        "`^[a-z0-9]+([.-]+[a-z0-9]+)*$`",
        "`^[a-z0-9]+([.-][a-z0-9]*)*$`",
        "`^[a-z0-9.-]+$`",
        "`^[a-z0-9]*([.-][a-z0-9]+)*$`",
        "`^[a-z0-9]+([.-][a-z0-9]+)*`",
        "`[a-z0-9]+([.-][a-z0-9]+)*$`",
        "`^[a-z]+([.-][a-z]+)*$`",
        "`^[a-zA-Z0-9]+([.-][a-zA-Z0-9]+)*$`",
        "`^[a-z0-9]+([.-][a-z0-9]+)?$`",
    ):
        yield f"code: names {new}", swap(CSS, names, new)
    taken = "isTaken && other != token.Path"
    for new in (
        "isTaken",
        "isTaken && false",
        "isTaken || other != token.Path",
        "!isTaken && other != token.Path",
    ):
        yield f"code: two paths, if {new}", swap(CSS, taken, new)
    yield (
        "code: the paths of one view alone",
        swap(
            CSS,
            "\tpaths := make(map[string]string)\n\n"
            "\tfor _, permutation := range permutations {\n",
            "\tfor _, permutation := range permutations {\n"
            "\t\tpaths := make(map[string]string)\n\n",
        ),
    )
    yield (
        "code: no path is kept",
        swap(CSS, "\t\tpaths[name] = token.Path\n", ""),
    )
    for kind in ("Color", "StrokeStyle"):
        for sign, words in (("", "alone"), ("!", "left out")):
            yield (
                f"code: the paths of a {kind} {words}",
                swap(
                    CSS,
                    "\t\tpaths[name] = token.Path\n",
                    f"\t\tif _, isKind := token.Value.(dtcg.{kind}); {sign}isKind {{\n"
                    "\t\t\tpaths[name] = token.Path\n\t\t}\n",
                ),
            )
    yield (
        "code: the fault is named late",
        swap(
            CSS,
            "\t\terr = checkProperties(permutation.Tokens, paths)\n",
            "\t\t_ = checkProperties(permutation.Tokens, paths)\n",
        ),
    )
    yield (
        "code: the two paths the other way",
        swap(
            CSS,
            "other, token.Path, name, ErrProperty",
            "token.Path, other, name, ErrProperty",
        ),
    )
    yield (
        "code: two paths are a name",
        swap(CSS, "name, ErrProperty)", "name, ErrName)"),
    )
    for old, new in (
        ("and single dots and dashes inside", "and dots"),
        ("two paths for one property", "one property"),
        ("%s and %s give %s: %w", "%s and %s: %[4]w"),
    ):
        yield f"code: says {new}", swap(CSS, old, new)


def seed_pairs() -> Iterator[tuple[str, space.Edit]]:
    for file, path, old, new in (
        (WINDOW, "data.group.gap", "2.625rem", "2.75rem"),
        (WINDOW, "data.plot.height", "14rem", "16rem"),
        (WINDOW, "data.row.height", "2.625rem", "2.5rem"),
        (WINDOW, "data.run.gap", "0.125rem", "0.1rem"),
        (WINDOW, "data.run.thickness", "0.375rem", "0.4rem"),
        (WINDOW, "data.run-small.thickness", "0.25rem", "0.2rem"),
        (WINDOW, "data.step.thickness", "0.125rem", "0.1rem"),
        (PAPER, "data.group.gap", "37.5px", "38px"),
        (PAPER, "data.plot.height", "200px", "201px"),
        (PAPER, "data.row.height", "37.5px", "37px"),
        (PAPER, "data.run.gap", "1.778px", "1.78px"),
        (PAPER, "data.run.thickness", "5.333px", "5px"),
        (PAPER, "data.run.thickness", "5.333px", "5.334px"),
        (PAPER, "data.run-small.thickness", "3.556px", "3.5px"),
        (PAPER, "data.step.thickness", "1.778px", "2px"),
        (SLIDE, "data.run.gap", "4px", "3px"),
        (SLIDE, "data.run.thickness", "12px", "11px"),
        (SLIDE, "data.run.thickness", "12px", "13px"),
        (SLIDE, "data.run-small.thickness", "8px", "6px"),
        (COVER, "data.run.gap", "6px", "5px"),
        (COVER, "data.run.thickness", "18px", "17px"),
        (COVER, "data.run.thickness", "18px", "19px"),
        (COVER, "data.run-small.thickness", "8px", "9px"),
        (WINDOW, "data.scale.thickness", "1px", "2px"),
        (WINDOW, "data.run-small.gap", "0.0625rem", "0.125rem"),
        (NODE, "mark.node", "1.125rem", "1.25rem"),
        (NODE, "mark.ring", "2px", "3px"),
    ):

        def edit(root: Path, own: tuple = (file, path, old, new)) -> None:
            name, path, old, new = own
            unit = "rem" if new.endswith("rem") else "px"
            value = {"unit": unit, "value": float(new.removesuffix(unit))}
            data(
                f"tokens/{name}",
                lambda held: space.at(held, tuple(path.split("."))).update(
                    {"$value": value}
                ),
            )(root)
            text = (root / TABLE).read_text()
            medium = Path(name).name.split(".")[0]
            start = (
                text.index(f'\t\t"{medium}": {{\n')
                if "/" in name
                else text.index("lengths := map[string]string{")
            )
            head, rest = text[:start], text[start:]
            row = f'"{path}": "{old}"'
            if row not in rest:
                raise ValueError(f"{row} is not in the table of {name}")
            (root / TABLE).write_text(
                head + rest.replace(row, f'"{path}": "{new}"', 1)
            )

        yield f"pair: {file} {path} {new}, with its row", edit


def seeds() -> Iterator[tuple[str, space.Edit]]:
    for part in (
        space.seed_tokens,
        seed_document,
        seed_words,
        seed_sheet,
        seed_code,
        seed_pairs,
    ):
        yield from part()


def judge(seed: tuple[str, space.Edit], own: Callable = space.judge) -> str:
    name, edit = seed

    def whole(root: Path) -> None:
        shutil.copytree(space.ROOT / "results", root / "results")
        edit(root)

    return own((name, whole))


space.seeds, space.judge = seeds, judge

if __name__ == "__main__":
    space.main()
