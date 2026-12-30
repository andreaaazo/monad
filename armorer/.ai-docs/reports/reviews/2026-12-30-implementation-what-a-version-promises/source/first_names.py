# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib
import subprocess
import sys

NAMES = {
    "color.action.first": "color.action.primary.$root",
    "color.text.quiet": "color.text.secondary",
    "data.old": "data.run.gap",
    "edge.space": "edge.gap",
    "layout.side": "layout.margin",
    "mark.old": "mark.choice",
    "motion.old": "motion.fade",
    "page.side": "page.margin",
    "space.old": "space.next",
    "target.old": "target.least",
    "type.loud": "type.strong",
    "window.broad": "window.wide",
}
FILES = ("armorer.css", "roles.md", "armorer.views.json")


def held(tokens, path):
    for name in path.split("."):
        tokens = tokens.get(name, {})
    return tokens


def add(tokens, old, new):
    target = held(tokens, new)
    if "$value" not in target:
        return
    *groups, last = old.split(".")
    group = tokens
    for name in groups:
        group = group.setdefault(name, {})
    words = f"Use {{{new.removesuffix('.$root')}}}."
    group[last] = {"$deprecated": words, "$value": f"{{{new}}}"}
    if "$type" in target:
        group[last]["$type"] = target["$type"]


def main():
    module = pathlib.Path(sys.argv[1])
    for file in module.glob("tokens/**/*.tokens.json"):
        tokens = json.loads(file.read_text())
        for old, new in NAMES.items():
            add(tokens, old, new)
        file.write_text(json.dumps(tokens, ensure_ascii=False, indent=2, sort_keys=True) + "\n")
    changelog = module / "CHANGELOG.md"
    lines = "".join(f"- `{old}`: take `{new.removesuffix('.$root')}`.\n" for old, new in NAMES.items())
    text = changelog.read_text().replace("\n### Added", f"\n### Deprecated\n\n{lines}\n### Added", 1)
    changelog.write_text(text)
    for name in FILES:
        command = ["go", "run", "-buildvcs=false", "./cmd/generate", "tokens", f"generated/{name}"]
        made = subprocess.run(command, cwd=module, stdout=subprocess.PIPE, check=True)
        (module / "tokens/generated" / name).write_bytes(made.stdout)


main()
