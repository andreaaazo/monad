# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import collections
import json
import math
import pathlib
import re
import sys

PACKAGES = pathlib.Path(sys.argv[1])
SHADCN = pathlib.Path(sys.argv[2])
ARMORER = pathlib.Path(sys.argv[3])

CHROMATIC_AT_LEAST = 0.03
HUE_GAP = 15
NEUTRALS = {
    "Material 3": "neutral neutral-variant grey grey-variant",
    "Carbon": "gray coolGray warmGray",
    "Fluent 2": "grey",
    "Primer": "neutral display-gray",
    "Atlassian": "Neutral DarkNeutral",
    "Polaris": "gray",
    "Spectrum 2": "gray silver",
    "Radix Colors": "gray mauve slate sage olive sand",
    "Tailwind": "slate gray zinc neutral stone mauve olive mist taupe",
    "GOV.UK": "black",
    "USWDS": "gray gray-cool gray-warm",
    "GitLab": "neutral",
    "Cloudscape": "",
    "Armorer": "neutral",
}


def oklch(red, green, blue):
    linear = [
        c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4
        for c in (red, green, blue)
    ]
    r, g, b = linear
    long = (0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b) ** (1 / 3)
    medium = (0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b) ** (1 / 3)
    short = (0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b) ** (1 / 3)
    light = 0.2104542553 * long + 0.7936177850 * medium - 0.0040720468 * short
    a = 1.9779984951 * long - 2.4285922050 * medium + 0.4505937099 * short
    bb = 0.0259040371 * long + 0.7827717662 * medium - 0.8086757660 * short
    return light, math.hypot(a, bb), math.degrees(math.atan2(bb, a)) % 360


def colour(text):
    text = text.strip().lower()
    if text.startswith("#"):
        digits = text[1:]
        if len(digits) in (3, 4):
            digits = "".join(d * 2 for d in digits)
        if len(digits) == 8 and digits[6:] != "ff":
            return None
        return oklch(*(int(digits[i : i + 2], 16) / 255 for i in (0, 2, 4)))
    if text.startswith("rgb"):
        parts = [float(p) for p in re.findall(r"[\d.]+", text)]
        if len(parts) == 4 and parts[3] < 1:
            return None
        return oklch(*(p / 255 for p in parts[:3]))
    if text.startswith("oklch"):
        if "/" in text:
            return None
        parts = re.findall(r"([\d.]+)(%?)", text[5:])
        light = float(parts[0][0]) / (100 if parts[0][1] else 1)
        return (
            light,
            float(parts[1][0]),
            float(parts[2][0]) if len(parts) > 2 else 0.0,
        )
    if text == "white":
        return 1.0, 0.0, 0.0
    if text == "black":
        return 0.0, 0.0, 0.0
    if text in ("transparent", "currentcolor") or "gradient" in text:
        return None
    raise SystemExit(f"count: not a colour: {text}")


def tokens(node, path=()):
    if not isinstance(node, dict):
        return
    if "$value" in node:
        yield path, node
        return
    for key, value in node.items():
        if key == "$root" or not key.startswith("$"):
            yield from tokens(value, path + (key,))


def load(path):
    return json.loads((PACKAGES / path).read_text())


def text(path):
    return (PACKAGES / path).read_text()


def material():
    root = "mweb/tokens/versions/latest/sass/"
    ref = dict(
        re.findall(
            r"^\$([a-z0-9-]+): (#[0-9a-f]+);",
            text(root + "_md-ref-palette.scss"),
            re.M,
        )
    )
    ramps = collections.defaultdict(dict)
    for name in ref:
        match = re.fullmatch(r"([a-z-]+?)(\d+)", name)
        if match:
            ramps[match[1]][match[2]] = ref[name]
    modes = {}
    for mode, name in (
        ("light", "_md-sys-color.scss"),
        ("dark", "_md-sys-color__dark.scss"),
    ):
        found = re.findall(
            r"^\$([a-z-]+): md-ref-palette\.\$([a-z0-9-]+);",
            text(root + name),
            re.M,
        )
        modes[mode] = {role: ref[step] for role, step in found}
    return ramps, modes


def carbon():
    raw = {
        ".".join(p): n["$value"].get("hex")
        for p, n in tokens(load("carbon-colors/tokens/colors.tokens.json"))
    }
    ramps = collections.defaultdict(dict)
    for name in raw:
        match = re.fullmatch(r"([a-zA-Z]+)\.(\d+)", name)
        if match:
            ramps[match[1]][match[2]] = raw[name]
    modes = {}
    for mode, theme in (("light", "white"), ("dark", "g100")):
        roles = {}
        for file in (
            "theme",
            "status",
            "tag",
            "notification",
            "button",
            "content-switcher",
        ):
            for path, node in tokens(
                load(f"carbon-themes/tokens/themes/{theme}/{file}.tokens.json")
            ):
                value = node["$value"]
                name = ("tag-hue." if file == "tag" else "") + ".".join(path)
                if isinstance(value, str) and value.strip("{}") in raw:
                    roles[name] = raw[value.strip("{}")]
                elif isinstance(value, str):
                    roles[name] = "alias:" + value.strip("{}")
                else:
                    roles[name] = (
                        value["hex"]
                        if value.get("hex") and value.get("alpha", 1) == 1
                        else "transparent"
                    )
        for name, value in roles.items():
            while value.startswith("alias:"):
                value = roles.get(value[6:], "transparent")
            roles[name] = value
        modes[mode] = roles
    return ramps, modes


def fluent():
    source = text("fluent-tokens/lib/global/colors.js")
    table = {}
    for name, body in re.findall(
        r"const ([A-Za-z]+) = \{(.*?)\};", source, re.S
    ):
        table[name] = dict(re.findall(r"'?([A-Za-z0-9]+)'?: '([^']+)'", body))
    table["brand"] = dict(
        re.findall(
            r"(\d+): `(#[0-9a-f]+)`",
            text("fluent-tokens/lib/global/brandColors.js").split("brandTeams")[
                0
            ],
        )
    )
    singles = dict(re.findall(r"const ([A-Za-z]+) = '([^']+)'", source))
    ramps = {
        n: b
        for n, b in table.items()
        if not n.endswith("Alpha") and not n.startswith("hc")
    }
    names = text("fluent-tokens/lib/sharedColorNames.js")
    status = re.findall(r"'(\w+)'", names.split("personaSharedColorNames")[0])
    persona = re.findall(
        r"'(\w+)'",
        names.split("personaSharedColorNames")[1].split(
            "mappedStatusColorNames"
        )[0],
    )
    modes = {}
    for mode in ("light", "dark"):
        roles = {}
        for role, base, step in re.findall(
            r"(color\w+): ([a-zA-Z]+)(?:\[(\d+)\])?",
            text(f"fluent-tokens/lib/alias/{mode}Color.js"),
        ):
            roles[role] = (
                table[base][step] if step else singles.get(base, "transparent")
            )
        palette = text(f"fluent-tokens/lib/alias/{mode}ColorPalette.js")
        blocks = palette.split("personaSharedColorNames.reduce")
        for group, block in (
            (status, blocks[0]),
            (persona, blocks[1].split("colorStatusTokens")[0]),
        ):
            for slot, step in re.findall(
                r"colorPalette\$\{color\}(\w+)`\]: \w+\[sharedColor\]\.(\w+)",
                block,
            ):
                for hue in group:
                    roles[f"hue.{hue}.{slot}"] = table[hue][step]
        for slot, step in re.findall(
            r"colorStatus\$\{color\}(\w+)`\]: \w+\[sharedColor\]\.(\w+)",
            palette,
        ):
            for meaning, hue in (
                ("Success", "green"),
                ("Warning", "orange"),
                ("Danger", "cranberry"),
            ):
                roles[f"colorStatus{meaning}{slot}"] = table[hue][step]
        modes[mode] = roles
    return ramps, modes


def primer():
    display = json5("primer/src/tokens/base/color/light/display-light.json5")
    base = json5("primer/src/tokens/base/color/light/light.json5")
    ramps = {}
    for prefix, ramp_set in (
        ("", base["base"]["color"]),
        ("display-", display["base"]["display"]["color"]),
    ):
        for name, steps in ramp_set.items():
            if "0" in steps and "1" in steps:
                ramps[prefix + name] = {
                    s: hexadecimal(base, display, n["$value"])
                    for s, n in steps.items()
                }
    modes = {}
    for mode in ("light", "dark"):
        roles = {}
        for name, node in load(
            f"primer/dist/docs/functional/themes/{mode}.json"
        ).items():
            if (
                node.get("type") == "color"
                and isinstance(node["value"], str)
                and "/deprecated" not in node["filePath"]
            ):
                area = node["filePath"].split("tokens/")[1]
                roles[f"{area}|{name}"] = node["value"]
        modes[mode] = roles
    return ramps, modes


def hexadecimal(base, display, value):
    while isinstance(value, str) and value.startswith("{"):
        path = value.strip("{}").split(".")
        node = display if path[1] == "display" else base
        for key in path:
            node = node[key]
        value = node["$value"]
    return value["hex"] if isinstance(value, dict) else value


def json5(path):
    source = text(path)
    source = re.sub(r"/\*.*?\*/", "", source, flags=re.S)
    source = re.sub(r"^\s*//.*$", "", source, flags=re.M)
    strings = []

    def keep(match):
        strings.append(match[1])
        return f"\u0001{len(strings) - 1}\u0001"

    source = re.sub(r"'((?:[^'\\]|\\.)*)'", keep, source)
    source = re.sub(r"([{,]\s*)([A-Za-z_$][\w$]*)\s*:", r'\1"\2":', source)
    source = re.sub(r",(\s*[}\]])", r"\1", source)
    source = re.sub(
        "\u0001(\\d+)\u0001", lambda m: json.dumps(strings[int(m[1])]), source
    )
    return json.loads(source)


def atlassian():
    ramps = collections.defaultdict(dict)
    source = text("atl-tokens/dist/esm/artifacts/palettes-raw/palette.js")
    for token in json.loads(
        re.search(r"var tokens = (\[.*\]);", source, re.S)[1]
    ):
        match = re.fullmatch(r"([A-Za-z]+?)(\d+)", token["path"][-1])
        if (
            match
            and token["path"][1] == "palette"
            and isinstance(token["value"], str)
        ):
            ramps[match[1]][match[2]] = token["value"]
    modes = {}
    for mode in ("light", "dark"):
        source = text(
            f"atl-tokens/dist/esm/artifacts/tokens-raw/atlassian-{mode}.js"
        )
        body = json.loads(re.search(r"var tokens = (\[.*\]);", source, re.S)[1])
        modes[mode] = {
            t["cleanName"]: t["value"]
            for t in body
            if t["attributes"].get("group") == "paint"
            and t["attributes"].get("state") == "active"
        }
    return ramps, modes


def polaris():
    source = text("polaris-tokens/dist/cjs/src/colors.js")
    table = {}
    for name, body in re.findall(r"var (\w+) = \{(.*?)\};", source, re.S):
        table[name] = dict(re.findall(r"'?(\d+)'?: '([^']+)'", body))
    ramps = {n: b for n, b in table.items() if not n.endswith("Alpha")}
    found = re.findall(
        r"'(color-[\w-]+)': \{\s*value: (?:colors\.(\w+)\[(\d+)\]|'([^']+)')",
        text("polaris-tokens/dist/cjs/src/themes/base/color.js"),
    )
    light = {
        n: table[f][s] if f else v
        for n, f, s, v in found
        if n != "color-scheme"
    }
    return ramps, {"light": light}


def spectrum():
    files = {}
    for name in ("color-palette", "semantic-color-palette", "color-aliases"):
        files.update(load(f"spectrum/src/{name}.json"))
    live = {n: t for n, t in files.items() if not t.get("deprecated")}
    ramps = collections.defaultdict(dict)
    for name in load("spectrum/src/color-palette.json"):
        match = re.fullmatch(r"([a-z]+)-(\d+)", name)
        if match and name in live:
            ramps[match[1]][match[2]] = (
                files[name]["sets"]["light"]["value"]
                if "sets" in files[name]
                else files[name]["value"]
            )

    def resolve(name, mode):
        node = files[name]
        value = node["sets"][mode]["value"] if "sets" in node else node["value"]
        if isinstance(value, str) and value.startswith("{"):
            return resolve(value.strip("{}"), mode)
        return value

    modes = {}
    for mode in ("light", "dark"):
        roles = {}
        for file in ("semantic-color-palette", "color-aliases"):
            for name in load(f"spectrum/src/{file}.json"):
                if name not in live or re.search(
                    r"opacity|drop-shadow-(elevated|emphasized|dragged)$|emphasized-hover$|-color-\d+$",
                    name,
                ):
                    continue
                value = resolve(name, mode)
                if isinstance(value, str) and value.startswith("rgb"):
                    roles[name] = value
        modes[mode] = roles
    return ramps, modes


def radix():
    ramps = {}
    for path in sorted((PACKAGES / "radix").glob("*.css")):
        if "alpha" in path.name or "dark" in path.name:
            continue
        ramps[path.stem] = dict(
            re.findall(
                rf"^  --{path.stem}-(\d+): (#[0-9a-f]+)", path.read_text(), re.M
            )
        )
    return ramps, {}


def tailwind():
    ramps = collections.defaultdict(dict)
    for name, step, value in re.findall(
        r"--color-([a-z]+)-(\d+): (oklch[^;]+);", text("tailwind/theme.css")
    ):
        ramps[name][step] = value
    return ramps, {}


def govuk():
    source = text(
        "govuk/dist/govuk/settings/_colours-palette--internal.scss"
    ).split("$govuk-pre-brand")[0]
    table = {}
    for name, body in re.findall(r'"(\w+)": \((.*?)\)', source, re.S):
        table[name] = dict(re.findall(r'"([\w-]+)": (#[0-9a-f]+)', body))
    table["white"] = {"primary": "#ffffff"}
    ramps = {n: b for n, b in table.items() if n != "white"}
    functional = text(
        "govuk/dist/govuk/settings/_colours-functional.scss"
    ).split("@function")[0]
    roles = {"print-text": "#000000"}
    for name, hue, variant in re.findall(
        r'"([\w-]+)": \(\s*name: "(\w+)"(?:,\s*variant: "([\w-]+)")?',
        functional,
    ):
        roles[name] = table[hue][variant or "primary"]
    return ramps, {"light": roles}


def uswds():
    table = {"white": "#ffffff"}
    ramps = {}
    for path in sorted(
        (PACKAGES / "uswds/packages/uswds-tokens/colors").glob("*.json")
    ):
        for prop in json.loads(path.read_text())["props"]:
            steps = {}
            for step in prop["value"]:
                if isinstance(step["value"], list):
                    for vivid in step["value"]:
                        if vivid["value"]:
                            table[f"{prop['name']}-{vivid['name']}v"] = vivid[
                                "value"
                            ]
                            steps[vivid["name"] + "v"] = vivid["value"]
                elif step["value"]:
                    table[f"{prop['name']}-{step['name']}"] = step["value"]
                    steps[step["name"]] = step["value"]
            ramps[prop["name"]] = steps
    source = text(
        "uswds/packages/uswds-core/src/styles/settings/_settings-color.scss"
    )
    given = {}
    for name, value in re.findall(
        r'^\$theme-(?:color-)?([\w-]+): "([\w-]+)" !default;', source, re.M
    ):
        if not name.endswith("-family"):
            given[name] = value
    roles = {}
    for name, value in given.items():
        for _ in range(4):
            value = {"ink": given["base-ink"]}.get(
                value, given.get(value, value)
            )
        if value in table:
            roles[name] = table[value]
    return ramps, {"light": roles}


def gitlab():
    modes = {}
    for mode, file in (("light", "tokens.json"), ("dark", "tokens.dark.json")):
        roles = {}
        for path, node in tokens_or_values(
            load(f"gitlab/src/tokens/build/json/{file}")
        ):
            value = node.get("value", node.get("$value"))
            area = node.get("filePath", "").split("tokens/")[-1]
            if isinstance(value, str) and area.startswith(
                ("semantic/", "contextual/")
            ):
                try:
                    colour(value)
                except SystemExit, ValueError:
                    continue
                roles[f"{area}|{'.'.join(path)}"] = value
        modes[mode] = roles
    ramps = collections.defaultdict(dict)
    for file in ("blue", "green", "orange", "purple", "red", "neutral", "data"):
        for path, node in tokens(
            load(f"gitlab/src/tokens/constant/color.{file}.tokens.json")
        ):
            value = node["$value"]
            ramps[path[-2]][path[-1]] = value["hex"]
    return ramps, modes


def tokens_or_values(node, path=()):
    if isinstance(node, dict):
        if "value" in node or "$value" in node:
            yield path, node
            return
        for key, value in node.items():
            yield from tokens_or_values(value, path + (key,))


def cloudscape():
    data = load("cloudscape/index-visual-refresh.json")["tokens"]
    ramps = collections.defaultdict(dict)
    modes = {"light": {}, "dark": {}}
    for name, node in data.items():
        if not name.startswith("color"):
            continue
        match = re.fullmatch(r"color-charts-([a-z]+(?:-\d)?)-(\d{3,4})", name)
        if match:
            ramps["chart-" + match[1]][match[2]] = (
                node["$value"]["light"]
                if isinstance(node["$value"], dict)
                else node["$value"]
            )
        for mode in modes:
            value = node["$value"]
            value = value[mode] if isinstance(value, dict) else value
            modes[mode][name] = value
    return ramps, modes


def shadcn():
    source = (SHADCN / "themes.ts").read_text()
    first = source.split('name: "stone"')[0]
    modes = {}
    for mode in ("light", "dark"):
        body = re.search(rf"{mode}: \{{(.*?)\}}", first, re.S)[1]
        modes[mode] = {
            n: v for n, v in re.findall(r'"?([\w-]+)"?: "(oklch[^"]+)"', body)
        }
    return {}, modes


def armorer():
    ramps = collections.defaultdict(dict)
    for file in ("primitive.tokens.json", "generated/neutral.tokens.json"):
        for path, node in tokens(json.loads((ARMORER / file).read_text())):
            light, chroma, hue = node["$value"]["components"]
            ramps["-".join(path[1:-1])][path[-1]] = (
                f"oklch({light} {chroma} {hue})"
            )
    views = json.loads((ARMORER / "generated/armorer.views.json").read_text())[
        "views"
    ]
    modes = {}
    for view in views:
        choice = view["input"]
        if choice["medium"] != "wide":
            continue
        name = "brand" if choice["context"] == "brand" else choice["theme"]
        if choice["context"] in ("evidence", "brand") and name not in modes:
            modes[name] = {k: v for k, v in flat(view["tokens"])}
    return ramps, modes


def flat(node):
    for name, value in node.items():
        light, chroma, hue = value["components"]
        yield name, f"oklch({light} {chroma} {hue})"


KINDS = (
    (
        "component",
        r"component/(?!label|diffblob|codemirror|contribution)|contextual/|^button-|^content-switcher|^chat-|^ai-",
    ),
    ("diff", r"diff(?!erent)|syntax-(inserted|deleted)|code\.(added|removed)"),
    (
        "code",
        r"component/codemirror|syntax|prettylights|codemirror|(?<![a-z])ansi|\.code\b",
    ),
    ("data", r"chart(?!reuse)|data-vis|\bcolor\.data\b|contribution"),
    (
        "hue",
        r"^hue\.|^tag-hue\.|display\.json5|component/label|accent\.(lime|red|orange|yellow|green|teal|blue|purple|magenta|gray)|^(blue|brown|celery|chartreuse|cinnamon|cyan|fuchsia|gray|green|indigo|magenta|orange|pink|purple|red|seafoam|silver|turquoise|yellow)-(background|subtle|visual)|^avatar|color-avatar",
    ),
    (
        "state",
        r"error|danger|critical|negative|destructive|warning|caution|notice|attention|success|positive|info|severe|discovery|emergency|support-|status|feedback|severity|colorstatus",
    ),
)


def kind(name):
    lowered = name.lower()
    for label, pattern in KINDS:
        if re.search(pattern, lowered):
            return label
    return "interface"


def hues(values):
    angles = sorted({v[2] for v in values if v[1] >= CHROMATIC_AT_LEAST})
    if not angles:
        return 0
    groups = 1 + sum(b - a > HUE_GAP for a, b in zip(angles, angles[1:]))
    if groups > 1 and angles[0] + 360 - angles[-1] <= HUE_GAP:
        groups -= 1
    return groups


def rounded(value):
    return tuple(round(c, 3) for c in value)


def greys(system, ramps):
    named = NEUTRALS[system].split()
    return [
        n
        for n, s in ramps.items()
        if n in named
        or all(
            colour(v)[1] < CHROMATIC_AT_LEAST for v in s.values() if colour(v)
        )
    ]


def use_of(ramps, modes, neutrals):
    taken = {
        rounded(v)
        for roles in modes.values()
        for v in map(colour, roles.values())
        if v
    }
    parts = []
    for label, wanted in (("neutral", True), ("chromatic", False)):
        steps = [
            rounded(v)
            for n, s in ramps.items()
            if (n in neutrals) == wanted
            for v in map(colour, s.values())
            if v
        ]
        if steps:
            parts.append(
                f"{label} {sum(v in taken for v in steps)} of {len(steps)}"
            )
    return "steps whose value some role takes, in any mode read: " + ", ".join(
        parts
    )


ERROR = re.compile(r"error|danger|critical|negative|destructive")
TINTED_AT_LEAST = 0.01
PROPERTIES = (
    (
        "text or icon",
        r"text|fgcolor|foreground|icon|content|^on-|\|fg|link|visual",
    ),
    ("border", r"border|stroke|outline|ring"),
    ("ground", r"background|bgcolor|surface|fill|container|layer|bg"),
)


def property_of(name):
    for label, pattern in PROPERTIES:
        if re.search(pattern, name):
            return label
    return "other"


def error_steps(ramps, roles):
    steps = {}
    for ramp, values in ramps.items():
        for step, value in values.items():
            if colour(value):
                steps.setdefault(rounded(colour(value)), f"{ramp}.{step}")
    chosen = collections.defaultdict(set)
    for name, value in roles.items():
        lowered = name.lower().split("|")[-1]
        found = colour(value)
        if (
            ERROR.search(lowered)
            and kind(name) in ("interface", "state")
            and found
            and found[1] >= TINTED_AT_LEAST
        ):
            chosen[property_of(lowered)].add(rounded(found))
    values = set().union(*chosen.values())
    parts = [
        f"{label} "
        + " ".join(
            sorted(steps.get(v, "lch" + "/".join(map(str, v))) for v in found)
        )
        for label, found in sorted(chosen.items())
    ]
    return f"  error: {len(values)} values; " + "; ".join(parts)


SYSTEMS = {
    "Material 3": material,
    "Carbon": carbon,
    "Fluent 2": fluent,
    "Primer": primer,
    "Atlassian": atlassian,
    "Polaris": polaris,
    "Spectrum 2": spectrum,
    "Radix Colors": radix,
    "Tailwind": tailwind,
    "GOV.UK": govuk,
    "USWDS": uswds,
    "GitLab": gitlab,
    "Cloudscape": cloudscape,
    "shadcn/ui": shadcn,
    "Armorer": armorer,
}


def main():
    for number, (system, read) in enumerate(SYSTEMS.items()):
        ramps, modes = read()
        print(("\n" if number else "") + f"## {system}")
        if ramps:
            sizes = collections.Counter(len(s) for s in ramps.values())
            neutral = greys(system, ramps)
            print(
                f"ramps {len(ramps)}, of which neutral {len(neutral)}: {', '.join(neutral)}"
            )
            print(
                f"colours {sum(map(len, ramps.values()))}, steps to ramps {dict(sorted(sizes.items()))}"
            )
            print("  " + ", ".join(f"{n} {len(s)}" for n, s in ramps.items()))
        if ramps and modes:
            print(use_of(ramps, modes, greys(system, ramps)))
        for mode, roles in modes.items():
            read_colours = {n: colour(v) for n, v in roles.items()}
            groups = collections.defaultdict(dict)
            for name, value in read_colours.items():
                groups[kind(name)][name] = value
            print(f"{mode}: roles {len(roles)}")
            for label in (
                "interface",
                "state",
                "hue",
                "data",
                "code",
                "diff",
                "component",
            ):
                group = groups.get(label, {})
                solid = [v for v in group.values() if v]
                distinct = {tuple(round(c, 3) for c in v) for v in solid}
                chromatic = [v for v in distinct if v[1] >= CHROMATIC_AT_LEAST]
                print(
                    f"  {label:9} {len(group):4} roles, {len(distinct):3} opaque values, {len(chromatic):3} chromatic, {hues(solid):2} hues"
                )
            core = [
                v
                for label in ("interface", "state")
                for v in groups.get(label, {}).values()
                if v
            ]
            distinct = {tuple(round(c, 3) for c in v) for v in core}
            chromatic = [v for v in distinct if v[1] >= CHROMATIC_AT_LEAST]
            print(
                f"  interface+state: {len(distinct)} opaque values, {len(chromatic)} chromatic, {hues(core)} hues"
            )
            wider = core + [
                v for v in groups.get("component", {}).values() if v
            ]
            distinct = {rounded(v) for v in wider}
            chromatic = [v for v in distinct if v[1] >= CHROMATIC_AT_LEAST]
            print(
                f"  with components: {len(distinct)} opaque values, {len(chromatic)} chromatic, {hues(wider)} hues"
            )
            print(error_steps(ramps, roles))


if __name__ == "__main__":
    main()
