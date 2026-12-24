# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The runs under a claim, and the tie from the claim to the step its number names, as SVG."""

from dataclasses import dataclass, field
from html import escape
from statistics import mean

from facts import RESULTS, ends, level, said
from measure import width
from tokens import CAP

LINE = 1.25
LIFT = 0.36
AIR = 0.18
"""The least white between a word and a mark that is not its line, in parts of the text."""
FAR = 2.9
"""The furthest a word may stand from its level, in heights of a capital."""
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
    top: int = 0
    """Where the axis starts: under the words, when they pass over it."""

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
    base: int | None = None
    """Where zero stands: the foot, unless a difference goes under it."""
    lift: float = 0
    """The white between a word and its line: half, where the whole one has no place."""
    body: list = field(default_factory=list)
    marks: list = field(default_factory=list)
    words: list = field(default_factory=list)
    levels: list = field(default_factory=list)

    def __post_init__(self):
        self.lift = self.slot.lift
        if self.base is None:
            self.base = self.slot.height - self.slot.tie

    def y(self, value):
        """The top of the thin line of a value: zero is the line of zero."""
        return self.base - round(value * self.scale)

    def rect(self, kind, x, y, w, h):
        self.body.append(
            f'<rect class="{kind}" x="{x:g}" y="{y:g}" width="{w:g}" height="{h:g}"/>'
        )
        if kind != "tie":
            self.marks.append(Box(x, y, x + w, y + h))

    def runs(self, values, x, wide, kind="run", size=None):
        thick, cut = size or self.slot.lane(len(values))
        pitch = (wide + cut) / len(values)
        for index, value in enumerate(values):
            left = round(x + index * pitch)
            right = round(x + (index + 1) * pitch) - cut
            middle = self.y(value) + self.slot.tie / 2
            self.rect(kind, left, middle - thick / 2, right - left, thick)

    def wide(self, row):
        return sum(
            width(
                text,
                self.slot.text,
                BOLD if kind == "value" else 400,
                ("tnum",),
            )
            for kind, text in row
        )

    def beyond(self, left, right, y, side, tall):
        """The first place over a level, or under it, that no run fills: the words stand on the runs."""
        tie, lift = self.slot.tie, self.lift
        crossed = [
            box
            for box in self.marks
            if box.left < right + 2 * tie and box.right > left - 2 * tie
        ]
        air = min(AIR * self.slot.text, lift - 1)
        while True:
            top = y - lift - tall if side == "over" else y + tie + lift
            box = Box(left - air, top - air, right + air, top + tall + air)
            met = [one for one in crossed if box.meets(one)]
            if not met:
                return top
            y = (
                min(one.top for one in met)
                if side == "over"
                else max(one.bottom for one in met) - tie
            )
            if not 0 <= y <= self.slot.height:
                return None

    def free(self, words, own):
        """Inside its place, on no other word, and nearer to its own level than to any other."""
        slot = self.slot
        figure = width("0", slot.text, BOLD, ("tnum",))
        near = Box(
            words.left - figure,
            words.top - 2 * slot.tie,
            words.right + figure,
            words.bottom + 2 * slot.tie,
        )

        def off(y):
            return max(words.top - y - slot.tie, y - words.bottom, 0)

        return (
            words.left >= -1
            and words.right <= slot.thing + 1
            and words.top >= slot.under - 1
            and words.bottom <= slot.height - self.lift + 1
            and not any(map(near.meets, self.words))
            and all(
                off(own) < off(y)
                for y, start in self.levels
                if y != own and start < words.right
            )
        )

    def place(
        self,
        rows,
        own,
        span,
        first=(("start", "over"), ("end", "under")),
        sides=("over", "under"),
        home=None,
    ):
        """Write rows of (kind, text) at their level: where the first choices are free, or the nearest place.

        With no sides, the first choices are the only ones, and the words go past the runs in their way.
        With a home, half of the words stand over the runs they name, or half of those runs under them.
        """
        slot = self.slot
        wide = max(map(self.wide, rows))
        tall = ((len(rows) - 1) * LINE + CAP) * slot.text
        start, end = span
        steps = range(0, max(1, round(end - start - wide) + 1), 4)
        asked = [
            (start if anchor == "start" else end - wide, anchor, side)
            for anchor, side in first
        ]
        around = [
            (start + step, "start", side) for step in steps for side in sides
        ]
        found = []
        for order, (left, anchor, side) in enumerate((*asked, *around)):
            top = self.beyond(left, left + wide, own, side, tall)
            if top is None:
                continue
            words = Box(left, top, left + wide, top + tall)
            if home:
                shared = min(words.right, home[1]) - max(left, home[0])
                if shared < min(wide, home[1] - home[0]) / 2:
                    continue
            if self.free(words, own):
                off = max(own - words.bottom, words.top - own - slot.tie)
                if off > FAR * CAP * slot.text:
                    continue
                late = order >= len(asked)
                found.append(
                    (round(off - self.lift), late, order, anchor, words)
                )
        if not found:
            return False
        at_once = [one for one in found if one[0] <= 1 or not sides]
        _, _, _, anchor, words = min(at_once or found, key=lambda one: one[:3])
        self.write(rows, words, anchor)
        return True

    def write(self, rows, words, anchor):
        self.words.append(words)
        at = words.left if anchor == "start" else words.right
        for index, row in enumerate(rows):
            base = words.top + (CAP + index * LINE) * self.slot.text
            said = "".join(
                f'<tspan class="{kind}">{escape(text)}</tspan>'
                for kind, text in row
            )
            self.body.append(
                f'<text x="{at:g}" y="{base:.1f}" text-anchor="{anchor}">{said}</text>'
            )

    def must(self, what, *tries):
        """The first of several ways that has a place for all its words."""
        kept = len(self.body), len(self.words)
        for part in (1, 0.5):
            self.lift = part * self.slot.lift
            for tried in tries:
                done = all(self.place(*words) for words in tried)
                self.lift = self.slot.lift if done else self.lift
                if done:
                    return
                del self.body[kept[0] :], self.words[kept[1] :]
        raise ValueError(f"{what} has no place where it covers nothing")

    def tie(self, ends, holds, starts=(0, 0)):
        """Thin from the claim to the lower end, thick along the length that the number names."""
        slot = self.slot
        ys = [self.y(one) for one in ends]
        self.levels += zip(ys, starts, strict=True)
        self.rect(
            "tie",
            slot.axis - slot.tie // 2,
            slot.top,
            slot.tie,
            max(ys) - slot.top,
        )
        for y, start in zip(ys, starts, strict=True):
            self.rect("level", start, y, slot.axis - start, slot.tie)
        if holds:
            self.rect(
                "step",
                slot.axis - slot.step // 2,
                min(ys),
                slot.step,
                max(ys) + slot.tie - min(ys),
            )

    def ground(self):
        """The line of zero, when no end of the tie stands on it."""
        self.rect("level", 0, self.y(0), self.slot.thing, self.slot.tie)
        self.levels.append((self.y(0), 0))

    def zero(self, text, ends):
        """What zero is, on its line, at the end of the drawing when it is free."""
        low, slot = self.y(0), self.slot
        self.must(
            f"the zero, {text!r},",
            *(
                [([[("name", text)]], low, (0, end), (("end", "over"),))]
                for end in ends
            ),
            [([[("name", text)]], low, (0, slot.thing))],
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


def unit(result, spec, levels):
    """The words of the zero; a value that is zero says the figure itself."""
    bare, better = spec.get("bare"), f"{result['better']} is better"
    figure = (
        ""
        if any(
            said(one, result["digits"]) == said(0, result["digits"])
            for one in levels
        )
        else "0"
    )
    if bare:
        return figure
    if spec.get("short"):
        better = ""
    gap = "" if result["unit"].startswith("%") or not figure else " "
    return ", ".join(filter(None, (f"{figure}{gap}{result['unit']}", better)))


def listed(runs):
    return ", ".join(f"{run:g}" for run in sorted(runs))


def two(spec, slot, result):
    """The other thing at the left, what is tried at the right, on one zero.

    Where a word has no place over its own runs, the drawing gives up the height of a word.
    """
    try:
        return both(spec, slot, result, False)
    except ValueError as why:
        if "no place" not in str(why):
            raise
        return both(spec, slot, result, True)


def both(spec, slot, result, lower):
    groups = result["groups"]
    if min(min(group["runs"]) for group in groups) < 0:
        raise ValueError("a value under zero: this form measures from zero up")
    levels = [level(result, group) for group in groups]
    count = [len(group["runs"]) for group in groups]
    size = slot.lane(sum(count) + 1)
    lane = (slot.thing + size[1]) / (sum(count) + 1)
    starts = (0, (count[0] + 1) * lane)
    wides = tuple(one * lane - size[1] for one in count)
    highest = max(max(group["runs"]) for group in groups)
    scale = fit(slot, size[0], highest, highest if lower else max(levels))
    shape = Shape(slot, scale)
    shape.ground()
    shape.tie(levels, result["verdict"], starts)
    for group, start, wide in zip(groups, starts, wides, strict=True):
        shape.runs(sorted(group["runs"]), start, wide, size=size)
    whole = (0, slot.thing)
    said_of = [
        (
            [[("name", name)] for name in group["names"]],
            [("value", said(one, result["digits"]))],
            shape.y(one),
            (start, start + wide),
        )
        for group, start, wide, one in zip(
            groups, starts, wides, levels, strict=True
        )
    ]
    ways = (("start", "over"), ("end", "under")), ("over", "under")
    if spec.get("bare"):
        shape.must(
            "a value",
            [([value], y, span) for _, value, y, span in said_of],
            [([value], y, whole, *ways, span) for _, value, y, span in said_of],
        )
    else:
        for names, value, y, span in said_of:
            below = ((("start", "under"),), ())
            alone = len(names) == 1
            row = [[*value, ("name", f" {names[0][0][1]}")]]
            shape.must(
                f"the value {value[0][1]}",
                [([value], y, span), (names, y, span, *below)],
                *([[(row, y, span)]] if alone else []),
                [([*names, value], y, span)],
                [
                    ([value], y, whole, *ways, span),
                    (names, y, whole, *ways, span),
                ],
                *([[(row, y, whole, *ways, span)]] if alone else []),
                [([*names, value], y, whole, *ways, span)],
            )
    zero = unit(result, spec, levels)
    if zero:
        shape.zero(zero, (slot.thing, wides[0]))
    alt = " ".join(
        f"{' '.join(group['names'])}, from the lowest: {listed(group['runs'])}; {result['statistic']} {said(one, result['digits'])} {result['unit']}."
        for group, one in zip(groups, levels, strict=True)
    )
    return shape.svg(f"On one zero. {alt}")


def pairs(spec, slot, result):
    """One line for each pair, the second less the first, over a zero that means no difference."""
    each = sorted(result["pairs"]["differences"])
    percent = result["pairs"]["percent"]
    middle = mean(each)
    low, high = min(0, *each), max(0, *each)
    room = slot.height - slot.under - slot.run[0]
    scale = room / (high - low)
    shape = Shape(
        slot, scale, round(slot.height - slot.run[0] / 2 + low * scale)
    )
    shape.tie((0, middle), result["verdict"])
    shape.runs(each, 0, slot.thing)
    value = said(abs(middle), 0 if percent else result["digits"]) + (
        "%" if percent else ""
    )
    word = "more" if middle > 0 else "less"
    unit = "" if percent else f" {result['unit']}"
    row = [("value", value)]
    if not spec.get("bare"):
        row = [
            ("name", f"{result['statistic'].capitalize()} "),
            *row,
            ("name", f"{unit} {word}"),
        ]
    whole = (0, slot.thing)
    side = "over" if middle > 0 else "under"
    shape.must(
        "the mean",
        [([row], shape.y(middle), whole, (("start", side), ("end", side)))],
    )
    other = "under" if middle > 0 else "over"
    shape.must(
        "the zero",
        [
            (
                [[("name", "0" if spec.get("bare") else "0, no difference")]],
                shape.y(0),
                whole,
                (("end", other), ("end", side))
                if middle > 0
                else (("start", other), ("end", other), ("end", side)),
            )
        ],
    )
    first, second = result["groups"]
    signed = ", ".join(f"{one:+.{0 if percent else 1}f}" for one in each)
    return shape.svg(
        f"Each pair, {' '.join(second['names'])} less {' '.join(first['names'])}, from the lowest, in {'percent' if percent else result['unit']}: {signed}; {result['statistic']} {value}{unit} {word}. Zero is no difference."
    )


def share(spec, slot, result):
    """The part a thing takes of a whole, from zero, with each run of that thing."""
    group = result["groups"][1]
    part, whole = level(result, group), result["whole"]
    shape = Shape(slot, fit(slot, slot.run[0], whole, whole))
    top = shape.y(whole)
    shape.levels.append((top, 0))
    shape.rect("level", 0, top, slot.axis, slot.tie)
    shape.tie((part, 0), result["verdict"])
    shape.runs(sorted(group["runs"]), 0, slot.thing)
    inside = (0, slot.thing)
    for value, digits, name in (
        (whole, 0, f" {result['unit']} in all"),
        (part, result["digits"], f" {spec['part']}"),
    ):
        row = [("value", said(value, digits)), ("name", name)]
        shape.must(name, [([row], shape.y(value), inside)])
    shape.zero(unit(result, spec, (part,)), (slot.thing,))
    return shape.svg(
        f"Of {whole} {result['unit']}, the {result['unit']} {spec['part']} of each {result['each']}, from the lowest: {listed(group['runs'])}; {result['statistic']} {said(part, result['digits'])}."
    )


def trend(spec, slot, result):
    """Each run day by day, thin, and their mean, thick; the step is between the medians of its two ends."""
    beds = result["beds"]
    line = [mean(day) for day in zip(*beds, strict=True)]
    levels, digits = ends(result), result["digits"]
    shape = Shape(
        slot, fit(slot, slot.run[0], max(map(max, beds)), max(levels))
    )
    shape.ground()
    shape.tie(levels, result["verdict"])
    for bed in beds:
        shape.runs(bed, 0, slot.thing, "bed", (slot.tie, slot.small[1]))
    shape.runs(line, 0, slot.thing, "run mean")
    whole = (0, slot.thing)
    for one, name, first in zip(
        levels,
        result["names"],
        (("start", "over"), ("end", "over")),
        strict=True,
    ):
        value, y = ("value", f"{said(one, digits)}%"), shape.y(one)
        shape.must(
            f"the value of the {name}",
            [([[value, ("name", f" {name}")]], y, whole, (first,))],
            [([[value]], y, whole, (first,))],
        )
    shape.zero(unit(result, spec, levels), (slot.thing,))
    before, after = (said(one, digits) for one in levels)
    return shape.svg(
        f"The {spec['what']} of {len(beds)} {result['each']}s day by day, from zero, and their mean: its median is {before}% in the {result['names'][0]}, {after}% in the {result['names'][1]}."
    )


KINDS = {"share": share, "trend": trend, "two": two}


def draw(spec, slot, result=None):
    result = result or RESULTS[spec["of"]]
    if result["pairs"]:
        if "kind" in spec:
            raise ValueError("a result in pairs is drawn by its differences")
        return pairs(spec, slot, result)
    return KINDS[spec.get("kind", "two")](spec, slot, result)
