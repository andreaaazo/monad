# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import os
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

LAB, COPIES = Path(sys.argv[1]).resolve(), Path(sys.argv[2])
ONLY = sys.argv[3:]


def text(name, *pairs):
    def seed(lab):
        path = lab / name
        words = path.read_text()
        for old, new in pairs:
            if words.count(old) != 1:
                raise SystemExit(f"{name} has {words.count(old)} of: {old}")
            words = words.replace(old, new)
        path.write_text(words)

    return seed


def tokens(name, change):
    def seed(lab):
        path = lab / "tokens" / "motion" / f"{name}.tokens.json"
        data = json.loads(path.read_text())
        change(data["motion"])
        path.write_text(json.dumps(data))
        subprocess.run(
            ["node", "proto/css.mjs", "tokens", "kit/colour.css"],
            cwd=lab,
            check=True,
        )

    return seed


def travel(motion):
    motion["arrive"]["$value"]["duration"]["value"] = 240
    for n, far in enumerate((8, 17, 28), 1):
        motion["line"]["start"][str(n)]["$value"] = {"unit": "px", "value": far}


def far(group, name, value):
    def change(motion):
        motion["line"][group][name]["$value"]["value"] = value

    return change


def tight(motion):
    motion["line"]["clearance"]["$value"]["value"] = 0


MOTION = "F/motion.js"
FAULTS = {
    "the still dose travels": (tokens("still", travel), ["table", "still"]),
    "no rule for a line that does not travel": (
        text(
            MOTION,
            (
                "  return from.some((far, i) => far !== to[i]);",
                "  return true;",
            ),
        ),
        ["still"],
    ),
    "still without the signature": (
        tokens("still", lambda motion: motion.pop("signature")),
        ["table"],
    ),
    "a theme only on the page": (
        text(
            "kit/colour.css",
            ('\n[data-theme="dark"] {', '\n:root[data-theme="dark"] {'),
        ),
        ["table"],
    ),
    "the acts do not follow the setting": (
        text(MOTION, ("\nfollow(clear);\n", "\n")),
        ["follow"],
    ),
    "the signature does not follow the setting": (
        text("kit/opening.js", ("  follow(stop);\n", "")),
        ["follow"],
    ),
    "a total of 0 is divided": (
        text(
            MOTION,
            (
                "duration === 0 ? Number(since >= 0) : way(since / duration)",
                "way(since / duration)",
            ),
        ),
        ["follow"],
    ),
    "the old rest": (
        tokens("constant", far("rest", "2", 5)),
        ["table", "measure"],
    ),
    "another point of measure": (
        text(
            MOTION,
            ("left: `${at + scrollX - near}px`", "left: `${at + scrollX}px`"),
        ),
        ["measure"],
    ),
    "no least room": (
        text(MOTION, ('room >= length("rest-3", element)', "room > 0")),
        ["measure"],
    ),
    "the face read as one word": (
        text(
            MOTION,
            (
                "`${fontStyle} ${fontWeight} ${fontSize} ${fontFamily}`",
                "getComputedStyle(text.parentElement).font",
            ),
            ("if (!pen.font.includes(fontSize))", "if (!pen.font)"),
        ),
        ["air"],
    ),
    "no space to the letters": (tokens("constant", tight), ["table", "air"]),
    "the place kept before the scroll": (
        text(
            MOTION,
            ("left: left + scrollX,\n  top: top + scrollY,", "left,\n  top,"),
            ("kept.left - scrollX,\n    right", "kept.left,\n    right"),
            ("kept.left - scrollX + kept.width", "kept.left + kept.width"),
            ("top: kept.top - scrollY", "top: kept.top"),
            ("left: `${kept.left}px`", "left: `${kept.left + scrollX}px`"),
            ("top: `${kept.top}px`", "top: `${kept.top + scrollY}px`"),
        ),
        ["air"],
    ),
    "lines drawn out of the window": (
        text(
            MOTION,
            (" || box.top < 0 || box.top >= innerHeight) return;", ") return;"),
        ),
        ["place"],
    ),
    "the words lead nowhere": (
        text(
            "kit/say.js",
            ("    field.focus({\n      preventScroll: true,\n    });\n", ""),
        ),
        ["place"],
    ),
}


def run(name):
    seed, checks = FAULTS[name]
    lab = COPIES / re.sub(r"\W+", "-", name)
    shutil.rmtree(lab, ignore_errors=True)
    shutil.copytree(
        LAB,
        lab,
        ignore=shutil.ignore_patterns(
            "copies", "out", "fonts", "artwork", "module"
        ),
    )
    for heavy in ("fonts", "artwork"):
        if (LAB / "kit" / heavy).exists():
            os.symlink(LAB / "kit" / heavy, lab / "kit" / heavy)
    seed(lab)
    told = []
    for check in checks:
        done = subprocess.run(
            ["node", f"{check}.mjs", f"out/{check}"],
            cwd=lab,
            capture_output=True,
            text=True,
            check=False,
        )
        lines = done.stdout.strip().splitlines()
        last = json.loads(lines[-1]) if lines and lines[-1][0] == "{" else {}
        found = last.get("faults", 0)
        said = lines + done.stderr.splitlines()
        first = next(
            (line for line in said if line.startswith("FAULT")), "FAULT ?"
        )
        told.append((name, check, found, done.returncode, first[6:190]))
    return told


missed = 0
with ThreadPoolExecutor(3) as pool:
    for told in pool.map(run, ONLY or FAULTS):
        for name, check, found, code, first in told:
            missed += not (found and code)
            print(f"{name} | {check} | {found} faults | {first}", flush=True)
print(json.dumps({"faults seeded": len(ONLY or FAULTS), "not found": missed}))
sys.exit(bool(missed))
