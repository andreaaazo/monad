# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
from fragments import escape, icon, slug

SECTIONS = [
    ("Sound and Bluetooth", ""),
    ("Network", ""),
    ("Power", ""),
    ("Keyboards", "1 to correct"),
    ("Start", ""),
    ("What survives a restart", ""),
    ("Disks", "Read only"),
    ("Upkeep", ""),
    ("This machine", ""),
]


def settings_nav():
    items = []
    for index, (name, note) in enumerate(SECTIONS):
        here = ' aria-current="true"' if name == "Keyboards" else ""
        words = f'<span class="note">{note}</span>' if note else ""
        items.append(
            f'<li><a class="row" href="#{slug(name)}"{here}><span class="word">{escape(name)}</span>{words}</a></li>'
        )
    return "\n".join(items)


def setting(key, name, words, control, more=""):
    return (
        f'<div class="setting"><div class="setting-words"><span class="t-label" id="{key}-label">{escape(name)}</span>'
        f'<p class="help" id="{key}-help">{words}</p>{more}</div>\n<div class="setting-control">{control}</div></div>'
    )


def switch(key, name, words, state="on"):
    attributes = " checked" if "on" in state.split() else ""
    attributes += " disabled" if "held" in state.split() else ""
    control = f'<label class="opt"><input class="switch" id="{key}" type="checkbox" role="switch" aria-labelledby="{key}-label" aria-describedby="{key}-help"{attributes}><span class="word">{"On" if "on" in state.split() else "Off"}</span></label>'
    return setting(key, name, words, control)


def one_of(key, name, words, *choices):
    items = []
    for choice in choices:
        attributes = " checked" if choice.startswith("*") else ""
        attributes += (
            " disabled"
            if choice.startswith("!") or choice.startswith("*!")
            else ""
        )
        items.append(
            f'<label class="seg-item" data-control><input type="radio" name="{key}"{attributes}><span class="word">{escape(choice.lstrip("*!"))}</span></label>'
        )
    return setting(
        key,
        name,
        words,
        f'<div class="seg" role="radiogroup" aria-labelledby="{key}-label" aria-describedby="{key}-help">{"".join(items)}</div>',
    )


def held(key, name, words, value):
    return setting(
        key,
        name,
        words,
        f'<input class="in" id="{key}" value="{escape(value)}" readonly aria-labelledby="{key}-label" aria-describedby="{key}-help">',
    )


def picked(key, name, words, *choices):
    options = "".join(
        f"<option{' selected' if choice.startswith('*') else ''}>{escape(choice.lstrip('*'))}</option>"
        for choice in choices
    )
    return setting(
        key,
        name,
        words,
        f'<span class="choice"><select class="select" id="{key}" aria-labelledby="{key}-label" aria-describedby="{key}-help">{options}</select>{icon("expand")}</span>',
    )


def kept_rows(*paths):
    rows = []
    for index, path in enumerate(paths):
        example = " data-example" if index == 2 else ""
        rows.append(
            f'<li class="row" data-menu="kept-more"{example}><code class="word">{escape(path)}</code><button class="btn quiet" type="button" popovertarget="kept-more" aria-haspopup="menu" aria-label="More about {escape(path)}"><span class="word">More</span>{icon("expand")}</button></li>'
        )
    return "\n".join(rows)
