# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import html
import json
import re
import sys
from pathlib import Path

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
        if not isinstance(step, list):
            continue
        size, line, tracking, ink = step
        face = ROLES["roles"][role]
        fallback = (
            "monospace"
            if role == "code"
            else "serif"
            if role == "voice"
            else "sans-serif"
        )
        out.append(
            f'--{role}: {face["weight"]} {length(size, unit)}/{length(line, unit)} "{face["family"]}", "{face["family"]} fallback", {fallback};'
        )
        out.append(f"--{role}-track: {tracking:g}em;")
        out.append(f"--{role}-ink: var(--color-text-{ink});")
        out.append(f"--{role}-size: {length(size, unit)};")
        if face.get("inks"):
            out.append(f"--{role}-inks: {' '.join(face['inks'])};")
    return " ".join(out)


def drawn_as(role):
    return f"--role: {role}; font: var(--{role}); letter-spacing: var(--{role}-track); color: var(--{role}-ink);"


def with_roles(css):
    return re.sub(r"(?<![\w-])role: ([a-z]+);", lambda m: drawn_as(m[1]), css)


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
    rules.append("@container page (width < 75rem) { " + " ".join(narrow) + " }")
    rules.append(
        f"@media print {{ .page, [data-context] .page {{ {variables('sheet', media['sheet'])} }} }}"
    )
    for role in ROLES["roles"]:
        rules.append(f".{role} {{ {drawn_as(role)} }}")
    return "\n".join(rules) + "\n"


def bind(text):
    return re.sub(rf"(\d) (?=(?:{UNITS})\b)", "\\1\u00a0", text)


def breakable(code):
    out = []
    for word in re.split(r"( +)", code):
        pieces = re.split(r"(?<=[/:])(?![/:])", word)
        out.append(
            "<wbr>".join(
                f'<span class="whole-word">{html.escape(piece)}</span>'
                if "-" in piece.strip("-")
                else html.escape(piece)
                for piece in pieces
                if piece
            )
        )
    return "".join(out)


def curly(text, opened):
    out = []
    for i, letter in enumerate(text):
        if letter == '"':
            out.append("\u201d" if opened else "\u201c")
            opened = not opened
        elif letter == "'":
            out.append("\u2019")
        else:
            out.append(letter)
    return "".join(out), opened


def inline(text):
    parts = re.split(r"(`` .+? ``|`[^`]+`|\]\([^)]*\))", text)
    out, opened = [], False
    for part in parts:
        if part.startswith("`"):
            code = part[3:-3] if part.startswith("`` ") else part[1:-1]
            out.append(f"<code>{breakable(code)}</code>")
            continue
        if not part.startswith("]("):
            part, opened = curly(bind(part), opened)
        out.append(html.escape(part, quote=False))
    joined = "".join(out)
    joined = re.sub(r"\[(.+?)\]\((.+?)\)", r'<a href="\2">\1</a>', joined)
    return re.sub(
        r"\*\*(.+?)\*\*", r'<strong class="strong">\1</strong>', joined
    )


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
        f'<div class="wide {kind.split()[0]}-box" tabindex="0" role="region" aria-label="{html.escape(head[0])}"><table role="table" class="data {kind}" style="--n:{len(head) - 1}">'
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
    out = []
    for line in lines:
        parts = re.match(r"(.*?\S)(\s+(?=# )|\s{2,})(\S.*)$", line)
        if parts:
            at = len(parts[1] + parts[2])
            out.append(
                f'<span class="line" style="--at:{at}ch">{breakable(parts[1])}{parts[2]}<span class="comment">{html.escape(parts[3])}</span></span>'
            )
        else:
            out.append(
                f'<span class="line">{breakable(line) or "&nbsp;"}</span>'
            )
    return f'<pre class="code">{"".join(out)}</pre>'


def parse(lines):
    blocks, i = [], 0
    while i < len(lines):
        line = lines[i]
        if (
            not line.strip()
            or line.startswith(("<", "  <"))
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
            items = "".join(f"<li>{flow(item)}</li>" for item in value)
            out.append(f"<{kind}>{items}</{kind}>")
        elif kind == "h3":
            out.append(f'<h3 class="sub strong">{inline(value)}</h3>')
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
    return f'<section class="part" id="{slug}"><h2 class="heading">{inline(title)}</h2>{"".join(out)}</section>'


def pair(claims):
    out = []
    for i, claim in enumerate(claims["pair"]):
        node = '<i class="node"></i>' if claims["node"] and i == 0 else ""
        out.append(
            f'<p class="unit"><span class="lead"><span class="claim claim-{claims["lines"]}">{claim["value"]}{node}</span></span> '
            f'<span class="proof">{inline(claim["proof"])}</span></p>'
        )
    return f'<div class="duo">{"".join(out)}</div>'


TOP = '<header class="top"><a class="heading" href="#">Monad</a><nav aria-label="Site"><ul class="body"><li><a href="#">Work</a></li><li><a href="#">Notes</a></li><li><a href="#">CV</a></li></ul></nav></header>'


def page(title, body, medium="page", attributes=""):
    top = TOP if medium == "page" else ""
    frame = "frame" if medium.split()[0] == "page" else "canvas"
    return (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {attributes}>\n<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>{title}</title>'
        '<link rel="stylesheet" href="fonts.css"><link rel="stylesheet" href="colour.css"><link rel="stylesheet" href="roles.css"><link rel="stylesheet" href="page.css"></head>\n'
        f'<body class="{frame}"><div class="{medium}">{top}<main>{body}</main></div></body></html>\n'
    )


SPECIMEN = {
    "name": "Controlled",
    "title": "Choose the run to compare",
    "heading": "Where monados is slower",
    "claim-4": (
        "7.34 s",
        "with monados, from the power on to the passphrase of the disk on the screen. Median of 3 boots. The machine is virtual, with UEFI and two processors, and its graphics card has its driver outside the initrd, as on a real machine.",
    ),
    "claim-3": (
        "388 Mbit/s",
        "for an upload to a far server by cable, with monados. Median of 3 uploads. The server is behind a line with 500 Mbit/s and 100 ms.",
    ),
    "claim-2": (
        "31 ms",
        "with the NixOS default, for the same name. Median of 5 silences.",
    ),
    "proof": "Median of 40 packets. The line has 20 Mbit/s and 10 ms of delay.",
    "body": "A default is rarely wrong everywhere.",
    "strong": "Whole line",
    "voice": "We measured the wait before the second one.",
    "label": "Compare the run",
    "data": "0.34 s, 5.26 s",
    "code": "task bench:boot",
}


SPECIMEN_OF = {
    "slide": {
        "claim-4": (
            "7.34 s",
            "with monados, from the power on to the passphrase of the disk on the screen. Median of 3 boots, in a virtual machine with UEFI.",
        ),
        "claim-3": (
            "388 Mbit/s",
            "with monados. Median of 3 uploads. The server is behind a line with 500 Mbit/s and 100 ms.",
        ),
    },
    "sheet": {
        "claim-4": (
            "7.34 s",
            "with monados, to the passphrase. Median of 3 boots.",
        ),
        "claim-3": (
            "405 ms",
            "with the NixOS default, median of 40 packets.",
        ),
        "claim-2": ("15 s", "with the NixOS default, median of 3 boots."),
    },
    "cover": {
        "claim-4": ("7.34 s", "with monados, median of 3 boots"),
        "claim-3": ("31 ms", "with the NixOS default, median of 5 silences"),
        "claim-2": ("15 s", "with the NixOS default, median of 3 boots"),
        "proof": "median of 3 boots",
        "voice": "We measured the wait.",
    },
}


def specimen(medium):
    media = ROLES["media"]
    steps = {
        **(media["window"] if medium == "narrow" else {}),
        **media[medium],
    }
    rows = []
    parted = ", " if medium in ("slide", "cover") else "<br>"
    for role, words in (SPECIMEN | SPECIMEN_OF.get(medium, {})).items():
        size, line, tracking, ink = steps[role]
        face = ROLES["roles"][role]
        named = f'{role.replace("-", ".")}{parted}<span class="secondary">{face["family"]} {face["weight"]}{parted}{size:g} on {line:g}, {f"{tracking:g} em, ".replace("-", chr(8722)) if tracking else ""}{ink}</span>'
        shown = (
            f'<p class="unit"><span class="lead"><span class="claim {role}">{words[0]}</span></span> <span class="proof">{inline(words[1])}</span></p>'
            if role.startswith("claim")
            else f'<p class="{role}">{breakable(words) if role == "code" else inline(words)}</p>'
        )
        rows.append(f'<p class="label named">{named}</p>{shown}')
    kind = "page" if medium in ("window", "narrow") else medium
    return page(
        f"Specimen, {medium}",
        f'<div class="styles">{"".join(rows)}</div>',
        f"{kind} specimen",
        'data-context="brand"' if medium == "cover" else 'data-theme="light"',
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
    body = f'<div class="opening"><h1 class="title">{inline(blocks[0][1])}</h1></div>{pair(claims["claims"][0])}<div class="part"><div class="text body">{flow(intro)}</div></div>'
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
    body = f'<div class="opening"><h1 class="title">Contributing</h1><p class="body">From a fresh clone to a merged pull request.</p><nav aria-label="Page"><ul class="body menu">{menu}</ul></nav></div>'
    return page(
        "Contributing",
        body + "".join(part(*p) for p in parts),
        attributes='data-theme="light"',
    )


def main():
    OUT.mkdir(exist_ok=True)
    claims = json.loads((HERE / "copy/network-claim.json").read_text())
    (OUT / "roles.css").write_text(roles_css())
    for sheet in ("fonts.css", "colour.css"):
        (OUT / sheet).write_text((HERE / sheet).read_text())
    (OUT / "page.css").write_text(with_roles((HERE / "page.css").read_text()))
    (OUT / "network.html").write_text(network(claims))
    (OUT / "contributing.html").write_text(contributing())
    for medium in ROLES["media"]:
        (OUT / f"specimen-{medium}.html").write_text(specimen(medium))
    for extra in sorted(HERE.glob("pages/*.html")):
        body = extra.read_text()
        head = json.loads(body.split("\n", 1)[0])
        content = re.sub(
            r"<!--TABLE\n(.*?)\nTABLE-->",
            lambda m: table(m[1].splitlines()),
            body.split("\n", 1)[1],
            flags=re.DOTALL,
        )
        (OUT / extra.name).write_text(
            page(
                head["title"],
                content,
                head.get("medium", "page"),
                head["attributes"],
            )
        )


main()
