# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: mutants.py <the folder armorer with the change> <a scratch folder> <a git revision>.

Lists from the diff with that revision each number, each name between backticks, each context and each
link of the lines that a page gained, changes one at a time into a near one, swaps each two names in a row of
docs/motion.md, and prints what each test sees.
It wants the Go and the browser of mise.toml in PATH.
"""

import concurrent.futures
import itertools
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
PAGES = [
    "README.md",
    "CHANGELOG.md",
    "docs/motion.md",
    "docs/web.md",
    "docs/program.md",
]
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100".split()
RUN = "Motion|Description|OnePlace|Subject|Leads|Pages|Page|Told|Say|Token|Link|Name|InTime"
SKIP = "CopyHolds|Picture|Browser|Drawn|NoBox|Slide"
SWAPPED = "docs/motion.md"
NEAR = {
    "motion.arrive": "motion.leave",
    "motion.leave": "motion.arrive",
    "motion.fade": "motion.arrive",
    "motion.line.start": "motion.line.rest",
    "motion.line.start.1": "motion.line.rest.1",
    "motion.line.start.2": "motion.line.rest.2",
    "motion.line.start.3": "motion.line.rest.3",
    "motion.line.rest": "motion.line.start",
    "motion.line.rest.1": "motion.line.start.1",
    "motion.line.rest.2": "motion.line.start.2",
    "motion.line.rest.3": "motion.line.rest.1",
    "motion.line.width": "motion.line.clearance",
    "motion.line.clearance": "motion.line.width",
    "color.mark.change": "color.mark.choice",
    "color.border.structure": "color.border.control",
    "color.border.layer.front": "color.border.control",
    "edge.attention": "edge.pressed",
    "color.surface.page": "color.surface.raised",
    "reduced-motion": "less-motion",
    "org.freedesktop.appearance": "org.gnome.desktop.interface",
    "motion": "medium",
    "reduced": "full",
    "prefers-reduced-motion": "prefers-less-motion",
}
CONTEXTS = {"Evidence": "Product", "Product": "Evidence", "Brand": "Evidence"}


def lines():
    """Yield each line that a page gained, with its place."""
    for page in PAGES:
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


def mutants():
    """Yield no change, then each: a page, a line, the text of before and the one of after."""
    page, number, line = next(lines())
    yield page, number, line, line, "no change"
    for page, number, line in lines():
        for found in re.finditer(
            r"(?<![\w.#/`-])\d+(?:\.\d+)?(?![\w.]*\w*`)", line
        ):
            value = found[0]
            near = (
                f"{float(value) + 0.1:.1f}"
                if "." in value
                else str(int(value) + 1)
            )
            yield (
                page,
                number,
                line,
                line[: found.start()] + near + line[found.end() :],
                value,
            )
        for found in re.finditer(r"`([a-z-]+(?:\.[a-z0-9]+)*)`", line):
            if found[1] in NEAR:
                after = f"{line[: found.start(1)]}{NEAR[found[1]]}{line[found.end(1) :]}"
                yield page, number, line, after, found[1]
        for found in re.finditer("|".join(CONTEXTS), line):
            after = f"{line[: found.start()]}{CONTEXTS[found[0]]}{line[found.end() :]}"
            yield page, number, line, after, found[0]
        for found in re.finditer(r"\]\(([^)]+)\)", line):
            path, _, heading = found[1].partition("#")
            near = f"{path}#{heading}s" if heading else f"{path}x"
            yield (
                page,
                number,
                line,
                line[: found.start(1)] + near + line[found.end(1) :],
                found[1],
            )


def swaps():
    """Yield each two names that stand one after the other in a sentence, a row or an item, swapped."""
    text = (SOURCE / SWAPPED).read_text()
    names = list(re.finditer(r"`([a-z-]+(?:\.[a-z0-9-]+)*)`", text))
    for first, second in itertools.pairwise(names):
        between = text[first.end() : second.start()]
        if first[1] != second[1] and not re.search(r"\n\n|\n- |\n\|", between):
            after = (
                text[: first.start()]
                + second[0]
                + between
                + first[0]
                + text[second.end() :]
            )
            yield (
                SWAPPED,
                text.count("\n", 0, first.start()) + 1,
                None,
                after,
                f"{first[1]}, {second[1]}",
            )


def plant(job):
    """Return the line that says which tests see one change."""
    index, (page, number, before, after, what) = job
    root = SCRATCH / f"m{index}"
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
    if before is not None:
        text = (module / page).read_text().splitlines()
        assert text[number - 1] == before
        text[number - 1] = after
        after = "\n".join(text) + "\n"
    (module / page).write_text(after)
    red, failed = set(), False
    for package in ("docs", "tokens"):
        command = [*CAP, str(SCRATCH / f"{package}.test"), "-test.timeout=60s"]
        command += [f"-test.run={RUN}", f"-test.skip={SKIP}|{COSTLY}"]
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
    return f"{state}\t{page}:{number}\t{what}\t{', '.join(sorted(red))}"


COSTLY = "WideAsAPhone|ANameStands|ANameCan"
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
jobs = list(enumerate(itertools.chain(mutants(), swaps())))
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    for result in pool.map(plant, jobs):
        print(result, flush=True)
