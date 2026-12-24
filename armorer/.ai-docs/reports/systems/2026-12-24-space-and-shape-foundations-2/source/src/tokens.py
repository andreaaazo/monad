# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import re
from pathlib import Path

OWN = "io.github.andreaaazo.armorer"
BORROWED = json.loads((Path(__file__).parent / "borrowed.json").read_text())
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


def literal(sheet):
    values = flat("space.tokens.json")
    return re.sub(
        r"(@container[^{]+)",
        lambda rule: re.sub(
            r"--window-\w+", lambda name: values[name[0]], rule[0]
        ),
        sheet,
    )


def absent(selector, medium):
    names = []
    for group, body in json.loads(
        (TOKENS / "space.tokens.json").read_text()
    ).items():
        if group.startswith("$"):
            continue
        for key, token in body.items():
            if key.startswith("$"):
                continue
            own = token.get("$extensions", {}).get(OWN, {})
            if medium not in own.get("media", [medium]):
                names.append(f"--{group}-{key}: initial;")
    return f"{selector} {{ {' '.join(names)} }}"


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
                literal(
                    "@container page (width < --window-wide) { "
                    + narrow.replace(":is(.page, .far)", ":root .page")
                    + " }"
                ),
                rule(".sheet", "medium/sheet.tokens.json"),
                rule(":root .page :is(.mini, .sizes)", "space.tokens.json"),
                f"@media print {{ {rule(':root .page', 'medium/sheet.tokens.json')} }}",
                rule(".slide", "medium/slide.tokens.json"),
                rule(".cover", "medium/cover.tokens.json"),
                absent(".slide", "slide"),
                absent(".cover", "cover"),
                ":root { "
                + " ".join(f"--{k}: {v['value']};" for k, v in BORROWED.items())
                + " }",
            ]
        )
        + "\n"
    )
