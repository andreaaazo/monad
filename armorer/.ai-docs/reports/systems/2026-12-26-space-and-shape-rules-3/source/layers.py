# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import subprocess
import sys

from PIL import Image

OUT, LC = sys.argv[1:3]


def lc(pairs):
    pairs = list(pairs)
    text = "\n".join(" ".join(map(str, [*a, *b])) for a, b in pairs)
    done = subprocess.run(
        [LC], input=text, text=True, capture_output=True, check=True
    ).stdout.split()
    return dict(zip(pairs, (abs(float(x)) for x in done), strict=True))


def outward(image, box, side, at, reach):
    left, top, right, bottom = (round(v) for v in box)
    for step in range(-2, reach):
        x, y = {
            "left": (left - 1 - step, at),
            "right": (right + step, at),
            "top": (at, top - 1 - step),
            "bottom": (at, bottom + step),
        }[side]
        if 0 <= x < image.width and 0 <= y < image.height:
            yield image.getpixel((x, y))


ORDER = [".menu", ".dialog", ".window.front", ".window.behind"]


def covered(x, y, above):
    return any(
        left - 14 <= x <= right + 14 and top - 14 <= y <= bottom + 14
        for left, top, right, bottom in above
    )


def lines(image, box, ground, reach, above=()):
    left, top, right, bottom = (round(v) for v in box)
    counts, weakest, points, seen = [], 200, 0, 0
    for side, low, high in (
        ("left", top, bottom),
        ("right", top, bottom),
        ("top", left, right),
        ("bottom", left, right),
    ):
        limit = image.width if side in ("top", "bottom") else image.height
        for at in range(max(low, 0) + 3, min(high, limit) - 3, 3):
            place = {
                "left": (left, at),
                "right": (right, at),
                "top": (at, top),
                "bottom": (at, bottom),
            }[side]
            if covered(*place, above):
                continue
            strip = list(outward(image, box, side, at, reach))
            if len(strip) < reach + 2:
                continue
            known = lc({(p, ground) for p in strip})
            strong = [known[p, ground] >= 45 for p in strip]
            groups = sum(
                on and not before
                for before, on in zip([False, *strong], strong, strict=False)
            )
            points += 1
            seen += any(strong[:4])
            weakest = min(weakest, max(known[p, ground] for p in strip[:4]))
            counts.append((groups, sum(strong[:4])))
    return max(set(counts), key=counts.count), weakest, seen / points


faults, kinds = [], {}
seen_views = json.load(open(f"{OUT}/boxes.json"))
for name, found in sorted(seen_views.items()):
    theme = name.split("-")[-1]
    image = Image.open(f"{OUT}/{name}.png").convert("RGB")
    heavy = []
    for kind, box in found.items():
        ground = image.getpixel((round(box[0]) + 6, round(box[1]) + 12))
        reach = 12 if kind == ".dialog" else 5
        above = [
            found[one] for one in ORDER[: ORDER.index(kind)] if one in found
        ]
        (groups, thick), weakest, share = lines(
            image, box, ground, reach, above
        )
        inside = 0
        if kind.startswith(".window"):
            x = round(box[0]) + 60
            column = [
                image.getpixel((x, y))
                for y in range(round(box[1]) + 38, round(box[1]) + 52)
            ]
            known = lc({(p, ground) for p in column})
            inside = sum(known[p, ground] >= 45 for p in column)
        ink = weakest > 80
        chain = (
            f"{kind} under its menu"
            if ".menu" in found and kind in (".window.front", ".dialog")
            else kind
        )
        kinds.setdefault(theme, {}).setdefault(chain, set()).add(
            (groups, thick, inside, ink)
        )
        if thick >= 2:
            heavy.append(kind)
        print(
            f"{name} {kind}: {groups} line(s), {thick} px at the edge, {inside} px under the head, seen on {share:.0%} of its edge, weakest {weakest:.1f}"
        )
        if kind == ".dialog":
            outer = image.getpixel((3, image.height - 3))
            _, around, _ = lines(image, box, outer, reach, above)
            print(
                f"{name}: its line on the ground outside, weakest {around:.1f}"
            )
            if around < 45:
                faults.append(
                    f"cover-under-45 {name}: {around:.1f} on the ground outside"
                )
        if share < 1:
            faults.append(
                f"layer-edge {name} {kind}: {share:.0%} of the edge reaches Lc 45"
            )
    if len(heavy) != 1:
        faults.append(f"not-one-in-front {name}: {heavy} have 2 px")
    if ".dialog" in found:
        left, top, right, bottom = (round(v) for v in found[".dialog"])
        page = image.getpixel((3, image.height - 3))
        if ".menu" in found:
            m_left, m_top, m_right, m_bottom = (
                round(v) for v in found[".menu"]
            )
        else:
            m_left, m_top, m_right, m_bottom = left, top, right, bottom
        away = {
            image.getpixel((x, y))
            for x in range(image.width)
            for y in range(image.height)
            if not (
                left - 13 <= x <= right + 13 and top - 13 <= y <= bottom + 13
            )
            and not (
                m_left - 3 <= x <= m_right + 3
                and m_top - 3 <= y <= m_bottom + 3
            )
        }
        most = max(lc({(p, page) for p in away}).values())
        print(f"{name}: the strongest thing behind the dialog is Lc {most:.1f}")
        if most > 30:
            faults.append(f"page-behind {name}: Lc {most:.1f}")
for theme, by in kinds.items():
    flat = [(form, kind) for kind, forms in by.items() for form in forms]
    for at, (form, kind) in enumerate(flat):
        for other, second in flat[at + 1 :]:
            if form == other and kind != second:
                faults.append(
                    f"layer-twins {theme}: {kind} and {second}: {form}"
                )
print(
    "not looked at: a layer at any width but 1440 and 390 px, the words in a layer, what moves when it opens"
)
print(f"{len(seen_views)} views, {len(faults)} faults")
print("\n".join(faults))
