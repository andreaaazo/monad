# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The runs under a claim, and the tie from the claim to the step its number names, as SVG."""

import json
from dataclasses import dataclass
from pathlib import Path

from measure import width

DATA = json.loads((Path(__file__).parent / "lib" / "data.json").read_text())
BEDS = DATA["beds"]
CAP = 0.7273
LINE = 1.25
LIFT = 0.36


@dataclass(frozen=True)
class Slot:
    """What a piece gives its shape: the place, the size of the text, the widths of the marks."""

    thing: int
    height: int
    gutter: int
    group: float
    text: int
    tie: int
    run: int

    @property
    def axis(self):
        return self.thing + self.gutter // 2


@dataclass(frozen=True)
class Group:
    """The runs of one thing, the level its number stands for, and its words."""

    runs: tuple[float, ...]
    level: float
    names: tuple[str, ...]


def rect(kind, x, y, w, h):
    return f'<rect class="{kind}" x="{x:g}" y="{y:g}" width="{w:g}" height="{h:g}"/>'


def tall(names, text):
    return ((len(names) - 1) * LINE + CAP) * text


def words(names, x, top, text, anchor="start"):
    return "".join(
        f'<text x="{x:g}" y="{top + (CAP + index * LINE) * text:.1f}" text-anchor="{anchor}">{line}</text>'
        for index, line in enumerate(names)
    )


def svg(slot, alt, body):
    return (
        f'<svg role="img" aria-label="{alt}" width="{slot.axis}" height="{slot.height}" '
        f'viewBox="0 0 {slot.axis} {slot.height}">{body}</svg>'
    )


def tie(slot, scale, levels, starts, measured, foot=False):
    """Thin from the claim to the two levels, thick along the length that the number names."""
    ys = sorted(slot.height - round(level * scale) for level in levels)
    top, low = ys
    left = slot.axis - slot.tie // 2
    out = [rect("tie", left, 0, slot.tie, low if not foot else slot.height)]
    for level, start in zip(levels, starts, strict=True):
        out.append(
            rect(
                "level",
                start,
                slot.height - round(level * scale),
                slot.axis - start,
                slot.tie,
            )
        )
    if foot:
        out.append(
            rect("level", 0, slot.height - slot.tie, slot.axis, slot.tie)
        )
    if measured:
        begin, end = (low, slot.height) if foot else (top, low + slot.tie)
        length = min(levels) if foot else abs(levels[0] - levels[1])
        out.append(
            f'<rect class="step" data-measured="{length:.4f}" data-scale="{scale:.6f}" x="{slot.axis - 2 * slot.tie:g}" '
            f'y="{begin:g}" width="{4 * slot.tie:g}" height="{end - begin:g}"/>'
        )
    return "".join(out)


def draw_runs(group, x, wide, slot, scale):
    cut = max(2, round(slot.run / 3))
    pitch = (wide + cut) / len(group.runs)
    out = []
    for index, value in enumerate(sorted(group.runs)):
        left = round(x + index * pitch)
        right = round(x + (index + 1) * pitch) - cut
        mark = rect(
            "run",
            left,
            slot.height - round(value * scale) - slot.run // 2,
            right - left,
            slot.run,
        )
        out.append(
            mark.replace(
                "<rect", f'<rect data-value="{value}" data-scale="{scale:.6f}"'
            )
        )
    return "".join(out)


def beside(group, x, wide, slot, scale):
    """The words of a group: under its lowest run, or over its highest when zero leaves no room."""
    lift = LIFT * slot.text
    size = max(width(line, slot.text) for line in group.names)
    if size > wide:
        raise ValueError(f"{group.names} is wider than its place")
    pitch = wide / len(group.runs)
    runs = sorted(group.runs)
    over = runs[: max(1, min(len(runs), int(size / pitch + 1)))]
    under = slot.height - round(min(over) * scale) + slot.run / 2 + lift
    if under + tall(group.names, slot.text) + lift < slot.height:
        top = under
    else:
        top = (
            slot.height
            - round(max(over) * scale)
            - slot.run / 2
            - lift
            - tall(group.names, slot.text)
        )
    if top < slot.group - 1:
        raise ValueError(
            f"{group.names} is {top:.0f}px under the claim, and needs {slot.group:.0f}"
        )
    return words(group.names, x, top, slot.text)


def fit(slot, highest):
    return (slot.height - slot.group - slot.run) / highest


def compare(first, second, slot, holds, alt, zero=None):
    """The default at the left, what is tried at the right, on one zero."""
    apart = slot.text
    wide = (slot.thing - apart) / 2
    scale = fit(slot, max(*first.runs, *second.runs))
    body = rect("level", 0, slot.height - slot.tie, slot.thing, slot.tie)
    body += tie(
        slot, scale, (first.level, second.level), (0, wide + apart), holds
    )
    body += draw_runs(first, 0, wide, slot, scale) + draw_runs(
        second, wide + apart, wide, slot, scale
    )
    body += beside(first, 0, wide, slot, scale) + beside(
        second, wide + apart, wide, slot, scale
    )
    if zero:
        body += words(
            (zero,),
            slot.thing,
            slot.height - (LIFT + CAP) * slot.text,
            slot.text,
            "end",
        )
    return svg(slot, alt, body)


def nearest(value, digits):
    return f"{int(value * 10**digits + 0.5) / 10**digits:.{digits}f}"


FIELDS = {
    "dry": ("dryDays", "days", 1),
    "water": ("litres", "litres", 0),
    "weeds": ("weeds", "kg", 1),
}


def two(spec, slot, holds):
    field, unit, digits = FIELDS[spec["of"]]
    groups = []
    for who, name in (("timer", "Timer"), ("soil", "Controller")):
        level = DATA[spec["of"]][who]
        value = nearest(level + 1e-9, digits)
        words_of = (value,) if spec.get("bare") else (name, f"{value} {unit}")
        groups.append(
            Group(tuple(bed[who][field] for bed in BEDS), level, words_of)
        )
    alt = " ".join(
        f"{name}, from the lowest: {', '.join(map(str, sorted(group.runs)))}; mean {nearest(group.level + 1e-9, digits)} {unit}."
        for name, group in zip(("Timer", "Controller"), groups, strict=True)
    )
    return compare(
        *groups,
        slot,
        holds,
        f"Twelve beds each, on one zero. {alt}",
        spec.get("zero"),
    )


def total(spec, slot, holds):
    totals = DATA["total"]
    groups = [
        Group(
            (totals[who],),
            totals[who],
            (*spec["names"][who], f"{totals[who]:,} litres"),
        )
        for who in ("timer", "soil")
    ]
    return compare(
        *groups,
        slot,
        holds,
        f"Litres in 60 days: timer {totals['timer']:,}, controller {totals['soil']:,}.",
        spec.get("zero"),
    )


def share(spec, slot, holds):
    field = FIELDS[spec["of"]][0]
    part = DATA[spec["of"]]["soil"]
    whole = DATA["days"]
    runs = tuple(bed["soil"][field] for bed in BEDS)
    lift = LIFT * slot.text
    names = ("All 60 days",)
    scale = (slot.height - slot.group - tall(names, slot.text) - lift) / whole
    body = tie(slot, scale, (whole, part), (0, 0), holds, foot=True)
    body += draw_runs(Group(runs, part, ()), 0, slot.thing, slot, scale)
    body += words(
        names,
        0,
        slot.height - round(whole * scale) - lift - tall(names, slot.text),
        slot.text,
    )
    dry = ("Too dry", f"{nearest(part, 1)} days")
    body += words(
        dry,
        0,
        slot.height - round(max(runs) * scale) - lift - tall(dry, slot.text),
        slot.text,
    )
    alt = f"Of 60 days, those with too dry soil for each of 12 beds: {', '.join(map(str, sorted(runs)))}. Mean {nearest(part, 1)}."
    return svg(slot, alt, body)


def trend(spec, slot, holds):
    beds = [bed[spec["of"]]["water"] for bed in BEDS]
    mean = [sum(day) / len(day) for day in zip(*beds, strict=True)]
    first, last = 35, 43
    scale = fit(slot, max(map(max, beds)))
    pitch = slot.thing / len(mean)
    cut = max(1, round(slot.run / 4))

    def days(values, kind, thick):
        return "".join(
            rect(
                kind,
                round(day * pitch),
                slot.height - round(value * scale) - thick // 2,
                round((day + 1) * pitch) - round(day * pitch) - cut,
                thick,
            )
            for day, value in enumerate(values)
        )

    lift = LIFT * slot.text
    body = rect("level", 0, slot.height - slot.tie, slot.thing, slot.tie)
    body += tie(
        slot,
        scale,
        (mean[first], mean[last]),
        (round(first * pitch), round(last * pitch)),
        holds,
    )
    body += "".join(days(bed, "bed", slot.tie) for bed in beds) + days(
        mean, "run", slot.run
    )
    high = ("6 July", f"{mean[first]:.0f}%")
    low = ("14 July", f"{mean[last]:.0f}%")
    level = slot.height - round(mean[last] * scale)
    body += words(
        high,
        slot.thing,
        slot.height - round(mean[first] * scale) - lift - tall(high, slot.text),
        slot.text,
        "end",
    )
    body += words(
        low,
        (last - 7) * pitch,
        level - tall(low, slot.text) / 2,
        slot.text,
        "end",
    )
    body += words(
        (spec["zero"],),
        slot.thing,
        slot.height - (LIFT + CAP) * slot.text,
        slot.text,
        "end",
    )
    alt = f"Water in the soil of 12 beds with the timer, in percent, day by day from zero. Mean: {mean[first]:.0f}% on 6 July, {mean[last]:.0f}% on 14 July."
    return svg(slot, alt, body)


KINDS = {"runs": two, "share": share, "total": total, "trend": trend}


def draw(spec, slot, holds):
    return KINDS[spec["kind"]](spec, slot, holds)
