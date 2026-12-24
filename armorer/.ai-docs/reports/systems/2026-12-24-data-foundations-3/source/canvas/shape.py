# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The runs under a claim, and the tie from the claim to the step its number names, as SVG.

It writes no word of its own: the names, the values and the zero come from the one reading.
"""

from dataclasses import dataclass, field
from html import escape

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
        tight=False,
    ):
        """Write rows of (kind, text) at their level: where the first choices are free, or the nearest place.

        A first choice is an end of the span, or the left edge of the words; a tight one stands at its line.
        With no sides, the first choices are the only ones, and the words go past the runs in their way.
        With a home, half of the words stand over the runs they name, or half of those runs under them.
        """
        slot = self.slot
        wide = max(map(self.wide, rows))
        tall = ((len(rows) - 1) * LINE + CAP) * slot.text
        start, end = span
        steps = range(0, max(1, round(end - start - wide) + 1), 4)
        asked = [
            (
                {"start": start, "end": end - wide}.get(anchor, anchor),
                "end" if anchor == "end" else "start",
                side,
            )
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
        at_once = [one for one in found if one[0] <= 1 or not (sides or tight)]
        if tight and not at_once:
            return False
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


def two(slot, result, zeros, bare=False):
    """The other thing at the left, what is tried at the right, on one zero.

    Where a word has no place over its own runs, the drawing gives up the height of a word.
    """
    why = None
    for zero in zeros:
        for lower in (False, True):
            try:
                return both(slot, result, zero, bare, lower)
            except ValueError as fault:
                if "no place" not in str(fault):
                    raise
                why = fault
    raise why


def at_its_run(shape, group, start, lane, cut):
    """The left edges a value may take: at the start of the run of its median, then ending with it.

    A median between two runs is written in the middle of the two.
    """
    count = len(group["runs"])
    wide = shape.wide([("value", group["value"])])
    if count % 2 == 0:
        return (max(start, start + (count * lane - cut - wide) / 2),)
    run = start + count // 2 * lane
    return round(run), max(start, run + lane - cut - wide)


def both(slot, result, zero, bare, lower):
    groups = result["groups"]
    if min(min(group["runs"]) for group in groups) < 0:
        raise ValueError("a value under zero: this form measures from zero up")
    levels = [group["level"] for group in groups]
    count = [len(group["runs"]) for group in groups]
    size = slot.lane(sum(count) + 1)
    lane = (slot.thing + size[1]) / (sum(count) + 1)
    starts = (0, (count[0] + 1) * lane)
    wides = tuple(one * lane - size[1] for one in count)
    highest = max(max(group["runs"]) for group in groups)
    scale = fit(slot, size[0], highest, highest if lower else max(levels))
    shape = Shape(slot, scale)
    shape.ground()
    shape.tie(levels, result["holds"], starts)
    for group, start, wide in zip(groups, starts, wides, strict=True):
        shape.runs(sorted(group["runs"]), start, wide, size=size)
    whole = (0, slot.thing)
    said_of = [
        (
            [[("name", group["name"])]],
            [("value", group["value"])],
            shape.y(one),
            (start, start + wide),
            at_its_run(shape, group, start, lane, size[1]),
        )
        for group, start, wide, one in zip(
            groups, starts, wides, levels, strict=True
        )
    ]
    ways = (("start", "over"), ("end", "under")), ("over", "under")

    def own(value, y, span, lefts, *sides, tight=True):
        first = tuple((left, side) for side in sides for left in lefts)
        return [value], y, span, first, (), None, tight

    alike = [
        [
            own(value, y, span, lefts[:: 1 if tight else -1], side, tight=tight)
            for _, value, y, span, lefts in said_of
        ]
        for tight in (True, False)
        for side in ("over", "under")
    ]
    if bare:
        shape.must(
            "a value",
            *alike,
            [
                own(value, y, span, lefts, "over", "under")
                for _, value, y, span, lefts in said_of
            ],
            [([value], y, span) for _, value, y, span, _ in said_of],
            [
                ([value], y, whole, *ways, span)
                for _, value, y, span, _ in said_of
            ],
        )
    else:
        below = ((("start", "under"),), ())
        try:
            shape.must(
                "a value over its run",
                alike[0]
                + [
                    (names, y, span, *below) for names, _, y, span, _ in said_of
                ],
            )
        except ValueError:
            for names, value, y, span, lefts in said_of:
                row = [[*value, ("name", f" {names[0][0][1]}")]]
                shape.must(
                    f"the value {value[0][1]}",
                    [
                        own(value, y, span, lefts, "over"),
                        (names, y, span, *below),
                    ],
                    [([value], y, span), (names, y, span, *below)],
                    [(row, y, span)],
                    [([*names, value], y, span)],
                    [
                        ([value], y, whole, *ways, span),
                        (names, y, whole, *ways, span),
                    ],
                    [(row, y, whole, *ways, span)],
                    [([*names, value], y, whole, *ways, span)],
                )
    if zero:
        shape.zero(zero, (slot.thing, wides[0]))
    return shape.svg(result["alt"])
