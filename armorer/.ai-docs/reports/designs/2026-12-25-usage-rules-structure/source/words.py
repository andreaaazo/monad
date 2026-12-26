# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Count the words between the first line of the README and the last rule of a work, form by form."""

from collections import Counter
from pathlib import Path

from homes import HERE, rows

DRAFT = HERE.parent / "draft"
TODAY = HERE.parents[4] / "README.md"
PAGES = {"docs/colour.md", "docs/results.md", "docs/slide.md"}
WORKS = {
    "a slide with a result": ["slide", "results", "colour"],
    "a web page, or an interface": ["web", "colour"],
    "a program": ["program", "colour"],
}


def words(path, end=None):
    text = path.read_text()
    return len(text[: text.index(end) if end else None].split())


def main():
    page = {path.stem: words(path) for path in (DRAFT / "docs").glob("*.md")}
    index = words(DRAFT / "README.md", "## Foundations")
    print(f"README today {words(TODAY)}, to the end of the index {index}")
    homes = list(rows(HERE / "homes.psv"))
    first = Counter()
    later = Counter()
    for row in homes:
        if row["home"].startswith("docs/"):
            kind = first if row["increment"] == "1" else later
            kind[Path(row["home"]).stem] += len(row["rules"].split())
    tried = [Path(name).stem for name in PAGES]
    each = sum(page[name] for name in tried) / sum(
        first[name] for name in tried
    )
    print(f"{each:.0f} words a rule, with its tables and examples")
    end = {
        name: page.get(name, 0) + each * later[name] for name in first | later
    }
    for work, names in WORKS.items():
        now = index + sum(page[name] for name in names)
        then = index + sum(end[name] for name in names)
        print(
            f"{work}: {len(names) + 1} files, {now} words, {then:.0f} at the end"
        )
    print(
        f"one text with every page: {index + sum(end.values()):.0f} words at the end"
    )


if __name__ == "__main__":
    main()
