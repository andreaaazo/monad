# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Say whether each signed title is one that the tests hand to the contract.

titles.py <the signed results: cases.json states.json> -- <testdata/titles.jsonl>
"""

import json
import pathlib
import sys


def titles(node: object) -> list:
    """Give the title of each result, however deep it stands."""
    if isinstance(node, list):
        return [title for inner in node for title in titles(inner)]
    if not isinstance(node, dict):
        return []
    own = [node["title"]] if isinstance(node.get("title"), dict) else []
    return own + [title for inner in node.values() for title in titles(inner)]


def written(title: dict) -> str:
    """Write a title in one way."""
    return json.dumps(title, ensure_ascii=False, sort_keys=True)


def main() -> None:
    """Compare the two sets, both ways."""
    cut = sys.argv.index("--")
    signed = set()
    for name in sys.argv[1:cut]:
        found = titles(json.loads(pathlib.Path(name).read_text()))
        print(
            f"{pathlib.Path(name).name}: {len(found)} results with a title, "
            f"{len(set(map(written, found)))} titles"
        )
        signed |= set(map(written, found))
    lines = pathlib.Path(sys.argv[cut + 1]).read_text().splitlines()
    held = {written(json.loads(line)["title"]) for line in lines}
    print(f"{len(signed)} signed, {len(held)} in the tests")
    for title in sorted(signed ^ held):
        print("only signed:" if title in signed else "only in tests:", title)
    sys.exit(signed != held)


if __name__ == "__main__":
    main()
