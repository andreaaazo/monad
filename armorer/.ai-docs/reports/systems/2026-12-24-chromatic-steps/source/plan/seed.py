# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants a fault in the tokens of a scratch copy: run from its armorer/, with unused or orphan."""

import pathlib, sys


def swap(name, old, new):
    path = pathlib.Path("tokens") / name
    text = path.read_text()
    if text.count(old) != 1:
        sys.exit(f"{name}: {old!r} is there {text.count(old)} times")
    path.write_text(text.replace(old, new))


if sys.argv[1] == "unused":
    red = '"60": {\n          "$description": "Red that nobody uses.",\n          "$value": {"colorSpace": "oklch", "components": [0.6, 0.12, 27]}\n        },\n        '
    path = pathlib.Path("tokens/primitive.tokens.json")
    text = path.read_text()
    at = text.index('"84": {', text.index('"27": {'))
    path.write_text(text[:at] + red + text[at:])
    swap(
        "tokens_test.go",
        '\t\t"primitive.chromatic.27.84":',
        '\t\t"primitive.chromatic.27.60":  {Lightness: 0.6, Chroma: 0.12, Hue: 27},\n\t\t"primitive.chromatic.27.84":',
    )
    swap(
        "views_test.go",
        '\t\t{"primitive.chromatic.27.84",',
        '\t\t{"primitive.chromatic.27.60", "#BD6158"},\n\t\t{"primitive.chromatic.27.84",',
    )
elif sys.argv[1] == "orphan":
    swap(
        "theme/light.tokens.json",
        "{primitive.chromatic.27.42}",
        "{primitive.chromatic.27.47}",
    )
else:
    sys.exit("unused or orphan")
