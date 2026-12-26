# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder>

Lists the faults from the files of the change, seeds each alone in a copy and prints the
tests that fail: those of the faces first, and every other one but the browser when none does. "alone" is the fault as it is; "with its row" also changes the literal of
fonts/faces_test.go, to show what the other tests see. Two at a time, 60 s each.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (
    pathlib.Path(sys.argv[1]).resolve(),
    pathlib.Path(sys.argv[2]).resolve(),
)
CSS, DATA = "fonts/fonts.css", "tokens/primitive.tokens.json"
LOGS, READ = "CHANGELOG.md", "README.md"
ROW = "TestTheFacesAreTheseAlone"
NEAR = "Faces?[A-Z]|ReadmeLinks|ReadersWithNoPage|Signed"


def edits_of_the_sheet(text):
    start = text.index("@font-face")
    yield (
        "header: a second line that closes it",
        text.replace(" */", " *\n * fonts/*/ stays here.\n */", 1),
    )
    yield (
        "header: a rule after it",
        text[:start] + '@import "other.css";\n\n' + text[start:],
    )
    yield "end: a rule more", text + "\np {\n  color: red;\n}\n"
    for found in re.finditer(
        r"@font-face \{\n.*?\n\}\n?", text[start:], re.DOTALL
    ):
        a, b = found.start() + start, found.end() + start
        name = re.search(r'"([^"]*)"', found[0])[1]
        yield f"{name}: rule deleted", text[:a] + text[b:]
        yield f"{name}: rule twice", text[:b] + "\n" + found[0] + text[b:]
        for line in re.finditer(r"  [^\n]*\n", found[0]):
            c, d, words = a + line.start(), a + line.end(), line[0].strip()
            yield f"{name}: deleted {words}", text[:c] + text[d:]
            e = text.index(": ", c) + 1
            yield (
                f"{name}: a hard space in {words}",
                text[:e] + "\u00a0" + text[e + 1 :],
            )
            for part in re.finditer(
                r'\d+|"[^"]*"|swap|, local\([^)]*\)', line[0]
            ):
                if part[0].isdigit():
                    news = [str(int(part[0]) - 1), str(int(part[0]) + 1)]
                elif part[0].startswith('"'):
                    news = [
                        f'"{part[0][1:-1]}x"',
                        f'"{part[0][1:-1].lower()}x"',
                    ]
                else:
                    news = ["block"] if part[0] == "swap" else [""]
                for new in news:
                    e, f = c + part.start(), c + part.end()
                    yield (
                        f"{name}: {words} -> {new or 'without ' + part[0]}",
                        text[:e] + new + text[f:],
                    )


def edits_of_the_data(text):
    for found in re.finditer(r'\n( +"([^"]+ fallback)",)', text):
        a, b = found.span(1)
        yield f"{found[2]} deleted", text[:a].rstrip(" \n") + text[b:]
        yield (
            f"{found[2]} renamed",
            text[:a] + found[1].replace(" fallback", " Fallback") + text[b:],
        )
        yield f"{found[2]} twice", text[:b] + "\n" + found[1] + text[b:]
        line = text.rfind("\n", 0, a - 1) + 1
        first = text[line : a - 1]
        yield (
            f"{found[2]} before its face",
            text[:line] + found[1] + "\n" + first + text[b:],
        )


def edits_of_the_words(text, start):
    a = text.index("\n- " + start)
    b = text.index("\n- ", a + 1)
    item = text[a:b]
    yield "item deleted", text[:a] + text[b:]
    for found in re.finditer(r"`[^`]+`|\]\([^)]+\)|\d+|alone", item):
        c, d = a + found.start(), a + found.end()
        near = {"`": found[0][:-1] + "x`", "]": found[0][:-1] + "x)"}.get(
            found[0][0],
            str(int(found[0]) + 100) if found[0].isdigit() else "only",
        )
        place = " ".join(item[max(0, found.start() - 24) : found.end()].split())
        yield f"...{place} -> {near}", text[:c] + near + text[d:]


def faults():
    texts = {
        name: (SOURCE / name).read_text() for name in (CSS, DATA, LOGS, READ)
    }
    for what, text in edits_of_the_sheet(texts[CSS]):
        yield "alone", CSS, what, text
        yield "with its row", CSS, what, text
    for what, text in edits_of_the_data(texts[DATA]):
        yield "alone", DATA, what, text
    for name, start in (
        (LOGS, "The faces of the text"),
        (READ, "A page takes the faces"),
        (READ, "A program that finds a font"),
    ):
        for what, text in edits_of_the_words(texts[name], start):
            yield "alone", name, what, text


def run(copy, skipped, wanted):
    failed = []
    for package in ("fonts", "tokens"):
        ended = subprocess.run(
            [
                "nice",
                "timeout",
                "60",
                str(SCRATCH / f"{package}.test"),
                "-test.timeout=50s",
                f"-test.run={wanted}",
                f"-test.skip=TestBrowser{'|' + skipped if skipped else ''}",
            ],
            cwd=copy / "armorer" / package,
            capture_output=True,
            text=True,
            check=False,
        )
        names = re.findall(r"^--- FAIL: (\w+)", ended.stdout, re.MULTILINE)
        if ended.returncode and not names:
            names = [
                f"{package} stops: {(ended.stdout + ended.stderr)[-200:]!r}"
            ]
        failed += names
    return sorted(failed)


def try_all(lane, wanted):
    copy = SCRATCH / f"copy{lane}"
    for kind, name, what, text in wanted:
        file = copy / "armorer" / name
        kept = file.read_text()
        assert text != kept, what
        file.write_text(text)
        if kind == "with its row":
            failed = run(copy, ROW, "Faces?[A-Z]")
        else:
            failed = run(copy, "", NEAR) or run(copy, "", ".")
        file.write_text(kept)
        sys.stdout.write(
            " | ".join((kind, name, what, ", ".join(failed) or "SURVIVED"))
            + "\n"
        )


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
    listed = subprocess.run(
        [
            "git",
            "ls-files",
            "-z",
            "--",
            "armorer",
            "REUSE.toml",
            "monados/docs/benchmarks/boot.md",
            ":!armorer/.*/**",
        ],
        cwd=SOURCE.parent,
        check=True,
        capture_output=True,
        text=True,
    ).stdout.split("\0")
    for lane in (0, 1):
        copy = SCRATCH / f"copy{lane}"
        for name in filter(None, listed):
            (copy / name).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(SOURCE.parent / name, copy / name)
        for words in (["init", "--quiet"], ["add", "."]):
            subprocess.run(["git", *words], cwd=copy, check=True)
        assert not run(copy, "", "."), "a copy with no fault is red"
    every = list(faults())
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        list(pool.map(try_all, (0, 1), (every[::2], every[1::2])))
    print(f"{len(every)} faults")


main()
