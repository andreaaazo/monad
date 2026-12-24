# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The two functions of the composition's figures that its shape reads."""

from math import floor
from statistics import mean, median

RESULTS = {}
STATISTIC = {"mean": mean, "median": median, "sum": sum}


def said(value, digits=0):
    """A half goes up, and a thousand takes its comma."""
    return f"{floor(value * 10**digits + 0.5 + 1e-9) / 10**digits:,.{digits}f}"


def level(result, group):
    return STATISTIC[result["statistic"]](group["runs"])
