# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import re
import subprocess
import sys
from collections import Counter
from pathlib import Path

from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

ROOT, FONTS, OUT = (Path(argument) for argument in sys.argv[1:4])
LEFT_OUT = re.compile(
    r"\.ai-docs/|claude_docs/|\.claude/|AGENTS|CLAUDE|LICENSES|/options\.md"
)
VALUE = re.compile(
    r"(?<![\w.])\d[\d.,]*\s?(?:ms|s|min|GiB|MiB|KiB|GB|MB|Mbit/s|MiB/s|GiB/s|W|%|°C)(?!\w)"
)
OTHER = re.compile(
    r"\b\d[\d.,]*\s?(?:seconds?|minutes?|hours?|days?|weeks?|kg|characters)\b"
)
TRIAL = ("monados/docs/benchmarks/network.md", "CONTRIBUTING.md")
COLUMN = {"computer": 512, "phone": 358, "floor": 288}
TEXT, HEAD, MONO_ADVANCE, CELL_GAP = 18, 24, 0.6, 24


def ruler(font, size):
    widths, glyphs = font["hmtx"], font.getBestCmap()
    scale = size / font["head"].unitsPerEm
    return lambda text: (
        scale * sum(widths[glyphs.get(ord(c), ".notdef")][0] for c in text)
    )


inter = ruler(
    instantiateVariableFont(
        TTFont(FONTS / "inter-Inter-var.ttf"), {"wght": 400, "opsz": 18}
    ),
    TEXT,
)
barlow = ruler(TTFont(FONTS / "barlow-Barlow-Medium.ttf"), HEAD)


def lines(text, width, measure):
    count, used = 1, 0.0
    for word in text.split():
        step = measure(word) + (measure(" ") if used else 0)
        if used and used + step > width:
            count, used = count + 1, measure(word)
        else:
            used += step
    return count


def plain(text):
    text = re.sub(r"!\[[^\]]*\]\([^)]*\)", "", text)
    text = re.sub(r"\[([^\]]*)\]\([^)]*\)", r"\1", text)
    return re.sub(r"[`*]|<[^>]+>", "", text).strip()


def cells(line):
    return [plain(cell) for cell in line.strip().strip("|").split("|")]


def read(name):
    body = re.sub(r"<!--.*?-->", "", (ROOT / name).read_text(), flags=re.S)
    opening = {"head": None, "text": ""}
    page = {
        "file": name,
        "words": Counter(),
        "sections": [opening],
        "paragraphs": [],
    }
    page |= {"commands": [], "tables": []}
    fence, paragraph, table, history = None, [], [], False

    def close():
        text = plain(" ".join(paragraph))
        if text:
            page["paragraphs"].append(text)
            page["words"]["prose"] += len(text.split())
        if table:
            page["tables"].append({"history": history, "rows": list(table)})
        paragraph.clear()
        table.clear()

    for line in body.split("\n"):
        mark = re.match(r"\s*```(\w*)", line)
        if mark:
            close()
            fence = None if fence is not None else mark[1]
            continue
        if fence is not None:
            kind = "diagram" if fence == "mermaid" else "code"
            page["words"][kind] += len(line.split())
            if fence in ("bash", "text") and line.strip():
                page["commands"].append(line)
            continue
        heading = re.match(r"#{1,6} (.*)", line)
        if heading:
            close()
            history = history or heading[1] == "History"
            page["sections"].append({"head": plain(heading[1]), "text": ""})
            continue
        page["sections"][-1]["text"] += line + "\n"
        if line.startswith("|"):
            if not re.match(r"^\|[\s:|-]+\|$", line):
                table.append(cells(line))
                page["words"]["table"] += sum(len(c.split()) for c in table[-1])
            continue
        item = re.match(r"\s*(?:[-*]|\d+\.) (.*)", line)
        if item:
            close()
            page["words"]["list"] += len(plain(item[1]).split())
        elif line.strip():
            paragraph.append(line.lstrip("> "))
        else:
            close()
    close()
    page["sections"] = [
        s for s in page["sections"] if s["head"] or s["text"].strip()
    ]
    return page


def width(table, part):
    columns = len(table[0])
    widest = [max(part(row[i]) for row in table) for i in range(columns)]
    return round(sum(widest) + CELL_GAP * (columns - 1))


def longest_word(cell):
    return max((inter(word) for word in cell.split()), default=0)


tracked = subprocess.run(
    ["git", "-C", str(ROOT), "ls-files", "*.md"],
    check=True,
    capture_output=True,
    text=True,
).stdout.split()
pages = [read(name) for name in tracked if not LEFT_OUT.search(name)]
sections = [(p["file"], s) for p in pages for s in p["sections"]]
outside = [s for f, s in sections if "/benchmarks/" not in f]
inside = [s for f, s in sections if "/benchmarks/" in f]
heads = [s["head"] for _, s in sections if s["head"]]
paragraphs = [text for p in pages for text in p["paragraphs"]]
commands = [line for p in pages for line in p["commands"]]
tables = [t for p in pages for t in p["tables"]]
words = sum((p["words"] for p in pages), Counter())
wide = [t["rows"] for t in tables if len(t["rows"][0]) == 5]


def columns(part):
    return dict(sorted(Counter(len(t["rows"][0]) for t in part).items()))


def values_of_today(page):
    rows = [
        row for t in page["tables"] if not t["history"] for row in t["rows"]
    ]
    return sum(len(VALUE.findall(" | ".join(row))) for row in rows)


result = {
    "files": {p["file"]: dict(p["words"]) for p in pages},
    "words": dict(words),
    "sections": {
        "in benchmarks": len(inside),
        "in benchmarks, with a value and its unit": sum(
            bool(VALUE.search(s["text"])) for s in inside
        ),
        "outside": len(outside),
        "outside, with a value and its unit": sum(
            bool(VALUE.search(s["text"])) for s in outside
        ),
        "outside, with another quantity": sorted(
            {q for s in outside for q in OTHER.findall(s["text"])}
        ),
    },
    "values with a unit in the tables, without the history": {
        p["file"]: values_of_today(p)
        for p in pages
        if "/benchmarks/" in p["file"]
    },
    "headings over one line at 24 px": {
        view: sum(lines(h, w, barlow) > 1 for h in heads)
        for view, w in COLUMN.items()
    },
    "headings": len(heads),
    "paragraphs": len(paragraphs),
    "paragraphs of two to four lines at 18 px": {
        view: sum(2 <= lines(p, w, inter) <= 4 for p in paragraphs)
        for view, w in COLUMN.items()
    },
    "commands": len(commands),
    "commands wider than the column at 18 px": {
        view: sum(len(c) * MONO_ADVANCE * TEXT > w for c in commands)
        for view, w in COLUMN.items()
    },
    "tables by columns": {
        "in the text of today": columns(t for t in tables if not t["history"]),
        "in the history": columns(t for t in tables if t["history"]),
    },
    "tables of today of the trial texts at 18 px": [
        {
            "file": p["file"],
            "columns": t["rows"][0],
            "every cell on one line": width(t["rows"], inter),
            "every cell as narrow as its longest word": width(
                t["rows"], longest_word
            ),
        }
        for p in pages
        if p["file"] in TRIAL
        for t in p["tables"]
        if not t["history"]
    ],
    "tables of five columns at 18 px": {
        "every cell on one line": sorted(width(t, inter) for t in wide),
        "every cell as narrow as its longest word": sorted(
            width(t, longest_word) for t in wide
        ),
    },
}
OUT.write_text(json.dumps(result, indent=2, ensure_ascii=False) + "\n")
