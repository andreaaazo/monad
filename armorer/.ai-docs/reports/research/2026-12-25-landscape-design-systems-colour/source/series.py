# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import pathlib
import re
import sys

sys.path.insert(0, str(pathlib.Path(__file__).parent))
import count

PACKAGES = count.PACKAGES
STATES = (
    ("error", r"error|danger|critical|negative|destructive"),
    ("warning", r"warning|caution|notice|attention"),
    ("success", r"success|positive"),
    ("information", r"info"),
)
NEARNESS = (15, 20)


def read(path):
    return (PACKAGES / path).read_text(errors="replace")


def carbon(mode):
    steps, _ = count.carbon()
    theme = {"light": "$white-theme-colors", "dark": "$dark-theme-colors"}[mode]
    block = (
        read("carbon-charts/scss/_color-palette.scss")
        .split(theme + ":")[1]
        .split("'14':", 1)[1]
    )
    order = re.findall(
        r"'\d+': (?:getColorValue\((\w+), (\d+)\)|(#[0-9a-f]{6}))", block
    )[:14]
    return [value or steps[hue][step] for hue, step, value in order]


def fluent(mode):
    block = (
        read("fluent-charts/lib/utilities/colors.js")
        .split("QualitativePalette = {")[1]
        .split("SemanticPalette")[0]
    )
    pairs = [
        re.findall(r"#[0-9a-f]{6}", group)
        for group in re.findall(r"'\d+': \[(.*?)\]", block, re.S)
    ]
    return [pair[-1] if mode == "dark" else pair[0] for pair in pairs]


def polaris(mode):
    files = [
        p.read_text()
        for p in (PACKAGES / "polaris-core/build/esm").rglob("*.js")
    ]
    named = dict(
        pair
        for body in files
        for pair in re.findall(r"const (\w+_SOLID) = '([^']+)'", body)
    )
    named |= {
        f"variables.{name}": value
        for name, value in re.findall(
            r'"(color\w+)": "([^"]+)"',
            read("polaris-core/build/esm/styles/shared/_variables.scss.js"),
        )
    }
    theme = {"light": "const LIGHT_THEME =", "dark": "const DARK_THEME ="}[mode]
    block = read("polaris-core/build/esm/constants.js").split(theme)[1]
    return [
        named[name]
        for name in re.search(r"all: \[(.*?)\]", block)[1].split(", ")
    ]


def spectrum(mode):
    source = json.loads(read("spectrum-charts/dist/index.js.map"))
    files = dict(zip(source["sources"], source["sourcesContent"]))
    text = next(
        body for name, body in files.items() if "spectrum2Colors" in name
    )
    palette = dict(
        re.findall(
            r"'([a-z]+-\d+)': '(#[0-9A-F]{6}|white|black)'",
            text.split(f"const {mode}Palette = {{")[1].split("\n}")[0],
        )
    )
    names = dict(re.findall(r"'(categorical-\d+)': '([^']+)'", text))
    return [palette[names[f"categorical-{n}00"]] for n in range(1, 21)]


def atlassian(mode):
    _, modes = count.atlassian()
    return [modes[mode][f"color.chart.categorical.{n}"] for n in range(1, 9)]


def cloudscape(mode):
    found = json.loads(read("cloudscape/index-visual-refresh.json"))["tokens"]
    return [
        found[f"color-charts-palette-categorical-{n}"]["$value"][mode]
        for n in range(1, 51)
    ]


def gitlab(mode):
    ramps, _ = count.gitlab()
    return [
        ramps[f"data-{hue}"]["500"]
        for hue in ("blue", "orange", "aqua", "green", "magenta")
    ]


LISTS = {
    "Carbon": (carbon, count.carbon),
    "Fluent 2": (fluent, count.fluent),
    "Atlassian": (atlassian, count.atlassian),
    "Polaris": (polaris, count.polaris),
    "Spectrum 2": (spectrum, count.spectrum),
    "GitLab": (gitlab, count.gitlab),
    "Cloudscape": (cloudscape, count.cloudscape),
}


def away(one, other):
    return abs((one - other + 180) % 360 - 180)


def state_hues(roles, pattern):
    found = [
        count.colour(v)
        for n, v in roles.items()
        if count.kind(n) == "state"
        and re.search(pattern, n.lower())
        and "inverse" not in n.lower()
    ]
    return sorted(
        {round(v[2]) for v in found if v and v[1] >= count.CHROMATIC_AT_LEAST}
    )


def main():
    for name, (series, roles) in LISTS.items():
        _, modes = roles()
        for mode in ("light", "dark"):
            values = [count.colour(v) for v in series(mode)]
            print(
                f"{name}, {mode}: {len(values)} colours; the first eight at hue {[round(v[2]) for v in values[:8]]}"
            )
            own = modes.get(mode) or modes["light"]
            for state, pattern in STATES:
                hues = state_hues(own, pattern)
                parts = []
                for limit in NEARNESS:
                    near = [
                        i + 1
                        for i, v in enumerate(values)
                        if v[1] >= count.CHROMATIC_AT_LEAST
                        and any(away(v[2], h) <= limit for h in hues)
                    ]
                    parts.append(
                        f"within {limit} degrees {len(near)}"
                        + (f", first at place {near[0]}" if near else "")
                    )
                print(f"  {state} {hues}: " + "; ".join(parts))


if __name__ == "__main__":
    main()
