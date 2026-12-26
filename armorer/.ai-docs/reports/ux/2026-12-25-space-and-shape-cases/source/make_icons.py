# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import re
import sys

USAGE = "usage: make_icons.py signs | make_icons.py set <folder of the SVG files> <file to write>"
HERE = pathlib.Path(__file__).resolve().parent
SYSTEMS = HERE.parent.parent.parent / "systems"
NAMES = json.loads(
    (SYSTEMS / "2026-12-24-icon-foundations-2/source/icons.json").read_text()
)["icons"]
SIGNS = SYSTEMS / "2026-12-24-icon-foundations/source/signs"


def drawing(path):
    text = re.sub(r"<!--.*?-->", "", path.read_text(), flags=re.DOTALL).strip()
    path_data = (
        re.search(r"<svg[^>]*>(.*)</svg>", text, flags=re.DOTALL)
        .group(1)
        .strip()
    )
    return f'<svg viewBox="0 0 16 16" fill="none" aria-hidden="true" focusable="false">{path_data}</svg>'


def script(drawings):
    return f"window.ARMORER_ICONS = {{ ...window.ARMORER_ICONS, ...{json.dumps(drawings, indent=2)} }};\n"


def main(arguments):
    if arguments == ["signs"]:
        drawings = {
            name: drawing(SIGNS / f"{name}.svg")
            for name, icon in NAMES.items()
            if icon["source"] == "armorer"
        }
        head = "// SPDX-FileCopyrightText: 2026 Andrea Zorzi\n// SPDX-License-Identifier: AGPL-3.0-or-later\n"
        (HERE / "fixed/signs.js").write_text(head + script(drawings))
    elif len(arguments) == 3 and arguments[0] == "set":
        folder = pathlib.Path(arguments[1])
        drawings = {
            name: drawing(folder / f"{icon['file']}.svg")
            for name, icon in NAMES.items()
            if icon["source"] == "atlassian"
        }
        head = "// @atlaskit/icon 38.5.1, Apache-2.0, https://registry.npmjs.org/@atlaskit/icon/-/icon-38.5.1.tgz\n"
        pathlib.Path(arguments[2]).write_text(
            head
            + script(drawings)
            + 'document.documentElement.dataset.icons = "";\n'
        )
    else:
        sys.exit(USAGE)


main(sys.argv[1:])
