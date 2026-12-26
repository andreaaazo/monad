# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import re

from fragments import HERE, escape, icon, slug

OPTIONS = HERE.parents[5] / "monados/docs/options.md"
SHOWN = [
    "monad.boot.server.menu",
    "monad.boot.server.partitions",
    "monad.disks.server.alone",
    "monad.disks.server.disks.*.device",
    "monad.disks.server.disks.*.set",
    "monad.disks.server.disks.*.type",
    "monad.disks.server.fastStack",
    "monad.disks.server.partner",
    "monad.disks.server.partnerSize",
    "monad.disks.server.stick",
    "monad.disks.server.systemSize",
]


def plain(text):
    return re.sub(r"\\(.)", r"\1", text)


def inline(text):
    parts = re.split(r"`\s?(.+?)\s?`", plain(text))
    return "".join(
        f"<code>{escape(part)}</code>" if place % 2 else escape(part)
        for place, part in enumerate(parts)
    )


def options():
    found = {}
    for block in re.split(r"^## ", OPTIONS.read_text(), flags=re.MULTILINE)[1:]:
        title, body = block.split("\n", 1)
        parts = re.split(
            r"^\*(Type|Default|Example|Declared by):\*\n",
            body,
            flags=re.MULTILINE,
        )
        found[plain(title).strip()] = {
            "words": parts[0].strip(),
            **{
                name: value.strip()
                for name, value in zip(parts[1::2], parts[2::2])
            },
        }
    return found


def prose(text):
    parts = []
    for paragraph in re.split(r"\n\s*\n|\n(?= - )", text):
        paragraph = paragraph.strip()
        if paragraph.startswith("- "):
            parts.append(f"<li>{inline(paragraph[2:])}</li>")
        elif paragraph:
            parts.append(f"<p>{inline(' '.join(paragraph.split()))}</p>")
    text = "\n".join(parts)
    return re.sub(
        r"((?:<li>.*?</li>\n?)+)", r"<ul>\n\1</ul>\n", text, flags=re.DOTALL
    )


def option_entries():
    known = options()
    entries = []
    for name in SHOWN:
        option = known[name]
        facts = [f"<div><dt>Type</dt><dd>{inline(option['Type'])}</dd></div>"]
        code = re.search(
            r"```nix\n(.*?)\n```", option.get("Example", ""), flags=re.DOTALL
        )
        example = (
            f'<div class="code"><p class="help">Example</p><pre tabindex="0"><code>{escape(code.group(1))}</code></pre></div>'
            if code
            else ""
        )
        entries.append(
            f'<section class="group" aria-labelledby="{slug(name)}"><div class="group-head"><h3 class="t-heading" id="{slug(name)}">{escape(name).replace(".", ".<wbr>")}</h3></div>\n'
            f'<div class="group-body text">{prose(option["words"])}\n<dl class="facts">{"".join(facts)}</dl>{example}</div></section>'
        )
    return "\n".join(entries)


def option_links():
    return "\n".join(
        f'<li><a href="#{slug(name)}">{escape(name).replace(".", ".<wbr>")}</a></li>'
        for name in SHOWN
    )


def code_block(title, *lines):
    text = " | ".join(lines).strip("\n")
    return f'<div class="code wide"><div class="tools"><p class="help">{escape(title)}</p><button class="btn quiet" type="button" aria-label="Copy {escape(title)}">{icon("copy")}<span class="word">Copy</span></button></div><pre tabindex="0"><code>{escape(text)}</code></pre></div>'
