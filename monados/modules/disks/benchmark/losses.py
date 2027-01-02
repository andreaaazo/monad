# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import statistics
from itertools import batched
from typing import TYPE_CHECKING, Any

import history
import measures
from limits import (
    ALL_MEASURES,
    LIMITS,
    NEEDED_RUNS,
    OWN_LIMITS,
    SMALLEST_GAINS,
    SPEED_GAINS,
)

if TYPE_CHECKING:
    from collections.abc import Mapping

    from history import Measure

type Table = dict[str, Any]


def shares_of_plain(measure: Measure) -> list[float]:
    *_, before, after = (
        batched(samples, measures.ROUNDS, strict=True)
        for samples in measure.samples.values()
    )
    return [
        statistics.median(ours) / statistics.median(plain)
        if history.clear(plain, ours)
        else 1
        for plain, ours in zip(before, after, strict=True)
    ]


def against_plain(measure: Measure) -> str:
    shares = shares_of_plain(measure)
    judged, *each = [
        "not clear" if share == 1 else history.percent(1, share)
        for share in (statistics.median(shares), *shares)
    ]
    return f"{judged} (of {', '.join(each)})" if len(each) > 1 else judged


def kept(measure: Measure) -> float:
    share = statistics.median(shares_of_plain(measure))
    return share if measure.better == "more" else 1 / share


def not_judged(generation: str) -> list[str]:
    if generation in OWN_LIMITS:
        return []
    family, _, model = generation.partition("-")
    fewer = f"fewer than the {NEEDED_RUNS} runs that set its limits"
    return [
        f"Speed not judged: CPU family {family}, model {model}, has {fewer}"
    ]


def limit_used(
    cell: tuple[str, str], limit: float, generation: str
) -> tuple[float, str]:
    own = OWN_LIMITS.get(generation, {})
    if cell in own:
        return own[cell], ", that of its generation, which lost more"
    others = any(cell in own for own in OWN_LIMITS.values())
    return limit, ", the common one" if others else ""


def against_limit(share: float, limit: float, whose: str, common: float) -> str:
    side = "past" if share < limit else "within"
    speed = f"{100 * limit:.3g}% of the speed of plain NixOS"
    between = limit <= share < common
    beyond = f", and past the common one, {common:.0%}" if between else ""
    return f"{side} its limit, {speed}{whose}{beyond}"


def beside_common(share: float, common: float) -> str:
    beyond = f", past the common limit, {common:.0%}"
    return f"not judged{beyond if share < common < 1 else ''}"


def past_common(results: history.Results) -> bool:
    return any(
        kept(measure) < limit
        for name, key, limit, _ in LIMITS
        if (measure := results.get(name, {}).get(ALL_MEASURES[key][0]))
    )


def speed_said(generation: str, results: history.Results) -> str:
    if not_judged(generation):
        return f"not-judged-{generation}"
    return "judged-past-common" if past_common(results) else "judged"


def lost_gains(
    title: str, found: Mapping[str, Measure], *, judged: bool
) -> list[tuple[str, bool]]:
    gains = [
        *((key, *gain, True) for key, gain in SMALLEST_GAINS.items()),
        *(
            (key, least, lost if judged else f"not judged: {lost}", judged)
            for (name, key), (least, lost) in SPEED_GAINS.items()
            if name == title
        ),
    ]
    return [
        (f"{title}: {label}, {against_plain(found[label])}: {lost}", past)
        for key, least, lost, past in gains
        if (label := ALL_MEASURES[key][0]) in found
        and kept(found[label]) < least
    ]


def losses(
    table: Table, found: Mapping[str, Measure], generation: str
) -> list[tuple[str, bool]]:
    title = table["title"]
    unjudged = not_judged(generation)
    accepted = {
        ALL_MEASURES[key][0]: (
            *limit_used((name, key), limit, generation),
            limit,
            gain,
        )
        for name, key, limit, gain in LIMITS
        if name == title
    }
    listed = lost_gains(title, found, judged=not unjudged)
    for label, measure in found.items():
        if (share := kept(measure)) >= 1:
            continue
        limit, whose, common, reason = accepted.get(
            label, (1, "", 1, "nobody accepted it")
        )
        past = share < limit and not unjudged
        if unjudged:
            reason = f"{beside_common(share, common)}: {reason}"
        elif whose or (past and label in accepted):
            reason = f"{against_limit(share, limit, whose, common)}: {reason}"
        listed.append(
            (f"{title}: {label}, {against_plain(measure)}: {reason}", past)
        )
    return listed
