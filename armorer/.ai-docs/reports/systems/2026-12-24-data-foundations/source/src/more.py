# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import csv
import json
import pathlib

HERE = pathlib.Path(__file__).parent
D = json.loads((HERE / "results.json").read_text())
T = D["trend"]


def series(name):
    return T["series"][name]


dates = T["dates"]
lanes = [
    {
        "full": f"{int(d[8:])} December",
        "mark": str(int(d[8:])) if i == 0 or dates[i - 1] != d else "",
    }
    for i, d in enumerate(dates)
]
fast = sorted(series("fast"))
low = [x for x in fast if x < 185]
high = [x for x in fast if x > 185]
MONTHS = {"March": "03", "June": "06", "September": "09", "December": "12"}
ice = {}
for name, number in MONTHS.items():
    with open(HERE.parent / "in/open" / f"N_{number}.csv") as f:
        ice[name] = {int(r[0]): float(r[4]) for r in list(csv.reader(f))[1:]}
years = range(1979, 2027)
out = {
    **D,
    "trend": {
        "better": "less",
        "lanes": lanes,
        "origin": T.get("origin"),
        "series": [
            {"code": n != "NixOS default", "name": n, "runs": v}
            for n, v in T["series"].items()
        ],
        "unit": "ms",
    },
    "two": {
        "better": "less",
        "each": "results",
        "groups": [
            {"code": True, "name": "fast", "runs": low},
            {"code": True, "name": "fast", "runs": high},
        ],
        "measure": T["measure"],
        "parts": True,
        "rule": {"percent": 10},
        "unit": "ms",
    },
    "many": {
        "better": "less",
        "each": "results",
        "groups": [
            {
                "code": False,
                "name": "NixOS default",
                "runs": series("NixOS default"),
            },
            {"code": True, "name": "saving", "runs": series("saving")},
        ],
        "measure": T["measure"],
        "rule": {"percent": 10},
        "unit": "ms",
    },
    "ice": {
        "lanes": [
            {
                "full": str(y),
                "mark": str(y) if y % 10 == 0 or y in (1979, 2026) else "",
            }
            for y in years
        ],
        "series": [
            {
                "name": n,
                "runs": [v.get(y) if v.get(y, -1) > 0 else None for y in years],
            }
            for n, v in ice.items()
        ],
        "unit": "million km²",
        "digits": 2,
        "room": 5,
    },
}
(HERE / "cases.json").write_text(
    json.dumps(out, ensure_ascii=False, indent=1) + "\n"
)
print(
    len(low),
    len(high),
    out["ice"]["series"][3]["runs"][:12],
    out["ice"]["series"][0]["runs"][-2:],
)
