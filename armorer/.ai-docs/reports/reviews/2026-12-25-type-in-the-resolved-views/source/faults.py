# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder> <results> <base commit> [seconds]

Seeds each fault alone in what a program is told since the base commit, and writes the tests of
tokens/ that fail: a number moved by one step of its last digit, a name of code changed or taken
out, a word turned into its contrary, and the pairs of faults that hide each other. It runs the
tests that read one of the four files, found once by taking the files away, and the three slow ones
only on a fault that the others let pass. A fault already in the results is not run again, so a run
cut by its limit of seconds goes on where it was.
"""

import concurrent.futures
import difflib
import pathlib
import re
import shutil
import subprocess
import sys
import time

SOURCE, SCRATCH, RESULTS = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
BASE, LIMIT = sys.argv[4], float(sys.argv[5]) if len(sys.argv) > 5 else 100
README, LOG = "README.md", "CHANGELOG.md"
VIEWS, TOKENS = (
    "tokens/armorer.views.schema.json",
    "tokens/extensions.schema.json",
)
SLOW = "WhereATitleIsLarger|NeverTallerThan|ChangelogNamesTheRoles"
CONTRARY = {
    "never": "always", "Never": "Always", "not": "", "above": "below", "below": "above",
    "first": "last", "last": "first", "off": "on", "on": "off", "half": "all", "ascent": "descent",
    "descent": "ascent", "enlarges": "ignores", "enlarged": "kept", "multiply": "divide",
    "capitals": "letters", "none": "one", "already": "never", "slide": "cover", "cover": "slide",
}  # fmt: skip
PAIRS = {
    "the ink from the input, the running text from the tokens": [
        (README, "| `ink` | Looks it up in the `tokens`", "| `ink` | Looks it up in the `input`"),
        (README, "running text of the medium in its `input`", "running text of the medium in its `tokens`"),
    ],
    "opsz in points": [(README, "there the size in px", "there the size in points"),
                       (VIEWS, "there too, in px", "there too, in points")],
    "the ligatures turned, in both schemas": [
        (f, "liga and calt off. With no member, the font joins those that it joins",
         "liga and calt on. With no member, turn them off") for f in (VIEWS, TOKENS)],
    "trim at the small letters, in both schemas": [
        (f, "at the top of the capitals", "at the top of the small letters") for f in (VIEWS, TOKENS)],
    "the ink from the first view": [
        (README, "`tokens` of the same view", "`tokens` of the first view"),
        (VIEWS, "in the tokens of the same view", "in the tokens of the first view")],
    "a missing member from another view": [
        (README, "take every member of it, and nothing from another view", "take a missing member from another view")],
    "always a multiple of the line of the font": [
        (VIEWS, "Never a multiple of the line", "Always a multiple of the line")],
    "the spacing in font sizes": [(VIEWS, "after each letter, with its unit", "after each letter, in font sizes")],
    "17 for the name 16": [(VIEWS, "the name 16 of OpenType", "the name 17 of OpenType")],
    "a likely slip of 98304": [(README, "over 98304", "over 73728")],
    "GTK and GNOME with the name of the other": [
        (README, "is `gtk-xft-dpi` over", "is `text-scaling-factor` over"),
        (README, "for `text-scaling-factor` of", "for `gtk-xft-dpi` of")],
    "the item on WOFF2 taken out": [
        (README, "- Some programs read no WOFF2: Pango, with which GTK draws a text, skips such a file, "
         "draws another\n  face and says nothing. Unpack it to TTF first; the names inside stay the same.\n", "")],
}  # fmt: skip


def before(name):
    return subprocess.run(
        ["git", "show", f"{BASE}:./{name}"],
        cwd=SOURCE,
        capture_output=True,
        text=True,
        check=True,
    ).stdout


def is_new(name, text):
    """For each character, whether the change wrote it."""
    split = re.compile(r"\S+\s*|\s+")
    old, new = split.findall(before(name)), split.findall(text)
    marks = []
    for kind, _, _, start, end in difflib.SequenceMatcher(
        None, old, new, autojunk=False
    ).get_opcodes():
        for word in new[start:end]:
            marks.extend([kind != "equal"] * len(word))
    return marks


def faults():
    for name in (VIEWS, TOKENS, README, LOG):
        text = (SOURCE / name).read_text()
        marks = is_new(name, text)
        words = "|".join(sorted(CONTRARY, key=len, reverse=True))
        for found in re.finditer(
            rf"`[^`\n]+`|(?<![\w.`#/-])-?\d+(?:\.\d+)?(?![\w`])|\b(?:{words})\b",
            text,
        ):
            if not marks[found.start()]:
                continue
            old = found[0]
            if old[0] == "`":
                news = [f"`{old[1:-1]}x`", ""]
            elif old in CONTRARY:
                news = [CONTRARY[old]]
            else:
                places = len(old.partition(".")[2])
                news = [
                    f"{float(old) + step * 10**-places:.{places}f}"
                    for step in (1, -1)
                ]
            for new in news:
                around = " ".join(
                    text[max(0, found.start() - 36) : found.end()].split()
                )
                yield (
                    name,
                    f"{found.start()}: ...{around} -> {new or 'nothing'}",
                    [(name, text[: found.start()] + new + text[found.end() :])],
                )
    for what, edits in PAIRS.items():
        whole = {}
        for name, old, new in edits:
            text = whole.get(name, (SOURCE / name).read_text())
            assert text.count(old) == 1, (what, old)
            whole[name] = text.replace(old, new)
        yield "together", what, list(whole.items())


def run(copied, tests, skipped):
    ran = subprocess.run(
        [copied / "tokens.test", "-test.timeout=50s", f"-test.skip=Browser|{skipped}", f"-test.run={tests}"],
        cwd=copied / "tokens", capture_output=True, text=True,
    )  # fmt: skip
    failed = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", ran.stdout, re.MULTILINE))
    )
    if "panic:" in ran.stdout + ran.stderr or (ran.returncode and not failed):
        failed.append("stopped")
    return failed


def readers(copied):
    held = SCRATCH / "readers.txt"
    if not held.exists():
        found = set()
        for name in (VIEWS, TOKENS, README, LOG):
            (copied / name).unlink()
            found.update(run(copied, ".", "Browser"))
            shutil.copy(SOURCE / name, copied / name)
        if "stopped" in found:
            sys.exit("a test stops the others when a file is not there")
        held.write_text(f"^({'|'.join(sorted(found))})$")
    return held.read_text()


def seeded(copied, edits, tests):
    for name, text in edits:
        (copied / name).write_text(text)
    failed = run(copied, tests, SLOW) or run(copied, SLOW, "Browser")
    for name, _ in edits:
        shutil.copy(SOURCE / name, copied / name)
    return " ".join(failed) or "SURVIVED"


def main():
    end = time.monotonic() + LIMIT
    copies = [SCRATCH / f"copy-{number}" / "armorer" for number in range(2)]
    binary = SCRATCH / "tokens.test"
    if not binary.exists():
        subprocess.run(
            ["go", "test", "-c", "-o", binary, "./tokens"],
            cwd=SOURCE,
            check=True,
        )
    for copied in copies:
        if not (copied / "tokens.test").exists():
            shutil.copytree(
                SOURCE,
                copied,
                dirs_exist_ok=True,
                ignore=shutil.ignore_patterns(".ai-docs", ".claude"),
            )
            shutil.copytree(
                SOURCE.parent / "monados" / "docs",
                copied.parent / "monados" / "docs",
                dirs_exist_ok=True,
            )
            shutil.copy(binary, copied / "tokens.test")
        for name in (VIEWS, TOKENS, README, LOG):
            shutil.copy(SOURCE / name, copied / name)
    tests = readers(copies[0])
    if seeded(copies[0], [], tests) != "SURVIVED":
        sys.exit("a test fails with no fault seeded")
    RESULTS.touch()
    done = {
        tuple(line.split("\t")[:2]) for line in RESULTS.read_text().splitlines()
    }
    every = list(faults())
    left = [fault for fault in every if fault[:2] not in done]

    def worker(number):
        for name, what, edits in left[number::2]:
            if time.monotonic() > end:
                return
            line = f"{name}\t{what}\t{seeded(copies[number], edits, tests)}\n"
            with RESULTS.open("a") as out:
                out.write(line)

    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        list(pool.map(worker, range(2)))
    lines = RESULTS.read_text().splitlines()
    print(
        len(every),
        "faults,",
        len(lines),
        "run,",
        sum(x.endswith("SURVIVED") for x in lines),
        "survived",
    )


main()
