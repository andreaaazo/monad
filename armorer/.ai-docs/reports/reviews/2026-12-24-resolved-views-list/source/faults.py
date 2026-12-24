# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in what the readers of the views are told, and say which tests fail.

python3 -I faults.py FOLDER, the armorer folder of a scratch copy with fixes.diff applied. The
pinned go is the first on PATH. Four copies at once.
"""

import concurrent.futures, json, os, queue, re, shutil, subprocess, sys, tempfile

BASE = os.path.abspath(sys.argv[1])
S, R = "tokens/armorer.views.schema.json", "README.md"
D, V = "tokens/armorer.resolver.json", "tokens/generated/armorer.views.json"


def sub(old, new):
    words = r"\s+".join(re.escape(word) for word in old.split(" "))
    return lambda text: re.subn(words, lambda _: new, text, count=1)


def swap(text):
    file = json.loads(text)
    views = file["views"]
    views[0], views[1] = views[1], views[0]
    return json.dumps(file, indent=2) + "\n", 1


FAULTS = [
    (
        "forced: size of the text",
        R,
        sub(
            "- On a screen, where the reader forces the colours of the system",
            "- On a screen, where the reader forces the size of the text and not the colours of the system",
        ),
    ),
    (
        "forced: dark theme",
        R,
        sub(
            "- On a screen, where the reader forces the colours of the system",
            "- On a screen, where the reader forces the dark theme of the system",
        ),
    ),
    (
        "forced: a rule more for a slide",
        R,
        sub(
            "take those of the views.",
            "take those of the views. On a slide, take those of the system.",
        ),
    ),
    (
        "forced: a slide shown left out",
        R,
        sub(": for a slide shown there too", ""),
    ),
    (
        "forced: a file takes the system",
        R,
        sub(
            "On a sheet, and for a slide or a cover that a program writes to a file, take those of the views.",
            "On a sheet, take those of the views.",
        ),
    ),
    (
        "forced: taken on a sheet",
        R,
        sub("take those of the views.", "take those of the system."),
    ),
    (
        "theme: the file in README alone",
        R,
        sub(
            "the choice of who makes it, then light;",
            "the preference of the system, then light;",
        ),
    ),
    (
        "theme: the file in the schema alone",
        S,
        sub(
            "the choice of who makes it, then light;",
            "the preference of the system, then light;",
        ),
    ),
    (
        "theme: a slide shown, README",
        R,
        sub("; one shown on a screen has a reader", ""),
    ),
    (
        "theme: a slide shown, schema",
        S,
        sub("; one shown on a screen has a reader", ""),
    ),
    (
        "theme: no cover, schema",
        S,
        sub("For a slide or a cover that", "For a slide that"),
    ),
    ("paper: the heading", R, sub("### On paper", "### In print")),
    (
        "paper: no proof",
        R,
        sub("Print a proof of a Brand page before a print run.", ""),
    ),
    (
        "paper: the sign",
        R,
        sub(
            "Their sign and their words say which state it is.",
            "Their colour says which state it is.",
        ),
    ),
    (
        "paper: a colour alone says it",
        R,
        sub("no longer says it: put", "says it: put"),
    ),
    (
        "paper: Brand keeps its ground",
        R,
        sub("Brand keeps its ground.", "Brand loses its ground."),
    ),
    (
        "colour: opposite",
        R,
        sub("The exact colour, in OKLCH", "The exact opposite, in OKLCH"),
    ),
    (
        "colour: grey",
        R,
        sub("The same colour in sRGB", "The same grey in sRGB"),
    ),
    (
        "file: measures",
        R,
        sub(
            "The file holds the colours alone",
            "The file holds the measures alone",
        ),
    ),
    (
        "file: an object",
        R,
        sub("Its `views` are a list.", "Its `views` are an object, by theme."),
    ),
    (
        "role: no size",
        R,
        sub("Some are for one size or weight of text alone.", ""),
    ),
    (
        "role: another folder",
        R,
        sub(
            "[`tokens/theme/`](tokens/theme/), and not",
            "[`tokens/medium/`](tokens/medium/), and not",
        ),
    ),
    (
        "role: in this file",
        R,
        sub(", and not in this file", ", and in this file"),
    ),
    (
        "resolver: theme of a sheet",
        D,
        sub(
            "a technical fallback only. On a sheet, always light.",
            "a technical fallback only.",
        ),
    ),
    (
        "resolver: theme the other way",
        D,
        sub(
            "the choice of the reader, then the preference of the system",
            "the preference of the system, then the choice of the reader",
        ),
    ),
    (
        "resolver: never in the colours of a window",
        D,
        sub(
            "in the colours of a window. On",
            "never in the colours of a window. On",
        ),
    ),
    (
        "resolver: only a slide",
        D,
        sub("; slide or cover, a canvas", "; slide, a canvas"),
    ),
    ("views: two places swapped", V, swap),
]


def seed(fault):
    name, path, change = fault
    copy = copies.get()
    try:
        target = os.path.join(copy, path)
        with open(os.path.join(BASE, path), encoding="utf-8") as file:
            text = file.read()
        changed, count = change(text)
        if not count:
            return name, "NOT APPLIED"
        with open(target, "w", encoding="utf-8") as file:
            file.write(changed)
        run = subprocess.run(
            ["go", "test", "-count=1", "-buildvcs=false", "./tokens"],
            cwd=copy,
            stdin=subprocess.DEVNULL,
            capture_output=True,
            text=True,
        )
        with open(target, "w", encoding="utf-8") as file:
            file.write(text)
        failed = re.findall(r"^--- FAIL: (\S+)", run.stdout, re.M)
        return name, "SURVIVED" if run.returncode == 0 else ", ".join(
            failed
        ) or run.stdout[-300:]
    finally:
        copies.put(copy)


with tempfile.TemporaryDirectory() as folder:
    copies = queue.Queue()
    for index in range(4):
        copies.put(
            shutil.copytree(
                BASE, os.path.join(folder, str(index), "armorer"), symlinks=True
            )
        )
    with concurrent.futures.ThreadPoolExecutor(4) as pool:
        results = list(pool.map(seed, FAULTS))
for name, result in results:
    print(f"{name:<45} | {result}")
print(
    len(results), "faults", sum(r == "SURVIVED" for _, r in results), "survived"
)
