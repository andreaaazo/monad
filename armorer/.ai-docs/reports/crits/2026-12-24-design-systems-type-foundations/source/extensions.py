# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import itertools
import json
import sys
from pathlib import Path

TOKENS = Path(sys.argv[1])
CONTEXTS = ("evidence", "product", "brand")
MEDIA = ("wide", "narrow", "sheet", "slide", "cover")


def leaves(tree: dict, path: tuple = ()):
    for key, value in tree.items():
        if not isinstance(value, dict) or key.startswith("$"):
            continue
        if "$value" in value:
            yield ".".join((*path, key)), value
        else:
            yield from leaves(value, (*path, key))


def read(name: str) -> dict:
    return dict(leaves(json.loads((TOKENS / name).read_text())))


modifiers = json.loads((TOKENS / "armorer.resolver.json").read_text())[
    "modifiers"
]
base = read("type.tokens.json")
needed = [name for name, token in base.items() if "$extensions" in token]
lost = 0
for context, medium in itertools.product(CONTEXTS, MEDIA):
    resolved = dict(base)
    for modifier, choice in (("context", context), ("medium", medium)):
        for source in modifiers[modifier]["contexts"][choice]:
            if (TOKENS / source["$ref"]).exists():
                resolved.update(read(source["$ref"]))
    without = [name for name in needed if "$extensions" not in resolved[name]]
    lost += len(without)
    print(context, medium, len(without), "of", len(needed), *without)
print(lost, "extensions lost")
sys.exit(lost > 0)
