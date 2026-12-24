# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import copy
import json
import sys
from pathlib import Path

ROOT = Path(__file__).parent.parent
ROLES = json.loads((ROOT / "src/roles.json").read_text())["media"]
STEPS = ("within", "next", "group", "part")
MEDIA = ("wide", "narrow", "sheet", "slide", "cover")


def read(name):
    path = ROOT / "tokens" / name
    return json.loads(path.read_text()) if path.exists() else {}


def load():
    return {
        "base": read("space.tokens.json"),
        "product": read("context/product.tokens.json"),
        **{m: read(f"medium/{m}.tokens.json") for m in MEDIA[1:]},
    }


def resolve(files, medium, context="evidence"):
    out = {}
    order = ["base"] + ([context] if context == "product" else [])
    for name in [*order, *([medium] if medium != "wide" else [])]:
        for group, body in files[name].items():
            if group.startswith("$"):
                continue
            for key, token in body.items():
                if not key.startswith("$"):
                    out[f"{group}.{key}"] = token
    return out


def px(token):
    value = token["$value"]
    return value["value"] * (16 if value["unit"] == "rem" else 1)


def line(medium):
    roles = ROLES.get(medium, {})
    return roles.get("body", ROLES["window"]["body"])[:2]


def judge(files):
    bad = []
    for medium in MEDIA:
        for context in ("evidence", "product"):
            got = resolve(files, medium, context)
            size, height = line(medium)
            where = f"{medium}, {context}"
            for step, share in zip(STEPS, (0.5, 1, 2, 4), strict=True):
                if abs(px(got[f"space.{step}"]) - share * height) > 0.01:
                    bad.append(f"{where}: space.{step} is not {share} lines")
            if medium in ("slide", "cover"):
                continue
            if px(got["page.margin"]) < size:
                bad.append(f"{where}: page.margin is under the text")
            room = {"wide": 1200, "narrow": 896, "sheet": 794}[medium]
            measure = (
                min(px(got["page.measure"]), 512)
                if medium == "narrow"
                else px(got["page.measure"])
            )
            used = (
                2 * px(got["page.margin"])
                + px(got["page.names"])
                + px(got["space.within"])
                + measure
            )
            if used > room:
                bad.append(f"{where}: the seam asks {used:g} px of {room}")
        for name, token in resolve(files, medium).items():
            if not token.get("$description"):
                bad.append(f"{medium}: {name} has no description")
    base = resolve(files, "wide")
    if px(base["target.least"]) < 44:
        bad.append("target.least is under 44 px")
    if not px(base["edge.active"]) > px(base["edge.rest"]):
        bad.append("edge.active is not heavier than edge.rest")
    return sorted(set(bad))


def seeded(files):
    def put(name, group, key, value):
        out = copy.deepcopy(files)
        out[name][group][key]["$value"]["value"] = value
        return out

    bare = copy.deepcopy(files)
    del bare["sheet"]["space"]["next"]["$description"]
    return {
        "step": put("slide", "space", "within", 24),
        "margin": put("narrow", "page", "margin", 0.875),
        "seam": put("base", "page", "names", 36),
        "target": put("base", "target", "least", 2.25),
        "edge": put("base", "edge", "active", 1),
        "description": bare,
    }


files = load()
found = judge(files)
print("\n".join(found) or "ok: 5 media, 2 contexts")
missed = [name for name, bad in seeded(files).items() if not judge(bad)]
print(
    f"planted faults caught: {len(seeded(files)) - len(missed)} of {len(seeded(files))}",
    *missed,
)
sys.exit(bool(found or missed))
