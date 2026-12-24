# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import re
from pathlib import Path

HERE = Path(__file__).parent
SITE = {"name": "site", "holds": ["Monad", "Work", "Notes", "CV"]}
LETTERS = 40
OUT_OF_ITS_PART = ("Samples by cable",)


def said(text):
    text = re.sub(r"\]\([^)]*\)", "", text.replace("**", ""))
    text = re.sub(r"[`\[]", "", text)
    return " ".join(text.split())[:LETTERS].strip()


def chunks(text):
    held, code = [], False
    for line in [*text.splitlines(), ""]:
        fence = line.lstrip().startswith("```")
        starts = re.match(r"\s*(#|- |\d+\. |<)", line)
        table = line.startswith("|")
        ends = not code and (
            not line.strip()
            or fence
            or starts
            or (held and table != held[0].startswith("|"))
        )
        if ends and held:
            yield held
            held = []
        if line.strip() or code:
            held.append(line)
        if fence:
            code = not code
            if not code:
                yield held
                held = []


def name(chunk):
    first = chunk[0].strip()
    if first.startswith("```"):
        if "mermaid" in first:
            return "A diagram stands here"
        return "command " + said(chunk[1])
    if first.startswith("|"):
        return "table " + said(first.split("|")[1])
    return said(re.sub(r"^(#+|-|\d+\.) ", "", " ".join(chunk).strip()))


def read(text):
    parts = []
    item = None
    for chunk in chunks(text):
        first = chunk[0]
        if first.strip() == "---" or first.lstrip().startswith("<"):
            continue
        what = name(chunk)
        if first.startswith("## "):
            part = {"name": what, "holds": [what]}
            parts.append(part)
            here, item = part, None
        elif first.startswith("### "):
            here = {"name": what, "holds": [what]}
            part["holds"].append(here)
            item = None
        elif first.startswith("# "):
            part = here = {"name": what, "holds": [what]}
            parts.append(part)
        elif re.match(r"(- |\d+\. )", first):
            here["holds"].append(what)
            item = (here["holds"], len(here["holds"]) - 1)
        elif first.startswith(" ") and item:
            holds, at = item
            if isinstance(holds[at], str):
                holds[at] = {"name": holds[at], "holds": [holds[at]]}
            holds[at]["holds"].append(what)
        else:
            item = None
            if what.startswith(OUT_OF_ITS_PART):
                here = part
            here["holds"].append(what)
    return parts


def results(claims):
    return {
        "name": "results",
        "holds": [
            {"name": c["value"], "holds": [c["value"], said(c["proof"])]}
            for c in claims["pair"]
        ],
    }


def network():
    claims = json.loads((HERE / "copy/network-claim.json").read_text())[
        "claims"
    ]
    text = (HERE / "copy/network.md").read_text()
    entries = [m.start() for m in re.finditer(r"^### 20", text, re.M)]
    opening, *parts = read(text[: entries[1]])
    for part in parts:
        if part["name"] == claims[1]["after"]:
            part["holds"].insert(1, results(claims[1]))
    return [
        SITE,
        opening["name"],
        results(claims[0]),
        {"name": "how it is measured", "holds": opening["holds"][1:]},
        *parts,
    ]


def contributing():
    text = (HERE / "copy/CONTRIBUTING.md").read_text()
    start = text.index("## Setup")
    links = re.findall(r'<a href="#[^"]+">([^<]+)</a>', text[:start])
    return [
        SITE,
        {
            "name": "opening",
            "holds": ["Contributing", "From a fresh clone to a merged"],
        },
        {"name": "page menu", "by": "group", "holds": links},
        *read(text[start:]),
    ]


for page, found in (("network", network()), ("contributing", contributing())):
    (HERE / f"groups/{page}.json").write_text(
        json.dumps(found, ensure_ascii=False, indent=2) + "\n"
    )
