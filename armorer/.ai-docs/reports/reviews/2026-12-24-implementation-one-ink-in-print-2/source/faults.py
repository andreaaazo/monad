# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

source, scratch = (pathlib.Path(path).resolve() for path in sys.argv[1:])
scratch.mkdir(parents=True, exist_ok=True)
README = "README.md"
CHANGES = "CHANGELOG.md"
RESOLVER = "tokens/armorer.resolver.json"
SHEET = "tokens/generated/armorer.css"
STATES = ("error", "info", "success", "warning")
INK = "var(--color-text-primary)"
PART = "@media print {\n  .part {"
KEPT = '`@media print`, on `:root` and\n  `[data-context="brand"]`'
LINES = "".join(f"      --color-state-{state}: {INK};\n" for state in STATES)
RULE = f'  @media print {{\n    :root,\n    [data-context="brand"] {{\n{LINES}    }}\n  }}\n'
DARK = '  @media print {\n    [data-theme="dark"] {\n      color-scheme: only light !important;\n    }\n  }\n'
LAST = "    color: var(--color-text-primary);\n  }\n}\n"


def other(text, old, new):
    assert old in text, old
    return text, text.replace(old, new)


FAULTS = {
    "control: nothing changed": (README, "", ""),
    "part: screen in place of print": (README, *other(PART, "print", "screen")),
    "part: on every medium": (README, *other(PART, "print", "all")),
    "part: only in forced colours": (
        README,
        *other(PART, "print", "print and (forced-colors: active)"),
    ),
    "part: another class": (README, *other(PART, ".part", ".parts")),
    "part: all the page": (README, *other(PART, ".part", ":root")),
    "part: its children alone": (README, *other(PART, ".part", ".part > *")),
    "part: all that is inside": (
        README,
        *other(PART, ".part", ".part,\n  .part *"),
    ),
    "kept: on a screen": (README, *other(KEPT, "print", "screen")),
    "kept: on the body": (README, *other(KEPT, ":root", "body")),
    "kept: on a dark section, not on Brand": (
        README,
        *other(KEPT, 'context="brand"', 'theme="dark"'),
    ),
    "kept: on every context": (README, *other(KEPT, '="brand"', "")),
    "sheet: print outside the layers": (SHEET, RULE, ""),
    "sheet: print is important": (SHEET, *other(RULE, ");", ") !important;")),
    "sheet: print on every section": (
        SHEET,
        *other(
            RULE, '[data-context="brand"]', "[data-theme],\n    [data-context]"
        ),
    ),
    "sheet: print on :root alone": (
        SHEET,
        *other(RULE, ',\n    [data-context="brand"]', ""),
    ),
    "sheet: Brand prints the colour of its ink, not the ink": (
        SHEET,
        RULE,
        *other(RULE, ',\n    [data-context="brand"]', "")[1:],
    ),
    "sheet: a chosen dark prints dark": (SHEET, DARK, ""),
    "words: an edge alone": (
        README,
        "A colour alone, as an\n  edge, a dot, a bar or a line,",
        "An edge alone",
    ),
    "words: no gap": (
        README,
        ", and\n  leave a gap between two grounds that touch",
        "",
    ),
    "words: no light-dark()": (README, "\n  with `light-dark()`", ""),
    "words: a PDF is no print": (README, "is a print too", "is no print"),
    "words: a state of its own, kept": (
        README,
        "In each\n  place, leave out a state that you set there yourself.",
        "",
    ),
    "words: a state of its own, in a part": (
        README,
        ", but\nfor one that you set yourself",
        "",
    ),
    "words: a part in a PDF that keeps the colours": (
        README,
        " Where a PDF keeps the colours of the states, leave this rule out.",
        "",
    ),
    "words: no sheet in Foundations": (
        README,
        " and, for the four states, on a sheet",
        "",
    ),
    "words: the changelog without the PDF": (
        CHANGES,
        "or is saved\n  as a PDF, a slide too",
        "",
    ),
    "words: the changelog without the part": (
        CHANGES,
        "; and, on paper, the states of a part with an ink of its own",
        "",
    ),
    "words: medium without its light": (
        RESOLVER,
        " Outside Brand, a sheet for paper takes the light theme.",
        "",
    ),
}
for state in STATES:
    line = f"    --color-state-{state}: {INK};\n  "
    FAULTS[f"part: {state} left out"] = (README, line, "  ")
    FAULTS[f"part: {state} in the secondary ink"] = (
        README,
        *other(line, "primary", "secondary"),
    )
    FAULTS[f"part: {state} in the ink of the words around"] = (
        README,
        *other(line, INK, "currentColor"),
    )


def more(name, text):
    if name == "sheet: print outside the layers":
        return text + RULE
    if name == "sheet: Brand prints the colour of its ink, not the ink":
        value = "oklch(0.95 0.0055 312.81)"
        brand = LINES.replace(INK, value)
        assert text.endswith(LAST)
        rule = f'  @media print {{\n    [data-context="brand"] {{\n{brand}    }}\n  }}\n'
        return text.removesuffix("}\n") + rule + "}\n"
    return text


def tried(item):
    name, (path, old, new) = item
    folder = pathlib.Path(tempfile.mkdtemp(dir=scratch)) / "armorer"
    shutil.copytree(
        source, folder, ignore=shutil.ignore_patterns(".ai-docs", ".claude")
    )
    target = folder / path
    text = target.read_text()
    assert not old or text.count(old) == 1, (name, text.count(old))
    changed = more(name, text.replace(old, new) if old else text)
    assert name.startswith("control") or changed != text, name
    target.write_text(changed)
    test = subprocess.run(
        ["mise", "exec", "--", "go", "test", "-count=1", "./tokens"],
        cwd=folder,
        env=os.environ | {"MISE_TRUSTED_CONFIG_PATHS": str(scratch)},
        capture_output=True,
        text=True,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", test.stdout, re.M)))
    shutil.rmtree(folder.parent)
    assert test.returncode == 0 or failed, (name, test.stdout, test.stderr)
    return name, ", ".join(failed) or "no test"


with ThreadPoolExecutor(6) as pool:
    for name, failed in pool.map(tried, FAULTS.items()):
        print(f"{name}: {failed}")
