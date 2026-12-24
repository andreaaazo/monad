# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import html
import json
import re
import sys
from pathlib import Path

import tokens

HERE = Path(__file__).parent
OUT = Path(sys.argv[1]) if len(sys.argv) > 1 else HERE.parent / "out"
ROLES = json.loads((HERE / "roles.json").read_text())
UNITS = "ms|s|px|Mbit/s|MiB/s|MiB|GiB|ms|minutes|packets|boots|silences|clocks|uploads|names|characters"


def length(value, unit):
    return f"{value / 16:g}rem" if unit == "rem" else f"{value:g}{unit}"


def variables(medium, steps):
    unit = ROLES["media"][medium]["unit"]
    out = []
    for role, step in steps.items():
        if role in ("unit", "contexts", "drawn", "seen"):
            continue
        size, line, tracking, _ = step
        face = ROLES["roles"][role]
        fallback = (
            "monospace"
            if role == "code"
            else "serif"
            if role == "voice"
            else "sans-serif"
        )
        out.append(
            f'--{role}: {face["weight"]} {length(size, unit)}/{length(line, unit)} "{face["family"]}", {fallback};'
        )
        out.append(f"--{role}-track: {tracking:g}em;")
        if role.startswith("claim"):
            out.append(f"--{role}-size: {length(size, unit)};")
    return " ".join(out)


def roles_css():
    media = ROLES["media"]
    rules = []
    where = {
        "window": ".page",
        "sheet": ".sheet",
        "slide": ".slide",
        "cover": ".cover",
    }
    for medium, selector in where.items():
        rules.append(f"{selector} {{ {variables(medium, media[medium])} }}")
        for context, steps in media[medium].get("contexts", {}).items():
            rules.append(
                f'[data-context="{context}"] {selector} {{ {variables(medium, steps)} }}'
            )
    narrow = [f".page {{ {variables('narrow', media['narrow'])} }}"]
    for context, steps in media["narrow"]["contexts"].items():
        narrow.append(
            f'[data-context="{context}"] .page {{ {variables("narrow", steps)} }}'
        )
    rules.append(
        tokens.literal("@container page (width < --window-wide) { ")
        + " ".join(narrow)
        + " }"
    )
    rules.append(
        f"@media print {{ .page, [data-context] .page {{ {variables('sheet', media['sheet'])} }} }}"
    )
    rules += inks(where)
    for role in ROLES["roles"]:
        rules.append(
            f".{role} {{ font: var(--{role}); letter-spacing: var(--{role}-track); }}"
        )
    return "\n".join(rules) + "\n"


def inks(where):
    media = ROLES["media"]
    wide = media["window"]
    rules = []

    def ink(selector, steps):
        return [
            f"{selector} .{role} {{ color: var(--color-text-{step[3]}); }}"
            for role, step in steps.items()
            if role in ROLES["roles"] and step[3] == "display"
        ]

    for medium, selector in where.items():
        rules += ink(selector, media[medium])
        for context, steps in media[medium].get("contexts", {}).items():
            inner = ink(f'[data-context="{context}"] {selector}', steps)
            rules += [
                tokens.literal("@container page (width >= --window-wide) { ")
                + " ".join(inner)
                + " }"
            ]
    assert wide["claim-2"][3] == "display"
    return rules


def bind(text):
    return re.sub(rf"(\d) (?=(?:{UNITS})\b)", "\\1\u00a0", text)


def inline(text):
    parts = re.split(r"(`` .+? ``|`[^`]+`)", text)
    out = []
    for part in parts:
        if part.startswith("`"):
            code = part[3:-3] if part.startswith("`` ") else part[1:-1]
            out.append(f"<code>{html.escape(code)}</code>")
            continue
        part = html.escape(bind(part), quote=False)
        part = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", part)
        out.append(part)
    joined = "".join(out)
    joined = re.sub(r"\[(.+?)\]\((.+?)\)", r'<a href="\2">\1</a>', joined)
    return re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", joined)


def table(rows):
    cells = [
        [c.strip() for c in re.split(r"(?<!\\)\|", r.strip()[1:-1])]
        for r in rows
    ]
    head, body = cells[0], cells[2:]
    number = re.compile(r"^(-?[\d.,]+ [A-Za-z%/]+|yes|no|better|worse|`\w+`)$")
    kind = (
        "figures"
        if all(number.match(c) for r in body for c in r[1:])
        else "words"
    )
    if kind == "words" and len(head) == 2:
        kind = "words pair"
    out = [
        f'<div class="wide {kind.split()[0]}-box" style="--n:{len(head) - 1}"><table role="table" class="data {kind}">'
    ]
    out.append(
        '<thead role="rowgroup"><tr role="row">'
        + "".join(
            f'<th role="columnheader" scope="col" class="label">{inline(h)}</th>'
            for h in head
        )
        + '</tr></thead><tbody role="rowgroup">'
    )
    for row in body:
        out.append('<tr role="row">')
        out.append(f'<th role="rowheader" scope="row">{inline(row[0])}</th>')
        for name, cell in zip(head[1:], row[1:], strict=True):
            out.append(
                f'<td role="cell" data-of="{html.escape(name.strip("`"))}">{inline(cell)}</td>'
            )
        out.append("</tr>")
    out.append("</tbody></table></div>")
    return "".join(out)


def command(lines):
    return (
        '<pre class="code">'
        + "".join(
            f'<span class="line">{html.escape(line) or "&nbsp;"}</span>'
            for line in lines
        )
        + "</pre>"
    )


def parse(lines):
    blocks, i = [], 0
    while i < len(lines):
        line = lines[i]
        if (
            not line.strip()
            or line.startswith("<")
            or line.startswith("  <")
            or line.strip() == "---"
        ):
            i += 1
        elif line.startswith("```"):
            j = i + 1
            while not lines[j].startswith("```"):
                j += 1
            blocks.append(
                ("mermaid" if "mermaid" in line else "code", lines[i + 1 : j])
            )
            i = j + 1
        elif line.startswith("#"):
            depth = len(line) - len(line.lstrip("#"))
            blocks.append((f"h{depth}", line[depth + 1 :]))
            i += 1
        elif line.startswith("|"):
            j = i
            while j < len(lines) and lines[j].startswith("|"):
                j += 1
            blocks.append(("table", lines[i:j]))
            i = j
        elif re.match(r"(\d+\.|-) ", line):
            kind = "ol" if line[0].isdigit() else "ul"
            items, j = [], i
            while j < len(lines) and (
                not lines[j].strip() or re.match(r"(\d+\.|-) |  ", lines[j])
            ):
                if re.match(r"(\d+\.|-) ", lines[j]):
                    items.append([lines[j].split(" ", 1)[1]])
                else:
                    items[-1].append(re.sub(r"^ {1,3}", "", lines[j]))
                j += 1
            blocks.append((kind, [parse(item) for item in items]))
            i = j
        else:
            j = i
            while (
                j < len(lines)
                and lines[j].strip()
                and not lines[j].startswith(("```", "|", "#"))
            ):
                j += 1
            blocks.append(("p", " ".join(s.strip() for s in lines[i:j])))
            i = j
    return blocks


def entry(blocks):
    (kind, sentence), *rest = blocks
    assert kind == "p"
    return f"<span>{inline(sentence)}</span>{flow(rest)}"


def flow(blocks):
    out = []
    for kind, value in blocks:
        if kind == "p":
            out.append(f"<p>{inline(value)}</p>")
        elif kind == "code":
            out.append(command(value))
        elif kind == "mermaid":
            out.append(
                f'<p class="label secondary left-out">A diagram stands here, {len(value)} lines of Mermaid. This trial leaves it out.</p>'
            )
        elif kind in ("ol", "ul"):
            items = "".join(f"<li>{entry(item)}</li>" for item in value)
            out.append(f"<{kind}>{items}</{kind}>")
        elif kind == "h3":
            out.append(f'<h3 class="sub">{inline(value)}</h3>')
        elif kind == "table":
            out.append(table(value))
    return "".join(out)


def part(title, blocks, first=""):
    out, text = [first], []

    def close():
        if text:
            out.append(f'<div class="text body">{flow(text)}</div>')
            text.clear()

    for block in blocks:
        if block[0] == "table":
            close()
            out.append(table(block[1]))
        else:
            text.append(block)
    close()
    slug = re.sub(r"[^a-z]+", "-", title.lower()).strip("-")
    return f'<section class="part" data-group="{slug}" id="{slug}"><h2 class="heading">{inline(title)}</h2>{"".join(out)}</section>'


def pair(claims, group=""):
    out = []
    for i, claim in enumerate(claims["pair"]):
        node = '&nbsp;<i class="node"></i>' if claims["node"] and i == 0 else ""
        out.append(
            f'<div class="unit" data-group="{claim["value"]}"><span class="claim claim-{claims["lines"]}">{claim["value"]}</span> '
            f'<span class="proof">{inline(claim["proof"])}{node}</span></div>'
        )
    return f'<div class="duo"{group}>{"".join(out)}</div>'


SCRIPT = '<script type="module" src="covers.js"></script>'
COVERS = "<div popover"
SET = {
    "page": "14 28 56 112",
    "sheet": "12.5 25 50 100",
    "slide": "28 56 112 224",
    "cover": "35 70 140 280",
}
TOP = '<header class="top" data-whole><a class="heading" href="#">Monad</a><nav aria-label="Site"><ul><li><a href="#">Work</a></li><li><a href="#">Notes</a></li><li><a href="#">CV</a></li></ul></nav></header>'


def page(title, body, medium="page", attributes=""):
    top = TOP if medium == "page" else ""
    return (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {attributes} data-set="{SET[medium]}">\n<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>{title}</title>'
        '<link rel="stylesheet" href="fonts.css"><link rel="stylesheet" href="colour.css"><link rel="stylesheet" href="roles.css"><link rel="stylesheet" href="space.css"><link rel="stylesheet" href="page.css"></head>\n'
        f'<body class="{"frame" if medium == "page" else "canvas"}"><div class="{medium}">{top}<main>{body.split(COVERS)[0]}</main>{body[body.find(COVERS) :] if COVERS in body else ""}</div>{SCRIPT if "data-cover" in body else ""}</body></html>\n'
    )


def split(blocks):
    parts, current = [], None
    for block in blocks:
        if block[0] == "h2":
            current = (block[1], [])
            parts.append(current)
        elif current is None:
            parts.append(("", [block]))
        else:
            current[1].append(block)
    return parts


def network(claims):
    lines = (HERE / "copy/network.md").read_text().splitlines()
    ends = [i for i, line in enumerate(lines) if line.startswith("### 20")]
    blocks = parse(lines[: ends[1]])
    intro = [b for b in blocks[1 : [b[0] for b in blocks].index("h2")]]
    parts = [p for p in split(blocks) if p[0]]
    body = f'<div class="opening" data-whole><h1 class="title">{inline(blocks[0][1])}</h1></div>{pair(claims["claims"][0], ' data-group="results"')}<div class="part"><div class="text body">{flow(intro)}</div></div>'
    return page(
        "Network benchmark",
        body
        + "".join(
            part(
                *p,
                pair(claims["claims"][1])
                if p[0] == claims["claims"][1]["after"]
                else "",
            )
            for p in parts
        ),
        attributes='data-theme="light"',
    )


def contributing():
    lines = (HERE / "copy/CONTRIBUTING.md").read_text().splitlines()
    start = next(i for i, line in enumerate(lines) if line == "## Setup")
    links = [
        (m[1], m[0])
        for m in re.findall(
            r'<a href="(#[^"]+)">([^<]+)</a>', "\n".join(lines[:start])
        )
    ]
    parts = split(parse(lines[start:]))
    menu = "".join(
        f'<li><a href="{href}">{text}</a></li>' for text, href in links
    )
    body = f'<div class="opening" data-whole><h1 class="title">Contributing</h1><p>From a fresh clone to a merged pull request.</p><nav aria-label="Page"><ul class="menu">{menu}</ul></nav></div>'
    return page(
        "Contributing",
        body + "".join(part(*p) for p in parts),
        attributes='data-theme="light"',
    )


def paints():
    sheet = (HERE / "colour.css").read_text()

    def block(selector):
        at = sheet.index(selector)
        body = sheet[at : sheet.index("}", at)]
        return dict(re.findall(r"--(color-[\w-]+):\s*(#\w{6})", body))

    light = block('[data-theme="light"]')
    dark = {**light, **block('[data-theme="dark"]')}
    brand = {**dark, **block('[data-context="brand"]')}
    return {
        name: {
            key.removeprefix("color-"): value for key, value in theme.items()
        }
        for name, theme in (("light", light), ("dark", dark), ("brand", brand))
    }


def styles():
    media = ROLES["media"]

    def faces(*names):
        out = []
        for name in names:
            steps = media[name]
            for held in (steps, *steps.get("contexts", {}).values()):
                out += [
                    {**ROLES["roles"][role], "size": step[0], "line": step[1]}
                    for role, step in held.items()
                    if role in ROLES["roles"]
                ]
        return {
            "faces": out,
            "least": media[names[0]]["body"][0],
            "unit": media[names[0]]["unit"],
        }

    return {
        "page": faces("window", "narrow"),
        "sheet": faces("sheet"),
        "slide": faces("slide"),
        "cover": faces("cover"),
    }


def main():
    OUT.mkdir(exist_ok=True)
    claims = json.loads((HERE / "copy/network-claim.json").read_text())
    (OUT / "roles.css").write_text(roles_css())
    (OUT / "paints.json").write_text(json.dumps(paints()))
    (OUT / "styles.json").write_text(json.dumps(styles()))
    (OUT / "space.css").write_text(tokens.css())
    for sheet in ("fonts.css", "colour.css", "page.css", "covers.js"):
        (OUT / sheet).write_text((HERE / sheet).read_text())
    sheet = tokens.literal((HERE / "page.css").read_text())
    seam = tokens.flat("space.tokens.json")["--window-seam"]
    opening = f"@container page (width >= {seam}) {{"
    start = sheet.index(opening + "\n  .part,")
    end = sheet.index("\n}\n", start) + 3
    printed = sheet[start:end].replace(
        opening,
        "@media print {\n:where(.page) {",
        1,
    )
    (OUT / "page.css").write_text(sheet[:end] + printed + "}\n" + sheet[end:])
    (OUT / "network.html").write_text(network(claims))
    (OUT / "contributing.html").write_text(contributing())
    for extra in sorted(HERE.glob("pages/*.html")):
        body = extra.read_text()
        head = json.loads(body.split("\n", 1)[0])
        content = re.sub(
            r"<!--TABLE\n(.*?)\nTABLE-->",
            lambda m: table(m[1].splitlines()),
            body.split("\n", 1)[1],
            flags=re.S,
        )
        (OUT / extra.name).write_text(
            page(
                head["title"],
                content,
                head.get("medium", "page"),
                head["attributes"],
            )
        )


if __name__ == "__main__":
    main()
