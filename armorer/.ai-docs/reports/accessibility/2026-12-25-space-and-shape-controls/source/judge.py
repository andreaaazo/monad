# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import os
import subprocess
import sys
from collections import Counter, defaultdict
from itertools import combinations
from pathlib import Path

import numpy as np
from PIL import Image

WIDEST_LINE = 6
OUTSIDE = 14
INSIDE = 12
NEAR = 2
SHORTEST = 12
LONGEST_GAP = 6
NOISE = 5
SMALL = {"checkbox", "radio", "switch"}
MARK = 24
MARKED = {"menuitem", "menuitemcheckbox", "menuitemradio", "option", "tab"}
LEVELS = (15, 30, 45)
UNEDGED = {"link", "menuitem", "option", "row", "tab", "treeitem"}
PLAIN = {"rest", "hover", "pressed"}
ALIKE = [
    {"hover", "focus"},
    {"hover", "pressed"},
    {"focus", "pressed"},
    {"focus+hover", "pressed"},
    {"focus+hover", "focus+pressed"},
]


class Contrast:
    def __init__(self):
        self.program = subprocess.Popen(
            [os.environ["ARMORER_LC"]],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            text=True,
        )
        self.known = {}

    def many(self, shapes, grounds):
        shapes = np.asarray(shapes, dtype=np.int64).ravel()
        grounds = np.asarray(grounds, dtype=np.int64).ravel()
        keys, back = np.unique((shapes << 24) | grounds, return_inverse=True)
        new = [key for key in keys.tolist() if key not in self.known]
        for at in range(0, len(new), 2000):
            part = new[at : at + 2000]
            self.program.stdin.write(
                "".join(f"{k >> 24:06x} {k & 0xFFFFFF:06x}\n" for k in part)
                + "\n"
            )
            self.program.stdin.flush()
            for key in part:
                self.known[key] = float(self.program.stdout.readline())
        return np.array([self.known[key] for key in keys.tolist()])[back]

    def one(self, shape, ground):
        return round(float(self.many([shape], [ground])[0]), 1)

    def apart(self, a, b):
        return np.maximum(np.abs(self.many(a, b)), np.abs(self.many(b, a)))


contrast = Contrast()


def image(path):
    pixels = np.asarray(Image.open(path).convert("RGB"), dtype=np.int64)
    return (pixels[..., 0] << 16) | (pixels[..., 1] << 8) | pixels[..., 2]


def channels(color):
    return (color >> 16 & 255, color >> 8 & 255, color & 255)


def alike(a, b, by=NEAR):
    return all(
        abs(x - y) <= by for x, y in zip(channels(a), channels(b), strict=True)
    )


def text(color):
    return f"#{color:06x}"


def strips(profile):
    out = []
    for color in profile.tolist():
        if out and alike(out[-1][0], color, 0):
            out[-1][1] += 1
        else:
            out.append([color, 1.0])
    at = 1
    while at < len(out) - 1:
        before, (color, size), after = out[at - 1], out[at], out[at + 1]
        if size == 1 and between(before[0], color, after[0]):
            share = part(before[0], color, after[0])
            after[1] += share
            before[1] += 1 - share
            out.pop(at)
            continue
        at += 1
    return out


def between(a, color, b):
    span = [y - x for x, y in zip(channels(a), channels(b), strict=True)]
    if max(map(abs, span)) < 12:
        return False
    shares = [
        (c - x) / s
        for x, c, s in zip(channels(a), channels(color), span, strict=True)
        if abs(s) >= 12
    ]
    return (
        min(shares) > 0.02
        and max(shares) < 0.98
        and max(shares) - min(shares) < 0.12
    )


def part(a, color, b):
    spans = [
        (abs(y - x), (c - x) / (y - x))
        for x, c, y in zip(
            channels(a), channels(color), channels(b), strict=True
        )
        if x != y
    ]
    return max(spans)[1]


def drawn(profile, start, scale):
    found = strips(profile)
    widest = WIDEST_LINE * scale + 0.5
    out = []
    at = start
    for index, (color, size) in enumerate(found):
        if (
            0 < index < len(found) - 1
            and size <= widest
            and not alike(color, found[0 if at < 0 else -1][0])
        ):
            out.append(
                {
                    "color": color,
                    "from": at,
                    "inside": found[index + 1][0],
                    "outside": found[index - 1][0],
                    "size": size,
                }
            )
        at += size
    return out, found[0][0], found[-1][0]


def sides(pixels, box, scale, round_edge, kind=""):
    left, top = box["x"] * scale, box["y"] * scale
    width, height = box["w"] * scale, box["h"] * scale
    out = {}
    for name in ("top", "right", "bottom", "left"):
        flat = name in ("top", "bottom")
        grid = pixels if flat else pixels.T
        along, across = (left, top) if flat else (top, left)
        length, depth = (width, height) if flat else (height, width)
        edge = across if name in ("top", "left") else across + depth
        sign = 1 if name in ("top", "left") else -1
        outside = int(OUTSIDE * scale)
        inside = int(
            max(3 * scale, depth * 0.3)
            if kind in SMALL
            else min(INSIDE * scale, depth / 2)
        )
        middle = along + length / 2
        half = min(length * 0.35, 60 * scale)
        first, last = (
            (int(middle), int(middle) + 1)
            if round_edge
            else (round(middle - half), round(middle + half))
        )
        near = round(edge)
        rows = (
            np.arange(near - outside, near + inside)
            if sign > 0
            else np.arange(near + outside - 1, near - inside - 1, -1)
        )
        if (
            rows.min() < 0
            or rows.max() >= grid.shape[0]
            or first < 0
            or last > grid.shape[1]
            or last <= first
        ):
            out[name] = None
            continue
        out[name] = side(grid[rows][:, first:last], -outside, scale)
    return own(out, kind == "link")


def own(edges, link):
    read = [edge for edge in edges.values() if edge]
    places = [[line["at"] for line in edge["lines"]] for edge in read]

    def around(line):
        return sum(
            any(abs(at - line["at"]) <= 1 for at in side) for side in places
        )

    kept = [
        [
            line
            for line in edge["lines"]
            if line["at"] >= (-3 if link else -0.5)
            or around(line) >= max(1, len(read) - 1)
        ]
        for edge in read
    ]
    for edge, lines in zip(read, kept, strict=True):
        edge["lines"] = lines
    return edges


def side(band, start, scale):
    readings = Counter()
    kept = {}
    for index in range(band.shape[1]):
        key = band[:, index].tobytes()
        readings[key] += 1
        kept[key] = index
    best = None
    for key, many in readings.most_common():
        lines, outside, inside = drawn(band[:, kept[key]], start, scale)
        ink = sum(line["size"] for line in lines)
        rank = (len(lines), ink, many)
        if many >= max(1, band.shape[1] * 0.04) and (
            best is None or rank > best[0]
        ):
            best = (rank, lines, outside, inside)
    if best is None:
        return None
    _, lines, outside, inside = best
    out = []
    for line in lines:
        row = band[int(round(line["from"] - start + line["size"] / 2 - 0.5))]
        inked = np.array([alike(c, line["color"], 10) for c in row.tolist()])
        runs = lengths(inked)
        dashes = [n for on, n in runs[1:-1] if on]
        gaps = [n for on, n in runs[1:-1] if not on]
        out.append(
            {
                "at": round(line["from"] / scale, 2),
                "color": text(line["color"]),
                "dash": float(np.median(dashes)) if dashes else None,
                "gap": float(np.median(gaps)) if gaps else None,
                "inked": round(float(inked.mean()), 2),
                "lcInside": contrast.one(line["color"], line["inside"]),
                "lcOutside": contrast.one(line["color"], line["outside"]),
                "px": round(line["size"], 2),
            }
        )
    return {
        "inside": text(inside),
        "lines": out,
        "outside": text(outside),
        "step": contrast.one(inside, outside),
    }


def lengths(flags):
    out = []
    for flag in flags.tolist():
        if out and out[-1][0] == flag:
            out[-1][1] += 1
        else:
            out.append([flag, 1])
    return [tuple(run) for run in out]


def form(edges, scale):
    def of(name):
        one = edges[name]
        if one is None:
            return "unread"
        return (
            " + ".join(
                f"{said(line['px'], scale)}"
                f"@{said(line['at'] * scale, scale)}"
                + (" dashed" if line["inked"] < 0.9 else "")
                for line in one["lines"]
            )
            or "none"
        )

    read = [of(name) for name in edges]
    if len(set(read)) == 1:
        return read[0]
    return ", ".join(
        f"{name} {seen}" for name, seen in zip(edges, read, strict=True)
    )


def said(size, scale):
    return f"{round(round(size * 2) / 2 / scale, 2) + 0.0:g}"


def rhythm(edges):
    one = next((edge for edge in edges.values() if edge), None)
    if not one or not one["lines"]:
        return None
    first = one["lines"][0]["at"]
    return tuple(
        (round(line["at"] - first), round(line["px"])) for line in one["lines"]
    )


def change(a, b, scale):
    if a.shape != b.shape:
        return None
    where = a != b
    area = float(where.sum()) / scale**2
    if where.sum() < NOISE:
        return {"area": 0, **{f"lc{level}": 0 for level in LEVELS}, "most": 0}
    apart = contrast.apart(a[where], b[where])
    return {
        "area": round(area, 1),
        **{
            f"lc{level}": round(float((apart >= level).sum()) / scale**2, 1)
            for level in LEVELS
        },
        "most": round(float(apart.max()), 1),
    }


def inset(box, clip):
    return {**box, "x": box["x"] - clip["x"], "y": box["y"] - clip["y"]}


def words(pixels, bare, box, scale):
    top, left = round(box["y"] * scale), round(box["x"] * scale)
    inside = (
        slice(max(0, top), top + round(box["h"] * scale)),
        slice(max(0, left), left + round(box["w"] * scale)),
    )
    pixels, bare = pixels[inside], bare[inside]
    where = pixels != bare
    if not where.any():
        return None, None
    apart = contrast.many(pixels[where], bare[where])
    most = np.abs(apart).argmax()
    return round(float(apart[most]), 1), f"#{int(pixels[where][most]):06x}"


def shift(facts, still):
    pairs = zip(facts["texts"], still["texts"], strict=False)
    by = [max(abs(x - u), abs(y - v)) for (x, y), (u, v) in pairs]
    return {
        "neighbours": round(facts["moved"]["far"], 2),
        "size": round(
            max(
                abs(facts["root"]["w"] - still["root"]["w"]),
                abs(facts["root"]["h"] - still["root"]["h"]),
            ),
            2,
        ),
        "words": round(max(by, default=0), 2),
    }


def states(found, folder):
    scale = found["scale"]
    groups = defaultdict(list)
    for record in found["states"]:
        groups[record["index"]].append(record)
    out = []
    for records in groups.values():
        still = next(r for r in records if r["doing"] == "rest")
        seen = {}
        row = {
            "class": still["class"],
            "doing": {},
            "is": still["is"],
            "kind": still["kind"],
            "name": still["name"],
            "pairs": {},
        }
        for record in records:
            facts = record["facts"]
            one = {"how": record["how"]}
            if record["how"] == "reached":
                pixels = image(folder / f"{record['file']}.png")
                seen[record["doing"]] = pixels
                box = inset(facts["edge"], record["clip"])
                small = min(box["w"], box["h"])
                round_edge = facts["roundShare"] >= 50 or (
                    facts["round"] >= small / 2 > 0
                )
                bare = image(folder / f"{record['file']}-bare.png")
                edges = sides(
                    bare,
                    box,
                    scale,
                    round_edge,
                    still["kind"],
                )
                strongest, ink = words(pixels, bare, box, scale)
                one |= {
                    "clipped": facts["clipped"],
                    "box": {
                        "h": round(box["h"], 2),
                        "w": round(box["w"], 2),
                        "x": round(box["x"], 2),
                        "y": round(box["y"], 2),
                    },
                    "edges": edges,
                    "file": str(
                        (folder / f"{record['file']}.png").relative_to(OUT)
                    ),
                    "form": form(edges, scale),
                    "ink": strongest,
                    "inkColor": ink,
                    "matches": facts["matches"],
                    "moves": record["moves"],
                    "shift": shift(facts, still["facts"]),
                    "style": facts["style"],
                }
            row["doing"][record["doing"]] = one
        for a, b in combinations(seen, 2):
            row["pairs"][f"{a} | {b}"] = {
                **(change(seen[a], seen[b], scale) or {}),
                "form": row["doing"][a]["form"] != row["doing"][b]["form"],
            }
        ring = row["pairs"].get("rest | focus")
        if ring:
            box = still["facts"]["edge"]
            ring["ofRing"] = round(
                ring["lc45"] / (4 * (box["w"] + box["h"])), 2
            )
        out.append(row)
    return out


def plain(names):
    return set(names.split(".")) - {"", "error", "off"}


def mark(pixels, box):
    left, top = round(box["x"]), round(box["y"])
    return pixels[
        max(0, top - 4) : top + round(box["h"]) + 4,
        max(0, left - 4) : left + round(box["w"]) + 4,
    ]


def beside(one, two, folder_images):
    """What stands beside the words of two entries, compared from their first corner."""
    first, second = one["box"], two["box"]
    size = [
        round(min(first[side], second[side]))
        - (0 if abs(first[side] - second[side]) < 1 else 8)
        for side in ("h", "w")
    ]
    parts = []
    for entry in (one, two):
        top, left = round(entry["box"]["y"]), round(entry["box"]["x"])
        pixels = folder_images(entry, "-bare")
        parts.append(pixels[top : top + size[0], left : left + size[1]])
    return change(*parts, 1)


def looks(rows, folder_images):
    out = []
    for a, b in combinations(rows, 2):
        if (
            a["kind"] != b["kind"]
            or a["is"] == b["is"]
            or plain(a["class"]) != plain(b["class"])
        ):
            continue
        for x, one in a["doing"].items():
            for y, two in b["doing"].items():
                if one["how"] != "reached" or two["how"] != "reached":
                    continue
                if one["form"] != two["form"]:
                    continue
                pair = {
                    "a": [a["class"], a["is"], x],
                    "b": [b["class"], b["is"], y],
                    "form": one["form"],
                    "kind": a["kind"],
                }
                if one["inkColor"] and two["inkColor"]:
                    pair["words"] = apart(one["inkColor"], two["inkColor"])
                first, second = one["edges"]["top"], two["edges"]["top"]
                if first and second:
                    pair["fill"] = apart(first["inside"], second["inside"])
                    if first["lines"] and second["lines"]:
                        pair["line"] = max(
                            apart(x["color"], y["color"])
                            for x, y in zip(
                                first["lines"], second["lines"], strict=True
                            )
                        )
                if a["kind"] in SMALL:
                    pair["pixels"] = change(
                        mark(folder_images(one), one["box"]),
                        mark(folder_images(two), two["box"]),
                        1,
                    )
                if a["kind"] in MARKED:
                    pair["beside"] = beside(one, two, folder_images)
                out.append(pair)
    return out


def apart(a, b):
    a, b = int(a[1:], 16), int(b[1:], 16)
    return round(float(contrast.apart([a], [b])[0]), 1)


def straight(pixels):
    height, width = pixels.shape
    differs = np.zeros((height + 1, width), dtype=bool)
    differs[1:height] = pixels[1:] != pixels[:-1]
    out = []
    for size in range(1, WIDEST_LINE + 1):
        rows = np.arange(1, height - size)
        mark = differs[rows] & differs[rows + size]
        for inner in range(1, size):
            mark &= ~differs[rows + inner]
        above = pixels[np.maximum(rows - WIDEST_LINE - 1, 0)]
        below = pixels[np.minimum(rows + size + WIDEST_LINE, height - 1)]
        mark &= (pixels[rows] != above) & (pixels[rows] != below)
        for index in np.flatnonzero(mark.any(axis=1)):
            y = int(rows[index])
            out += along(pixels, y, size, np.flatnonzero(mark[index]))
    return out


def along(pixels, y, size, columns):
    row = pixels[y]
    out = []
    current = None
    for x in columns.tolist():
        color = int(row[x])
        if current and x - current["to"] <= LONGEST_GAP:
            if not alike(color, current["color"]):
                continue
            if x - current["to"] > 1:
                current["dashes"] += 1
            current["to"] = x
            current["ink"] += 1
            continue
        if current:
            out.append(current)
        current = {
            "color": color,
            "dashes": 1,
            "from": x,
            "ink": 1,
            "size": size,
            "to": x,
            "y": y,
        }
    if current:
        out.append(current)
    kept = []
    for line in out:
        line["length"] = line["to"] - line["from"] + 1
        if line["length"] < SHORTEST or line["ink"] < line["length"] * 0.3:
            continue
        if line["dashes"] in (2, 3) and line["ink"] < line["length"] * 0.8:
            continue
        middle = (line["from"] + line["to"]) // 2
        line["ground"] = int(pixels[max(y - 1, 0), middle])
        kept.append(line)
    return kept


def view(record, folder, forced):
    pixels = image(folder / f"{record['name']}-bare.png")
    lines = {"across": straight(pixels), "down": straight(pixels.T)}
    everything = lines["across"] + lines["down"]
    length = sum(line["length"] for line in everything)
    area = pixels.size
    weight = (
        float(
            np.abs(
                contrast.many(
                    [line["color"] for line in everything],
                    [line["ground"] for line in everything],
                )
            )
            @ np.array([line["length"] for line in everything])
        )
        if everything
        else 0
    )
    size = record["size"]
    targets = record["targets"]
    return {
        "controls": record["frames"]["controls"],
        "frames": record["frames"]["closed"],
        "lines": None
        if forced
        else {
            "across": len(lines["across"]),
            "dashed": sum(line["dashes"] > 3 for line in everything),
            "down": len(lines["down"]),
            "ink": round(
                100
                * sum(line["ink"] * line["size"] for line in everything)
                / area,
                2,
            ),
            "length": length,
            "meanLc": round(weight / length, 1) if length else 0,
            "perControl": round(
                len(everything) / max(1, record["frames"]["controls"]), 2
            ),
            "strokes": sum(line["dashes"] for line in everything),
            "total": len(everything),
        },
        "overflows": record["wide"] > size["width"],
        "size": f"{size['width']}x{size['height']}",
        "targets": aims(targets),
    }


def aims(targets):
    out = []
    for one in targets:
        if one.get("covered") or "disabled" in one["is"]:
            continue
        hit = one["hit"]
        out.append(
            {
                "class": one["class"],
                "drawn": [
                    round(one["drawn"]["w"], 1),
                    round(one["drawn"]["h"], 1),
                ],
                "hit": [hit["w"], hit["h"]],
                "is": one["is"],
                "kind": one["kind"],
                "name": one["name"],
                "near": one["near"],
                "sentence": one["sentence"],
                "spaced24": not one["crowded"],
            }
        )
    return {
        "all": out,
        "covered": [one["name"] for one in targets if one.get("covered")],
        "under24": [t["name"] for t in out if under(t, 24)],
        "under24Crowded": [
            t["name"] for t in out if under(t, 24) and not t["spaced24"]
        ],
        "under44": [t["name"] for t in out if under(t, 44)],
    }


def under(target, least):
    return not target["sentence"] and min(target["hit"]) < least - 0.5


def layer(record, folder, scale):
    after = image(folder / f"{record['file']}-bare.png")
    shut = image(folder / f"{record['shut']}.png")
    covers = [cover for cover in record["covers"] if cover.get("seen")]
    out = []
    for index, cover in enumerate(covers):
        below = covers[index - 1] if index else None
        out.append(
            {
                "layer": cover["layer"],
                "border": cover["border"],
                "edges": sides(after, cover, scale, False),
                "ground": ground(after, cover, scale, covers[index + 1 :]),
                "modal": cover["modal"],
                "name": cover["selector"],
                "radius": cover["radius"],
                "shadow": cover["shadow"],
                "size": [round(cover["w"]), round(cover["h"])],
                "around": around(
                    after, shut, cover, scale, covers[index + 1 :]
                ),
                "overLast": (
                    around(
                        after,
                        shut,
                        cover,
                        scale,
                        covers[index + 1 :],
                        below,
                    )
                    if below
                    else None
                ),
            }
        )
    return {
        "covers": out,
        "file": str((folder / f"{record['file']}.png").relative_to(OUT)),
        "missing": [
            cover["selector"]
            for cover in record["covers"]
            if not cover.get("seen")
        ],
        "moves": record["moves"],
        "name": record["name"],
        "page": behind(after, shut, covers, scale),
        **read(record["readings"]),
        "twins": twins(out),
    }


def read(readings):
    """Each word of the page, letter by letter: seen, cut, covered, blank, out of sight."""
    if len({len(words) for pair in readings for words in pair}) != 1:
        raise ValueError("the words of the page changed while a layer opened")
    steps = [
        {
            "before": sum(was in "sk" for was in one),
            "blanked": sum(
                was in "sk" and now == "b" for was, now in zip(one, two)
            ),
            "covered": sum(
                was in "sk" and now == "c" for was, now in zip(one, two)
            ),
            "cut": sum(was == "s" and now == "k" for was, now in zip(one, two)),
        }
        for one, two in readings
    ]
    last = readings[-1][1]
    seen = [
        bool(set(word) & set("sk"))
        for word in zip(*(was for was, _ in readings))
    ]
    return {
        "before": sum(seen),
        "blanked": sum(was and now == "b" for was, now in zip(seen, last)),
        "cut": last.count("k"),
        "steps": steps,
    }


def twins(covers):
    out = []
    for a, b in combinations(covers, 2):
        if look(a) == look(b):
            out.append([a["name"], b["name"]])
    return out


def look(cover):
    return tuple(
        cover[part] for part in ("border", "ground", "radius", "shadow")
    )


def ground(after, cover, scale, above):
    free = np.zeros(after.shape, dtype=bool)
    for one, inside in ((cover, True), *((other, False) for other in above)):
        left, top = (max(0, round(one[side] * scale)) for side in "xy")
        free[
            top : round((one["y"] + one["h"]) * scale),
            left : round((one["x"] + one["w"]) * scale),
        ] = inside
    seen = after[free]
    return (
        text(Counter(seen.tolist()).most_common(1)[0][0]) if seen.size else None
    )


def around(after, shut, cover, scale, above, only=None):
    height, width = after.shape
    left, top = round(cover["x"] * scale), round(cover["y"] * scale)
    right = round((cover["x"] + cover["w"]) * scale)
    bottom = round((cover["y"] + cover["h"]) * scale)
    reach, deep, far = (
        round(12 * scale),
        round(8 * scale),
        round(OUTSIDE * scale),
    )
    corner = round(max(4, float(cover["radius"].split("px")[0] or 0)) * scale)
    best, steps, fades, depths = [], [], [], []
    points = [
        *(((x, top), (0, 1)) for x in range(left + corner, right - corner)),
        *(
            ((x, bottom - 1), (0, -1))
            for x in range(left + corner, right - corner)
        ),
        *(((left, y), (1, 0)) for y in range(top + corner, bottom - corner)),
        *(
            ((right - 1, y), (-1, 0))
            for y in range(top + corner, bottom - corner)
        ),
    ]
    own, base, across = [], [], []
    for (x, y), (dx, dy) in points:
        ox, oy = x - dx * far, y - dy * far
        if not (0 <= ox < width and 0 <= oy < height):
            continue
        if not (0 <= x < width and 0 <= y < height):
            continue
        if any(
            within(ox, oy, c, scale) or within(x, y, c, scale) for c in above
        ):
            continue
        if only and not within(ox, oy, only, scale):
            continue
        ground = int(after[oy, ox])
        zone = [int(after[y + dy * d, x + dx * d]) for d in range(deep)]
        for d in range(1, reach + 1):
            px, py = x - dx * d, y - dy * d
            if after[py, px] != shut[py, px]:
                zone.append(int(after[py, px]))
        own.append(zone)
        base.append(ground)
        across.append(int(after[y + dy * (deep - 1), x + dx * (deep - 1)]))
        rows = [int(after[y - dy * d, x - dx * d]) for d in range(1, far)]
        distinct = len(set(rows))
        depths.append(distinct)
        fades.append((rows[0], ground))
    if not own:
        return None
    flat = [
        (z, g) for zone, g in zip(own, base, strict=True) for z in set(zone)
    ]
    apart_all = contrast.apart([z for z, _ in flat], [g for _, g in flat])
    at = 0
    for zone in own:
        many = len(set(zone))
        best.append(float(apart_all[at : at + many].max()))
        at += many
    steps = contrast.apart(across, base)
    fade = contrast.apart([a for a, _ in fades], [b for _, b in fades])
    best = np.array(best)
    return {
        "fadeLc": round(float(np.median(fade)), 1),
        "fadeTones": float(np.median(depths)),
        "least": round(float(np.percentile(best, 5)), 1),
        "median": round(float(np.median(best)), 1),
        "points": len(best),
        **{
            f"share{level}": round(float((best >= level).mean()), 3)
            for level in LEVELS
        },
        "step": round(float(np.median(steps)), 1),
    }


def within(x, y, cover, scale):
    return (
        cover["x"] * scale <= x < (cover["x"] + cover["w"]) * scale
        and cover["y"] * scale <= y < (cover["y"] + cover["h"]) * scale
    )


def behind(after, shut, covers, scale):
    free = np.ones(after.shape, dtype=bool)
    margin = round(24 * scale)
    for cover in covers:
        left = max(0, round(cover["x"] * scale) - margin)
        top = max(0, round(cover["y"] * scale) - margin)
        free[
            top : round((cover["y"] + cover["h"]) * scale) + margin,
            left : round((cover["x"] + cover["w"]) * scale) + margin,
        ] = False
    if not free.any() or after.shape != shut.shape:
        return None
    was, now = shut[free], after[free]

    def ink(values):
        ground = Counter(values.tolist()).most_common(1)[0][0]
        lc = np.abs(contrast.many(values, np.full(values.shape, ground)))
        strong = lc[lc > 1]
        return ground, (
            round(float(np.percentile(strong, 95)), 1) if strong.size else 0
        )

    (ground_was, ink_was), (ground_now, ink_now) = ink(was), ink(now)
    return {
        "changed": round(float((was != now).mean()), 3),
        "ground": [text(ground_was), text(ground_now)],
        "groundLc": round(
            float(contrast.apart([ground_was], [ground_now])[0]), 1
        ),
        "strongest": [ink_was, ink_now],
    }


def sheet(rows, target):
    doing = [
        d for d in rows[0]["doing"] if any(d in row["doing"] for row in rows)
    ]
    tiles = []
    for row in rows:
        line = []
        for name in doing:
            one = row["doing"].get(name, {"how": "absent"})
            line.append(
                Image.open(OUT / one["file"]).convert("RGB")
                if one["how"] == "reached"
                else None
            )
        tiles.append(line)
    wide = [
        max((t.width for t in column if t), default=20)
        for column in zip(*tiles, strict=True)
    ]
    wide = [min(w, 420) for w in wide]
    tall = [max((t.height for t in line if t), default=20) for line in tiles]
    whole = Image.new(
        "RGB", (sum(wide) + 4 * len(wide), sum(tall) + 4 * len(tall)), "#777777"
    )
    y = 0
    for line, height in zip(tiles, tall, strict=True):
        x = 0
        for tile, width in zip(line, wide, strict=True):
            if tile:
                whole.paste(
                    tile.crop((0, 0, min(tile.width, width), tile.height)),
                    (x, y),
                )
            x += width + 4
        y += height + 4
    target.parent.mkdir(parents=True, exist_ok=True)
    whole.save(target)


def flags(done):
    out = []

    def flag(name, basis, where, value=None):
        out.append(
            {"basis": basis, "flag": name, "value": value, "where": where}
        )

    for row in done["states"]:
        who = " ".join(
            [row["kind"], row["class"], "+".join(row["is"]) or "plain"]
        )
        rest = row["doing"]["rest"]
        off = "disabled" in row["is"]
        if row["kind"] not in UNEDGED and not off and rest["how"] == "reached":
            found = boundary(rest["edges"])
            if found == 0:
                flag("no-edge", "measure", who)
            elif found is not None and found < 45:
                flag("edge-under-45", "adr", who, found)
        for doing in ("hover", "focus", "pressed"):
            pair = row["pairs"].get(f"rest | {doing}")
            if not pair or off:
                continue
            if not pair["area"]:
                flag(
                    f"{doing}-silent",
                    "wcag" if doing == "focus" else "measure",
                    who,
                )
            elif pair["most"] < 15:
                flag(f"{doing}-hue-only", "measure", who, pair["most"])
            elif not pair["form"]:
                flag(f"{doing}-tone-only", "measure", who, pair["most"])
        held = row["pairs"].get("hover | pressed")
        moved = row["pairs"].get("rest | pressed")
        if held and moved and moved["area"] and not held["area"] and not off:
            flag("pressed-is-hover", "measure", who)
        for under, both in (
            ("hover", "focus+hover"),
            ("pressed", "focus+hover+pressed"),
        ):
            pair = row["pairs"].get(f"{under} | {both}")
            if (
                pair
                and not pair["area"]
                and row["kind"] != "field"
                and row["pairs"]["rest | focus"]["area"]
            ):
                basis = "wcag" if under == "hover" else "measure"
                flag("focus-lost", basis, f"{who} {both}")
        focus = row["pairs"].get("rest | focus")
        if focus and focus.get("ofRing", 1) < 0.95:
            flag("focus-under-ring", "measure", who, focus["ofRing"])
        for doing, one in row["doing"].items():
            if one["how"] != "reached":
                continue
            for name in ("neighbours", "size", "words"):
                if one["shift"][name] > 0.5:
                    flag(
                        "shift",
                        "measure",
                        f"{who} {doing}",
                        {name: one["shift"][name]},
                    )
            if one["clipped"]:
                flag("clipped", "wcag", f"{who} {doing}", one["clipped"])
            slow = [
                move["lasts"]
                for move in one["moves"]
                if not move["endless"] and move["lasts"]
            ]
            if slow:
                flag("moves", "adr", f"{who} {doing}", max(slow))
        if row["kind"] != "field":
            for a, b in combinations(row["doing"], 2):
                one, two = row["doing"][a], row["doing"][b]
                if "reached" != one["how"] or "reached" != two["how"]:
                    continue
                pair = row["pairs"].get(f"{a} | {b}")
                if (
                    {a, b} in ALIKE
                    and rhythm(one["edges"])
                    and rhythm(one["edges"]) == rhythm(two["edges"])
                    and pair["area"]
                ):
                    flag(
                        "same-lines",
                        "measure",
                        f"{who} {a} | {b}",
                        pair["most"],
                    )
    for pair in done.get("looks", []):
        lasting, other = (
            (pair["b"], pair["a"]) if pair["b"][1] else (pair["a"], pair["b"])
        )
        held = lasting[2] != "rest"
        if held:
            if other[1] or lasting[2] != other[2] or other[2] not in PLAIN:
                continue
        elif other[2] != "rest" if other[1] else other[2] not in PLAIN:
            continue
        where = " | ".join(
            f"{pair['kind']} {'+'.join(one[1]) or 'plain'} {one[2]}"
            for one in (pair["a"], pair["b"])
        )
        apart_by = [
            pair[name] for name in ("fill", "line", "words") if name in pair
        ]
        if pair.get("pixels"):
            apart_by = [pair["pixels"]["most"]]
        if pair.get("beside") and pair["beside"]["lc15"] >= MARK:
            apart_by.append(pair["beside"]["most"])
        most = max(apart_by, default=0)
        if held and most >= 15:
            continue
        flag(
            "state-lost"
            if held
            else "states-alike"
            if most < 15
            else "states-same-form",
            "measure",
            where,
            most,
        )
    for seen in done["views"]:
        aim = seen["targets"]
        for name, basis in (
            ("under24Crowded", "wcag"),
            ("under24", "measure"),
            ("under44", "adr"),
        ):
            if aim[name]:
                flag(f"target-{name}", basis, seen["size"], aim[name])
        if seen["overflows"]:
            flag("overflows", "measure", seen["size"])
    for opened in done["layers"]:
        for name in opened["missing"]:
            flag("cover-missing", "tool", f"{opened['name']} {name}")
        for cover in opened["covers"]:
            for part, name in (
                ("around", "cover-under-45"),
                ("overLast", "cover-on-cover-under-45"),
            ):
                read = cover[part]
                if read and read["share45"] < 0.95:
                    flag(
                        name,
                        "measure",
                        f"{opened['name']} {cover['name']}",
                        read["median"],
                    )
        if opened["blanked"] > 0:
            flag("blanked", "measure", opened["name"], opened["blanked"])
        if opened["cut"] > 0:
            flag("cut", "measure", opened["name"], opened["cut"])
        for pair in opened["twins"]:
            flag("cover-twins", "measure", f"{opened['name']} {pair}")
    return out


def boundary(edges):
    found = []
    for edge in edges.values():
        if edge is None:
            continue
        found.append(
            max(
                [abs(edge["step"])]
                + [abs(line["lcOutside"]) for line in edge["lines"]]
            )
        )
    return min(found, default=None)


def judge(path):
    found = json.loads(path.read_text())
    folder = path.parent
    rows = states(found, folder)
    out = {
        "layers": [
            layer(record, folder, found["scale"]) for record in found["layers"]
        ],
        "mode": found["mode"],
        "page": found["page"],
        "scale": found["scale"],
        "solution": found["solution"],
        "states": rows,
        "theme": found["theme"],
        "views": [
            view(record, folder, found["mode"] == "forced")
            for record in found["views"]
        ],
    }
    if rows and found["scale"] == 1:
        out["looks"] = looks(
            rows,
            lambda one, which="": image(
                (OUT / one["file"])
                .with_suffix("")
                .with_name(f"{Path(one['file']).stem}{which}.png")
            ),
        )
        sheet(
            rows,
            OUT
            / "sheets"
            / f"{found['solution']}-{found['page']}-{folder.name}.png",
        )
    out["flags"] = flags(out)
    return out


if __name__ == "__main__":
    OUT = Path(sys.argv[1]).resolve()
    for path in map(Path, sys.argv[2:]):
        done = judge(path.resolve())
        (path.parent / "measures.json").write_text(
            json.dumps(done, indent=1, sort_keys=True)
        )
        print(
            done["solution"],
            done["page"],
            path.parent.name,
            f"{len(done['states'])} controls, {len(done['flags'])} flags",
        )
