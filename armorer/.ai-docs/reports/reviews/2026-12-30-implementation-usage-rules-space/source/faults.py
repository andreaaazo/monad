# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer with the change> <a scratch folder> <a git revision>.

Plants one fault at a time in a copy of armorer, and prints which tests of docs/ and tokens/ see it. The
faults are those of faults.tsv (a name, a page, the text and the one in its place); each number, count, name
and link of the lines that a page gained since that revision, changed into a near one; and each two names in
a row of docs/space.md, swapped. It wants the Go of mise.toml in PATH.
"""

import concurrent.futures
import itertools
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
SPACE, WEB, README = "docs/space.md", "docs/web.md", "README.md"
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100".split()
RUN = "Space|Page|Readme|Guide|Length|Width|Token|Say|Told|Description|OnePlace|Subject|Leads"
SKIP = "Browser|Picture|Drawn|NoBox|CopyHolds|ANameStands|ANameCan|Phone"
WORDS = {
    "half a line": "one line",
    "one line": "two lines",
    "two lines": "four lines",
}
WORDS |= {"four lines": "two lines", "Inter": "Literata", "Literata": "Inter"}
WORDS |= {"a slide": "a cover", "a cover": "a slide", "a sheet": "a cover"}
NEAR = {
    "space.within-small": "space.within",
    "space.within": "space.within-small",
    "space.next": "space.within",
    "space.group": "space.part",
    "space.part": "space.group",
    "space.read-row": "space.within-small",
    "edge.rest": "edge.attention",
    "edge.attention": "edge.pressed",
    "edge.pressed": "edge.current",
    "edge.current": "edge.pressed",
    "edge.disabled": "edge.rest",
    "color.border.structure": "color.border.control",
    "color.surface.raised": "color.surface.pressed",
    "color.text.disabled": "color.text.secondary",
    "color.action.primary": "color.action.primary.hover",
    "color.action.destructive.pressed": "color.action.primary.pressed",
    "color.text.inverse": "color.text.primary",
    "color.focus.ring": "color.border.control",
    "edge.gap": "edge.rest",
    "type.strong": "type.label",
    "type.data": "type.body",
    "page.claims": "page.names",
    "page.names": "page.claims",
    "target.least": "mark.choice",
}
FAULTS = pathlib.Path(__file__).with_name("faults.tsv")


def lines():
    """Yield each line that a page gained, with its place."""
    for page in (README, "docs/program.md", SPACE, WEB):
        command = ["git", "diff", "-U0", "--no-color", sys.argv[3], "--", page]
        diff = subprocess.run(
            command, cwd=SOURCE, capture_output=True, text=True, check=True
        )
        number = 0
        for line in diff.stdout.splitlines():
            if start := re.match(r"@@ -\S+ \+(\d+)", line):
                number = int(start[1])
            elif line.startswith("+") and not line.startswith("+++"):
                yield page, number, line[1:]
                number += 1


def near(line):
    """Yield each part of a line that has a near one: its place, the one of before and the one of after."""
    for found in re.finditer(r"(?<![\w.#/`-])\d+(?![\w.]*\w*`)", line):
        yield found.span(), found[0], str(int(found[0]) + 1)
    for found in re.finditer("|".join(rf"\b{w}\b" for w in WORDS), line):
        yield found.span(), found[0], WORDS[found[0]]
    for found in re.finditer(r"`([a-z-]+(?:\.[a-z0-9-]+)+)`", line):
        yield found.span(1), found[1], NEAR.get(found[1], "space.unknown")
    for found in re.finditer(r"\]\(([^)]+)\)", line):
        yield (
            found.span(1),
            found[1],
            found[1] + ("s" if "#" in found[1] else "x"),
        )


def faults():
    """Yield each fault: its name, its page, and the whole text of the page with it."""
    for row in FAULTS.read_text().splitlines():
        what, page, before, after = row.replace("\\n", "\n").split("\t")
        text = (SOURCE / page).read_text()
        assert before in text, what
        yield what, page, text.replace(before, after, 1)
    for page, number, line in lines():
        text = (SOURCE / page).read_text().splitlines()
        assert text[number - 1] == line
        for (start, end), before, after in near(line):
            text[number - 1] = line[:start] + after + line[end:]
            yield f"{number}: {before} > {after}", page, "\n".join(text) + "\n"
    text = (SOURCE / SPACE).read_text()
    names = list(re.finditer(r"`([a-z-]+(?:\.[a-z0-9-]+)+)`", text))
    for one, two in itertools.pairwise(names):
        between = text[one.end() : two.start()]
        if one[1] != two[1] and not re.search(r"\n\n|\n- |\n\|", between):
            swapped = (
                text[: one.start()]
                + two[0]
                + between
                + one[0]
                + text[two.end() :]
            )
            yield f"swapped: {one[1]}, {two[1]}", SPACE, swapped


def plant(job):
    """Return the line that says which tests see one fault."""
    index, (what, page, text) = job
    root = SCRATCH / f"f{index}"
    module = root / "armorer"
    shutil.copytree(
        SOURCE,
        module,
        ignore=shutil.ignore_patterns(".ai-docs", ".claude", "fonts"),
    )
    (module / "fonts").symlink_to(SOURCE / "fonts")
    for beside in SOURCE.parent.iterdir():
        if beside.name not in ("armorer", ".git"):
            (root / beside.name).symlink_to(beside)
    (module / page).write_text(text)
    red, failed = set(), False
    for package in ("docs", "tokens"):
        command = [*CAP, str(SCRATCH / f"{package}.test"), "-test.timeout=60s"]
        command += [f"-test.run={RUN}", f"-test.skip={SKIP}"]
        ran = subprocess.run(
            command, cwd=module / package, capture_output=True, text=True
        )
        red |= set(
            re.findall(
                r"^--- FAIL: (\w+)", ran.stdout + ran.stderr, re.MULTILINE
            )
        )
        failed = failed or ran.returncode != 0
    shutil.rmtree(root)
    state = "red" if red else "ERROR" if failed else "green"
    return f"{state}\t{page}\t{what}\t{', '.join(sorted(red))}"


SCRATCH.mkdir(parents=True, exist_ok=True)
for built in ("docs", "tokens"):
    build = [
        *CAP,
        "go",
        "test",
        "-c",
        "-o",
        str(SCRATCH / f"{built}.test"),
        f"./{built}",
    ]
    subprocess.run(build, cwd=SOURCE, check=True)
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    for result in pool.map(plant, enumerate(faults())):
        print(result, flush=True)
