# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one near fault at a time in a copy of armorer/, and say which tests fail.

mise exec -- /usr/bin/python3 -I <this file> ., from armorer/.
"changelog" edits the changelog, "helper" and "grammar" the code of the tests.
The control and the two marked "right" must stay green. The two marked "passes" are left to a
review, and .ai-docs/code/tokens.md says so.
"""

import os
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

SOURCE = sys.argv[1]
CHANGELOG = "CHANGELOG.md"
TESTS = "tokens/tokens_test.go"
LAST = "one of 1200 by 630."
SIDES = r"(\.(height|width))?|"
WORDS = "{shown.theme, shown.context, shown.medium}"
KEPT = 'if standing && strings.HasPrefix(name, "choice.")'
ENDS = 'strings.ContainsAny(line[:1], "-#")'


def entry(title, text):
    return ("### Changed\n", f"### {title}\n\n{text}\n\n### Changed\n")


def newer(title, text):
    return (
        "## [Unreleased]\n",
        f"## [Unreleased]\n\n### {title}\n\n{text}\n\n## [0.1.0]\n",
    )


CHANGELOG_FAULTS = {
    "a value with a digit": (LAST, LAST[:-1] + "; `narrow-1`."),
    "a value with a capital": (LAST, LAST[:-1] + "; `Narrow`."),
    "a value of two words": (LAST, LAST[:-1] + "; `narrow phone`."),
    "a choice with a hyphen": (
        "- The choice `medium`:",
        "- The choice `high-density`: `on`.\n- The choice `medium`:",
    ),
    "the extra value first": ("`medium`: `wide`", "`medium`: `narrow`, `wide`"),
    "the extra value on a later line": (
        "a page of A4",
        "`narrow`, a page of A4",
    ),
    "a value that is none, under Deprecated": entry(
        "Deprecated", "- The choice `medium`: `narrow` goes."
    ),
    "a value of another choice, under Fixed": entry(
        "Fixed", "- The choice `theme`: `slide` is right."
    ),
    "right: a value that stands, under Fixed": entry(
        "Fixed", "- The choice `medium`: `slide` is wider."
    ),
    "right: a value added again": newer(
        "Added", "- The choice `medium`: `slide`."
    ),
    "a value removed in a newer release": newer(
        "Removed", "- The choice `medium`: `slide`."
    ),
    "an extra value on a line with no indent": (
        "`theme`: `light` or `dark`.",
        "`theme`: `light`, `dark`\nor `auto`.",
    ),
    "passes: a whole choice under Removed": entry(
        "Removed", "- The choice `context`."
    ),
    "passes: an entry that starts otherwise": entry(
        "Security", "- The new choice `density`: `high`."
    ),
    "a value in the entry of no choice": (
        "`cover`, one of 1200 by 630.",
        "one of 1200 by 630.\n- `cover` is a value too.",
    ),
}
HELPER_FAULTS = {
    "every line keeps the choice": (
        '\t\t\tchoice = ""\n\t\tdefault:',
        '\t\t\tchoice += ""\n\t\tdefault:',
    ),
    "the entry anywhere in the line": ('"^- The choice', '"The choice'),
    "a line with no indent ends the entry": (
        ENDS,
        r'!strings.ContainsAny(line[:1], " \n")',
    ),
    "an empty line ends the entry": (
        ENDS,
        r'strings.ContainsAny(line[:1], "-#\n")',
    ),
    "a heading does not end the entry": (ENDS, 'strings.HasPrefix(line, "-")'),
    "an item does not end the entry": (ENDS, 'strings.HasPrefix(line, "#")'),
    "the choices read under Added alone": (
        "strings.Split(choicesByName(changelog)",
        "strings.Split(changelog",
    ),
    "small letters alone for a choice": (
        'choice `([^`]+)`"',
        'choice `([a-z]+)`"',
    ),
    "small letters alone for a value": ('"`([^`.]+)`"', '"`([a-z]+)`"'),
    "letters and digits for a value": (
        '"`([^`.]+)`"',
        '"`([A-Za-z0-9-]+)`"',
    ),
    "a token is a value too": ('"`([^`.]+)`"', '"`([^`]+)`"'),
    "a value without its choice": ('"`choice."+choice+".$1`"', '"`choice.$1`"'),
    "the head stays in the line": (
        "\t\t\tline = strings.TrimPrefix(line, head[0])\n",
        "",
    ),
    "what is removed stands": (
        KEPT,
        KEPT.replace("standing", "(standing || !standing)"),
    ),
    "the tokens stand as choices": (KEPT, "if standing"),
    "no order": ("\tslices.Sort(choices)\n\n", ""),
    "the choices out of the names": ("(?:choice|color|", "(?:color|"),
}
GRAMMAR_FAULTS = {
    "no height": (SIDES, r"(\.(width))?|"),
    "no width": (SIDES, r"(\.(height))?|"),
    "any side": (SIDES, r"(\.[a-z]+)?|"),
    "a theme in a name": (WORDS, "{shown.context, shown.medium}"),
    "a context in a name": (WORDS, "{shown.theme, shown.medium}"),
    "a medium in a name": (WORDS, "{shown.theme, shown.context}"),
    "a theme in the name of a colour": (
        "return slices.Contains(hues, part) || slices",
        'return slices.Contains(hues, part) || !strings.HasPrefix(name, "color.") && slices',
    ),
    "a side for a mark": (r"|mark\.[a-z]+)$", r"|mark\.[a-z]+(\.[a-z]+)?)$"),
    "a layout with no part": (r"layout\.[a-z]+(", r"layout(\.[a-z]+)?("),
}
FAULTS = [("control", TESTS, ("", ""))]
for group, name, faults in (
    ("changelog", CHANGELOG, CHANGELOG_FAULTS),
    ("helper", TESTS, HELPER_FAULTS),
    ("grammar", TESTS, GRAMMAR_FAULTS),
):
    FAULTS += [
        (f"{group}: {title}", name, edit) for title, edit in faults.items()
    ]


def run(fault):
    title, name, (old, new) = fault
    with tempfile.TemporaryDirectory() as parent:
        copy = os.path.join(parent, "armorer")
        shutil.copytree(
            SOURCE,
            copy,
            ignore=shutil.ignore_patterns(
                ".ai-docs", ".claude", ".agents", ".codex", "fonts"
            ),
        )
        path = os.path.join(copy, name)
        with open(path, encoding="utf-8") as file:
            text = file.read()
        assert old in text, title
        with open(path, "w", encoding="utf-8") as file:
            file.write(text.replace(old, new, 1))
        output = subprocess.run(
            ["go", "test", "./tokens"],
            cwd=copy,
            capture_output=True,
            text=True,
            check=False,
        )
    failed = sorted(
        line.split()[2]
        for line in output.stdout.splitlines()
        if line.startswith("--- FAIL")
    )
    if output.returncode and not failed:
        sys.exit(f"{title}: no test ran\n{output.stdout}{output.stderr}")
    return f"{'red  ' if failed else 'green'} {title} -> {', '.join(failed) or 'no test'}"


with ThreadPoolExecutor(6) as pool:
    print(*pool.map(run, FAULTS), sep="\n")
