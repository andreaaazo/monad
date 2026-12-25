# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The families that the generator writes, held to the steps already signed, and their strength beside Signal Violet."""

import json
import pathlib
import subprocess
import sys

ROOT = pathlib.Path(__file__).parent.parent / "repo"


def leaves(node, path=()):
    if "$value" in node:
        if isinstance(node["$value"], dict):
            yield ".".join(path), tuple(node["$value"]["components"])
    for name, inner in node.items():
        if isinstance(inner, dict) and name != "$value":
            yield from leaves(inner, (*path, name))


def main(made=ROOT / "armorer/tokens/generated/chromatic.tokens.json"):
    before = subprocess.run(
        [
            "git",
            "-C",
            ROOT,
            "show",
            "9f8b84ed:armorer/tokens/primitive.tokens.json",
        ],
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    signed = {
        k: v
        for k, v in leaves(json.loads(before))
        if k.startswith("primitive.chromatic.")
    }
    assert len(signed) == 8, f"{len(signed)} signed steps, want 8"
    steps = dict(leaves(json.loads(pathlib.Path(made).read_text())))
    moved = {
        k: (v, steps.get(k)) for k, v in signed.items() if steps.get(k) != v
    }
    print(
        f"{len(steps)} steps, {len(signed)} signed, moved or lost: {moved or 'none'}"
    )
    top = max(steps, key=lambda k: steps[k][1])
    print(
        f"the most vivid step is {top}, chroma {steps[top][1]}, {steps[top][1] / 0.176901996:.0%} of Signal Violet"
    )
    return bool(moved)


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:]))
