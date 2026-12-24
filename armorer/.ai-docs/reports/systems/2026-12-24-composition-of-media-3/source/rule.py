# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The two rules by which a difference holds: runs apart by 10% or more, or an interval without zero."""

from decimal import Decimal
from random import Random
from statistics import median

DRAWS = 10_000
SEED = 20261224
RULE = {
    "apart": True,
    "name": "no run mixes, and 10% or more apart",
    "percent": 10,
}


def exact(run):
    """A difference of 10% is one in the decimals the data was written in."""
    return Decimal(str(run))


def mixed(runs):
    first, second = runs
    return max(first) >= min(second) and max(second) >= min(first)


def passes(runs, rule):
    first, second = (median(map(exact, group)) for group in runs)
    return (
        not mixed(runs)
        and abs(second - first) * 100 >= abs(first) * rule["percent"]
    )


def direction(runs, rule):
    if not passes(runs, rule):
        return 0
    return 1 if median(runs[1]) > median(runs[0]) else -1


def interval(each, measure):
    """The middle 95 of 100 of the measure, on 10,000 draws of the differences with one seed."""
    dice = Random(SEED)
    drawn = sorted(
        measure([dice.choice(each) for _ in each]) for _ in range(DRAWS)
    )
    return [drawn[round(0.025 * DRAWS) - 1], drawn[round(0.975 * DRAWS) - 1]]
