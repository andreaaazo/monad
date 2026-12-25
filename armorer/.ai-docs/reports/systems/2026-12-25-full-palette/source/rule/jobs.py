# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What each step can do, as the least contrast over the ten families, on the page and on the raised surface of each theme."""

from colour import contrast, shown
from search import GROUND
from uses import INK, S

JOBS = {
    "light": {
        24: 75,
        31: 75,
        38: 75,
        45: 75,
        52: 60,
        59: 45,
        64: 45,
        94: "ground",
    },
    "dark": {
        24: "ground",
        31: "ground",
        69: 45,
        74: 45,
        79: 60,
        84: 70,
        89: 75,
        94: 75,
    },
}
HUES = sorted({k.split(".")[0] for k in S}, key=int)
GRID = sorted({int(k.split(".")[1]) for k in S} - {42, 47, 72})


def main():
    bad = 0
    for theme, jobs in JOBS.items():
        for s in GRID:
            on = {
                h: min(
                    abs(float(contrast(S[f"{h}.{s}"], shown(g))))
                    for g in GROUND[theme]
                )
                for h in HUES
            }
            under = {
                h: abs(float(contrast(INK[theme], S[f"{h}.{s}"]))) for h in HUES
            }
            job = jobs.get(s)
            low, words = (
                (min(under.values()), 90)
                if job == "ground"
                else (min(on.values()), job or 0)
            )
            bad += low < words
            print(
                f"{theme:5} {s}: as a shape {min(on.values()):5.1f} to {max(on.values()):5.1f}, body ink on it {min(under.values()):5.1f} | job {job or 'none'} {'' if low >= words else 'MISSED by ' + ', '.join(h for h in HUES if (under if job == 'ground' else on)[h] < words)}"
            )
    return bad


if __name__ == "__main__":
    raise SystemExit(main())
