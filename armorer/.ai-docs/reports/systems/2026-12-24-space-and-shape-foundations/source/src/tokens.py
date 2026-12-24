# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
from pathlib import Path

TOKENS = Path(__file__).parent.parent / "tokens"


def flat(name):
    out = {}
    for group, body in json.loads((TOKENS / name).read_text()).items():
        if group.startswith("$"):
            continue
        for key, token in body.items():
            if key.startswith("$"):
                continue
            value = token["$value"]
            if isinstance(value, dict):
                value = f"{value['value']:g}{value['unit']}"
            out[f"--{group}-{key}"] = value
    return out


def rule(selector, name):
    body = " ".join(f"{k}: {v};" for k, v in flat(name).items())
    return f"{selector} {{ {body} }}"


def css():
    narrow = rule(":is(.page, .far)", "medium/narrow.tokens.json")
    return (
        "\n".join(
            [
                rule(":root", "space.tokens.json"),
                rule(
                    '[data-context="product"] .page',
                    "context/product.tokens.json",
                ),
                f"@container page (width < 75rem) {{ {narrow.replace(':is(.page, .far)', ':root .page')} }}",
                rule(".sheet", "medium/sheet.tokens.json"),
                f"@media print {{ {rule(':root .page', 'medium/sheet.tokens.json')} }}",
                rule(".slide", "medium/slide.tokens.json"),
                rule(".cover", "medium/cover.tokens.json"),
            ]
        )
        + "\n"
    )
