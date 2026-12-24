# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The tokens of one medium, read from the DTCG files, and their CSS properties."""

import json
from pathlib import Path

HERE = Path(__file__).parent / "tokens" / "medium"


def walk(node, path=()):
    if "$value" in node:
        yield ".".join(path), node["$value"]
        return
    for key, value in node.items():
        if not key.startswith("$"):
            yield from walk(value, (*path, key))


def medium(name):
    type_file = json.loads((HERE / f"{name}.tokens.json").read_text())
    layout = json.loads((HERE / f"{name}.layout.tokens.json").read_text())
    out = {}
    for path, value in (*walk(type_file), *walk(layout)):
        if "fontSize" in value:
            size = value["fontSize"]["value"]
            out[f"{path}.size"] = size
            out[f"{path}.line"] = round(size * value["lineHeight"])
            out[f"{path}.tracking"] = value["letterSpacing"]["value"]
        else:
            out[path] = value["value"]
    line = out["type.proof.line"]
    out["layout.gutter"] = 3 * out["mark.node"]
    out["axis"] = (
        out["layout.margin"] + out["layout.thing"] + out["layout.gutter"]
    )
    out["blank.half"], out["blank.one"], out["blank.two"], out["blank.four"] = (
        line / 2,
        line,
        2 * line,
        4 * line,
    )
    out["blank.next"] = (
        out["blank.half"] if name == "cover" else out["blank.one"]
    )
    return out


def css(tokens):
    rows = (
        f"--{key.replace('.', '-')}: {value}px;"
        for key, value in tokens.items()
    )
    return f":root {{ {' '.join(rows)} }}"
