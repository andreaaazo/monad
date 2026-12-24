# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The real cases, and every published result of Monad, in the form of result.schema.json.

python3 -I extract.py <folder of the results of monados> <cases of the first round> <specimen>
"""

import json
import pathlib
import sys

HERE = pathlib.Path(__file__).parent
ROOT, FIRST, SPECIMEN = map(pathlib.Path, sys.argv[1:4])
LAST = {
    path.stem: [json.loads(line) for line in path.read_text().splitlines()]
    for path in sorted(ROOT.glob("*.jsonl"))
}
SAID = {
    "NixOS default": "the NixOS default",
    "disko default": "the disko default",
}
VM = {"long": "in a virtual machine", "short": "in a VM"}
DISK = {"long": "with a simulated disk", "short": "simulated disk"}
RADIO = {"long": "with simulated radios", "short": "simulated radio"}
CARD = {"long": "with a simulated sound card", "short": "simulated card"}
NO_AES = {"long": "on a processor without AES", "short": "no AES"}
STATED = {
    "audio": lambda part: [CARD],
    "boot": lambda part: [VM],
    "disks": lambda part: [NO_AES, DISK] if "without AES" in part else [DISK],
    "memory": lambda part: [VM],
    "network": lambda part: [VM] if part == "Cable" else [RADIO],
}


def thing(name, runs):
    plain = name.strip("`")
    out = {"name": plain}
    if name.startswith("`"):
        out["code"] = True
    if plain in SAID:
        out["said"] = SAID[plain]
    return {**out, "runs": runs}


def result(file, part, measure, names=None, **more):
    entry = LAST[file][-1]["results"][part][measure]
    samples = entry["samples"]
    yes = any(isinstance(x, bool) for runs in samples.values() for x in runs)
    things = [thing(n, samples[n]) for n in names or samples]
    if yes:
        for t in things:
            t["answer"] = all(t.pop("runs"))
        return {
            "kind": "answers",
            "measure": measure,
            "better": entry["better"],
            "conditions": STATED[file](part),
            "things": things,
        }
    rule = {"apart": True, "percent": 10}
    if entry["least"]:
        rule["least"] = entry["least"]
    return {
        "kind": "things",
        "measure": measure,
        "unit": entry["unit"],
        "better": entry["better"],
        "each": "run",
        "statistic": "mean" if measure.endswith("mean") else "median",
        "conditions": STATED[file](part),
        "rule": rule,
        "things": things,
        **more,
    }


every = [
    {"from": file, "part": part, "result": result(file, part, measure)}
    for file, entries in LAST.items()
    for part, measures in entries[-1]["results"].items()
    for measure in measures
]
first = json.loads(FIRST.read_text())
specimen = json.loads(SPECIMEN.read_text())
AES, DESKTOP, SATA = "CPU without AES, NVMe", "Desktop, NVMe", "SATA SSD"
SILENCE = "Silence while moving to another access point"
fast = next(s for s in first["trend"]["series"] if s["name"] == "fast")["runs"]
default = next(
    s for s in first["trend"]["series"] if s["name"] == "NixOS default"
)["runs"]
saving = next(s for s in first["trend"]["series"] if s["name"] == "saving")[
    "runs"
]
wifi = {
    "measure": SILENCE,
    "unit": "ms",
    "better": "less",
    "each": "result",
    "conditions": [RADIO],
}
rule = {"apart": True, "percent": 10}
NEAR = ("CPU without AES, NVMe", "4 KiB random writes")
near = next(
    e["result"] for e in every if (e["part"], e["result"]["measure"]) == NEAR
)
cases = {
    "up": result(
        "disks",
        AES,
        "Large file, read",
        phrase="in the speed to read a large file",
        title={
            "holds": "Without AES in the processor, monados reads a large file [faster|slower]"
        },
    ),
    "mixed": result(
        "disks",
        DESKTOP,
        "Large file, written",
        phrase="in the speed to write a large file",
        title={"unclear": "Writing a large file, neither is clearly faster"},
    ),
    "down": result(
        "disks",
        DESKTOP,
        "Programs, written",
        phrase="in the speed to write the programs",
        title={"holds": "monados writes the programs [faster|slower]"},
    ),
    "short": result(
        "disks",
        SATA,
        "4 KiB read, median wait",
        phrase="in the median wait of a read of 4 KiB",
        title={
            "unclear": "Small reads on a SATA SSD come apart, by less than the rule asks"
        },
    ),
    "less": result("boot", "Boot", "Passphrase asked after, median"),
    "five": result(
        "network", "Cable", "Name looked up after 20 s of silence, median"
    ),
    "upload": result("network", "Cable", "Upload to a far server, median"),
    "ten": result(
        "network",
        "Cable",
        "Name looked up right after another, median",
        phrase="in the wait for a name looked up right after another",
        title={
            "unclear": "A name looked up right after another takes as long, or nearly"
        },
    ),
    "three": result(
        "audio",
        "Sound",
        "Wait for the card after a silence, median",
        ["NixOS default", "`fast`", "`saving`"],
        phrase="in the wait for the sound card after a silence",
        title={
            "holds": "After a silence, the card of <code>fast</code> answers [later|at once]"
        },
    ),
    "one": result(
        "memory",
        "With a swap disk, as with hibernation",
        "Data that shrinks to a third, 99 reads of 100 under",
        phrase="99 reads of 100 end within",
        title={"unclear": "Reads of swapped memory, measured only once"},
    ),
    "still": result("disks", DESKTOP, "Space of the programs"),
    "near": near,
    "clock": result(
        "network", "Cable", "Clock one hour ahead, right after, median"
    ),
    "two": {
        **wifi,
        "kind": "outcomes",
        "phrase": "while moving to another access point",
        "title": {
            "unclear": "With <code>fast</code>, the network goes silent for one of two times"
        },
        "thing": {"name": "fast", "code": True, "runs": fast},
    },
    "many": {
        **wifi,
        "kind": "things",
        "statistic": "median",
        "rule": rule,
        "things": [thing("NixOS default", default), thing("`saving`", saving)],
    },
    "pairs": {
        **wifi,
        "kind": "pairs",
        "statistic": "median",
        "phrase": "while moving to another access point",
        "things": [thing("NixOS default", default), thing("`fast`", fast)],
    },
    "trend": {
        **wifi,
        "kind": "trend",
        "marks": [
            {"full": m["full"], **({"mark": m["mark"]} if m["mark"] else {})}
            for m in first["trend"]["lanes"]
        ],
        "series": [
            {
                "name": s["name"],
                **({"code": True} if s["name"] != "NixOS default" else {}),
                "runs": s["runs"],
            }
            for s in first["trend"]["series"]
        ],
    },
    "ice": {
        "kind": "trend",
        "measure": "Extent of the Arctic sea ice",
        "phrase": "in the extent of the Arctic sea ice in September",
        "title": {"holds": "Arctic sea ice [grew|shrank] most in September"},
        "unit": "million km²",
        "digits": 2,
        "each": "year",
        "statistic": "median",
        "conditions": [],
        "rule": {"apart": True},
        "marks": [
            {"full": m["full"], **({"mark": m["mark"]} if m["mark"] else {})}
            for m in first["ice"]["lanes"]
        ],
        "series": first["ice"]["series"],
        "claims": {"ends": 10, "most": True, "series": ["September", "March"]},
    },
    "share": {
        "kind": "things",
        "measure": specimen["share"]["measure"],
        "unit": "%",
        "digits": 0,
        "each": "value",
        "statistic": "median",
        "conditions": [],
        "rule": rule,
        "things": [
            {"name": g["name"], "runs": g["runs"]}
            for g in specimen["share"]["groups"]
        ],
    },
    "chroma": {
        "kind": "trend",
        "measure": "Largest chroma in sRGB",
        "unit": "chroma",
        "digits": 2,
        "each": "step",
        "conditions": [],
        "marks": [
            {"full": m["full"], **({"mark": m["mark"]} if m["mark"] else {})}
            for m in specimen["chroma"]["lanes"]
        ],
        "series": specimen["chroma"]["series"],
    },
}
short = lambda r, k, runs: {
    **r,
    "things": [r["things"][0], {**r["things"][1], "runs": runs}][:2],
}
cases["uneven"] = {
    **cases["five"],
    "things": [
        cases["five"]["things"][0],
        {
            **cases["five"]["things"][1],
            "runs": cases["five"]["things"][1]["runs"][:3],
        },
    ],
}
gone = cases["one"]["things"]
cases["missing"] = {
    **cases["one"],
    "things": [
        {
            **{k: v for k, v in gone[0].items() if k != "runs"},
            "missing": "stopped for want of memory",
        },
        gone[1],
    ],
}
cases["table"] = [e["result"] for e in every if e["part"] == DESKTOP]
cases["sound"] = [e["result"] for e in every if e["part"] == "Sound"]
(HERE / "cases.json").write_text(
    json.dumps(cases, ensure_ascii=False, indent=1) + "\n"
)
(HERE / "every.json").write_text(
    json.dumps(every, ensure_ascii=False, indent=1) + "\n"
)
print(len(every), "results", near["measure"])
