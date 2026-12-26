# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from collections import Counter
from pathlib import Path

DOINGS = ("rest", "hover", "focus", "focus+hover", "pressed")


def main(folders):
    runs = [
        json.loads(path.read_text())
        for folder in folders
        for path in sorted(folder.glob("raw/*/*/*/measures.json"))
    ]
    names = sorted({run["solution"] for run in runs})
    for title, make in (
        ("What a view draws", views),
        ("Targets", targets),
        ("What covers", covers),
        ("Flags, by solution", flags),
        ("The form of each state", forms),
    ):
        head, rows = make(runs, names)
        if rows:
            print(f"## {title}\n")
            print("| " + " | ".join(head) + " |")
            print("|" + " --- |" * len(head))
            for row in rows:
                print("| " + " | ".join(str(cell) for cell in row) + " |")
            print()


def mode(run):
    return f"{run['theme']}, {run['mode']}@{run['scale']:g}"


def views(runs, _):
    head = "Page|Width|Solution|Mode|Controls|Lines|Strokes|Closed frames|Length, px|Page inked by lines, %|Mean Lc"
    rows = [
        [
            run["page"],
            view["size"].split("x")[0],
            run["solution"],
            mode(run),
            view["controls"],
            view["lines"]["total"],
            view["lines"]["strokes"],
            view["frames"],
            view["lines"]["length"],
            view["lines"]["ink"],
            view["lines"]["meanLc"],
        ]
        for run in runs
        for view in run["views"]
        if view["lines"]
    ]
    return head.split("|"), sorted(
        rows, key=lambda row: [str(x) for x in row[:4]]
    )


def targets(runs, _):
    head = "Page|Width|Solution|Mode|Targets|Smallest side, px|Under 44|Under 24|Under 24 and crowded|Touching another|Covered|Scrolls sideways"
    rows = []
    for run in runs:
        for view in run["views"]:
            found = [
                target
                for target in view["targets"]["all"]
                if not target["sentence"]
            ]
            sides = [min(target["hit"]) for target in found]
            rows.append(
                [
                    run["page"],
                    view["size"].split("x")[0],
                    run["solution"],
                    mode(run),
                    len(found),
                    min(sides, default=""),
                    len(view["targets"]["under44"]),
                    len(view["targets"]["under24"]),
                    len(view["targets"]["under24Crowded"]),
                    sum(
                        target["near"] is not None and target["near"] < 1
                        for target in found
                    ),
                    len(view["targets"]["covered"]),
                    "yes" if view["overflows"] else "no",
                ]
            )
    return head.split("|"), sorted(
        rows, key=lambda row: [str(x) for x in row[:4]]
    )


def covers(runs, _):
    head = "Page|Opened|Cover|Solution|Mode|Edge|Ground|Shadow|Corner|Border against what it covers, Lc: median|least|Points over Lc 45, %|The same over the cover below, %|Step of ground, Lc|Strongest behind, before and after, Lc|Page behind changed, %|Words in sight before|Blanked with nothing over them|Cut by an edge|By each cover in turn: in sight, blanked, covered, cut"
    rows = [
        [
            run["page"],
            layer["name"],
            cover["name"],
            run["solution"],
            mode(run),
            cover["border"].split(" oklch")[0],
            cover["ground"],
            "no" if cover["shadow"] == "none" else "yes",
            cover["radius"],
            cover["around"]["median"] if cover["around"] else "",
            cover["around"]["least"] if cover["around"] else "",
            share(cover["around"]),
            share(cover["overLast"]),
            cover["around"]["step"] if cover["around"] else "",
            " → ".join(str(value) for value in layer["page"]["strongest"]),
            round(layer["page"]["changed"] * 100, 1),
            layer["before"],
            layer["blanked"],
            layer["cut"],
            "; ".join(
                f"{step['before']}, {step['blanked']}, {step['covered']}, {step['cut']}"
                for step in layer["steps"]
            ),
        ]
        for run in runs
        for layer in run["layers"]
        for cover in layer["covers"]
    ]
    return head.split("|"), sorted(
        rows, key=lambda row: [str(x) for x in row[:5]]
    )


def share(found):
    return round(found["share45"] * 100) if found else ""


def top(edges):
    return edges["top"] or edges["left"] or edges["bottom"] or {"lines": []}


def said(edges):
    return (
        " + ".join(
            f"{line['px']:g} px {line['color']}" for line in top(edges)["lines"]
        )
        or "none"
    )


def flags(runs, names):
    found = Counter(
        (mode(run), flag["flag"], flag["basis"], run["solution"])
        for run in runs
        for flag in run["flags"]
    )
    kinds = sorted({key[:3] for key in found})
    return ["Mode", "Flag", "Basis", *names], [
        [*kind, *(found[(*kind, name)] for name in names)] for kind in kinds
    ]


def forms(runs, names):
    cells = {}
    names = [name for name in names if "-" not in name]
    for run in runs:
        if mode(run) != "light, normal@1" or run["solution"] not in names:
            continue
        for row in run["states"]:
            who = f"{row['kind']} {row['class']}".strip()
            state = " and ".join(row["is"]) or "plain"
            for doing in DOINGS:
                done = row["doing"].get(doing)
                if done and done["how"] == "reached":
                    key = (run["page"], mode(run), who, state, doing)
                    cells.setdefault(key, {})[run["solution"]] = (
                        f"{done['form']} ({said(done['edges'])})"
                    )
    return ["Page", "Mode", "Control", "State", "Doing", *names], [
        [*key, *(cell.get(name, "") for name in names)]
        for key, cell in cells.items()
    ]


main([Path(name) for name in sys.argv[1:]])
