# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""same.py ARMORER SCRATCH NAME... [NAME=VALUE...] [-- WORD...]

Draw the kept pictures of the approved design again, with NAME taken from the generated
style sheet of ARMORER in place of the proposed value, and compare each pixel. A
NAME=VALUE is a fault: the sheet gives that value instead. Only the pictures that hold a
WORD are drawn, if any is given. SCRATCH is a new folder. A picture that differs is drawn
three times. In forced colours, on a busy machine, a box takes now one light colour of the
system, now another, on an unchanged sheet too: there a pixel differs when one picture has a
line and the other the ground.
"""

import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageChops

DESIGN = ".ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3"
TIMES = 3
PAGE = re.compile(
    r"(files|measures|settings|windows)-after-(light|dark|forced)-(\d+)(?:x(\d+))?(?:-(.*?))?(-t32)?$"
)


def call_of(picture: Path) -> tuple[str, str]:
    """Return the program that draws a picture, and its argument, from the name."""
    name = picture.stem
    if board := re.match(r"choice-(.+)-(light|dark)$", name):
        return "sheets.mjs", ",".join(board.groups())
    if states := re.match(r"states-(after)-(\w+)$", name):
        return "sheet.mjs", ",".join(states.groups())
    page, theme, width, height, rest, large = PAGE.match(name).groups()
    if not height:
        size = Image.open(picture).height
        height = str(size) if size in (900, 844, 1024) else "whole"
    query, opened = "", rest or ""
    if opened.startswith(("drawer-", "find-")):
        query, opened = opened.replace("-", "=", 1), ""
    parts = [page, "after", theme, width, height, opened]
    parts += ["32"] if large else ["16"] if query else []
    return "pages.mjs", ",".join(parts + ([query] if query else []))


def lightest(picture: Image.Image) -> Image.Image:
    """Return the lightest of the three channels of each pixel."""
    red, green, blue = picture.split()
    return ImageChops.lighter(ImageChops.lighter(red, green), blue)


def difference(kept: Path, drawn: Path) -> str:
    """Return how two pictures differ, or nothing."""
    if not drawn.exists():
        return "was not drawn"
    one, other = (Image.open(path).convert("RGB") for path in (kept, drawn))
    if one.size != other.size:
        return f"is {other.size}, was {one.size}"
    apart = ImageChops.difference(one, other)
    if "-forced" in kept.name:
        apart = ImageChops.difference(lightest(one), lightest(other)).point(
            lambda value: 255 * (value > 128)
        )
    box = apart.getbbox()
    return f"differs inside {box}" if box else ""


def draw(kept: list[Path], armorer: Path, source: Path, out: Path) -> None:
    """Draw these pictures again, each with the program that made it."""
    calls = {}
    for picture in kept:
        program, argument = call_of(picture)
        calls.setdefault(program, []).append(argument)
    for program, asked in calls.items():
        place = [str(out)] if program == "sheets.mjs" else []
        subprocess.run(
            ["node", program, *place, *asked],
            check=True,
            cwd=source,
            env={"ARMORER": str(armorer), **os.environ, "OUT": str(out)},
            stdout=subprocess.DEVNULL,
        )


def main() -> int:
    arguments, _, words = " ".join(sys.argv[1:]).partition(" -- ")
    armorer, scratch, *names = arguments.split()
    armorer, scratch = Path(armorer).resolve(), Path(scratch).resolve()
    faults = dict(name.split("=") for name in names if "=" in name)
    names = {name.split("=")[0] for name in names}
    source, out = scratch / DESIGN / "source", scratch / "drawn"
    shutil.copytree(armorer / DESIGN / "source", source)
    out.mkdir()
    (scratch / "fonts").symlink_to(armorer / "fonts")
    generated = scratch / "tokens/generated"
    generated.mkdir(parents=True)

    sheet = (armorer / "tokens/generated/armorer.css").read_text()
    for name, value in faults.items():
        sheet, count = re.subn(rf"({name}: )[^;]+;", rf"\g<1>{value};", sheet)
        if not count:
            sys.exit(f"the sheet has no {name}")
    (generated / "armorer.css").write_text(sheet)

    proposed, left = [], set()
    for line in (source / "proposed.css").read_text().splitlines():
        found = re.match(r"  (--[a-z-]+): ", line)
        if found and found[1] in names:
            left.add(found[1])
        else:
            proposed.append(line)
    if left != names or any(f"{name}: " not in sheet for name in names):
        sys.exit(
            f"not proposed, or not in the sheet: {sorted(names - left) or sorted(names)}"
        )
    (source / "proposed.css").write_text("\n".join(proposed) + "\n")

    kept = sorted((armorer / DESIGN).glob("*.png"))
    kept = [
        one
        for one in kept
        if not words or any(word in one.name for word in words.split())
    ]
    if not kept:
        sys.exit("no picture to compare")
    told = dict.fromkeys(kept, "was not drawn")
    for _ in range(TIMES):
        draw([one for one, how in told.items() if how], armorer, source, out)
        told = {
            one: how and difference(one, out / one.name)
            for one, how in told.items()
        }

    for name, how in told.items():
        if how:
            print(f"{name.name} {how}, {TIMES} times")
    print(
        f"{sum(map(bool, told.values()))} of {len(told)} pictures differ, from the sheet: {sorted(names)}"
    )
    return int(any(told.values()))


if __name__ == "__main__":
    sys.exit(main())
