# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import copy
import itertools
import json
import sys
from pathlib import Path

from jsonschema import Draft202012Validator as Validator

TOKENS, MAIN, SCHEMAS = (Path(p) for p in sys.argv[1:4])
KEY = "io.github.andreaaazo.armorer"
SETTINGS = {
    "claim": {
        "figures": "proportional",
        "trim": "cap alphabetic",
        "wordSpacing": -0.1,
    },
    "code": {"ligatures": "none"},
    "data": {"figures": "tabular"},
    "proof": {"trim": "cap alphabetic"},
    "title": {"wrap": "balance"},
}
ROLES = json.loads((Path(__file__).parent / "roles.json").read_text())
FORMAT = Validator(json.loads((SCHEMAS / "format.json").read_text()))
RESOLVER = Validator(json.loads((SCHEMAS / "resolver.json").read_text()))


def read(name: str) -> dict:
    own = TOKENS / name
    return json.loads((own if own.exists() else MAIN / name).read_text())


def merge(into: dict, other: dict) -> None:
    for key, value in other.items():
        if (
            isinstance(value, dict)
            and isinstance(into.get(key), dict)
            and "$value" not in value
        ):
            merge(into[key], value)
        elif isinstance(value, dict) and isinstance(into.get(key), dict):
            into[key] = copy.deepcopy(value)
        else:
            into[key] = copy.deepcopy(value)


def at(tree: dict, path: str) -> object:
    for part in path.split("."):
        tree = tree[part]
    return tree


faults = 0
for file in sorted(TOKENS.rglob("*.json")):
    validator = RESOLVER if file.name.endswith("resolver.json") else FORMAT
    errors = list(validator.iter_errors(json.loads(file.read_text())))
    faults += len(errors)
    print(
        file.relative_to(TOKENS),
        "takes the official schema" if not errors else errors[0].message[:200],
    )
document = read("armorer.resolver.json")
views = 0
for context, medium in itertools.product(
    ("evidence", "product", "brand"),
    ("wide", "narrow", "sheet", "slide", "cover"),
):
    tree: dict = {}
    chosen = {"context": context, "medium": medium, "theme": "light"}
    for step in document["resolutionOrder"]:
        _, kind, name = step["$ref"].split("/")
        sources = (
            document[kind][name]["sources"]
            if kind == "sets"
            else document[kind][name]["contexts"][chosen[name]]
        )
        for source in sources:
            merge(tree, read(source["$ref"]))
    media = ROLES["media"]
    want = dict(media["window"])
    if medium == "wide":
        want |= media["window"]["contexts"].get(context, {})
    else:
        want |= media[medium]
    if medium == "narrow":
        want |= media["narrow"]["contexts"].get(context, {})
    unit = 16 if medium in ("wide", "narrow") else 1
    for role in ROLES["roles"]:
        value = at(tree["type"], role.replace("-", "."))["$value"]
        size = value["fontSize"]["value"] * unit
        family = at(tree, value["fontFamily"].strip("{}"))["$value"][0]
        weight = at(tree, value["fontWeight"].strip("{}"))["$value"]
        line = size * value["lineHeight"]
        got = (
            family,
            weight,
            round(size, 3),
            round(line, 1),
            round(value["letterSpacing"]["value"] * unit / size, 4),
        )
        face = ROLES["roles"][role]
        step = want[role]
        expected = (face["family"], face["weight"], step[0], step[1], step[2])
        if got != expected or abs(line - step[1]) > 0.02:
            faults += 1
            print("differs", context, medium, role, got, expected)
        views += 1
        token = at(tree["type"], role.replace("-", "."))
        base = role.split("-")[0]
        held = token.get("$extensions", {}).get(KEY, {})
        settings = {"ink": f"color.text.{step[3]}", **SETTINGS.get(base, {})}
        if held != settings:
            faults += 1
            print("settings", context, medium, role, held, settings)
        if not token.get("$description"):
            faults += 1
            print("no description", context, medium, role)
for kind in ("modifiers", "sets"):
    for name, each in document[kind].items():
        if not each.get("description"):
            faults += 1
            print("no description", kind, name)
colour = json.loads((MAIN / "armorer.resolver.json").read_text())
for name, each in colour["modifiers"].items():
    said = document["modifiers"][name].get("description", "")
    if not said.startswith(each["description"]):
        faults += 1
        print("description lost", name)
print(views, "values resolved,", faults, "faults")
sys.exit(faults > 0)
