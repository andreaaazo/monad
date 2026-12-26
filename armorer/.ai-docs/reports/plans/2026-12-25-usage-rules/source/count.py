# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Check every reference of rules.psv against the project, count the rules, write rules.md."""

import json
import re
import sys
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[4]
AREAS = {
    "C": "Colour",
    "X": "Context, theme and medium",
    "T": "Type",
    "S": "Space and shape",
    "M": "Motion",
    "I": "Icons",
    "D": "Charts and tables",
    "R": "A result as data",
    "K": "Covers, slides, A4",
    "G": "Life of the system",
    "W": "Words",
}
HELD = ["refused", "given", "data", "told", "value", "words"]
TESTED = ("refused", "given", "data")
VERDICTS = ["right", "wrong", "clash", "absent", "open"]
STATE = {"F": "final", "P": "provisional", "R": "in revision"}
BY = {"U": "user", "C": "Claude", "M": "manager"}


def licence():
    lines = Path(__file__).read_text().splitlines()[:3]
    return [line.removeprefix("#").strip() for line in lines]


def rows(name):
    lines = (HERE / name).read_text().splitlines()
    names = [name.strip() for name in lines[0].split(" | ")]
    for line in lines[1:]:
        cells = [cell.strip() for cell in line.split(" | ")]
        if len(cells) != len(names):
            sys.exit(f"{len(cells)} cells, not {len(names)}: {line}")
        yield dict(zip(names, cells, strict=True))


def described(node, path, found):
    for key, value in node.items():
        if isinstance(value, dict):
            place = f"{path}.{key}".strip(".")
            if "$description" in value:
                found.add(place)
            described(value, place, found)


def described_schema(node, path, found):
    if isinstance(node, dict):
        if isinstance(node.get("description"), str):
            found.add(path)
        for key, value in node.items():
            described_schema(value, f"{path}/{key}", found)


def project():
    tokens = set()
    for file in (ROOT / "tokens").rglob("*.tokens.json"):
        described(json.loads(file.read_text()), "", tokens)
    tokens |= {path.removesuffix(".$root") for path in tokens}
    result = set()
    described_schema(
        json.loads((ROOT / "results/result.schema.json").read_text()),
        "",
        result,
    )
    tests = {
        name
        for file in ROOT.rglob("*_test.go")
        for name in re.findall(
            r"^func (Test\w+)", file.read_text(), re.MULTILINE
        )
    }
    return {
        "tokens": tokens,
        "result": result,
        "tests": tests,
        "readme": (ROOT / "README.md").read_text().splitlines(),
        "changelog": " ".join((ROOT / "CHANGELOG.md").read_text().split()),
        "schema": (ROOT / "tokens/extensions.schema.json").read_text(),
    }


def outside_faults(place, have):
    kind, _, rest = place.partition(":")
    if kind == "README":
        number, _, words = rest.partition("~")
        near = " ".join(have["readme"][int(number) - 1 : int(number) + 2])
        return [] if words in near else [f"README {number} has no {words!r}"]
    if kind == "CHANGELOG":
        words = rest.removeprefix("~")
        return (
            []
            if words in have["changelog"]
            else [f"no {words!r} in the changelog"]
        )
    if kind == "schema":
        return [] if f'"{rest}"' in have["schema"] else [f"no member {rest}"]
    return [] if rest in have[kind] else [f"no description at {place}"]


def faults(row, have):
    found = []
    for number in row["adr"].split() if row["adr"] != "-" else []:
        files = list((ROOT / ".ai-docs/decisions").glob(f"{number}-*.md"))
        if not files:
            found.append(f"no ADR {number}")
            continue
        if "- Status: Superseded" in files[0].read_text():
            found.append(f"ADR {number} is superseded")
    proofs = row["proof"].split() if row["proof"] != "-" else []
    if row["held"] in (*TESTED, "told"):
        found += [
            f"no test {name}" for name in proofs if name not in have["tests"]
        ]
        if not proofs:
            found.append("held, with no test")
    elif row["held"] == "value":
        found += [
            f"no value {name}"
            for name in proofs
            if name not in have["tokens"] and not list(ROOT.glob(f"*/{name}"))
        ]
    elif proofs:
        found.append("words, with a proof")
    places = row["where"].split("; ") if row["where"] != "-" else []
    for place in places:
        found += outside_faults(place, have)
    if (row["out"] == "no") != (not places):
        found.append("out and where disagree")
    return found


def home(row):
    places = row["where"].split("; ") if row["where"] != "-" else []
    kinds = {place.partition(":")[0] for place in places}
    named = []
    if "README" in kinds or "CHANGELOG" in kinds:
        named.append("text")
    if kinds & {"tokens", "result", "schema"}:
        named.append("description")
    return "both" if len(named) == 2 else (named or ["nowhere"])[0]


def table(head, body):
    lines = [
        "| " + " | ".join(head) + " |",
        "| " + " | ".join("---" for _ in head) + " |",
    ]
    return lines + [
        "| " + " | ".join(str(cell) for cell in line) + " |" for line in body
    ]


def count(rules):
    out = []
    held = Counter(row["held"] for row in rules)
    out.append(f"rules {len(rules)}")
    out.append("held " + ", ".join(f"{name} {held[name]}" for name in HELD))
    for key, names in [("state", STATE), ("by", BY)]:
        found = Counter(row[key] for row in rules)
        out.append(
            key + " " + ", ".join(f"{names[k]} {found[k]}" for k in names)
        )
    found = Counter(row["out"] for row in rules)
    out.append(
        "outside "
        + ", ".join(f"{k} {found[k]}" for k in ("whole", "part", "no"))
    )
    found = Counter(home(row) for row in rules)
    out.append(
        "home " + ", ".join(f"{k} {v}" for k, v in sorted(found.items()))
    )
    clash = Counter(row["agree"] for row in rules)
    out.append(
        "agree " + ", ".join(f"{k} {v}" for k, v in sorted(clash.items()))
    )
    tested = [r for r in rules if r["held"] in TESTED]
    out.append(
        f"tested {len(tested)}, of which final {sum(r['state'] == 'F' for r in tested)}"
    )
    contract = [r for r in rules if r["id"][0] == "R"]
    rest = [r for r in rules if r["id"][0] != "R"]
    out.append(
        f"without the contract {len(rest)}: "
        + ", ".join(f"{n} {sum(r['held'] == n for r in rest)}" for n in HELD)
    )
    out.append(f"contract {len(contract)}")
    for letter, name in [
        ("w", "web"),
        ("s", "slide"),
        ("p", "paper"),
        ("n", "program"),
        ("b", "benchmark"),
    ]:
        mine = [r for r in rules if letter in r["who"]]
        o = Counter(r["out"] for r in mine)
        h = Counter(r["held"] for r in mine)
        out.append(
            f"for {name} {len(mine)}: whole {o['whole']}, part {o['part']}, no {o['no']}; "
            + ", ".join(f"{n} {h[n]}" for n in HELD)
        )
    out.append(f"for nobody outside {sum(r['who'] == '-' for r in rules)}")
    return out


def trial(rules):
    judged = list(rows("trial.psv"))
    log = [
        json.loads(line)
        for line in (HERE / "trial.jsonl").read_text().splitlines()
    ]
    names = {row["id"] for row in rules} | {"-"}
    bad = [
        f"trial {row['n']}: no rule {row['rule']}"
        for row in judged
        if row["rule"] not in names
    ]
    for row in judged:
        said = log[int(row["n"]) - 1]
        if (said["task"], said["kind"]) != (row["task"], row["log"]):
            bad.append(
                f"trial {row['n']}: the log has {said['task']}, {said['kind']}"
            )
    left = {n for n, said in enumerate(log, 1) if said["kind"] != "told"}
    bad += [
        f"trial {n}: not judged"
        for n in left - {int(row["n"]) for row in judged}
    ]
    if bad:
        sys.exit("\n".join(bad))
    kinds = Counter(said["kind"] for said in log)
    out = [
        f"trial {len(log)}: "
        + ", ".join(f"{k} {v}" for k, v in kinds.most_common())
    ]
    body = []
    for task in [*dict.fromkeys(said["task"] for said in log), "all"]:
        mine = [row for row in judged if task in (row["task"], "all")]
        found = Counter(row["verdict"] for row in mine)
        told = sum(
            said["kind"] == "told" and task in (said["task"], "all")
            for said in log
        )
        told -= sum(row["log"] == "told" for row in mine)
        body.append([task, told, *(found[name] for name in VERDICTS)])
    return out + table(["Task", "Told, and right", *VERDICTS], body)


def groups(rules):
    ready = [
        r
        for r in rules
        if r["state"] == "F"
        and r["agree"] in ("same", "one")
        and r["who"] != "-"
    ]
    waits = [r for r in rules if r["who"] != "-" and r not in ready]
    inside = [r for r in rules if r["who"] == "-"]
    return ready, waits, inside


def main():
    rules = list(rows("rules.psv"))
    have = project()
    names = Counter(row["id"] for row in rules)
    bad = [f"{name}: twice" for name, times in names.items() if times > 1]
    for row in rules:
        bad += [f"{row['id']}: {fault}" for fault in faults(row, have)]
    if bad:
        sys.exit("\n".join(bad))
    print("\n".join(count(rules)))
    ready, waits, inside = groups(rules)
    proven = [r for r in ready if r["held"] in TESTED]
    print("\n".join(trial(rules)))
    print(
        f"ready {len(ready)}, proven {len(proven)}; waits {len(waits)}; inside {len(inside)}"
    )
    body = []
    for letter, name in AREAS.items():
        mine = [r for r in rules if r["id"][0] == letter]
        h = Counter(r["held"] for r in mine)
        o = Counter(r["out"] for r in mine)
        mine_ready = [r for r in ready if r["id"][0] == letter]
        mine_proven = [r for r in proven if r["id"][0] == letter]
        body.append(
            [name, len(mine)]
            + [h[n] for n in HELD]
            + [
                o["whole"],
                o["part"],
                o["no"],
                len(mine_ready),
                len(mine_proven),
            ]
        )
    print(
        "\n".join(
            table(
                [
                    "Area",
                    "Rules",
                    "Refused",
                    "Given",
                    "Own data",
                    "Sentence held",
                    "Value",
                    "Words",
                    "Outside whole",
                    "In part",
                    "Not",
                    "Ready",
                    "Ready and tested",
                ],
                body,
            )
        )
    )
    text = [
        "<!--",
        *licence(),
        "-->",
        "",
        "# The usage rules of Armorer, one a line, 2026-12-25",
        "",
        "Written by `source/count.py` from `source/rules.psv`, which also checks each reference.",
        'The report beside this folder says what each word of "Held by" means, in "Gap".',
    ]
    for letter, name in AREAS.items():
        text += ["", f"## {name}", ""]
        text += table(
            [
                "#",
                "Rule",
                "ADR",
                "Decided by, state",
                "Held by",
                "Outside",
                "Also in",
                "Agree",
            ],
            [
                [
                    r["id"],
                    r["rule"],
                    r["adr"].replace(" ", ", "),
                    f"{BY[r['by']]}, {STATE[r['state']]}",
                    r["held"]
                    + (
                        ""
                        if r["proof"] == "-"
                        else ": "
                        + ", ".join(f"`{p}`" for p in r["proof"].split())
                    ),
                    r["out"]
                    + (
                        ""
                        if r["where"] == "-"
                        else ": "
                        + "; ".join(
                            f"`{w.partition('~')[0].rstrip(':')}`"
                            for w in r["where"].split("; ")
                        )
                    ),
                    r["inside"].replace(" ", ", "),
                    r["agree"],
                ]
                for r in rules
                if r["id"][0] == letter
            ],
        )
    (HERE.parent / "rules.md").write_text("\n".join(text) + "\n")


main()
