# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every result of monados that compares two things, from its latest run: python3 extract.py <results> > lib/monados.json

A result is contested when another part of the machine gives the same measure another verdict or
another claim: a short piece must then name its part.
"""

import json
import sys
from pathlib import Path
from statistics import median

from rule import RULE, direction


def found(node):
    """The measures of a run: results, then the part of the machine, then the name."""
    for part, measures in node["results"].items():
        for name, measure in measures.items():
            if isinstance(measure, dict) and "samples" in measure:
                yield part, name, measure


def number(run):
    return isinstance(run, (int, float)) and not isinstance(run, bool)


def results(folder):
    for path in sorted(Path(folder).glob("*.jsonl")):
        last = json.loads(path.read_text().strip().splitlines()[-1])
        for part, name, node in found(last):
            samples = node["samples"]
            if not isinstance(samples, dict) or len(samples) != 2:
                continue
            runs = list(samples.values())
            if min(map(len, runs)) < 3 or not all(map(number, sum(runs, []))):
                continue
            yield {
                "better": node["better"],
                "groups": [
                    {"name": thing, "runs": group}
                    for thing, group in samples.items()
                ],
                "name": name,
                "part": part,
                "unit": node["unit"],
                "of": path.stem,
            }


def told(one):
    """What a cover would claim of a result: its direction, and its difference in percent."""
    runs = [group["runs"] for group in one["groups"]]
    first, second = map(median, runs)
    way = direction(runs, RULE)
    return way, way and round(100 * (second - first) / first)


if __name__ == "__main__":
    out = list(results(sys.argv[1]))
    for one in out:
        claims = {told(other) for other in out if other["name"] == one["name"]}
        one["contested"] = len(claims) > 1
    json.dump(out, sys.stdout, indent=1, ensure_ascii=False)
