# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer with the change> <a scratch folder>.

Plants one fault at a time in a copy of armorer with the change, runs the tests that read the guide and
the tokens, and prints those that fail. It wants the Go and the browser of mise.toml in PATH.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
MOTION, WEB, README, RESOLVER = (
    "docs/motion.md",
    "docs/web.md",
    "README.md",
    "tokens/armorer.resolver.json",
)
MOVING, CONSTANT = (
    "tokens/motion/moving.tokens.json",
    "tokens/motion/constant.tokens.json",
)
PRODUCT = """        "product": [
          {
            "$ref": "context/product.tokens.json"
          },
          {
            "$ref": "motion/moving.tokens"""
CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 100".split()
RUN = (
    "Motion|Description|OnePlace|Subject|Leads|Pages|Page|Told|Say|Token|InTime"
)
RULES = "|BrowserKeepsTheRules|RulesOfTheWebPage"
SKIP = "CopyHolds|Picture|BrowserGives|BrowserReads|Drawn|NoBox"

FAULTS = [
    ("no fault", MOTION, "# Motion\n", "# Motion\n"),
    ("a value of the page", MOTION, "240 ms, 160 ms", "250 ms, 160 ms"),
    ("a value of the token", MOVING, '"value": 240', '"value": 250'),
    ("a start of the token", MOVING, '"value": 17', '"value": 18'),
    (
        "a row left out",
        MOTION,
        "| `motion.line.width`, `motion.line.clearance` | 1 px, 4 px | 1 px, 4 px |\n",
        "",
    ),
    (
        "a name twice for another",
        MOTION,
        "| `motion.line.width`, `motion",
        "| `motion.line.rest.1`, `motion",
    ),
    ("a value too few", MOTION, "| 0 ms, 0 ms, 100 ms |", "| 0 ms, 100 ms |"),
    (
        "the two doses swapped",
        MOTION,
        "| 1 px, 4 px, 10 px | 8 px, 17 px, 28 px |",
        "| 8 px, 17 px, 28 px | 1 px, 4 px, 10 px |",
    ),
    (
        "the two heads swapped",
        MOTION,
        "| Still: Evidence, and less motion | Moving: Product and Brand |",
        "| Moving: Product and Brand | Still: Evidence, and less motion |",
    ),
    (
        "a token that the page has not",
        CONSTANT,
        '      "rest": {',
        '      "gap": {"$description": "A gap.", "$value": {"unit": "px", "value": 9}},\n      "rest": {',
    ),
    (
        "Product still in the data",
        RESOLVER,
        PRODUCT,
        PRODUCT.replace("moving", "still"),
    ),
    (
        "Evidence moves in the words",
        MOTION,
        "Product and Brand move, and Evidence is still.",
        "Product, Brand and Evidence move.",
    ),
    (
        "another curve",
        MOTION,
        "cubic-bezier(0.2, 0.7,",
        "cubic-bezier(0.2, 0.8,",
    ),
    ("a wait", MOTION, "and no wait.", "and a wait of 100 ms."),
    ("300 ms as 400", MOTION, "over 300 ms", "over 400 ms"),
    ("200 ms as 300", MOTION, "over 200 with", "over 300 with"),
    (
        "at least 300 ms",
        MOTION,
        "nothing lasts over 300",
        "nothing lasts under 300",
    ),
    (
        "a transition left out",
        MOTION,
        "`motion.leave` or `motion.fade`, and never",
        "and never",
    ),
    (
        "the two colours swapped",
        MOTION,
        "takes `color.mark.change`, and one that stays `color.border.structure`",
        "takes `color.border.structure`, and one that stays `color.mark.change`",
    ),
    (
        "a dialog with the edge of a control",
        MOTION,
        "in `color.border.layer.front`",
        "in `color.border.control`",
    ),
    ("a dialog as thin as at rest", MOTION, "`edge.attention`", "`edge.rest`"),
    (
        "the lines of a dialog where they start",
        MOTION,
        "it, to `motion.line.rest.2`",
        "it, to `motion.line.start.2`",
    ),
    (
        "the choice of who asks nothing",
        MOTION,
        "the choice\n  `reduced`",
        "the choice\n  `full`",
    ),
    (
        "no fade with less motion",
        MOTION,
        "rest, by `motion.fade`:",
        "rest, by `motion.arrive`:",
    ),
    (
        "the room by the width",
        MOTION,
        "`motion.line.clearance` what",
        "`motion.line.width` what",
    ),
    (
        "Evidence has the lines",
        MOTION,
        "In Product and in Brand. What",
        "In Product and in Evidence. What",
    ),
    (
        "a dialog with its two parts swapped",
        MOTION,
        "as thick as\n  `edge.attention`",
        "as thick as\n  `motion.line.rest.2`",
        "to `motion.line.rest.2` and",
        "to `edge.attention` and",
    ),
    (
        "the room said by the wrong name",
        MOTION,
        "`motion.line.start` and `motion.line.rest.3`\n  say when, and `motion.line.clearance`",
        "`motion.line.clearance` and `motion.line.start`\n  say when, and `motion.line.rest.3`",
    ),
    (
        "the start and the rest swapped",
        MOTION,
        "each `motion.line.start` is",
        "each `motion.line.rest` is",
        "same as its `motion.line.rest`",
        "same as its `motion.line.start`",
    ),
    (
        "the choice and its group swapped",
        MOTION,
        "the choice\n  `reduced` of `motion`",
        "the choice\n  `motion` of `reduced`",
    ),
    (
        "a dialog on another ground",
        MOTION,
        "is `color.surface.page`",
        "is `color.surface.raised`",
    ),
    (
        "another setting of a program",
        MOTION,
        "it is `reduced-motion`",
        "it is `less-motion`",
    ),
    (
        "another setting",
        MOTION,
        "`prefers-reduced-motion`",
        "`prefers-less-motion`",
    ),
    (
        "a link under the table",
        README,
        "| a web page or a program, where something changes | [Motion](docs/motion.md) |\n",
        "",
        "\nWhere a browser draws or prints a slide",
        "\nSee [Motion](docs/motion.md). Where a browser draws or prints a slide",
    ),
    (
        "a rule of one token",
        MOTION,
        "- **An error has",
        "- A line is as wide as `motion.line.width`.\n- **An error has",
    ),
    (
        "a description said again",
        MOTION,
        "- **An error has",
        "- It keeps the space from the nearest letter, icon, focus ring or edge.\n- **An error has",
    ),
    (
        "the old words of the README",
        README,
        "in a window alone, what came or went.",
        "from the edge of what changed to the far side of the line.",
    ),
    (
        "a heading that is not there",
        MOTION,
        "(#who-sees-them-move)",
        "(#who-sees-it-move)",
    ),
    (
        "the rule of the backdrop left out",
        WEB,
        "dialog::backdrop {\n  background-color: transparent;\n}\n",
        "",
    ),
    (
        "the backdrop in black",
        WEB,
        "dialog::backdrop {\n  background-color: transparent;",
        "dialog::backdrop {\n  background-color: rgb(0 0 0 / 0.1);",
    ),
    (
        "the backdrop by another state",
        WEB,
        "dialog::backdrop {",
        "dialog:open::backdrop {",
    ),
    (
        "the link to the rule of the backdrop",
        MOTION,
        "(web.md#links-and-native-controls)",
        "(web.md#links-and-controls)",
    ),
    (
        "the link to the lines of a dialog",
        WEB,
        "(motion.md#how-they-close)",
        "(motion.md#how-it-closes)",
    ),
    (
        "turned round: the edge of a dialog fades",
        MOTION,
        "neither travels nor fades",
        "travels and fades",
    ),
    (
        "turned round: the context wins",
        MOTION,
        "and the setting\n  wins",
        "and the context\n  wins",
    ),
    (
        "turned round: measured first",
        MOTION,
        "**First the page settles",
        "**Last the page settles",
    ),
    (
        "turned round: 0 asks for less",
        MOTION,
        "portal: 1 asks for less",
        "portal: 0 asks for less",
    ),
    (
        "turned round: a slide moves",
        MOTION,
        "**Nothing moves on a cover, on a slide",
        "**All moves on a cover, on a slide",
    ),
    (
        "turned round: words travel",
        MOTION,
        "and no word does.**",
        "and each word does.**",
    ),
    (
        "turned round: a menu has lines",
        MOTION,
        "a dialog closes | no line |",
        "a dialog closes | three lines |",
    ),
    (
        "turned round: grounds",
        MOTION,
        "as borders, never as grounds",
        "as grounds, never as borders",
    ),
    (
        "turned round: a switch",
        MOTION,
        "and add no switch of your\n  own",
        "and add a switch of your\n  own",
    ),
    (
        "turned round: a line at rest",
        MOTION,
        "one that passes is not\n  drawn",
        "one that passes is\n  drawn",
    ),
]


def plant(number):
    """Return the line that says which tests see one fault."""
    name, file, *changes = FAULTS[number]
    root = SCRATCH / str(number)
    module = root / "armorer"
    shutil.copytree(
        SOURCE, module, ignore=shutil.ignore_patterns(".ai-docs", ".claude")
    )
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
        command += [
            f"-test.run={RUN}{RULES if file == WEB else ''}",
            f"-test.skip={SKIP}",
        ]
        ran = subprocess.run(
            command, cwd=module / package, capture_output=True, text=True
        )
        said, failed = (
            said + ran.stdout + ran.stderr,
            failed or ran.returncode != 0,
        )
    shutil.rmtree(root)
    red = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)))
    return f"{'red' if red else 'ERROR' if failed else 'green'}\t{name}\t{', '.join(red)}"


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
    for line in pool.map(plant, range(len(FAULTS))):
        print(line, flush=True)
