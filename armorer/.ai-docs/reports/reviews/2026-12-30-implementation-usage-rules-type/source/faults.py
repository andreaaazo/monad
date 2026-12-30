# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer with the draft> <a scratch folder>.

Plants one fault at a time in a copy of armorer with the draft, runs the tests that read the guide and
the styles, and prints those that fail. It wants the Go and the browser of mise.toml in PATH.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
TYPE, WEB, README = "docs/type.md", "docs/web.md", "README.md"
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100".split()
RUN = "Type|Description|OnePlace|Subject|Leads|Pages|Page|Reader|Told|Say|Room|Styles|Token"
SKIP = "CopyHolds|Picture|Browser|Drawn|NoBox"

FAULTS = [
    ("no fault", TYPE, "# Type\n", "# Type\n"),
    ("a style under no face", TYPE, "`type.label`, `type.data` |", "`type.label` |"),
    ("a style of another face", TYPE, "a person | `type.voice`", "a person | `type.code`"),
    ("no style of a cover", TYPE, ", and on a cover `type.claim.unclear` |", " |"),
    ("two names swapped", TYPE, "page, in any medium | `type.title`", "page, in any medium | `type.name`"),
    ("a name left out", TYPE, "| at the top of a page, in any medium | `type.title` |\n", ""),
    (
        "a name twice for another",
        TYPE,
        "| at the top of a page, in any medium | `type.title` |",
        "| over a text of its own, in a row too | `type.heading` |",
    ),
    (
        "a claim for other lines",
        TYPE,
        "two take `type.claim.2`, three `type.claim.3`",
        "two take `type.claim.3`, three `type.claim.2`",
    ),
    (
        "a claim twice for another",
        TYPE,
        "three `type.claim.3`",
        "two `type.claim.2`",
    ),
    (
        "an ink left out",
        TYPE,
        "`color.text.disabled`, `color.text.inverse`, `color.state",
        "`color.text.inverse`, `color.state",
    ),
    (
        "an ink too many",
        TYPE,
        "names a state | `color.state.error`",
        "names a state | `color.text.inverse`, `color.state.error`",
    ),
    ("18 px as 16", TYPE, "has 18 px or more", "has 16 px or more"),
    ("18 px or less", TYPE, "has 18 px or more", "has 18 px or less"),
    ("12 pt as 10", TYPE, "and 12 pt or more", "and 10 pt or more"),
    ("a control of 14 px", TYPE, "may have 16 px", "may have 14 px"),
    (
        "a slide and a cover swapped",
        TYPE,
        "a slide at two thirds, in a window of 1280 px, and a cover at a\n  third",
        "a slide at a third, in a window of 1280 px, and a cover at two\n  thirds",
    ),
    ("a line of 1.4", TYPE, "line height is 1.5", "line height is 1.4"),
    ("a line of 1.5 or less", TYPE, "is 1.5 or more", "is 1.5 or less"),
    ("a line of 1.5 on a cover too", TYPE, "more,** but on a cover", "more,** and on a cover"),
    ("a line of 90 characters", TYPE, "text has 80 characters", "text has 90 characters"),
    ("80 characters at least", TYPE, "characters at most", "characters at least"),
    ("a proof of 32 rem", TYPE, "at most 28 rem", "at most 32 rem"),
    ("28 rem at least", TYPE, "at most 28 rem", "at least 28 rem"),
    ("a token that is not there", TYPE, "level, in `type.data`", "level, in `type.text`"),
    (
        "no row in the readme",
        README,
        "| any of them, with text | [Type](docs/type.md) |\n",
        "",
    ),
    (
        "a rule said again",
        WEB,
        "nothing says so.\n- For two",
        "nothing says so. A value with one line of proof is no claim: it stays in the text.\n"
        "- For two",
    ),
    (
        "a description that joins",
        "tokens/type.tokens.json",
        'a state, a byline."',
        'a state, a byline. It may take color.text.secondary or color.text.disabled."',
    ),
    (
        "one token alone",
        TYPE,
        "- **Only a link is underlined.**",
        "- **Only a link is underlined.** So `type.code` is not.",
    ),
    (
        "a link under the table",
        README,
        "| any of them, with text | [Type](docs/type.md) |\n",
        "",
        "\nWhere a browser draws or prints a slide",
        "\nSee [Type](docs/type.md). Where a browser draws or prints a slide",
    ),
    ("a name in a drawing, as a label", TYPE, "its level | `type.data`", "its level | `type.label`"),
    ("a table that folds elsewhere", WEB, "does under 23 rem", "does under 24 rem"),
    ("a page of 30 rem", WEB, "max-width: 28rem", "max-width: 30rem"),
    ("360 px", WEB, "A page works from 320 px", "A page works from 360 px"),
    ("150%", WEB, "its text at 200%", "its text at 150%"),
    ("turned round: a row", TYPE, "over a text of its own, in", "at the top of a page, in"),
    ("turned round: a slide", TYPE, "On a slide it keeps its\n  size", "On a slide it loses its\n  size"),
    ("turned round: justify", TYPE, "Never justify it", "Always justify it"),
    ("turned round: by size", TYPE, "never by how large", "and by how large"),
    ("turned round: one line", TYPE, "proof is no claim", "proof is a claim"),
]


def plant(number):
    """Return the line that says which tests see one fault."""
    name, file, *changes = FAULTS[number]
    root = SCRATCH / str(number)
    module = root / "armorer"
    shutil.copytree(SOURCE, module, ignore=shutil.ignore_patterns(".ai-docs", ".claude"))
    for beside in SOURCE.parent.iterdir():
        if beside.name not in ("armorer", ".git"):
            (root / beside.name).symlink_to(beside)
    page = module / file
    words = page.read_text()
    for old, new in zip(changes[::2], changes[1::2], strict=True):
        if words.count(old) != 1:
            return f"NOT PLANTED {name}: {words.count(old)} places"
        words = words.replace(old, new)
    page.write_text(words)
    said, failed = "", False
    for package in ("docs", "tokens"):
        command = [*CAP, str(SCRATCH / f"{package}.test"), "-test.timeout=90s"]
        command += [f"-test.run={RUN}", f"-test.skip={SKIP}"]
        ran = subprocess.run(command, cwd=module / package, capture_output=True, text=True)
        said, failed = said + ran.stdout + ran.stderr, failed or ran.returncode != 0
    shutil.rmtree(root)
    red = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)))
    return f"{'red' if red else 'ERROR' if failed else 'green'}\t{name}\t{', '.join(red)}"


SCRATCH.mkdir(parents=True, exist_ok=True)
for built in ("docs", "tokens"):
    build = [*CAP, "go", "test", "-c", "-o", str(SCRATCH / f"{built}.test"), f"./{built}"]
    subprocess.run(build, cwd=SOURCE, check=True)
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    for line in pool.map(plant, range(len(FAULTS))):
        print(line, flush=True)
