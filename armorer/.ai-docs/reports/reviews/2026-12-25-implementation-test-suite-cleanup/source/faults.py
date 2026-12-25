# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed each fault in a scratch copy, on the tests as they were and as they are, and compare.

python3 faults.py COPY AUDIT PATCH RESULTS SECONDS

COPY is a clone at the commit before the change, PATCH the diff of the tests. AUDIT is the folder
`.ai-docs/reports/quality/2026-12-25-armorer/source/`, whose lists and runner it uses: until that
audit is in the default branch, take it from the branch `docs/audit-the-armorer-tests`. One fault at
a time, since each edits files that the tests read. It stops after SECONDS, and starts again where
it stopped.
"""

import json
import os
import re
import subprocess
import sys
import time

copy, audit, patch, results, budget = *sys.argv[1:5], float(sys.argv[5])
sys.argv = ["", copy, "written", results, "0"]
sys.dont_write_bytecode = True
sys.path.insert(0, audit)
import run_written as runner  # noqa: E402
import written as first  # noqa: E402
from written import DROP, RESOLVER, T, signed  # noqa: E402

README, VIEWS = "README.md", "tokens/armorer.views.schema.json"
MEDIA = '{"wide", "narrow", "sheet", "slide", "cover"}'
readme = open(os.path.join(copy, "armorer", README), encoding="utf-8").read()


def text(old, new, file=README):
    return [("text", file, old, new)]


def choice(name, contexts, place=4):
    whole = json.load(
        open(os.path.join(copy, "armorer", RESOLVER), encoding="utf-8")
    )
    order = whole["resolutionOrder"]
    order.insert(place + 1, {"$ref": f"#/modifiers/{name}"})
    body = {
        "contexts": contexts,
        "default": next(iter(contexts)),
        "description": "x",
    }
    return [
        ("json", RESOLVER, ["modifiers", name], body),
        ("json", RESOLVER, ["resolutionOrder"], order),
    ]


def named(name, new):
    path = ["properties", "views", "items", "properties", "input", "properties"]
    schema = json.load(
        open(os.path.join(copy, "armorer", VIEWS), encoding="utf-8")
    )
    for part in path:
        schema = schema[part]
    old = [("json", VIEWS, [*path, name], DROP)]
    return (
        old
        if new is None
        else [*old, ("json", VIEWS, [*path, new], schema[name])]
    )


# Each edit is (id, what changes, whether the files are generated again, edits). The ids: V, the
# views that the tests read; N, the names of the choices; S, the selectors; L, the links; H, a
# change that no test should see. Then the faults of the audit that the seven tests had seen.
FAULTS = [
    (
        "V01",
        "a fourth choice of the document, of two empty contexts",
        True,
        choice("density", {"full": [], "low": []}),
    ),
    (
        "V02",
        "the same, before the others",
        True,
        choice("density", {"full": [], "low": []}, 0),
    ),
    (
        "V03",
        "a medium more, with no file",
        True,
        [("json", RESOLVER, "modifiers.medium.contexts.poster".split("."), [])],
    ),
    (
        "V04",
        "the document loses the context product",
        True,
        [
            (
                "json",
                RESOLVER,
                "modifiers.context.contexts.product".split("."),
                DROP,
            )
        ],
    ),
    (
        "V05",
        "the tests forget the cover",
        False,
        [signed(MEDIA, MEDIA.replace(', "cover"', ""))],
    ),
    (
        "V06",
        "the tests forget the wide window",
        False,
        [signed(MEDIA, MEDIA.replace('"wide", ', ""))],
    ),
    (
        "V07",
        "the tests read a sheet twice and no cover",
        False,
        [signed(MEDIA, MEDIA.replace("cover", "sheet"))],
    ),
    (
        "V08",
        "the tests read a sheet twice",
        False,
        [signed(MEDIA, MEDIA.replace('"sheet"', '"sheet", "sheet"'))],
    ),
    (
        "V09",
        "the tests read the full motion twice",
        False,
        [signed('{"full", "reduced"} {', '{"full", "full"} {')],
    ),
    (
        "V10",
        "the tests forget the reduced motion",
        False,
        [signed('{"full", "reduced"} {', '{"full"} {')],
    ),
    (
        "V11",
        "the tests read a medium that the document has not",
        False,
        [signed(MEDIA, MEDIA.replace('"cover"', '"cover", "poster"'))],
    ),
    (
        "V12",
        "the tests forget the motion in the input",
        False,
        [signed('\t\t"motion": shown.motion,\n', "")],
    ),
    *(
        (
            f"N{n}1",
            f"the schema of the views does not name {name}",
            False,
            named(name, None),
        )
        for n, name in enumerate(("theme", "context", "medium"), 1)
    ),
    *(
        (
            f"N{n}2",
            f"the schema of the views names {name} by another word",
            False,
            named(name, name + "s"),
        )
        for n, name in enumerate(("theme", "context", "medium"), 1)
    ),
    (
        "N42",
        "the schema of the views gives nothing for theme",
        False,
        [
            (
                "json",
                VIEWS,
                [
                    "properties",
                    "views",
                    "items",
                    "properties",
                    "input",
                    "properties",
                    "theme",
                ],
                None,
            )
        ],
    ),
    (
        "N41",
        "the words of context change in the schema",
        False,
        text("Take evidence, unless", "Take evidence unless", VIEWS),
    ),
    (
        "S01",
        "the ring on :focus",
        False,
        text(".filled:focus-visible {", ".filled:focus {"),
    ),
    (
        "S02",
        "a selection with no :root",
        False,
        text(":root ::selection {", "::selection {"),
    ),
    (
        "S03",
        "a selection beside :root",
        False,
        text(":root ::selection {", ":root::selection {"),
    ),
    (
        "S04",
        "pressed becomes hovered",
        False,
        text(".button:active {", ".button:hover {"),
    ),
    (
        "S05",
        "hovered becomes focused",
        False,
        text(".filled:hover {", ".filled:focus-within {"),
    ),
    (
        "S06",
        "pressed on every element",
        False,
        text(".filled:active {", ":active {"),
    ),
    (
        "S07",
        "a disabled field only when it is required",
        False,
        [
            (
                "first",
                README,
                "\n.field:disabled {",
                "\n.field:disabled:required {",
            )
        ],
    ),
    (
        "S08",
        "a disabled field left out",
        False,
        [
            (
                "first",
                README,
                ".button:disabled,\n.field:disabled {",
                ".button:disabled {",
            )
        ],
    ),
    (
        "S09",
        "a disabled field left out in forced colours",
        False,
        text(
            "  .button:disabled,\n  .field:disabled {", "  .button:disabled {"
        ),
    ),
    (
        "S10",
        "the placeholder of every input",
        False,
        text(".field::placeholder {", "input::placeholder {"),
    ),
    (
        "S11",
        "a rule more, the first of all",
        False,
        text("```css\na {", "```css\na:visited {\n  color: red;\n}\n\na {"),
    ),
    (
        "S12",
        "a rule more, the last of all",
        False,
        text(
            "```\n\n- A link takes",
            "\n.button:invalid { opacity: 0; }\n```\n\n- A link takes",
        ),
    ),
    (
        "S13",
        "a selector more in a list",
        False,
        text("a {\n  color: inherit;", "a,\na:hover {\n  color: inherit;"),
    ),
    (
        "S14",
        "a rule more on one line, in print",
        False,
        text(
            "  @media print {\n    .part {",
            "  @media print {\n    .part:target { opacity: 0; }\n    .part {",
        ),
    ),
    (
        "S15",
        "a rule written twice",
        False,
        text(
            ".filled:hover {",
            ".filled:hover {\n  opacity: 1;\n}\n\n.filled:hover {",
        ),
    ),
    (
        "S16",
        "a rule nested in another",
        False,
        text(
            "  print-color-adjust: exact;\n}\n\n.filled:hover",
            "  print-color-adjust: exact;\n\n  &:checked {\n    opacity: 0;\n  }\n}\n\n.filled:hover",
        ),
    ),
    (
        "S20",
        "pressed gives way to hovered",
        False,
        text(
            ".filled:hover {\n  background-color: var(--color-action-primary-hover);\n}\n\n.filled:active {\n  background-color: var(--color-action-primary-pressed);\n}",
            ".filled:active {\n  background-color: var(--color-action-primary-pressed);\n}\n\n.filled:hover {\n  background-color: var(--color-action-primary-hover);\n}",
        ),
    ),
    (
        "S17",
        "a rule more with no colon in its selector",
        False,
        text(
            ".field::placeholder {",
            ".ghost {\n  opacity: 0;\n}\n\n.field::placeholder {",
        ),
    ),
    (
        "S18",
        "a placeholder in the ink of what is disabled",
        False,
        text("var(--color-text-placeholder)", "var(--color-text-disabled)"),
    ),
    (
        "S19",
        "the ground of @page is another role",
        False,
        text(
            "@page { background-color: var(--color-surface-page); }",
            "@page { background-color: var(--color-surface-raised); }",
        ),
    ),
    (
        "L90",
        "the heading On paper has another name",
        False,
        text("### On paper", "### In print"),
    ),
    (
        "L91",
        "the link to On paper names no heading",
        False,
        text("](#on-paper)", "](#on-papers)"),
    ),
    (
        "L92",
        "the link to On paper names the end of a heading",
        False,
        text("](#on-paper)", "](#paper)"),
    ),
    (
        "L93",
        "a link to a heading of a file that is not there",
        False,
        [("first", README, "](CHANGELOG.md)", "](CHANGES.md#unreleased)")],
    ),
    (
        "L94",
        "a link to nothing at the end",
        False,
        text(
            "result.\n\n## What comes next",
            "result. See [more](docs/more.md).\n\n## What comes next",
        ),
    ),
    (
        "H01",
        "two rules that do not meet change place",
        False,
        text(
            ".filled:focus-visible {\n  outline: 2px solid var(--color-focus-ring);\n  outline-offset: 2px;\n}\n\n",
            "",
        )
        + text(
            "a {\n  color: inherit;\n}\n\n",
            "a {\n  color: inherit;\n}\n\n.filled:focus-visible {\n  outline: 2px solid var(--color-focus-ring);\n  outline-offset: 2px;\n}\n\n",
        ),
    ),
    (
        "H02",
        "two selectors of a list change place",
        False,
        [
            (
                "first",
                README,
                ".button:disabled,\n.field:disabled {",
                ".field:disabled,\n.button:disabled {",
            )
        ],
    ),
    (
        "H03",
        "a link to a heading of ours, by its name",
        False,
        text(
            "result.\n\n## What comes next",
            "result. See [first](#foundations).\n\n## What comes next",
        ),
    ),
    (
        "H04",
        "a free section says the same in other words",
        False,
        text(
            "Record where they hesitate or misread the\nresult.",
            "Write down where they stop or misread the\nresult.",
        ),
    ),
    (
        "H05",
        "the media stand in another order in the tests",
        False,
        [signed(MEDIA, '{"cover", "wide", "narrow", "sheet", "slide"}')],
    ),
]
FAULTS += [
    (
        "W01",
        "the advice on the context turned round, in both places",
        False,
        text("Take evidence, unless", "Take evidence, if")
        + text("Take evidence, unless", "Take evidence, if", VIEWS),
    ),
    (
        "W02",
        "the lightness of a color turned round",
        False,
        text(
            "The lightness, from black to white.",
            "The lightness, from white to black.",
            VIEWS,
        ),
    ),
    (
        "W03",
        "three advices of a page turned round",
        False,
        text(
            "Nothing goes inside a Brand section",
            "Anything goes inside a Brand section",
        )
        + text("never with `color-scheme`", "or with `color-scheme`")
        + text("Never take a ring away", "Take a ring away"),
    ),
    (
        "S21",
        "a rule more after another, on its line",
        False,
        text(
            "var(--color-action-primary-pressed);\n}",
            "var(--color-action-primary-pressed);\n} .part:hover { opacity: 0; }",
        ),
    ),
    (
        "L95",
        "the link to On paper names the start of a heading",
        False,
        text("](#on-paper)", "](#on)"),
    ),
    (
        "L96",
        "every link is taken away",
        False,
        [
            ("first", README, link[0], "]")
            for link in re.finditer(r"\]\(([^)]+)\)", readme)
        ],
    ),
]
for number, link in enumerate(re.finditer(r"\]\(([^)]+)\)", readme), 1):
    start = readme.rfind("\n", 0, link.start()) + 1
    end = readme.find("\n", link.end())
    line = readme[start:end]
    broken = line.replace(link[0], "](nowhere/" + link[1].strip("#") + ")")
    if readme.count(line) == 1 and line.count(link[0]) == 1:
        FAULTS.append(
            (
                f"L{number:02}",
                f"link {number} leads to nothing: {link[1]}",
                False,
                text(line, broken),
            )
        )
    else:
        print("not alone on its line:", number, link[0])

AUDIT = {
    "written": "D17",
    "written2": "E01 E02 E03 E04 E05 E06 E09 E10 E11",
    "written3": "X02",
    "written6": "Q16 Q35",
    "written9": "Q63",
}
for name, ids in AUDIT.items():
    module = __import__(name)
    for fault in module.FAULTS:
        if fault[0] in ids.split():
            FAULTS.append((fault[0], fault[2], fault[3], fault[4]))

if __name__ == "__main__":
    module, began = runner.module, time.time()
    known = set()
    if os.path.exists(results):
        known = {
            (row["id"], row["tests"])
            for row in map(json.loads, open(results, encoding="utf-8"))
        }
    git = ["git", "-C", copy]
    for tests in ("before", "after"):
        subprocess.run([*git, "checkout", "--quiet", "--", "."], check=True)
        if tests == "after":
            subprocess.run([*git, "apply", patch], check=True)
        for name, change, regen, edits in FAULTS:
            if (name, tests) in known or time.time() - began > budget:
                continue
            row = {
                **runner.run((name, "", change, regen, edits)),
                "tests": tests,
            }
            with open(results, "a", encoding="utf-8") as file:
                file.write(json.dumps(row) + "\n")
    subprocess.run([*git, "checkout", "--quiet", "--", "."], check=True)
    print(round(time.time() - began), "s", len(FAULTS), "faults")
