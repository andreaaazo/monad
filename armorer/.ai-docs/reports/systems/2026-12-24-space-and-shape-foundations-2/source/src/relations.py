# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import copy
import json
import sys
from pathlib import Path

ROOT = Path(__file__).parent.parent
SOURCE = json.loads((ROOT / "src/roles.json").read_text())
FACES = json.loads((ROOT / "src/faces.json").read_text())
OWN = "io.github.andreaaazo.armorer"
STEPS = {"within": 0.5, "next": 1, "group": 2, "part": 4}
MEDIA = ("wide", "narrow", "sheet", "slide", "cover")
READ = ("body", "proof", "voice")
PARTED = {"body": "next", "proof": "next", "voice": "group"}
LEFT = {("cover", "body"), ("cover", "proof")}
TOKENS = 16


def read(name):
    path = ROOT / "tokens" / name
    return json.loads(path.read_text()) if path.exists() else {}


def load():
    return {
        "base": read("space.tokens.json"),
        "product": read("context/product.tokens.json"),
        **{m: read(f"medium/{m}.tokens.json") for m in MEDIA[1:]},
    }


def leaves(body):
    for group, tokens in body.items():
        if not group.startswith("$"):
            for key, token in tokens.items():
                if not key.startswith("$"):
                    yield f"{group}.{key}", token


def resolve(files, medium, context="evidence"):
    order = ["base"] + ([context] if context == "product" else [])
    out = {}
    for name in [*order, *([medium] if medium != "wide" else [])]:
        out.update(leaves(files[name]))
    return out


def px(token):
    value = token["$value"]
    return value["value"] * (16 if value["unit"] == "rem" else 1)


def media(token):
    return token.get("$extensions", {}).get(OWN, {}).get("media", list(MEDIA))


def role(medium, name):
    roles = {**SOURCE["media"]["window"], **SOURCE["media"].get(medium, {})}
    return roles[name][:2]


def seam(got, room, least, where):
    left = (
        room
        - 2 * px(got["page.margin"])
        - px(got["page.names"])
        - px(got["space.within"])
    )
    if left < least:
        return [f"{where}: {left:g} px beside the names, under {least:g}"]
    return []


def judge(files):
    bad = []
    base = resolve(files, "wide")
    if len(base) != TOKENS:
        bad.append(f"{len(base)} tokens and not {TOKENS}")
    for medium in MEDIA:
        for context in ("evidence", "product"):
            got = resolve(files, medium, context)
            where = f"{medium}, {context}"
            size, height = role(medium, "body")
            for step, share in STEPS.items():
                if abs(px(got[f"space.{step}"]) - share * height) > 0.01:
                    bad.append(f"{where}: space.{step} is not {share} lines")
            for name in READ:
                size, height = role(medium, name)
                family = SOURCE["roles"][name]["family"]
                asked = 2.5 * FACES[family] * size - height
                gap = px(got[f"space.{PARTED[name]}"])
                if gap < asked and (medium, name) not in LEFT:
                    bad.append(
                        f"{where}: {name} asks {asked:.1f} px between two"
                        f" texts, and space.{PARTED[name]} gives {gap:g}"
                    )
            for name, token in got.items():
                held = medium in media(token)
                if held == (
                    name.startswith("page.") and "page" not in PAGED[medium]
                ):
                    bad.append(f"{where}: {name} holds there, or does not")
            if medium in ("slide", "cover"):
                continue
            if px(got["page.margin"]) < role(medium, "body")[0]:
                bad.append(f"{where}: page.margin is under the text")
            first = {
                "wide": px(base["window.wide"]),
                "narrow": px(base["window.seam"]),
                "sheet": 794,
            }[medium]
            least = px(
                got["page.measure"]
                if medium == "sheet"
                else base["page.measure"]
            )
            bad += seam(got, first, least, where)
        for name, token in resolve(files, medium).items():
            if not token.get("$description"):
                bad.append(f"{medium}: {name} has no description")
    if px(base["target.least"]) < 44:
        bad.append("target.least is under 44 px")
    if not px(base["edge.active"]) > px(base["edge.rest"]):
        bad.append("edge.active is not heavier than edge.rest")
    widths = [px(base[f"window.{k}"]) for k in ("stack", "seam", "wide")]
    if widths != sorted(set(widths)) or widths[-1] > px(base["page.widest"]):
        bad.append("the widths of a window are out of order")
    return sorted(set(bad))


PAGED = {
    "wide": ("page",),
    "narrow": ("page",),
    "sheet": ("page",),
    "slide": (),
    "cover": (),
}


def seeded(files):
    def put(name, group, key, value):
        out = copy.deepcopy(files)
        out[name][group][key]["$value"]["value"] = value
        return out

    bare = copy.deepcopy(files)
    del bare["sheet"]["space"]["next"]["$description"]
    held = copy.deepcopy(files)
    del held["base"]["page"]["names"]["$extensions"]
    lost = copy.deepcopy(files)
    del lost["base"]["window"]["stack"]
    return {
        "step": put("slide", "space", "within", 24),
        "paragraph": put("sheet", "space", "next", 22),
        "voice": put("base", "space", "group", 3),
        "margin": put("narrow", "page", "margin", 0.875),
        "seam": put("base", "page", "names", 36),
        "seam-narrow": put("base", "window", "seam", 54),
        "order": put("base", "window", "stack", 60),
        "target": put("base", "target", "least", 2.25),
        "edge": put("base", "edge", "active", 1),
        "description": bare,
        "media": held,
        "count": lost,
    }


def caught(bad):
    try:
        return bool(judge(bad))
    except KeyError:
        return True


files = load()
found = judge(files)
print("\n".join(found) or f"ok: {TOKENS} tokens, 5 media, 2 contexts")
missed = [name for name, bad in seeded(files).items() if not caught(bad)]
print(
    f"planted faults caught: {len(seeded(files)) - len(missed)} of {len(seeded(files))}",
    *missed,
)
for medium, name in sorted(LEFT):
    size, height = role(medium, name)
    asked = 2.5 * FACES[SOURCE["roles"][name]["family"]] * size - height
    print(f"left to the composition: {medium}, {name}, {asked:.1f} px asked")
sys.exit(bool(found or missed))
