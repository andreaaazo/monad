# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import re
import shutil
import subprocess
import sys

DESIGN = "designs/2026-12-30-what-a-version-promises/source/see.go"
SEE = pathlib.Path(__file__).resolve().parents[3] / DESIGN
NAMES = {
    "color.state.info": "color.state.note",
    "color.text.secondary": "color.text.quiet",
    "edge.gap": "edge.space",
    "page.margin": "page.side",
    "type.claim.3": "type.claim.9",
    "type.code": "type.machine",
    "type.strong": "type.loud",
    "type.title": "type.head",
}
SET = (
    ":root{--color-state-info:rgb(1,2,3);--color-text-secondary:rgb(3,4,5);--edge-gap:9px}"
    '[data-context="product"]{--page-margin:77px}'
    '[data-k="dark/evidence"]{--color-state-info:rgb(7,7,7)}'
)
SEEN = (
    "color background-color padding-left font-family font-size font-weight "
    "font-variant-numeric font-variant-ligatures letter-spacing line-height overflow-wrap "
    "text-box-trim text-box-edge text-wrap-mode text-wrap-style text-fit"
)


def written(value):
    if isinstance(value, dict):
        return {name: written(inner) for name, inner in value.items()}
    if isinstance(value, list):
        return [written(inner) for inner in value]
    if value in NAMES:
        return NAMES[value]
    if isinstance(value, str) and value[1:-1] in NAMES:
        return "{" + NAMES[value[1:-1]] + "}"
    return value


def rename(folder):
    for file in folder.glob("tokens/**/*.tokens.json"):
        tokens = written(json.loads(file.read_text()))
        for old, new in NAMES.items():
            *groups, last = old.split(".")
            held = tokens
            for group in groups:
                held = held.get(group, {})
            if "$value" not in held.get(last, {}):
                continue
            inside = tokens
            for group in new.split(".")[:-1]:
                inside = inside.setdefault(group, {})
            inside[new.split(".")[-1]] = held.pop(last)
            if file.parent.name in ("tokens", "theme"):
                held[last] = {"$value": "{" + new + "}", "$deprecated": "Use {" + new + "}."}
        file.write_text(json.dumps(tokens))
    command = folder / "cmd/generate/main.go"
    text = command.read_text()
    for old in ("page.margin", "type.code", "type.strong"):
        text = text.replace(f'"{old}"', f'"{NAMES[old]}"')
    command.write_text(text)


def page(sheet, today, rules):
    names = sorted(set(re.findall(r"^\s+(--[a-z0-9-]+):", today, re.M)))
    classes = sorted(set(re.findall(r"^\s+\.(type-[a-z0-9-]+) \{", today, re.M)))

    def part(tag):
        for name in names:
            kind = "color" if name.startswith("--color") else "padding-left"
            yield f'<i data-k="{tag} {name}" style="{kind}:var({name})"></i>'
        for name in classes:
            yield (
                f'<div class="box"><p data-k="{tag} .{name}" class="{name}">Text '
                f'<code data-k="{tag} .{name} code" class="type-code">cmd</code> and '
                f'<b data-k="{tag} .{name} strong" class="type-strong">12</b></p></div>'
            )

    body = []
    for theme in ("", "light", "dark"):
        for context in ("", "evidence", "product", "brand"):
            tag = f"{theme or '-'}/{context or '-'}"
            chosen = f' data-theme="{theme}"' if theme else ""
            chosen += f' data-context="{context}"' if context else ""
            body.append(f'<section{chosen} data-k="{tag}">{"".join(part(tag))}</section>')
    for tag, outer, inner in (
        ("brand>product", 'data-context="brand"', 'data-context="product"'),
        ("product>dark", 'data-context="product"', 'data-theme="dark"'),
    ):
        body.append(
            f"<section {outer}><section {inner}>{''.join(part(tag))}</section></section>"
        )
    return (
        '<!doctype html><html lang="en"><meta charset="utf-8"><title>Names</title>'
        f'<link rel="stylesheet" href="{sheet.as_uri()}">'
        f"<style>.box{{container-type:size;width:20rem;height:6rem}}{rules}</style>"
        f"<body>{''.join(body)}<script>function read(){{const seen={{}};"
        'for(const part of document.querySelectorAll("[data-k]")){'
        f'const style=getComputedStyle(part);seen[part.dataset.k]="{SEEN}".split(" ")'
        '.map(name=>style.getPropertyValue(name)).join("|")}return seen}'
        'matchMedia("print").addEventListener("change",'
        "event=>{if(event.matches)window.printed=read()})</script>"
    )


def property_of(name):
    return "--" + name.replace(".", "-")


def copied(sheet):
    old = {property_of(name): property_of(new) for name, new in NAMES.items()}
    held, lines = {}, []
    for line in sheet.splitlines(keepends=True):
        own = re.match(r"\s+(--[a-z0-9-]+): (.*);$", line)
        if own and own[2] == f"var({old.get(own[1])})":
            line = line.replace(own[2], held[old[own[1]]])
        elif own:
            held[own[1]] = own[2]
        lines.append(line)
    return "".join(lines)


def main():
    module, scratch = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    folders = {name: scratch / name for name in ("today", "aged")}
    for folder in folders.values():
        shutil.rmtree(folder, ignore_errors=True)
        for part in ("cmd", "internal", "tokens"):
            shutil.copytree(module / part, folder / part)
        for part in ("go.mod", "go.sum"):
            shutil.copy(module / part, folder / part)
    rename(folders["aged"])
    sheet = folders["aged"] / "tokens/generated/armorer.css"
    command = ["go", "run", "-buildvcs=false", "./cmd/generate", "tokens", "generated/armorer.css"]
    made = subprocess.run(command, cwd=folders["aged"], stdout=subprocess.PIPE, check=True)
    sheet.write_bytes(made.stdout)
    (folders["today"] / "cmd/see").mkdir()
    shutil.copy(SEE, folders["today"] / "cmd/see/main.go")
    before = folders["today"] / "tokens/generated/armorer.css"
    copy = scratch / "copy.css"
    copy.write_text(copied(sheet.read_text()))
    set_new = SET
    for old, new in NAMES.items():
        set_new = set_new.replace(property_of(old), property_of(new))

    def seen(held, rules):
        shown = scratch / "page.html"
        shown.write_text(page(held, before.read_text(), rules))
        command = ["go", "run", "-buildvcs=false", "./cmd/see", str(scratch), shown.as_uri()]
        made = subprocess.run(command, cwd=folders["today"], stdout=subprocess.PIPE, check=True)
        return json.loads(made.stdout)

    for said, today, rules in (
        ("reads the old names", "", ""),
        ("sets and reads the old names", SET, SET),
        ("sets the new names and reads the old", SET, set_new),
    ):
        want = seen(before, today)
        for form, held in (("a second name", sheet), ("a copy of the value", copy)):
            got = seen(held, rules)
            lost = sum(got[name] != value for name, value in want.items())
            print(f"{form}, a page that {said}: {lost} of {len(want)} differ")


main()
