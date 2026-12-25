# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every literal colour of the signed sources, held to the colours of the roles.

A file that is a copy of the tokens, or an output, is named and left out: it would only
compare the tokens with themselves. What a page lacks is not seen here: a person reads it.
"""

import json, pathlib, re, sys

root = pathlib.Path(sys.argv[1])


def components(name):
    found = {}

    def walk(node, path):
        if not isinstance(node, dict):
            return
        value = node.get("$value")
        if isinstance(value, dict) and value.get("colorSpace") == "oklch":
            found[".".join(path)] = tuple(map(float, value["components"]))
        for key, inner in node.items():
            if not key.startswith("$"):
                walk(inner, path + [key])

    walk(json.loads((root / "tokens" / name).read_text()), [])
    return found


primitives = components("primitive.tokens.json") | components(
    "generated/neutral.tokens.json"
)
hexes = {
    t["hex"].lower()
    for v in json.loads(
        (root / "tokens/generated/armorer.views.json").read_text()
    )["views"]
    for t in v["tokens"].values()
}
taken = set(
    re.findall(
        r"\{(primitive[^}]+)\}",
        "".join(
            p.read_text() for p in (root / "tokens").rglob("*.tokens.json")
        ),
    )
)
known = {primitives[name] for name in taken}
SIGNED = (
    "2026-12-21-colour-foundations",
    "2026-12-24-data-foundations-3",
    "2026-12-24-composition-of-media-3",
    "2026-12-24-icon-foundations-2",
    "2026-12-24-motion-foundations",
    "2026-12-24-motion-foundations-2",
    "2026-12-24-space-and-shape-foundations-3",
    "2026-12-24-type-foundations",
)
COPIES = {"data.js", "armorer.css", "colour.css"}
OKLCH = re.compile(r"oklch\(\s*([\d.]+)\s+([\d.]+)\s+([\d.]+)[^)]*\)")
HEX = re.compile(
    r"(?<![&\w])#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b"
)
OTHER = re.compile(
    r'\b(?:rgba?|hsla?|color-mix|lab|lch|oklab)\(\s*[\d][^)]*\)|(?<=[:\s])(?:red|green|orange|yellow|gold|crimson|tomato|teal|blue|purple|pink|brown|navy|maroon|olive)(?=\s*[;"}])'
)
roles = strangers = 0
for report in SIGNED:
    base = root / ".ai-docs/reports/systems" / report
    left = []
    inside = 0
    out = []
    files = 0
    for path in sorted((base / "source").rglob("*")):
        if (
            path.suffix
            not in {".html", ".css", ".mjs", ".js", ".svg", ".py", ".json"}
            or "tokens" in path.parts
        ):
            continue
        if path.name in COPIES or "out" in path.parts:
            left.append(path.name)
            continue
        files += 1
        for number, line in enumerate(
            path.read_text(errors="replace").splitlines(), 1
        ):
            marks = [
                (m.group(0), tuple(map(float, m.groups())) in known)
                for m in OKLCH.finditer(line)
            ]
            marks += [
                (m.group(0), m.group(0).lower() in hexes)
                for m in HEX.finditer(line)
            ]
            marks += [(m.group(0), False) for m in OTHER.finditer(line)]
            inside += sum(ok for _, ok in marks)
            out += [
                f"{path.relative_to(base)}:{number} {mark}"
                for mark, ok in marks
                if not ok
            ]
    roles += inside
    strangers += len(out)
    print(
        f"{report}: {files} files read, {inside} literals of a role, {len(out)} of none; left out: {', '.join(sorted(set(left))) or 'none'}"
    )
    for line in out:
        print("   ", line)
print(f"{roles} literals of a role, {strangers} of none")
