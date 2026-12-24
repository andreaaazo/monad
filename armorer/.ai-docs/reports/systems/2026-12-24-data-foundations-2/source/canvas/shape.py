# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The runs under a claim, and the tie from the claim to the step its number names, as SVG."""

from dataclasses import dataclass, field, replace
from html import escape
from statistics import mean

from facts import RESULTS, level, said
from measure import width
from tokens import CAP

LINE = 1.25
LIFT = 0.36
BOLD = 600


@dataclass(frozen=True)
class Slot:
    """What a piece gives its shape: the place, the size of the text, the widths of the marks."""

    thing: int
    height: int
    gutter: int
    under: float
    text: int
    tie: int
    run: tuple
    small: tuple
    step: int

    @property
    def axis(self):
        return self.thing + self.gutter // 2

    def lane(self, count):
        """The run that fits a lane, by the data foundations; a run that would be a dot is refused."""
        for (thick, cut), least in ((self.run, 2.25), (self.small, 1.3)):
            if self.thing / count - cut >= least * thick:
                return thick, cut
        raise ValueError(
            f"{count} runs in {self.thing} px: each would be a dot"
        )

    @property
    def lift(self):
        return LIFT * self.text


@dataclass(frozen=True)
class Box:
    left: float
    top: float
    right: float
    bottom: float

    def meets(self, other):
        return (
            self.left < other.right
            and other.left < self.right
            and self.top < other.bottom
            and other.top < self.bottom
        )


@dataclass
class Shape:
    """A drawing that knows where its marks and its words stand, so that no word covers one."""

    slot: Slot
    scale: float
    body: list = field(default_factory=list)
    taken: list = field(default_factory=list)
    levels: list = field(default_factory=list)

    def y(self, value):
        """The top of the thin line of a value: zero is the line of zero."""
        return self.slot.height - self.slot.tie - round(value * self.scale)

    def rect(self, kind, x, y, w, h):
        self.body.append(
            f'<rect class="{kind}" x="{x:g}" y="{y:g}" width="{w:g}" height="{h:g}"/>'
        )
        if kind != "tie":
            self.taken.append(Box(x, y, x + w, y + h))

    def runs(self, values, x, wide, kind="run", size=None):
        thick, cut = size or self.slot.lane(len(values))
        pitch = (wide + cut) / len(values)
        for index, value in enumerate(values):
            left = round(x + index * pitch)
            right = round(x + (index + 1) * pitch) - cut
            middle = self.y(value) + self.slot.tie / 2
            self.rect(kind, left, middle - thick / 2, right - left, thick)

    def say(self, rows, x, places, what, own=None):
        """Write rows of (kind, text) at the first place where they cover nothing.

        A place is (anchor, x, side, y): the words stand over y or under it. The words of a level
        of their own stand nearer to it than to any other.
        """
        slot = self.slot
        wide = max(
            sum(
                width(
                    text, slot.text, BOLD if kind == "value" else 400, ("tnum",)
                )
                for kind, text in row
            )
            for row in rows
        )
        tall = ((len(rows) - 1) * LINE + CAP) * slot.text
        air = 2 * slot.tie
        for anchor, at, side, y in places:
            left = at if anchor == "start" else at - wide
            top = (
                y - slot.lift - tall
                if side == "over"
                else y + slot.tie + slot.lift
            )
            box = Box(
                left - air, top - air, left + wide + air, top + tall + air
            )
            inside = left >= x[0] - 1 and left + wide <= x[1] + 1
            high = top >= slot.under - 1
            low = top + tall <= slot.height - slot.lift + 1
            if (
                inside
                and high
                and low
                and not any(map(box.meets, self.taken))
                and self.belongs(Box(left, top, left + wide, top + tall), own)
            ):
                self.taken.append(Box(left, top, left + wide, top + tall))
                for index, row in enumerate(rows):
                    base = top + (CAP + index * LINE) * slot.text
                    words = "".join(
                        f'<tspan class="{kind}">{escape(text)}</tspan>'
                        for kind, text in row
                    )
                    self.body.append(
                        f'<text x="{at:g}" y="{base:.1f}" text-anchor="{anchor}">{words}</text>'
                    )
                return side, top
        raise ValueError(f"{what} has no place where it covers nothing")

    def belongs(self, words, own):
        """No other level that passes over or under the words is as near to them as their own."""
        if own is None:
            return True

        def off(y):
            return max(words.top - y - self.slot.tie, y - words.bottom, 0)

        return all(
            off(own) < off(y)
            for y, start in self.levels
            if y != own and start < words.right
        )

    def around(self, start, end, wide, y):
        """The places beside a level, the nearest first, with the middle of the word on its group."""
        half = wide / 2
        for far in range(0, round(LINE * self.slot.text), 2):
            for off in range(0, round(end - start + half), 4):
                for x in (start + off, start - off):
                    if start <= x + half <= end:
                        yield "start", x, "over", y - far
                        yield "start", x, "under", y + far

    def clear(self, x, wide, y):
        """The top of the runs that a word over the level y would cover, when they are near it."""
        cap = CAP * self.slot.text
        near = [
            box.top
            for box in self.taken
            if box.left < x + wide and box.right > x and y - cap <= box.top <= y
        ]
        return min(near, default=y)

    def tie(self, levels, starts, holds, foot=False):
        """Thin from the claim to the two levels, thick along the length that the number names."""
        slot = self.slot
        ys = sorted(self.y(one) for one in levels)
        self.levels = [
            (self.y(one), start)
            for one, start in zip(levels, starts, strict=True)
        ]
        self.levels.append((slot.height - slot.tie, 0))
        top, low = ys
        if foot:
            low = slot.height - slot.tie
        self.rect("tie", slot.axis - slot.tie // 2, 0, slot.tie, low)
        for one, start in zip(levels, starts, strict=True):
            self.rect("level", start, self.y(one), slot.axis - start, slot.tie)
        if foot:
            self.rect("level", 0, low, slot.axis, slot.tie)
            top = self.y(min(levels))
        if holds:
            self.rect(
                "step",
                slot.axis - slot.step // 2,
                top,
                slot.step,
                low + slot.tie - top,
            )

    def zero(self, text, ends):
        """The unit, and which way is better, over the zero line, at its right end when it is free."""
        slot = self.slot
        low = slot.height - slot.tie
        places = [("end", end, "over", low) for end in ends]
        self.say(
            [[("name", text)]],
            (0, slot.thing),
            [*places, ("start", 0, "over", low)],
            f"the zero, {text!r},",
        )

    def svg(self, alt):
        slot = self.slot
        return (
            f'<svg role="img" aria-label="{escape(alt)}" width="{slot.axis}" height="{slot.height}" '
            f'viewBox="0 0 {slot.axis} {slot.height}">{"".join(self.body)}</svg>'
        )


def fit(slot, thick, highest, highest_level, rows=1):
    """The scale at which the highest run, and the words over the highest level, stay under the claim."""
    room = slot.height - slot.under - slot.tie
    words = ((rows - 1) * LINE + CAP) * slot.text + 2 * slot.lift
    return min((room - thick) / highest, (room - words) / highest_level)


def unit(result, spec):
    """The words of the zero; "short" leaves which way is better to the label, which must say it."""
    if spec.get("bare"):
        return "0"
    gap = "" if result["unit"].startswith("%") else " "
    better = "" if spec.get("short") else f", {result['better']} is better"
    return f"0{gap}{result['unit']}{better}"


def listed(runs):
    return ", ".join(f"{run:g}" for run in sorted(runs))


def two(spec, slot, result):
    """The default at the left, what is tried at the right, on one zero."""
    groups = result["groups"]
    if min(min(group["runs"]) for group in groups) < 0:
        raise ValueError("a value under zero: this form measures from zero up")
    levels = [level(result, group) for group in groups]
    count = [len(group["runs"]) for group in groups]
    size = slot.lane(sum(count) + 1)
    lane = slot.thing / (sum(count) + 1)
    starts = (0, (count[0] + 1) * lane)
    wides = (count[0] * lane - size[1], count[1] * lane)
    highest = max(max(group["runs"]) for group in groups)
    shape = Shape(slot, fit(slot, size[0], highest, max(levels)))
    shape.rect("level", 0, slot.height - slot.tie, slot.thing, slot.tie)
    shape.tie(levels, starts, result["verdict"])
    for group, start, wide in zip(groups, starts, wides, strict=True):
        shape.runs(sorted(group["runs"]), start, wide, size=size)
    for group, start, wide, one in zip(
        groups, starts, wides, levels, strict=True
    ):
        inside, end = (start, start + wide), start + wide
        value = [("value", said(one, result["digits"]))]
        names = [[("name", name)] for name in group["names"]]
        y = shape.y(one)
        lowest = shape.y(min(group["runs"])) + size[0] / 2 - slot.tie
        what = f"{group['short']} {value[0][1]}"
        wide = width(value[0][1], slot.text, BOLD, ("tnum",))
        over = shape.clear(start, wide, y)
        whole = (0, slot.thing)
        near = [*shape.around(start, end, wide, y)]
        places = [
            ("start", start, "over", y),
            ("end", end, "under", y),
            ("start", start, "over", over),
        ]
        if spec.get("bare"):
            shape.say([value], whole, [*places, *near], what, y)
            continue
        kept = len(shape.body), len(shape.taken)
        try:
            shape.say([value], inside, places, what, y)
            top = lowest + slot.tie + slot.lift
            others = [shape.y(level) for level in levels if level != one]
            if any(abs(top - other) < abs(top - y) for other in others):
                raise ValueError("the name stands at the level of the other")
            shape.say(
                names,
                inside,
                [("start", start, "under", lowest)],
                group["short"],
            )
        except ValueError:
            del shape.body[kept[0] :], shape.taken[kept[1] :]
            try:
                shape.say([*names, value], inside, [places[0], places[2]], what)
            except ValueError:
                del shape.body[kept[0] :], shape.taken[kept[1] :]
                shape.say([value], whole, near, what, y)
                shape.say(
                    names,
                    whole,
                    [
                        ("start", start, side, lowest + far)
                        for far in range(0, slot.height, 4)
                        for side in ("under",)
                    ],
                    group["short"],
                )
    shape.zero(unit(result, spec), (slot.thing, wides[0]))
    alt = " ".join(
        f"{' '.join(group['names'])}, from the lowest: {listed(group['runs'])}; {result['statistic']} {said(one, result['digits'])} {result['unit']}."
        for group, one in zip(groups, levels, strict=True)
    )
    return shape.svg(f"On one zero. {alt}")


def share(spec, slot, result):
    """The part a thing takes of a whole, from zero, with each run of that thing."""
    group = result["groups"][1]
    part, whole = level(result, group), spec["whole"]
    shape = Shape(slot, fit(slot, slot.run[0], whole, whole))
    shape.tie((whole, part), (0, 0), result["verdict"], foot=True)
    shape.runs(sorted(group["runs"]), 0, slot.thing)
    inside = (0, slot.thing)
    for value, digits, name in (
        (whole, 0, f" {result['unit']} in all"),
        (part, result["digits"], f" {result['what']}"),
    ):
        row = [("value", said(value, digits)), ("name", name)]
        y = shape.y(value)
        shape.say(
            [row],
            inside,
            [("start", 0, "over", y), ("end", slot.thing, "under", y)],
            name,
        )
    shape.zero(unit(result, spec), (slot.thing,))
    return shape.svg(
        f"Of {whole} {result['unit']}, the {result['what']} for each {result['each']}: {listed(group['runs'])}; {result['statistic']} {said(part, result['digits'])}."
    )


def trend(spec, slot, result):
    """Each run day by day, thin, and their mean, thick; the step is between two moments."""
    beds = result["beds"]
    line = [mean(day) for day in zip(*beds, strict=True)]
    first, last = result["moments"]
    shape = Shape(
        slot, fit(slot, slot.run[0], max(map(max, beds)), line[first], 2)
    )
    pitch = slot.thing / len(line)
    shape.rect("level", 0, slot.height - slot.tie, slot.thing, slot.tie)
    shape.tie(
        (line[first], line[last]),
        (round(first * pitch), round(last * pitch)),
        result["verdict"],
    )
    for bed in beds:
        shape.runs(bed, 0, slot.thing, "bed", (slot.tie, slot.small[1]))
    shape.runs(line, 0, slot.thing, "run mean")
    before, after = (
        [[("name", name)] for name in names] for names in result["names"]
    )
    y = shape.y(line[last])
    shape.say(
        [*before, [("value", f"{said(line[first])}%")]],
        (0, slot.thing),
        [("end", slot.thing, "over", shape.y(line[first]))],
        "the first moment",
    )
    shape.say(
        [*after, [("value", f"{said(line[last])}%")]],
        (0, slot.thing),
        [("end", (last - 7) * pitch, "over", y + 2 * slot.text)],
        "the last moment",
    )
    shape.zero(unit(result, spec), (slot.thing,))
    return shape.svg(
        f"The {result['what']} of {len(beds)} {result['each']}s day by day from zero, and their {result['statistic']}: {said(line[first])}% on {result['names'][0][0]}, {said(line[last])}% on {result['names'][1][0]}."
    )


class Signed(Shape):
    """A drawing whose zero stands above its foot, for differences of either sign."""

    base = 0

    def y(self, value):
        return self.base - round(value * self.scale)


def pairs(spec, slot, result):
    """One line for each pair, the second less the first, over the zero that means no difference."""
    first, second = (group["runs"] for group in result["groups"])
    percent = spec.get("percent")
    each = sorted(
        (100 * (b - a) / a if percent else b - a)
        for a, b in zip(first, second, strict=True)
    )
    middle = mean(each)
    if spec.get("under"):
        slot = replace(slot, under=spec["under"])
    room = slot.height - slot.under - slot.run[0]
    low, high = min(0, *each), max(0, *each)
    shape = Signed(slot, room / (high - low))
    shape.base = round(slot.height - slot.run[0] / 2 + low * shape.scale)
    zero, held = shape.y(0), shape.y(middle)
    shape.levels = [(held, 0), (zero, 0)]
    shape.rect("tie", slot.axis - slot.tie // 2, 0, slot.tie, max(zero, held))
    for y in (zero, held):
        shape.rect("level", 0, y, slot.axis, slot.tie)
    shape.rect(
        "step",
        slot.axis - slot.step // 2,
        min(zero, held),
        slot.step,
        abs(zero - held) + slot.tie,
    )
    shape.runs(each, 0, slot.thing)
    inside = (0, slot.thing)
    word = "more" if middle > 0 else "less"
    said_ = said(abs(middle), result["digits"]) + ("%" if percent else "")
    name = f" {word}" if percent else f" {result['unit']} {word}"
    bare = spec.get("bare")
    row = [("value", said_)] if bare else [("value", said_), ("name", name)]
    lane = slot.thing / len(each)
    shape.say(
        [row],
        inside,
        [
            *(
                ("start", i * lane, side, held)
                for i in range(len(each))
                for side in ("over", "under")
            ),
            *(
                ("end", (i + 1) * lane, side, held)
                for i in range(len(each))
                for side in ("over", "under")
            ),
        ],
        "the mean",
    )
    shape.say(
        [[("name", "0" if bare else "0, no difference")]],
        inside,
        [
            ("end", slot.thing, "under", zero),
            ("end", slot.thing, "over", zero),
            ("start", 0, "over", zero),
            ("start", 0, "under", zero),
        ],
        "the zero",
    )
    return shape.svg("pairs")


KINDS = {"pairs": pairs, "share": share, "trend": trend, "two": two}


def draw(spec, slot):
    return KINDS[spec.get("kind", "two")](spec, slot, RESULTS[spec["of"]])
