# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import re
from pathlib import Path

import build

HERE = Path(__file__).parent
SITE = {"name": "site", "holds": ["Monad", "Work", "Notes", "CV"]}


def plain(text):
    text = re.sub(r"`` (.+?) ``|`([^`]+)`", lambda m: m[1] or m[2], text)
    text = re.sub(r"\*\*(.+?)\*\*", r"\1", text)
    text = re.sub(r"\[(.+?)\]\((.+?)\)", r"\1", text)
    return re.sub(r"\s+", " ", text).strip()[:40].strip()


def texts(blocks):
    out = []
    for kind, value in blocks:
        if kind == "p":
            out.append(plain(value))
        elif kind == "code":
            out.append("command " + plain(value[0]))
        elif kind == "mermaid":
            out.append("A diagram stands here")
        elif kind == "table":
            out.append("table " + plain(value[0].split("|")[1]))
        elif kind in ("ol", "ul"):
            for item in value:
                held = texts(item)
                out += (
                    held
                    if len(held) == 1
                    else [{"name": held[0], "holds": held}]
                )
    return out


def results(claims):
    return {
        "name": "results",
        "holds": [
            {
                "name": c["value"],
                "holds": [c["value"], plain(c["proof"])],
            }
            for c in claims["pair"]
        ],
    }


def section(title, blocks, first=()):
    holds, sub = [plain(title), *first], None
    for block in blocks:
        if block[0] == "h3":
            sub = {"name": plain(block[1]), "holds": [plain(block[1])]}
            holds.append(sub)
        elif sub and block[0] == "p" and sub["holds"][-1].startswith("table "):
            sub = None
            holds.extend(texts([block]))
        else:
            (sub["holds"] if sub else holds).extend(texts([block]))
    return {"name": plain(title), "holds": holds}


def network():
    claims = json.loads((HERE / "copy/network-claim.json").read_text())[
        "claims"
    ]
    lines = (HERE / "copy/network.md").read_text().splitlines()
    ends = [i for i, line in enumerate(lines) if line.startswith("### 20")]
    blocks = build.parse(lines[: ends[1]])
    intro = blocks[1 : [b[0] for b in blocks].index("h2")]
    parts = [p for p in build.split(blocks) if p[0]]
    return [
        SITE,
        plain(blocks[0][1]),
        results(claims[0]),
        {"name": "how it is measured", "holds": texts(intro)},
        *(
            section(
                *p, [results(claims[1])] if p[0] == claims[1]["after"] else ()
            )
            for p in parts
        ),
    ]


def contributing():
    lines = (HERE / "copy/CONTRIBUTING.md").read_text().splitlines()
    start = next(i for i, line in enumerate(lines) if line == "## Setup")
    links = re.findall(
        r'<a href="#[^"]+">([^<]+)</a>', "\n".join(lines[:start])
    )
    return [
        SITE,
        {
            "name": "opening",
            "holds": ["Contributing", "From a fresh clone to a merged"],
        },
        {"name": "page menu", "holds": links},
        *(section(*p) for p in build.split(build.parse(lines[start:]))),
    ]


for name, found in (("network", network()), ("contributing", contributing())):
    (HERE / f"groups/{name}.json").write_text(
        json.dumps(found, ensure_ascii=False, indent=2) + "\n"
    )
