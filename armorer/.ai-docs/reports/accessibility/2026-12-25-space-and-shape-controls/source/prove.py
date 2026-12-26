# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

NORMAL = "light-normal@1"
FAULTS = {
    "alike": (NORMAL, "pressed-is-hover"),
    "bare-cover": (NORMAL, "cover-under-45"),
    "blanked": (NORMAL, "blanked"),
    "choice-lost": (NORMAL, "state-lost"),
    "clip": ("light-text200@1", "clipped"),
    "cut": (NORMAL, "cut"),
    "edgeless": (NORMAL, "no-edge"),
    "faint": (NORMAL, "edge-under-45"),
    "focus-lost": (NORMAL, "focus-lost"),
    "ground": ("light-forced@1", "hover-hue-only"),
    "hue": (NORMAL, "states-alike"),
    "moved": (NORMAL, "shift"),
    "ringless": (NORMAL, "focus-silent"),
    "shadow": (NORMAL, "cover-under-45"),
    "shift": (NORMAL, "shift"),
    "slow": (NORMAL, "moves"),
    "state-lost": (NORMAL, "state-lost"),
    "target": (NORMAL, "target-under24Crowded"),
    "twins": (NORMAL, "cover-twins"),
    "unmarked": (NORMAL, "states-alike"),
    "words": (NORMAL, "states-same-form"),
}
SIZES = {
    ("Plain", "rest"): "{one}@0",
    ("Plain", "hover"): "2@0",
    ("Plain", "focus"): "2@-4 + {one}@0",
    ("Plain", "pressed"): "2@0 + 2@4",
    ("Off", "rest"): "{one}@0 dashed",
    ("Full", "rest"): "none",
    ("Full", "focus"): "2@-4",
    ("Full", "pressed"): "2@2",
    ("Wrong", "rest"): "2@0",
    ("First", "rest"): "{one}@0",
    ("Second", "rest"): "6@0",
    ("Deep", "hover"): "2@0",
}
ONE = {"1": "1", "1.5": "0.67", "2": "1"}
CONTRASTS = {
    "light": {"rest": (58.9, 64.8), "hover": (96.8, 102.8)},
    "dark": {"rest": (-49.1, -47.8), "hover": (-96.0, -94.7)},
}


def read(out, solution, print_):
    path = out / "raw" / solution / "known" / print_ / "measures.json"
    return json.loads(path.read_text())


def seen(run):
    return {(flag["flag"], flag["where"]) for flag in run["flags"]}


def forms(run):
    return {
        (row["name"], doing): one["form"]
        for row in run["states"]
        for doing, one in row["doing"].items()
        if one["how"] == "reached"
    }


def main(out):
    wrong = []

    def check(name, good, said=""):
        print("ok   " if good else "WRONG", name, said)
        if not good:
            wrong.append(name)

    for theme in ("light", "dark"):
        for scale in ("1", "1.5", "2"):
            run = read(out, "sound", f"{theme}-normal@{scale}")
            got = forms(run)
            for key, size in SIZES.items():
                form = size.format(one=ONE[scale])
                check(
                    f"{theme} {scale}x {' '.join(key)} is {form}",
                    got[key] == form,
                    got[key],
                )
            plain = next(r for r in run["states"] if r["name"] == "Plain")
            for doing, pair in CONTRASTS[theme].items():
                line = plain["doing"][doing]["edges"]["top"]["lines"][0]
                check(
                    f"{theme} {scale}x Plain {doing} contrast is {pair}",
                    (line["lcOutside"], line["lcInside"]) == pair,
                    f"{line['lcOutside']} {line['lcInside']}",
                )
    for fault, (print_, flag) in FAULTS.items():
        new = seen(read(out, fault, print_)) - seen(read(out, "sound", print_))
        found = sorted(where for name, where in new if name == flag)
        check(f"{fault} shows as {flag}", found, "; ".join(found)[:120])
    moves = [
        where
        for name, where in seen(read(out, "sound", NORMAL))
        if name
        in (
            "shift",
            "states-alike",
            "state-lost",
            "focus-lost",
            "moves",
            "blanked",
            "cut",
            "target-under24Crowded",
        )
    ]
    check("a sound page raises no false alarm", not moves, "; ".join(moves))
    sound = forms(read(out, "sound", NORMAL))
    check(
        "a line drawn as a shadow reads as a line",
        forms(read(out, "line-by-shadow", NORMAL)) == sound,
    )
    thin = forms(read(out, "thin", "light-normal@2"))["Plain", "rest"]
    check("half a pixel reads as half a pixel at 2x", thin == "0.5@0", thin)
    print(f"{len(wrong)} wrong")
    sys.exit(1 if wrong else 0)


main(Path(sys.argv[1]))
