# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder> [<an expression>]

Seeds each fault alone in a copy, and prints the tests that fail. "both" is a fault written in
fonts/fonts.css and in the literal of its test alike: that test is left out, to show what the
others see. The expression keeps the faults whose line it finds. Two at a time, each command with
its own limit.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(given).resolve() for given in sys.argv[1:3])
KEPT = sys.argv[3] if len(sys.argv) > 3 else ""
CSS, LOGS, READ = "fonts/fonts.css", "CHANGELOG.md", "README.md"
ROW = "TestTheFacesAreTheseAlone"
FILES = {
    "Barlow": "barlow/Barlow-Medium.woff2",
    "Inter": "inter/InterVariable.woff2",
    "JetBrains Mono": "jetbrains-mono/JetBrainsMono[wght].ttf",
    "Literata": "literata/Literata[opsz,wght].woff2",
}
OTHERS = {
    "Barlow": "barlow/Barlow-SemiBold.woff2",
    "Inter": "inter/InterVariable-Italic.woff2",
    "JetBrains Mono": "jetbrains-mono/JetBrainsMono-Italic[wght].ttf",
    "Literata": "literata/Literata-Italic[opsz,wght].woff2",
}
NEAR = (
    ("===", "!=="),
    ("===", ">"),
    ("===", "<"),
    (".length", ""),
    ("some", "every"),
    ("0)", "1)"),
    ("throw ", ""),
    ("await ", ""),
    ("Promise.all", "Promise.race"),
    ("Promise.all", "Promise.allSettled"),
    ("fonts.load", "fonts.check"),
    ("no fonts", "none, fonts"),
    ("500 1em Barlow", "600 1em Barlow"),
    ("500 1em Barlow", "1em Barlow"),
    ('"1em Inter"', '"900 1em Inter"'),
    ('"1em Inter"', '"1em Inter Variable"'),
    ('"1em Inter", ', ""),
    (', "1em Literata"', ""),
    ('"1em Literata"', '"1em Literata fallback"'),
    ("'1em \"JetBrains Mono\"'", '"1em JetBrains"'),
    ('"Inter", "Inter fallback", sans-serif', '"Inter", sans-serif'),
    ('"Inter", "Inter fallback", sans-serif', '"Inter", "Inter fallback"'),
    (
        '"Inter", "Inter fallback", sans-serif',
        '"Inter fallback", "Inter", sans-serif',
    ),
    ('font-family: "Inter"', 'family: "Inter"'),
)


def put(name, text):
    return lambda root: (root / name).write_text(text)


def edits_of_the_sheet(text):
    for found in re.finditer(r"@font-face \{\n.*?\n\}\n", text, re.DOTALL):
        name = re.search(r'"([^"]*)"', found[0])[1]
        yield (
            f"{name}: rule deleted",
            text[: found.start()] + text[found.end() :],
        )
        for line in re.finditer(r"  [^\n]*\n", found[0]):
            c = found.start() + line.start()
            d, words = found.start() + line.end(), line[0].strip()
            yield f"{name}: deleted {words}", text[:c] + text[d:]
            for part in re.finditer(r'\d+|"[^"]*"|swap|%5B|%5D', line[0]):
                near = {"%5B": ["["], "%5D": ["]"], "swap": ["block"]}.get(
                    part[0]
                )
                if part[0].isdigit():
                    near = [str(int(part[0]) + by) for by in (-1, 1)]
                for new in near or [f'"{part[0][1:-1]}x"']:
                    e, f = c + part.start(), c + part.end()
                    yield (
                        f"{name}: {words} -> {new}",
                        text[:e] + new + text[f:],
                    )


def edits_of_the_words(text, start, end):
    a = text.index(start)
    b = text.index(end, a + 1)
    yield "all of it deleted", text[:a] + text[b:]
    for found in re.finditer(r"`[^`\n]+`|\]\([^)]+\)|\b\d+\b|alone", text[a:b]):
        c, d = a + found.start(), a + found.end()
        near = {"`": found[0][:-1] + "x`", "]": found[0][:-1] + "x)"}.get(
            found[0][0],
            str(int(found[0]) + 100) if found[0].isdigit() else "only",
        )
        place = " ".join(text[max(a, c - 24) : d].split())
        yield f"...{place} -> {near}", text[:c] + near + text[d:]


def swap(file, other):
    return lambda root: shutil.copy(
        root / "fonts" / other, root / "fonts" / file
    )


def faults():
    sheet, logs, read = (
        (SOURCE / name).read_text() for name in (CSS, LOGS, READ)
    )
    for family, file in FILES.items():
        other = OTHERS[family]
        yield (
            "alone",
            "fonts/",
            f"{family}: its file is missing",
            (lambda root, file=file: (root / "fonts" / file).unlink()),
        )
        yield (
            "alone",
            "fonts/",
            f"{family}: its file holds {other}",
            swap(file, other),
        )
        written = file.replace("[", "%5B").replace("]", "%5D")
        for what, address in (
            (
                "the address of another file",
                other.replace("[", "%5B").replace("]", "%5D"),
            ),
            ("a wrong address", written.replace("/", "/x", 1)),
        ):
            text = sheet.replace(written, address)
            assert text != sheet
            yield "both", CSS, f"{family}: {what}", put(CSS, text)
    for what, text in edits_of_the_sheet(sheet):
        yield "alone", CSS, what, put(CSS, text)
        yield "both", CSS, what, put(CSS, text)
    for family in ("woff2", "truetype"):
        yield (
            "both",
            CSS,
            f"format {family} -> woff3",
            put(
                CSS, sheet.replace(f'format("{family}")', 'format("woff3")', 1)
            ),
        )
    for old, new in NEAR:
        assert read.count(old) >= 1, old
        a = read.index("```js")
        if old not in read[a:]:
            a = read.index("## Fonts in a web page")
        text = read[:a] + read[a:].replace(old, new, 1)
        yield "alone", READ, f"{old} -> {new or 'nothing'}", put(READ, text)
    trial = {
        "M1": (
            READ,
            read.replace("Promise.all(", "Promise.allSettled(").replace(
                "face.length", "face.value?.length"
            ),
        ),
        "M2": (READ, read.replace("const found", "found")),
        "M3": (
            CSS,
            sheet.replace("100 599", "100 499").replace("600 900", "500 900"),
        ),
        "M4": (
            CSS,
            sheet.replace(
                "  src: url(", "  unicode-range: U+0000-00FF;\n  src: url("
            ),
        ),
        "M6": (READ, read.replace('fonts/fonts.css">', 'armorer.css">')),
        "a return": (READ, read.replace("if (found", "return;\nif (found")),
        "two rules of one style": (CSS, sheet.replace("100 900", "100 499")),
    }
    for what, (name, text) in trial.items():
        yield "both", name, f"trial {what}", put(name, text)
    for name, text, start, end in (
        (LOGS, logs, "- The faces of the text", "\n- "),
        (READ, read, "- A program that finds a font", "\n- "),
        (READ, read, "## Fonts in a web page", "\n## "),
    ):
        for what, new in edits_of_the_words(text, start, end):
            yield "alone", name, what, put(name, new)


def run(copy, skipped):
    for package in ("fonts", "tokens"):
        ended = subprocess.run(
            [
                "nice",
                "timeout",
                "60",
                str(SCRATCH / f"{package}.test"),
                "-test.timeout=50s",
                "-test.run=Face|Page|Family|Readers|Recorded|PathsThatItShows",
                f"-test.skip=TestBrowser|Views|Paper|License{'|' + skipped if skipped else ''}",
            ],
            cwd=copy / package,
            capture_output=True,
            text=True,
            check=False,
        )
        names = re.findall(r"^--- FAIL: (\w+)", ended.stdout, re.MULTILINE)
        if ended.returncode and not names:
            names = [
                f"{package} stops: {(ended.stdout + ended.stderr)[-200:]!r}"
            ]
        if names:
            return sorted(names)
    return []


def try_all(lane, wanted):
    copy = SCRATCH / f"copy{lane}" / "armorer"
    said = []
    for kind, name, what, change in wanted:
        kept = {
            file: (copy / file).read_bytes()
            for file in (
                CSS,
                LOGS,
                READ,
                *(f"fonts/{f}" for f in FILES.values()),
            )
        }
        change(copy)
        assert any(
            not (copy / file).exists() or (copy / file).read_bytes() != was
            for file, was in kept.items()
        ), what
        failed = run(copy, ROW if kind == "both" else "")
        for file, was in kept.items():
            (copy / file).write_bytes(was)
        said.append(
            " | ".join((kind, name, what, ", ".join(failed) or "SURVIVED"))
        )
    return said


def main():
    for package in ("fonts", "tokens"):
        subprocess.run(
            [
                "go",
                "test",
                "-c",
                "-o",
                str(SCRATCH / f"{package}.test"),
                f"./{package}",
            ],
            cwd=SOURCE,
            check=True,
        )
    for lane in (0, 1):
        copy = SCRATCH / f"copy{lane}" / "armorer"
        shutil.copytree(
            SOURCE, copy, ignore=shutil.ignore_patterns(".ai-docs", ".claude")
        )
        red = run(copy, "")
        assert not red, f"a copy with no fault is red: {red}"
    every = [
        fault for fault in faults() if re.search(KEPT, " | ".join(fault[:3]))
    ]
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        lanes = pool.map(try_all, (0, 1), (every[::2], every[1::2]))
        said = sorted(line for lane in lanes for line in lane)
    print("\n".join(said))
    left = sum(line.endswith("SURVIVED") for line in said)
    print(f"{len(said)} faults, {left} survived")


main()
