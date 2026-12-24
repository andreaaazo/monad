# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The tokens of one medium, read from the DTCG files, what is computed from them, and their CSS."""

import json
from pathlib import Path

HERE = Path(__file__).parent / "tokens"
CAP = 0.7273
"""The height of a capital of Inter, in parts of its size."""


def walk(node, path=()):
    if "$value" in node:
        yield ".".join(path), node["$value"]
        return
    for key, value in node.items():
        if not key.startswith("$"):
            yield from walk(value, (*path, key))


def read(path):
    return walk(json.loads(path.read_text()))


def between(tokens):
    """Two groups of a label stand at the least distance that shows twice the white of two lines."""
    white = tokens["type.body.line"] - CAP * tokens["type.body.size"]
    steps = sorted(
        value for key, value in tokens.items() if key.startswith("space.")
    )
    return next(step for step in steps if step >= white)


def medium(name):
    out = {}
    for path, value in (
        *read(HERE / "medium" / f"{name}.tokens.json"),
        *read(HERE / "space" / f"{name}.tokens.json"),
        *read(HERE / "data" / f"{name}.tokens.json"),
        *read(HERE / "medium" / f"{name}.layout.tokens.json"),
    ):
        if "fontSize" in value:
            size = value["fontSize"]["value"]
            out[f"{path}.size"] = size
            out[f"{path}.line"] = round(size * value["lineHeight"])
            out[f"{path}.tracking"] = value["letterSpacing"]["value"]
        else:
            out[path] = value["value"]
    out["layout.gutter"] = 3 * out["mark.node"]
    out["layout.axis"] = (
        out["layout.margin"] + out["layout.thing"] + out["layout.gutter"]
    )
    out["mark.step"] = 4 * out["mark.tie"]
    out["gap.group"] = between(out)
    out["gap.seen"] = (
        out["gap.group"] + out["type.body.line"] - CAP * out["type.body.size"]
    )
    return out


def css(tokens):
    rows = (
        f"--{key.replace('.', '-')}: {value:g}px;"
        for key, value in tokens.items()
    )
    return f":root {{ {' '.join(rows)} }}"
