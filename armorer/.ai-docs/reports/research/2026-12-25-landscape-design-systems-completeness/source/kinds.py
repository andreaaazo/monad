# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import pathlib
import re
import sys

PLACES = {
    "Material 3": ("mweb/tokens",),
    "Carbon": (
        "carbon-type/scss",
        "carbon-type/src",
        "carbon-layout/scss",
        "carbon-layout/src",
        "carbon-motion/scss",
        "carbon-motion/src",
        "carbon-themes/scss",
    ),
    "Fluent 2": ("fluent-tokens/lib",),
    "Primer": ("primer/dist/css",),
    "Atlassian": ("atl-tokens/dist/esm/artifacts",),
    "Polaris": ("polaris-tokens/dist/css",),
    "Spectrum 2": ("spectrum/src",),
    "Tailwind": ("tailwind/theme.css",),
    "GOV.UK": ("govuk/dist/govuk/settings",),
    "USWDS": ("uswds/packages/uswds-core/src/styles",),
    "GitLab": (
        "gitlab/src/tokens/constant",
        "gitlab/src/tokens/semantic",
        "gitlab/src/tokens/build/css",
        "gitlab/src/scss",
        "gitlab/tailwind.defaults.js",
    ),
    "Cloudscape": ("cloudscape/index-visual-refresh.json",),
}
KINDS = {
    "type": r"md-sys-typescale|(?:--ds-font-body|font-size-body-m|fontSizeBase\d+|--text-body-size-\w+|--p-font-size-\d+|font-size-\d+|--text-sm|\$govuk-typography-scale|\$theme-h5-font-size|\$body-01|body01)",
    "space": r"spacingVertical\w+|--space-\w+|--base-size-\d+|--ds-space-\d+|--p-space-\d+|spacing-\d+|--spacing|\$govuk-spacing-points|\$spacing-\d+|spacing_scale|--gl-spacing-scale-\d+|space-container-\w+|\$system-spacing",
    "corner": r"corner-(?:full|radius)[\w-]*|borderRadius\w+|--borderRadius-\w+|--ds-radius-\w+|--p-border-radius-\w+|--radius-\w+|\$theme-border-radius[\w-]*|border-radius-\w+",
    "shadow": r"md-sys-elevation|\bshadow\d+\b|--shadow-\w+|--ds-shadow-\w+|--p-shadow-\w+|drop-shadow-\w+|\$box-shadow-\w+|--gl-shadow-\w+|shadow-(?:card|container)\w*",
    "duration": r"duration-(?:short|long|fast|slow|moderate)[\w-]*|duration(?:Slow|Fast)\w*|--base-duration-\d+|--p-motion-duration-\d+|motion-duration-\w+|--default-transition-duration|\$gl-transition-duration-\w+|\$project-easing: [\d.]+s",
    "curve": r"easing-(?:standard|emphasized|linear)[\w-]*|curve(?:Linear|Easy)\w*|--base-easing-\w+|--p-motion-ease[\w-]*|--ease-\w+|motion-easing-\w+|motion\((?:standard|entrance)|(?:standard|entrance|exit): \{|motion\.easing\.\w+|\$project-easing|transitionTimingFunction",
    "layer": r"zIndex\w+|--zIndex-\w+|--p-z-index-\d+|\$z-index-\w+|zindex[\w.-]*",
    "breakpoint": r"--breakpoint-\w+|--p-breakpoints-\w+|\$govuk-breakpoints|\$grid-breakpoints|\$system-breakpoints|\$theme-utility-breakpoints|breakpoints? = \{|\$breakpoint-(?:sm|md)",
}


def text(root, places):
    parts = []
    for place in places:
        path = root / place
        files = (
            [path]
            if path.is_file()
            else sorted(
                p for p in path.rglob("*") if p.is_file() and p.suffix != ".map"
            )
        )
        parts += [p.read_text(errors="replace") + "\n" + p.stem for p in files]
    return "\n".join(parts)


def deprecated(root):
    tokens = {}
    for path in sorted((root / "spectrum/src").glob("*.json")):
        found = json.loads(path.read_text())
        tokens |= {
            (path.stem, n): t for n, t in found.items() if isinstance(t, dict)
        }
    return len(tokens), sum(bool(t.get("deprecated")) for t in tokens.values())


def main():
    root = pathlib.Path(sys.argv[1])
    totals = dict.fromkeys(KINDS, 0)
    for system, places in PLACES.items():
        body = text(root, places)
        print(f"## {system}")
        for kind, pattern in KINDS.items():
            found = re.search(pattern, body)
            totals[kind] += bool(found)
            print(f"{kind}: {found[0] if found else 'not found'}")
        print()
    print(
        f"Of {len(PLACES)}: "
        + ", ".join(f"{kind} {total}" for kind, total in totals.items())
    )
    total, old = deprecated(root)
    print(f"Spectrum 2: {total} tokens, {old} marked deprecated")


if __name__ == "__main__":
    main()
