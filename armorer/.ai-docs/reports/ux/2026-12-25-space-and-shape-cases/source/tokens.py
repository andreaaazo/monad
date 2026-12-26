# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json

from fragments import HERE, escape, icon, slug

TOKENS = HERE.parents[4] / "tokens"
CHOSEN = "color.border.control"
COMPARED = [CHOSEN, "color.border.structure", "color.state.error"]
SURFACES = [
    "color.surface.page",
    "color.surface.raised",
    "color.surface.pressed",
]
CONTEXTS = ["evidence", "product", "brand"]
UNCHOSEN = f" data-example data-in-unchosen='{escape(json.dumps({'aria-selected': 'false'}))}'"
MEDIA = ["wide", "narrow", "slide", "cover", "sheet"]


def load(name):
    return json.loads((TOKENS / name).read_text())


def leaves(node, path=()):
    if "$value" in node:
        yield ".".join(part for part in path if part != "$root"), node
        return
    for key, child in node.items():
        if isinstance(child, dict) and (
            key == "$root" or not key.startswith("$")
        ):
            yield from leaves(child, (*path, key))


THEMES = {
    theme: dict(leaves(load(f"theme/{theme}.tokens.json")))
    for theme in ("light", "dark")
}
VIEWS = {
    (
        view["input"]["context"],
        view["input"]["medium"],
        view["input"]["theme"],
    ): view["tokens"]
    for view in load("generated/armorer.views.json")["views"]
}
ROLES = list(THEMES["light"])
CHROMATIC = dict(leaves(load("generated/chromatic.tokens.json")))
NEUTRAL = dict(leaves(load("generated/neutral.tokens.json")))


CONTRASTS = json.loads((HERE / "data/contrast.json").read_text())
ASKED = load("contrast.json")["nontext"]


def shade(role, theme, context="product", medium="wide"):
    return VIEWS[context, medium, theme][role]["hex"]


def reference(role, theme):
    return (
        THEMES[theme][role]["$value"].strip("{}").replace("primitive.", "")
        if role in THEMES[theme]
        and isinstance(THEMES[theme][role]["$value"], str)
        else ""
    )


def swatch(colour):
    return f'<svg class="swatch" viewBox="0 0 16 16" aria-hidden="true" focusable="false"><rect width="16" height="16" fill="{colour}"/></svg>'


def step_swatch(token):
    lightness, chroma, hue = token["$value"]["components"]
    return swatch(f"oklch({lightness} {chroma} {hue})")


def pair(role, theme, surface=SURFACES[0]):
    return f"{shade(role, theme)} {shade(surface, theme)}"


def contrast(role, theme, surface=SURFACES[0]):
    return f"{CONTRASTS[pair(role, theme, surface)]:.1f}"


def branch(name, count, children="", open_=False, chosen=False):
    expanded = f' aria-expanded="{str(open_).lower()}"' if children else ""
    row = f'<div class="row" role="treeitem" tabindex="{0 if chosen else -1}" aria-selected="{str(chosen).lower()}"{expanded}><span class="word">{escape(name)}</span><span class="count">{count}</span></div>'
    group = (
        f'<ul role="group"{"" if open_ else " hidden"}>{children}</ul>'
        if children
        else ""
    )
    return f'<li role="none">{row}{group}</li>'


def token_tree():
    families = {}
    for role in ROLES:
        families.setdefault(role.split(".")[1], []).append(role)
    roles = "".join(
        branch(name, len(listed), chosen=name == "border")
        for name, listed in families.items()
    )
    hues = {}
    for name in CHROMATIC:
        hues.setdefault(name.split(".")[2], []).append(name)
    chromatic = "".join(
        branch(f"hue {hue}", len(listed)) for hue, listed in hues.items()
    )
    others = [
        (name, len(list(leaves(load(f"{file}.tokens.json")))))
        for name, file in (
            ("space, edge, page", "space"),
            ("type", "type"),
            ("data", "data"),
            ("mark", "mark"),
        )
    ]
    primitives = (
        branch("neutral", len(NEUTRAL))
        + branch("chromatic", len(CHROMATIC), chromatic)
        + branch("brand", 13)
    )
    return "\n".join(
        [
            branch("color", len(ROLES), roles, open_=True),
            branch(
                "primitive",
                len(NEUTRAL) + len(CHROMATIC) + 13,
                primitives,
                open_=True,
            ),
            *[branch(name, count) for name, count in others],
        ]
    )


def role_count():
    return str(len(ROLES))


def token_rows():
    rows = []
    for role in ROLES:
        chosen = role == CHOSEN
        rows.append(
            f'<li class="row" role="option" tabindex="{0 if chosen else -1}" aria-selected="{str(chosen).lower()}" data-menu="token-more"{UNCHOSEN if chosen else ""}>'
            f'{swatch(shade(role, "light"))}{swatch(shade(role, "dark"))}<span class="word">{escape(role.removeprefix("color."))}</span>'
            f'<span class="note">{escape(reference(role, "light"))}</span></li>'
        )
    return "\n".join(rows)


def chosen_description():
    return escape(THEMES["light"][CHOSEN]["$description"])


def chosen_reference(theme):
    return reference(CHOSEN, theme)


def value_rows():
    rows = []
    for context in CONTEXTS:
        for medium in MEDIA:
            cells = "".join(
                f"<td>{swatch(shade(CHOSEN, theme, context, medium))} <code>{shade(CHOSEN, theme, context, medium)}</code></td>"
                for theme in ("light", "dark")
            )
            rows.append(
                f'<tr><th scope="row">{context}, {medium}</th>{cells}</tr>'
            )
    return "\n".join(rows)


def contrast_rows():
    rows = []
    for surface in SURFACES:
        cells = "".join(
            f'<td class="num">{contrast(CHOSEN, theme, surface)}</td>'
            for theme in ("light", "dark")
        )
        rows.append(
            f'<tr><th scope="row"><code>{surface.removeprefix("color.")}</code></th>{cells}<td class="num">{ASKED}</td></tr>'
        )
    return "\n".join(rows)


def chosen_source():
    return escape(
        json.dumps(
            {"control": {"$root": THEMES["light"][CHOSEN]}},
            indent=2,
            ensure_ascii=False,
        )
    )


def ramp_rows():
    rows = []
    for name, token in NEUTRAL.items():
        step = name.removeprefix("primitive.")
        used = [
            role.removeprefix("color.")
            for role in ROLES
            if reference(role, "light") == step
        ]
        rows.append(
            f'<li class="row" role="option" tabindex="{0 if step == reference(CHOSEN, "light") else -1}" aria-selected="{str(step == reference(CHOSEN, "light")).lower()}">{step_swatch(token)}<span class="word">{step}</span><span class="note">{escape(", ".join(used)) or "in no role"}</span></li>'
        )
    return "\n".join(rows)


def step_options(theme):
    now = reference(CHOSEN, theme)
    return "\n".join(
        f'<button class="item" type="button" role="option" aria-selected="{str(step == now).lower()}">{step_swatch(token)}<span class="word">{step}</span></button>'
        for step, token in (
            (name.removeprefix("primitive."), token)
            for name, token in NEUTRAL.items()
        )
    )


def asked():
    return str(ASKED)


def compare_rows():
    rows = []
    for role in COMPARED:
        rows.append(
            f'<tr><th scope="row">{swatch(shade(role, "light"))}{swatch(shade(role, "dark"))} <code>{escape(role.removeprefix("color."))}</code></th>'
            f'<td class="num">{contrast(role, "light")}</td><td class="num">{contrast(role, "dark")}</td></tr>'
        )
    return "\n".join(rows)


def menu_button(name):
    return f'<button class="btn quiet" type="button" popovertarget="{slug(name)}-menu" aria-haspopup="menu"><span class="word">{escape(name)}</span></button>'


def menu_items(*items):
    lines = []
    for item in items:
        if item == "-":
            lines.append('<hr class="line">')
            continue
        name, _, key = item.partition("~")
        off = name.startswith("!")
        checked = name.startswith("*")
        name = name.lstrip("!*").strip()
        role = (
            'role="menuitemcheckbox" aria-checked="true"'
            if checked
            else 'role="menuitem"'
        )
        keys = f"<kbd>{escape(key.strip())}</kbd>" if key else ""
        lines.append(
            f'<button class="item" type="button" {role}{' aria-disabled="true"' if off else ""}><span class="word">{escape(name)}</span>{keys}</button>'
        )
    return "\n".join(lines)


def more(name, words):
    return f'<button class="btn quiet" type="button" popovertarget="{name}" aria-haspopup="menu" aria-label="{escape(words)}"><span class="word">More</span>{icon("expand")}</button>'


if __name__ == "__main__":
    print(
        "\n".join(
            sorted(
                {
                    pair(role, theme, surface)
                    for role in COMPARED
                    for theme in ("light", "dark")
                    for surface in SURFACES
                }
            )
        )
    )
