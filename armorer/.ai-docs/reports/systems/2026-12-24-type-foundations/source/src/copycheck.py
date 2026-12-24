# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import difflib
import html
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
OUT = Path(sys.argv[1]) if len(sys.argv) > 1 else HERE.parent / "out"
COPY = HERE / "copy"
WHOLE = {"contributing": "CONTRIBUTING.md", "network": "network.md"}
SOURCES = ("route.md", "boot.md", "network.md", "CONTRIBUTING.md")
ALLOWED = json.loads((COPY / "allowed.json").read_text())
CLAIMS = json.loads((COPY / "claims.json").read_text())
MARKS = str.maketrans({"\u201c": '"', "\u201d": '"', "\u2019": "'"})
faults = []


def pressed(text: str) -> str:
    return re.sub(r"[`*#|\\\s]", "", text.translate(MARKS))


def plain(text: str) -> str:
    text = re.sub(r"[`*|]", " ", text.translate(MARKS).replace("\u00a0", " "))
    text = re.sub(r"\s+([,.:;)])", r"\1", text)
    return " ".join(text.split())


def words(text: str) -> str:
    return f" {' '.join(re.findall(r'[\w.\-/%]*\w', plain(text).lower()))} "


def of_markdown(text: str) -> str:
    text = re.sub(r"<!--.*?-->", "", text, flags=re.DOTALL)
    text = re.sub(
        r"```mermaid.*?```",
        lambda m: f" DIAGRAM{m[0].count(chr(10)) - 1} ",
        text,
        flags=re.DOTALL,
    )
    text = re.sub(r"^\s*```\w*$", "", text, flags=re.MULTILINE)
    text = re.sub(r"^\s*\|?[\s:|-]+\|?\s*$", "", text, flags=re.MULTILINE)
    text = re.sub(r"^\s*(?:\d+\.|-)\s+", "", text, flags=re.MULTILINE)
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    if "<h1" in text:
        text = re.sub(
            r"(`[^`\n]*`)|<[a-z/][^>]*>|•", lambda m: m[1] or "", text
        )
    return pressed(text)


def main_of(name: str) -> str:
    text = (OUT / f"{name}.html").read_text()
    return re.split(r"<main[^>]*>", text, maxsplit=1)[1].split("</main>")[0]


def blocks_of(name: str) -> list[str]:
    text = re.sub(
        r"</?(?:b|strong|a|code|em|i|wbr|span)\b[^>]*>", "", main_of(name)
    )
    text = re.sub(r"<br>", " ", text)
    return [
        plain(html.unescape(each))
        for each in re.split(r"<[^>]+>", text)
        if each.strip()
    ]


def fault(name: str, text: str) -> None:
    faults.append(name)
    print(f"  FAULT {name}: {text}")


for name, source in WHOLE.items():
    text = (COPY / source).read_text()
    if name == "network":
        text = "### 20".join(text.split("### 20")[:2])
    page = re.sub(
        r"A diagram stands here, (\d+) lines of Mermaid[^<]*",
        r" DIAGRAM\1 ",
        main_of(name),
    )
    before = of_markdown(text)
    after = pressed(html.unescape(re.sub(r"<[^>]+>", "", page)))
    left = [pressed(each["text"]) for each in ALLOWED[name]]
    for each in left:
        if after.count(each) != 1:
            fault(name, f"added words found {after.count(each)} times: {each}")
        after = after.replace(each, "", 1)
    for tag, a, b, c, d in difflib.SequenceMatcher(
        None, before, after, autojunk=False
    ).get_opcodes():
        if tag != "equal":
            fault(name, f"{tag}: {before[a:b][:120]!r} -> {after[c:d][:120]!r}")
    print(
        f"{name}: {len(before)} characters of {source}, {len(left)} additions allowed"
    )

known = " ".join(words((COPY / each).read_text()) for each in SOURCES)
of_a_claim = {
    (each["page"], each["value"])
    for each in CLAIMS
    if each["page"] != "network"
}
for path in sorted((HERE / "pages").glob("*.html")):
    name = path.stem
    allowed = [words(each["text"]) for each in ALLOWED.get(name, [])]
    used = set()
    seen = 0
    for block in blocks_of(name):
        for part in re.split(r"(?<=[.;:]) (?=[A-Z0-9])", block):
            if not words(part).strip():
                continue
            seen += 1
            if words(part) in known:
                continue
            if words(part) in allowed:
                used.add(words(part))
                continue
            fault(name, f"words of no source: {part!r}")
    for each in allowed:
        if each not in used:
            fault(name, f"allowed and not on the page:{each}")
    print(f"{name}: {seen} sentences, {len(allowed)} additions allowed")


def cell(file: str, row: str, column: str) -> str:
    head: list[str] = []
    for line in (COPY / file).read_text().splitlines():
        cells = [each.strip() for each in line.strip().strip("|").split("|")]
        if column in cells:
            head = cells
        if head and cells[0] == row and len(cells) == len(head):
            return cells[head.index(column)]
    return ""


drawn: dict = {}
for name in {each["page"] for each in CLAIMS} | {
    path.stem for path in (HERE / "pages").glob("*.html")
}:
    for value, proof in re.findall(
        r'<span class="claim[^"]*">(.*?)</span></span> <span class="proof">(.*?)</span></p>',
        main_of(name),
        flags=re.DOTALL,
    ):
        value, proof = (
            plain(
                html.unescape(re.sub(r"<[^>]+>", " " if "br" in x else "", x))
            )
            for x in (value, proof)
        )
        drawn[name, value] = proof
listed = {(each["page"], each["value"]) for each in CLAIMS}
for each in sorted(set(drawn) ^ listed):
    fault(each[0], f"claim {each[1]!r} drawn and listed do not match")
rows = []
for claim in CLAIMS:
    name, value = claim["page"], claim["value"]
    proof = drawn.get((name, value), "")
    found = cell(*claim["cell"])
    if found != value:
        fault(name, f"{value!r} is {found!r} in {claim['cell']}")
    if claim["what"] not in proof:
        fault(name, f"{value!r}: its proof does not say {claim['what']!r}")
    page = plain(" ".join(blocks_of(name)))
    places = []
    for fact in ("sample", "conditions", "limits"):
        if claim[fact] is None:
            places.append("on the page")
            continue
        said, file, source = claim[fact]
        if plain(source) not in plain((COPY / file).read_text()):
            fault(name, f"{value!r}: {file} does not say {source!r}")
        numbers = re.findall(r"\d+", said)
        if not all(re.search(rf"\b{n}\b", source) for n in numbers):
            fault(name, f"{value!r}: {said!r} is not {source!r}")
        if said not in proof and (
            fact == "sample" or said.lower() not in page.lower()
        ):
            fault(name, f"{value!r}: {fact} not said: {said!r}")
        places.append("proof" if said in proof else "beside")
    for fact in ("method", "date"):
        if claim[fact] is None:
            places.append("on the page")
            continue
        if claim[fact] not in page:
            fault(name, f"{value!r}: {fact} not said: {claim[fact]!r}")
        places.append("beside" if claim[fact] in page else "MISSING")
    rows.append((name, value, *places))
print(
    f"{len(rows)} claims: page, value, sample, conditions, limits, method, date"
)
for row in rows:
    print("  " + " | ".join(row))
print(f"{len(faults)} faults")
sys.exit(bool(faults))
