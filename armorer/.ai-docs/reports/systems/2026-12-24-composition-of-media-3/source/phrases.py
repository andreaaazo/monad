# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The words of a real result on a slide, a cover and an A4 page, composed from its data.

lib/measures.json holds one phrase for each measure; nothing here is written for one result.
"""

from facts import level, said
from measure import barlow_width, width
from rule import mixed

UNCLEAR = "Not clear"
COVER_ROWS = 4
"""The lines of a cover, but for its address and its name: a fifth would push the name off the floor."""


class Words:
    """A result, the numbers it is told with, and the words of its direction."""

    def __init__(self, result):
        self.result, self.words = result, result["words"]
        self.other, self.mine = (group["short"] for group in result["groups"])
        self.first, self.second = (
            level(result, group) for group in result["groups"]
        )
        self.digits, self.unit = result["digits"], result["unit"]
        self.up = self.second > self.first
        self.holds = result["verdict"]
        self.count = len(result["groups"][0]["runs"])
        part = (
            100 * abs(self.second - self.first) / self.first
            if self.first
            else 100
        )
        self.percent = f"{said(part)}%" if round(part) < 100 else None
        self.word = self.words["words"][self.up]
        self.counted = self.words["words"][0] == "fewer"
        self.more = ("fewer" if self.counted else "less", "more")[self.up]
        self.gap = said(abs(self.second - self.first), self.digits)

    def value(self, number, unit=True):
        tail = f" {self.unit}" if unit and not self.counted else ""
        return f"{said(number, self.digits)}{tail}"


def fits(rows, size, room):
    return all(width(row, size) <= room for row in rows)


def wrap(text, size, room):
    rows = [""]
    for word in text.split():
        longer = f"{rows[-1]} {word}".strip()
        if width(longer, size) <= room:
            rows[-1] = longer
        else:
            rows.append(word)
    if len(rows) > 1 and " " not in rows[-1]:
        before, last = rows[-2].rsplit(" ", 1)
        rows[-2:] = [before, f"{last} {rows[-1]}"]
    return rows


def condition(result, size, room):
    """One row for both facts when it holds them, or a row for each."""
    said = result["condition"]["said"]
    together = " ".join(said)
    if fits([together], size, room):
        return [together] if together else []
    return [row for one in said for row in wrap(one, size, room)]


def cover(one, size, room):
    """The claim is a number and its sign; both names, then the condition, then the runs when they fit."""
    words = one.words
    gap = words["difference"].format(word=one.more, unit=one.unit)
    row = f"{one.mine} {one.value(one.second, False)}, {one.other} {one.value(one.first, False)}"
    apart = [
        f"{one.mine} {one.value(one.second)},",
        f"{one.other} {one.value(one.first)}",
    ]
    if one.holds and not one.percent:
        claim, before, phrase = one.gap, "", None
    else:
        claim = one.percent if one.holds else UNCLEAR
        before = "" if one.holds else "if "
        phrase = words["percent"].format(word=one.word)
    tail = "" if one.counted else f", {one.unit}"
    ways = [[f"{before}{gap}:", row], [f"{before}{gap}:", *apart]]
    if phrase:
        own = [
            [f"{before}{phrase}{tail}:", row],
            [f"{before}{phrase}:", *apart],
        ]
        speed = words["words"][0] == "slower"
        ways = [*own, *ways] if speed else [own[0], ways[0], own[1], ways[1]]
    proof = next((rows for rows in ways if fits(rows, size, room)), None)
    if not proof:
        raise ValueError(f"no line of a cover holds {phrase or gap!r}")
    condition = ", ".join(one.result["condition"]["short"])
    runs, name = f"{one.count} runs", one.result["statistic"]
    named = f"{name.capitalize()} of {runs}"
    for label in (
        [f"{named}, {condition}" if condition else named],
        [f"{named},", condition],
        [f"{runs}, {condition}"],
        [condition[:1].upper() + condition[1:]],
    ):
        if len(proof) + len(label) <= COVER_ROWS and fits(label, size, room):
            return claim, proof, [label]
    raise ValueError(f"no line of a cover holds {condition!r}")


def told(one):
    """The sentences of a slide or of a page: what against what, by how much, and why it holds or not."""
    words = one.words
    pair = (
        f"{one.value(one.second)} with both"
        if said(one.first, one.digits) == said(one.second, one.digits)
        else f"{one.value(one.second)}, not {one.value(one.first, False)}"
    )
    whole = words["whole"].format(word=one.word)
    against = f"with {one.mine} than with {one.other}"
    if one.holds:
        head = one.percent or (
            one.gap if one.counted else f"{one.gap} {one.unit}"
        )
        word, rest = whole.split(" ", 1)
        claims = [(f"{head} {word}", rest), (head, whole)]
        if not one.percent and words["words"][0] == "slower":
            claims.append((one.gap, f"{one.unit} {whole}"))
        way = words["ways"][one.up]
        why = f"No run of {one.other} is as {way}."
    else:
        claims = [(UNCLEAR, f"if {words['verb']} {whole}")]
        why = (
            "The runs of the two mix."
            if mixed([group["runs"] for group in one.result["groups"]])
            else "They are less than 10% apart."
        )
    return [
        (claim, f"{rest} {against}: {pair}. {why}") for claim, rest in claims
    ]


def page(one, tokens, room, most):
    """The claim takes its word when the column holds it; its size follows the lines of its proof."""
    size = tokens["type.body.size"]
    for claim, text in told(one):
        proof = wrap(text, size, room)
        if not 2 <= len(proof) <= most:
            continue
        step = f"type.claim.{len(proof)}"
        wide = barlow_width(
            claim, tokens[f"{step}.size"], tokens[f"{step}.tracking"]
        )
        if wide <= tokens["layout.thing"]:
            return claim, proof
    raise ValueError(f"the claim {claim!r} is wider than its column")


def title(one, claim, proof):
    return f"{claim} {' '.join(proof).split(': ')[0]}"


def write(result, medium, tokens, room, short=False):
    """A finding, with every word it needs; one that no line holds is refused."""
    one = Words(result)
    size = tokens["type.body.size"]
    if medium == "cover":
        claim, proof, label = cover(one, size, room)
        return {
            "claim": claim,
            "label": label,
            "proof": proof,
            "title": " ".join([claim, *proof]),
        }
    claim, proof = page(one, tokens, room, 4)
    each = f"Each line is a run, from the lowest; each value is the {result['statistic']} of the {one.count}."
    if short:
        each += f" {result['better'].capitalize()} is better."
    out = {"claim": claim, "proof": proof, "title": title(one, claim, proof)}
    if medium == "sheet":
        said_of = " ".join(result["condition"]["said"])
        out["parts"] = [
            ["How it was measured", each],
            *([["Where it holds", said_of]] if said_of else []),
        ]
    else:
        rows = [wrap(each, size, room), condition(result, size, room)]
        out["label"] = [group for group in rows if group]
    return out
