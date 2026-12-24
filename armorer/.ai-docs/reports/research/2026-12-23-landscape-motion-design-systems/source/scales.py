# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Reads the general duration scale of each design system from its npm package.

python3 -I scales.py <folder with one unpacked package per folder> <output.json>
Durations of single components (a spinner, a toast) and pauses are left out.
"""

import json
import pathlib
import re
import sys

MS = r"(\d+(?:\.\d+)?)(ms|s)"
SOURCES = {
    "Ant Design": (
        "antd",
        "antd",
        "es/theme/themes/shared/genCommonMapToken.js",
        None,
    ),
    "Atlassian": (
        "@atlaskit/tokens",
        "_atlaskit_tokens",
        "dist/esm/artifacts/palettes-raw/motion-palette.js",
        r"\"motion\.duration\.Duration(\d+)()\"",
    ),
    "Carbon": (
        "@carbon/motion",
        "_carbon_motion",
        "es/index.js",
        rf"const duration\w+ = \"{MS}\"",
    ),
    "Cloudscape": (
        "@cloudscape-design/design-tokens",
        "_cloudscape-design_design-tokens",
        "index-visual-refresh.json",
        rf"\"motion-duration-(?:responsive|expressive|complex)\": \{{\s*\"\$value\": \{{\s*\"default\": \"{MS}\"",
    ),
    "EUI": (
        "@elastic/eui-theme-borealis",
        "_elastic_eui-theme-borealis",
        "lib/eui_theme_borealis_light.json",
        rf"\"euiAnimSpeed\w+\": \"{MS}\"",
    ),
    "Fluent": (
        "@fluentui/tokens",
        "_fluentui_tokens",
        "lib/global/durations.js",
        rf"duration\w+: '{MS}'",
    ),
    "GitLab": (
        "@gitlab/ui",
        "_gitlab_ui",
        "src/scss/variables.scss",
        rf"transition-duration[\w-]*:\s*{MS}",
    ),
    "Material": (
        "@material/web",
        "_material_web",
        "tokens/versions/latest/sass/_md-sys-motion.scss",
        rf"duration-[\w-]+'?:\s*(?:if\([^,]+,\s*null,\s*)?{MS}",
    ),
    "Polaris": (
        "@shopify/polaris-tokens",
        "_shopify_polaris-tokens",
        "dist/esm/src/themes/base/motion.mjs",
        rf"'motion-duration-\d+': \{{\s*value: '{MS}'",
    ),
    "Primer": (
        "@primer/primitives",
        "_primer_primitives",
        "src/tokens/base/motion/timing.json5",
        r"\{value: (\d+), unit: '(ms)'\}",
    ),
    "Salesforce": (
        "@salesforce-ux/design-system",
        "_salesforce-ux_design-system",
        "design-tokens/dist/primitive.json",
        rf"\"DURATION_(?!PAUSED|TOAST)[A-Z_]+\": \"{MS}\"",
    ),
    "Tailwind": (
        "tailwindcss",
        "tailwindcss",
        "theme.css",
        rf"--default-transition-duration: {MS}",
    ),
}

root, output = map(pathlib.Path, sys.argv[1:3])
systems = {}
for system, (package, folder, file, pattern) in SOURCES.items():
    text = (root / folder / file).read_text()
    if (
        pattern is None
    ):  # Ant Design computes its steps: base + unit, unit * 2, unit * 3
        seed = (root / folder / "es/theme/themes/seed.js").read_text()
        base, unit = (
            float(re.search(rf"motion{name}: ([\d.]+)", seed)[1])
            for name in ("Base", "Unit")
        )
        steps = [round((base + unit * n) * 1000) for n in (1, 2, 3)]
    else:
        steps = [
            round(float(n) * (1000 if u == "s" else 1))
            for n, u in re.findall(pattern, text)
        ]
    steps = sorted(set(steps))
    if not steps:
        sys.exit(f"{system}: no step in {file}")
    version = json.loads((root / folder / "package.json").read_text())[
        "version"
    ]
    systems[system] = {
        "package": f"{package}@{version}",
        "file": file,
        "ms": steps,
    }
output.write_text(json.dumps(systems, indent=1) + "\n")
