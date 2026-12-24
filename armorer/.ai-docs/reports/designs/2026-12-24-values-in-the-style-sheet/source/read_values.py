# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Read every value of a style sheet in the pinned browser, and compare it with the tokens.

read_values.py BROWSER SHEET TOKENS, where TOKENS is the folder that made SHEET.
"""

import json
import os
import re
import subprocess
import sys
import tempfile
from itertools import product
from pathlib import Path

LEFT_OUT = (
    "--color",
    "--window",
    "--layout",
    "--mark-tie",
    "--type",
    "--motion",
    "--primitive",
)
CONTEXTS = ("", "evidence", "product", "brand")
PAGE = """<!doctype html><meta charset=utf-8><style>%s</style><section></section><script>
const [cases, names] = %s;
const root = document.documentElement;
const section = document.querySelector("section");
const choose = (element, choice) => {
  for (const [name, value] of Object.entries(choice)) {
    element.setAttribute(`data-${name}`, value);
    if (value === "") element.removeAttribute(`data-${name}`);
  }
};
const read = () => cases.map(([outer, inner]) => {
  choose(root, outer);
  choose(section, inner);
  const style = getComputedStyle(section);
  return Object.fromEntries(names.map((name) => [name, style.getPropertyValue(name)]));
});
const screen = read();
matchMedia("print").addEventListener("change", ({ matches }) => {
  if (matches) console.log(JSON.stringify({ screen, print: read() }));
});
</script>"""


def flat(node, path=()):
    found = {}
    for name, child in node.items():
        if name.startswith("$") and name != "$root":
            continue
        here = (*path, name)
        if "$value" not in child:
            found |= flat(child, here)
            continue
        value = child["$value"]
        if isinstance(value, dict) and "unit" in value:
            value = f"{value['value']:g}{value['unit']}"
        if isinstance(value, str):
            found["--" + "-".join(part for part in here if part != "$root")] = (
                value
            )
    return found


def resolve(folder, context, medium):
    document = json.loads((folder / "armorer.resolver.json").read_text())
    modifiers = document["modifiers"]
    sources = [
        source
        for part in document["sets"].values()
        for source in part["sources"]
    ]
    sources += modifiers["context"]["contexts"][context]
    sources += modifiers["medium"]["contexts"][medium]
    found = {}
    for source in sources:
        found |= flat(json.loads((folder / source["$ref"]).read_text()))
    return {
        name: value
        for name, value in found.items()
        if not name.startswith(LEFT_OUT)
    }


def browse(browser, page, width):
    with tempfile.TemporaryDirectory() as made:
        folder = Path(made)
        (folder / "page.html").write_text(page)
        said = subprocess.run(
            [
                browser,
                "--no-sandbox",
                "--host-resolver-rules=MAP * ~NOTFOUND",
                f"--user-data-dir={folder}/profile",
                f"--window-size={width},900",
                "--enable-logging=stderr",
                f"--print-to-pdf={folder}/page.pdf",
                (folder / "page.html").as_uri(),
            ],
            capture_output=True,
            check=True,
            env={
                **os.environ,
                "DBUS_SESSION_BUS_ADDRESS": f"unix:path={folder}/bus",
                "XDG_RUNTIME_DIR": made,
            },
            text=True,
        ).stderr
    return json.loads(
        re.search(r':CONSOLE:\d+\] "(\{.*\})", source: ', said)[1]
    )


def main():
    browser, sheet, tokens = sys.argv[1], Path(sys.argv[2]), Path(sys.argv[3])
    names = sorted(resolve(tokens, "evidence", "wide"))
    cases = [
        ({"context": outer}, {"context": inner, "theme": theme})
        for outer, inner, theme in product(CONTEXTS, CONTEXTS, ("", "dark"))
    ]
    page = PAGE % (sheet.read_text(), json.dumps([cases, names]))
    read = wrong = 0
    for width in (600, 1199, 1200, 1440):
        seen = browse(browser, page, width)
        window = "narrow" if width < 1200 else "wide"
        for shown, medium in (("screen", window), ("print", "sheet")):
            for values, (outer, inner) in zip(seen[shown], cases, strict=True):
                context = inner["context"] or outer["context"] or "evidence"
                want = resolve(tokens, context, medium)
                for name in names:
                    read += 1
                    if values[name] != want[name]:
                        wrong += 1
                        print(
                            width,
                            shown,
                            outer,
                            inner,
                            name,
                            values[name],
                            "for",
                            want[name],
                        )
    print(f"{read} values read, {wrong} wrong")


main()
