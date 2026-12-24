# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The rule of a measure of Monad: when a difference between two groups of runs holds."""

from statistics import median


def passes(runs, rule):
    first, second = runs
    apart = max(first) < min(second) or max(second) < min(first)
    least = abs(median(first)) * rule["percent"] / 100
    return apart and abs(median(second) - median(first)) >= least
