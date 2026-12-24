# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import sys

ROOT = pathlib.Path(sys.argv[1])
OUT = pathlib.Path(sys.argv[2])
TAG = "SPDX"


def flat(node, path=()):
    if "$value" in node:
        value = node["$value"]
        yield "-".join(path), f"{value['value']:g}{value['unit']}"
        return
    for key, child in node.items():
        if not key.startswith("$") and isinstance(child, dict):
            yield from flat(child, (*path, key))


def rule(selector, name):
    body = " ".join(
        f"--{k}: {v};" for k, v in flat(json.loads((ROOT / name).read_text()))
    )
    return f"{selector} {{ {body} }}"


sheet = rule(".page", "medium/sheet.data.tokens.json")
OUT.write_text(
    "\n".join(
        [
            f"/* {TAG}-FileCopyrightText: 2026 Andrea Zorzi */",
            f"/* {TAG}-License-Identifier: AGPL-3.0-or-later */",
            rule(".page", "data.tokens.json"),
            rule(".sheet", "medium/sheet.data.tokens.json"),
            rule(".slide", "medium/slide.data.tokens.json"),
            rule(".cover", "medium/cover.data.tokens.json"),
            f"@media print {{ {sheet} }}",
            "",
        ]
    )
)
