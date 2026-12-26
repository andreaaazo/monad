# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

import collections
import json
import math
import subprocess
import sys

from PIL import Image, ImageChops

OUT, LC, THEME = sys.argv[1:4]
NAMES = [
    "Button",
    "First button",
    "First button, open",
    "Destructive",
    "Destructive, confirmed",
    "Quiet button",
    "Quiet button, open",
    "Button in a row",
    "Button in a row, open",
    "Option",
    "Option, chosen",
    "Field",
    "Field, wrong",
    "Field that opens",
    "Field, open",
    "Tab",
    "Tab, chosen",
    "Row",
    "Row, chosen",
    "Row, current",
    "Entry of a menu",
    "Entry that removes",
    "Entry, chosen",
    "Choice of one",
    "Choice, chosen",
    "Choice of many",
    "Choice of many, chosen",
    "Choice of many, some",
    "Link",
]
LASTING = {
    "First button, open": "Button",
    "Destructive": "Button",
    "Destructive, confirmed": "Button",
    "Quiet button, open": "Quiet button",
    "Button in a row, open": "Button in a row",
    "Field, open": "Field that opens",
    "Option, chosen": "Option",
    "Field, wrong": "Field",
    "Tab, chosen": "Tab",
    "Row, chosen": "Row",
    "Row, current": "Row, chosen",
    "Entry, chosen": "Entry of a menu",
    "Choice, chosen": "Choice of one",
    "Choice of many, chosen": "Choice of many",
    "Choice of many, some": "Choice of many",
}
APART_WITHOUT_COLOUR = [
    ("Destructive", "Button"),
    ("Destructive, confirmed", "First button"),
    ("Destructive, confirmed", "Destructive"),
    ("First button", "Button"),
]
STATES = [
    "rest",
    "pointer",
    "pressed",
    "focus",
    "focus+pointer",
    "focus+pressed",
]
NOT_PRESSED = {"Field", "Field, wrong", "Field that opens", "Field, open"}
WORD = 15
EDGE = 45
DIM = 40
INSIDE = {
    "Button in a row",
    "Button in a row, open",
    "Tab",
    "Tab, chosen",
    "Row",
    "Row, chosen",
    "Row, current",
    "Entry of a menu",
    "Entry that removes",
    "Entry, chosen",
}
CLEAR = 5
REMOVES = ("Destructive", "Entry that removes")


def lc(pairs):
    pairs = list(pairs)
    text = "\n".join(" ".join(map(str, [*a, *b])) for a, b in pairs)
    done = subprocess.run(
        [LC], input=text, text=True, capture_output=True, check=True
    ).stdout.split()
    return dict(zip(pairs, (abs(float(x)) for x in done), strict=True))


def cut(image, box, scale):
    x, y, w, h = (v * scale for v in box)
    return image.crop((round(x), round(y), round(x + w), round(y + h)))


def seen(a, b):
    size = (min(a.width, b.width), min(a.height, b.height))
    one, two = a.crop((0, 0, *size)), b.crop((0, 0, *size))
    where = ImageChops.difference(one, two).getbbox()
    if not where:
        return 0
    pairs = [
        (p, q)
        for p, q in zip(
            one.crop(where).get_flattened_data(),
            two.crop(where).get_flattened_data(),
            strict=True,
        )
        if p != q
    ]
    known = lc(set(pairs))
    return sum(known[pair] >= WORD for pair in pairs)


def kept(plain, lasting, later):
    size = (
        min(plain.width, lasting.width, later.width),
        min(plain.height, lasting.height, later.height),
    )
    a, b, c = (
        one.crop((0, 0, *size)).get_flattened_data()
        for one in (plain, lasting, later)
    )
    known = lc({(p, q) for p, q in zip(a, b, strict=True) if p != q})
    mark = [
        (q, r)
        for p, q, r in zip(a, b, c, strict=True)
        if p != q and known[p, q] >= WORD
    ]
    return sum(q == r for q, r in mark) / len(mark) if mark else 0


def ring(image, box, scale, ground):
    x, y, w, h = (v * scale for v in box)
    cx, cy, r = x + w / 2, y + h / 2, w / 2
    best = []
    for turn in range(72):
        t = math.tau * turn / 72
        points = {
            (
                int(cx + (r - d / 4) * math.cos(t)),
                int(cy + (r - d / 4) * math.sin(t)),
            )
            for d in range(int(14 * scale))
        }
        best.append(
            max(lc({(image.getpixel(p), ground) for p in points}).values())
        )
    return min(best)


faults, facts, shares = [], [], []
boxes = json.load(open(f"{OUT}/boxes-{THEME}.json"))
for name, cells in boxes.items():
    _, theme, dpr = name.split("-")
    scale = float(dpr)
    image = Image.open(f"{OUT}/{name}.png").convert("RGB")
    ground = image.getpixel((2, 2))
    drawn = {
        (NAMES[int(k[1:].split("-")[0])], STATES[int(k.split("-")[1])]): cut(
            image, v["cell"], scale
        )
        for k, v in cells.items()
    }
    least = scale * scale * 20
    for one in NAMES:
        for at, first in enumerate(STATES):
            for second in STATES[at + 1 :]:
                if (
                    one in NOT_PRESSED
                    and "pressed" in second
                    and first in second.replace("pressed", "pointer")
                ):
                    continue
                changed = seen(drawn[one, first], drawn[one, second])
                if changed < least:
                    faults.append(
                        f"alike {name}: {one}, {first} and {second}: {changed} pixels"
                    )
        base = LASTING.get(one)
        for state in STATES if base else []:
            changed = seen(drawn[one, state], drawn[base, state])
            if changed < least:
                faults.append(
                    f"state-lost {name}: {one}, {state}, looks as {base}: {changed} pixels"
                )
            share = kept(
                drawn[base, "rest"], drawn[one, "rest"], drawn[one, state]
            )
            shares.append((share, name, one, state))
            if share < 1 / 3:
                faults.append(
                    f"mark-lost {name}: {one}, {state}: {share:.0%} of its mark is left"
                )
        for state in STATES[1:] if base else []:
            if base in NOT_PRESSED and "pressed" in state:
                continue
            changed = seen(drawn[base, state], drawn[one, "rest"])
            if changed < least:
                faults.append(
                    f"passes-for {name}: {base}, {state}, looks as {one} at rest: {changed} pixels"
                )
    for one, other in APART_WITHOUT_COLOUR if THEME == "forced" else []:
        for state in STATES:
            changed = seen(drawn[one, state], drawn[other, state])
            if changed < least:
                faults.append(
                    f"kinds-alike {name}: {one} and {other}, {state}: {changed} pixels"
                )
    for one in REMOVES if THEME != "forced" else []:
        tones = {}
        for which, state in (
            (one, "rest"),
            (one, "pressed"),
            ("Destructive, confirmed", "pressed"),
        ):
            pixels = drawn[which, state].get_flattened_data()
            tones[which, state] = collections.Counter(pixels).most_common(2)
        want = {tone for tone, _ in tones["Destructive, confirmed", "pressed"]}
        got = {tone for tone, _ in tones[one, "pressed"]}
        if not (got & want) - {ground}:
            faults.append(
                f"removal-not-filled {name}: {one}: {tones[one, 'pressed']}"
            )
    for one in INSIDE:
        box = cells[f"c{NAMES.index(one)}-3"]["it"]
        inner = cut(
            image, [box[0] + 8, box[1] + 8, box[2] - 16, box[3] - 16], scale
        )
        band = round(CLEAR * scale)
        edge = round(scale)
        sides = [
            inner.crop((edge, edge, band, inner.height - edge)),
            inner.crop(
                (
                    inner.width - band,
                    edge,
                    inner.width - edge,
                    inner.height - edge,
                )
            ),
        ]
        for side, strip in zip(("start", "end"), sides, strict=True):
            loud = lc({(p, ground) for p in strip.get_flattened_data()})
            touched = sum(
                loud[p, ground] >= EDGE for p in strip.get_flattened_data()
            )
            if touched:
                faults.append(
                    f"ring-near {name}: {one}: {touched} pixels of a word are under {CLEAR} px from the ring, at its {side}"
                )
        out = cells[f"c{NAMES.index(one)}-3"]
        rest = cells[f"c{NAMES.index(one)}-0"]
        x, y, w, h = (round(v * scale) for v in out["it"])
        left, top, wide, tall = (round(v * scale) for v in out["cell"])
        back = (
            round(rest["cell"][0] * scale) - left,
            round(rest["cell"][1] * scale) - top,
        )
        touched = 0
        for place_y in range(top, top + tall):
            for place_x in range(left, left + wide):
                if x <= place_x < x + w and y <= place_y < y + h:
                    continue
                touched += image.getpixel((place_x, place_y)) != image.getpixel(
                    (place_x + back[0], place_y + back[1])
                )
        if touched:
            faults.append(
                f"ring-outside {name}: {one}: {touched} pixels of its ring lie on what is beside it"
            )
    for one, base in LASTING.items():
        a, b = (cells[f"c{NAMES.index(which)}-0"] for which in (one, base))
        moved = max(
            abs(
                (a["after"][i] - a["cell"][i % 2] * (i < 2))
                - (b["after"][i] - b["cell"][i % 2] * (i < 2))
            )
            for i in range(4)
        )
        if moved > 0.01:
            faults.append(
                f"neighbour-shift {name}: {one}: what stands after it moves {moved:.2f} px"
            )
    for k, v in cells.items():
        row, to = k[1:].split("-")
        rest = cells[f"c{row}-0"]
        for part in ("it", "after"):
            if any(
                abs(
                    (v[part][i] - v["cell"][i % 2] * (i < 2))
                    - (rest[part][i] - rest["cell"][i % 2] * (i < 2))
                )
                > 0.01
                for i in range(4)
            ):
                faults.append(
                    f"shift {name}: {NAMES[int(row)]}, {STATES[int(to)]}: the {part} box moves or grows"
                )
        if v["ring"] and to == "0" and "chosen" not in NAMES[int(row)]:
            value = ring(image, v["ring"], scale, ground)
            facts.append(f"ring {name}: {value:.1f}")
            if value < EDGE:
                faults.append(
                    f"edge-under-45 {name}: {NAMES[int(row)]}: {value:.1f}"
                )
LIVE = {
    "Button": "Button, disabled",
    "First button": "First button, disabled",
    "Destructive": "Destructive, disabled",
    "Quiet button": "Quiet button, disabled",
    "Option": "Option, disabled",
    "Option, chosen": "Option, chosen, disabled",
    "Tab": "Tab, disabled",
    "Field": "Field, disabled",
    "Choice of one": "Choice of one, disabled",
    "Choice, chosen": "Choice, chosen, disabled",
    "Choice of many": "Choice of many, disabled",
    "Choice of many, chosen": "Choice of many, chosen, disabled",
}
NO_EDGE = {"Tab, disabled", "Quiet button, disabled"}
CHOSEN = {
    "Option, disabled": "Option, chosen, disabled",
    "Choice of one, disabled": "Choice, chosen, disabled",
    "Choice of many, disabled": "Choice of many, chosen, disabled",
}
offs = json.load(open(f"{OUT}/offs-{THEME}.json"))
for name, cells in offs.items():
    scale = float(name.split("-")[2])
    image = Image.open(f"{OUT}/{name}.png").convert("RGB")
    ground = image.getpixel((2, 2))
    whole = {one: cut(image, it, scale) for one, it, _ in cells}
    marks = {one: cut(image, mark, scale) for one, _, mark in cells}
    alive = {
        one: cut(image, boxes[name][f"c{at}-0"]["it"], scale)
        for at, one in enumerate(NAMES)
    }
    least = scale * scale * 20
    for live, off in LIVE.items():
        changed = seen(alive[live], whole[off])
        if changed < least:
            faults.append(
                f"off-alike {name}: {off} looks as {live}: {changed} pixels"
            )
        if off in NO_EDGE:
            continue
        box = marks[off]
        rim = box.crop(
            (
                round(box.width * 0.2),
                0,
                round(box.width * 0.8),
                max(1, round(scale)),
            )
        )
        loud = max(lc({(p, ground) for p in rim.get_flattened_data()}).values())
        if THEME == "forced" and not any(
            max(p) - min(p) > 80 for p in rim.get_flattened_data()
        ):
            faults.append(
                f"off-edge {name}: {off}: its edge does not take the colour of what is disabled"
            )
        if THEME != "forced" and loud > DIM:
            faults.append(
                f"off-edge {name}: {off}: its edge is as loud as Lc {loud:.1f}"
            )
    for plain, chosen in CHOSEN.items():
        a, b = marks[plain], marks[chosen]
        words = whole["Button, disabled"]
        most = max(
            lc({(p, ground) for p in words.get_flattened_data()}).values()
        )
        rim = round(3 * scale)
        inner = b.crop((rim, rim, b.width - rim, b.height))
        loud = max(
            lc({(p, ground) for p in inner.get_flattened_data()}).values()
        )
        if loud > most + 1:
            faults.append(
                f"off-mark-loud {name}: {chosen}: its mark has Lc {loud:.1f}, the words of what is disabled {most:.1f}"
            )
        if plain.startswith("Option"):
            deep = round(3 * scale)
            strip = b.crop(
                (
                    round(3 * scale),
                    b.height - deep,
                    b.width - round(3 * scale),
                    b.height - 1,
                )
            )
            strong = lc({(p, ground) for p in strip.get_flattened_data()})
            share = sum(
                strong[p, ground] >= EDGE for p in strip.get_flattened_data()
            ) / (strip.width * strip.height)
            if share < 0.95:
                faults.append(
                    f"off-mark-lost {name}: {chosen}: {share:.0%} of its bar is seen"
                )
        elif seen(a, b) < least:
            faults.append(
                f"off-mark-lost {name}: {chosen}: {seen(a, b)} pixels of its mark"
            )
SEEN_NOT = (
    "not looked at: what a control says to a screen reader; a control with "
    "other words, in Brand, or in a real contrast theme; a switch"
)
print("\n".join(facts))
print(SEEN_NOT)
print("least of a mark kept:", *min(shares))
print(
    f"{len(boxes)} sheets of {len(NAMES)} controls in {len(STATES)} states, "
    f"{len(faults)} faults"
)
print("\n".join(faults[:40]))
