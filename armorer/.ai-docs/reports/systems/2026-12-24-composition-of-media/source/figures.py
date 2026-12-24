# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every figure that a piece says about the data, computed again from the data: python3 figures.py"""

import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).parent
DATA = json.loads((HERE / "lib" / "data.json").read_text())
BEDS = DATA["beds"]


def nearest(value):
    return int(value + 0.5)


def tenth(value):
    return f"{nearest(value * 10) / 10:.1f}"


water, dry, weeds = DATA["water"], DATA["dry"], DATA["weeds"]
mean = [
    sum(bed["timer"]["water"][day] for bed in BEDS) / 12 for day in range(60)
]
days = [bed["soil"]["dryDays"] for bed in BEDS]
low, high = (nearest(100 * abs(end)) for end in weeds["interval"])
KNOWN = {
    "cover-result": ["36%", "304 litres a bed, not 478", "24 beds, 60 days"],
    "cover-worse": ["4.3", "9.6 a bed, not 5.3"],
    "slide-dry": [
        "4.3 days",
        "9.6 days a bed",
        "5.3 with the timer",
        "10 of the 12 pairs",
        "0.8 to 7.4",
    ],
    "slide-long": ["2,092 litres", "3,644", "5,736", "All 12 pairs"],
    "slide-share": ["16%", "9.6 of 60", "5 to 16 days"],
    "slide-trend": ["17 points", "from 30%", "to 13%", "All 12 beds"],
    "slide-unclear": [
        "2.1 kg a bed, not 2.2",
        "7 of the 12 pairs",
        "10% fewer to 1% more",
    ],
    "slide-water": [
        "36% less",
        "304 litres a bed, not 478",
        "All 12 pairs",
        "33 to 40%",
    ],
}
KNOWN["sheet-garden"] = KNOWN["slide-water"] + [
    "4.3 days",
    "9.6 a bed, not 5.3",
    "10 of the 12 pairs",
    "0.8 to 7.4",
]
computed = {
    "0.8 to 7.4": f"{tenth(dry['interval'][0])} to {tenth(dry['interval'][1])}",
    "10 of the 12 pairs": f"{dry['worse']} of the 12 pairs",
    "10% fewer to 1% more": f"{high}% fewer to {low}% more",
    "16%": f"{nearest(100 * dry['soil'] / 60)}%",
    "17 points": f"{nearest(mean[35] - mean[43])} points",
    "2,092 litres": f"{DATA['total']['timer'] - DATA['total']['soil']:,} litres",
    "2.1 kg a bed, not 2.2": f"{tenth(weeds['soil'])} kg a bed, not {tenth(weeds['timer'])}",
    "24 beds, 60 days": f"{2 * len(BEDS)} beds, {DATA['days']} days",
    "3,644": f"{DATA['total']['soil']:,}",
    "304 litres a bed, not 478": f"{nearest(water['soil'])} litres a bed, not {nearest(water['timer'])}",
    "33 to 40%": f"{nearest(100 * water['interval'][0])} to {nearest(100 * water['interval'][1])}%",
    "36%": f"{nearest(100 * water['saved'])}%",
    "36% less": f"{nearest(100 * water['saved'])}% less",
    "4.3": tenth(dry["difference"]),
    "4.3 days": f"{tenth(dry['difference'])} days",
    "5 to 16 days": f"{min(days)} to {max(days)} days",
    "5,736": f"{DATA['total']['timer']:,}",
    "5.3 with the timer": f"{tenth(dry['timer'] + 1e-9)} with the timer",
    "7 of the 12 pairs": f"{weeds['less']} of the 12 pairs",
    "9.6 a bed, not 5.3": f"{tenth(dry['soil'])} a bed, not {tenth(dry['timer'])}",
    "9.6 days a bed": f"{tenth(dry['soil'])} days a bed",
    "9.6 of 60": f"{tenth(dry['soil'])} of {DATA['days']}",
    "All 12 beds": f"All {sum(b['timer']['water'][43] < b['timer']['water'][35] for b in BEDS)} beds",
    "All 12 pairs": f"All {water['less']} pairs",
    "from 30%": f"from {nearest(mean[35])}%",
    "to 13%": f"to {nearest(mean[43])}%",
}
wrong = 0
count = 0
for name, figures in KNOWN.items():
    page = re.sub(r"<svg.*?</svg>", " ", (HERE / f"{name}.html").read_text())
    text = re.sub(
        r"\s+", " ", re.sub(r"<[^>]+>", " ", page.split("<body", 1)[1])
    )
    for figure in figures:
        count += 1
        if computed[figure] != figure or figure not in text:
            wrong += 1
            print(
                f"FAIL {name}: says {figure!r}, the data gives {computed[figure]!r}, on the page {figure in text}"
            )
print(f"{count} figures, {wrong} wrong")
sys.exit(bool(wrong))
