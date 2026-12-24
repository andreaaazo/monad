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
SIGNED = json.loads((ROOT / "src/signed.json").read_text())
TYPES = {"edge.off": "strokeStyle"}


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
                    kind = token.get("$type", tokens.get("$type"))
                    yield f"{group}.{key}", {**token, "$type": kind}


def resolve(files, medium, context="evidence"):
    order = ["base"] + ([context] if context == "product" else [])
    out = {}
    for name in [*order, *([medium] if medium != "wide" else [])]:
        out.update(leaves(files[name]))
    return out


def px(token):
    value = token["$value"]
    return value["value"] * (16 if value["unit"] == "rem" else 1)


def said(token):
    value = token["$value"]
    if isinstance(value, dict):
        return f"{value['value']:g}{value['unit']}"
    return value


def against_the_signed(files):
    bad = []
    for name, signed in SIGNED.items():
        held = dict(leaves(files[name]))
        for token in sorted({*signed, *held}):
            if token not in held:
                bad.append(f"lost: {name}, {token}")
                continue
            if token not in signed:
                bad.append(f"not signed: {name}, {token}")
                continue
            if said(held[token]) != signed[token]:
                bad.append(
                    f"value: {name}, {token} is {said(held[token])},"
                    f" signed at {signed[token]}"
                )
            if held[token]["$type"] != TYPES.get(token, "dimension"):
                bad.append(f"type: {name}, {token}, {held[token]['$type']}")
            if not held[token].get("$description"):
                bad.append(f"description: {name}, {token} has none")
            unknown = {*media(held[token])} - {*MEDIA}
            if unknown or not media(held[token]):
                bad.append(f"media: {name}, {token}, {sorted(unknown)}")
    return bad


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
        return [f"seam: {where}, {left:g} px beside the names, under {least:g}"]
    return []


def judge(files):
    bad = against_the_signed(files)
    if any(fault.startswith(("lost", "type")) for fault in bad):
        return bad
    base = resolve(files, "wide")
    for medium in MEDIA:
        for context in ("evidence", "product"):
            got = resolve(files, medium, context)
            where = f"{medium}, {context}"
            size, height = role(medium, "body")
            for step, share in STEPS.items():
                if abs(px(got[f"space.{step}"]) - share * height) > 0.01:
                    bad.append(
                        f"step: {where}, space.{step} is not {share} lines"
                    )
            for name in READ:
                size, height = role(medium, name)
                family = SOURCE["roles"][name]["family"]
                asked = 2.5 * FACES[family] * size - height
                gap = px(got[f"space.{PARTED[name]}"])
                if gap < asked and (medium, name) not in LEFT:
                    bad.append(
                        f"apart: {where}, {name} asks {asked:.1f} px between two"
                        f" texts, and space.{PARTED[name]} gives {gap:g}"
                    )
            for name, token in got.items():
                held = medium in media(token)
                if held == (
                    name.startswith("page.") and "page" not in PAGED[medium]
                ):
                    bad.append(
                        f"held: {where}, {name} holds there, or does not"
                    )
            if medium in ("slide", "cover"):
                continue
            if px(got["page.margin"]) < role(medium, "body")[0]:
                bad.append(f"margin: {where}, page.margin is under the text")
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
    if px(base["target.least"]) < 44:
        bad.append("target: target.least is under 44 px")
    if not px(base["edge.active"]) > px(base["edge.rest"]):
        bad.append("edge: edge.active is not heavier than edge.rest")
    widths = [px(base[f"window.{k}"]) for k in ("stack", "seam", "wide")]
    if widths != sorted(set(widths)) or widths[-1] > px(base["page.widest"]):
        bad.append("order: the widths of a window are out of order")
    return sorted(set(bad))


PAGED = {
    "wide": ("page",),
    "narrow": ("page",),
    "sheet": ("page",),
    "slide": (),
    "cover": (),
}


def change(file, group, token, act):
    def planted(files):
        out = copy.deepcopy(files)
        act(out[file][group], token)
        return out

    return planted


def put(value):
    def act(tokens, token):
        held = tokens[token]
        if isinstance(held["$value"], dict):
            held["$value"]["value"] = value
        else:
            held["$value"] = value

    return act


def drop(key):
    return lambda tokens, token: tokens[token].pop(key)


def typed(tokens, token):
    tokens[token]["$type"] = "number"


def slyde(tokens, token):
    tokens[token]["$extensions"][OWN]["media"].append("slyde")


def lost(tokens, token):
    del tokens[token]


def added(tokens, token):
    tokens[token] = copy.deepcopy(tokens["next"])


FAULTS = (
    ("step", "slide", "space", "within", put(24)),
    ("apart", "sheet", "space", "next", put(22)),
    ("apart", "base", "space", "group", put(3)),
    ("margin", "narrow", "page", "margin", put(0.875)),
    ("seam", "base", "page", "names", put(36)),
    ("seam", "base", "window", "seam", put(54)),
    ("order", "base", "window", "stack", put(60)),
    ("target", "base", "target", "least", put(2.25)),
    ("edge", "base", "edge", "active", put(1)),
    ("description", "sheet", "space", "next", drop("$description")),
    ("held", "base", "page", "names", drop("$extensions")),
    ("lost", "base", "window", "stack", lost),
    ("not signed", "base", "space", "half", added),
    ("type", "base", "space", "next", typed),
    ("media", "base", "page", "names", slyde),
    ("value", "base", "window", "stack", put(5)),
    ("value", "base", "window", "wide", put(80)),
    ("value", "base", "edge", "gap", put(0)),
    ("value", "base", "edge", "off", put("dotted")),
    ("value", "narrow", "page", "measure", put(60)),
)


def main():
    files = load()
    found = judge(files)
    count = len(SIGNED["base"])
    print("\n".join(found) or f"ok: {count} tokens, 5 media, 2 contexts")
    missed = []
    for claim, *where in FAULTS:
        bad = judge(change(*where)(files))
        if not any(fault.startswith(f"{claim}: ") for fault in bad):
            missed.append((claim, *where[:3]))
    print(
        f"planted faults caught, each by its claim:"
        f" {len(FAULTS) - len(missed)} of {len(FAULTS)}",
        *missed,
    )
    for medium, name in sorted(LEFT):
        size, height = role(medium, name)
        asked = 2.5 * FACES[SOURCE["roles"][name]["family"]] * size - height
        print(
            f"left to the composition: {medium}, {name}, {asked:.1f} px asked"
        )
    sys.exit(bool(found or missed))


if __name__ == "__main__":
    main()
