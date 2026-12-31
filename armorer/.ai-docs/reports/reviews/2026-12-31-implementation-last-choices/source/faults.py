# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants each fault alone in a copy of armorer, runs the tests that read it, and puts the file back.

python3 -I faults.py <copy> <first> <last>, with the pinned Go in PATH. A fault that also changes a
generated file writes it again first, so that only a test of the words can see it.
"""

import re
import subprocess
import sys
from pathlib import Path

copy, first, last = Path(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3])
faults: list[tuple[str, str, str, int]] = []


def add(name: str, old: str, *new: str, at: int = 0) -> None:
    faults.extend((name, old, one, at) for one in new)


PROMISE = [
    ("`primitive.*`, and of the members in their `$extensions`", "`primitive.*`"),
    ("a `container-type`, and `.type-proof`", "a `container-type`"),
    ("a `container-type`, and `.type-proof`", "`.type-proof`"),
    ("a `container-type`, and `.type-proof`", "a `container-type`, and `.type-proofs`"),
    ("a `container-type`, and `.type-proof`", "a `container-type`, and `.type-body`"),
    (" `tokens/extensions.schema.json`,", ""),
    ("`tokens/extensions.schema.json`", "`tokens/contrast.schema.json`"),
    ("`tokens/extensions.schema.json`", "`tokens/extension.schema.json`"),
    ("So do `ink`,", "So do `media`,"),
    ("So do `ink`, `figures`", "So do `figures`"),
    ("`ligatures`, `trim` and `wrap`", "`ligatures` and `trim`"),
    ("What a token has in `$extensions`", "What a token has"),
    ("only with a major version too", "with a minor version too"),
    ("comes with a minor version", "comes with a patch"),
]
for old, new in PROMISE:
    add("README.md", old, new)
add("tokens/extensions.schema.json", '"wrap": {', '"wraps": {')
add("tokens/armorer.views.schema.json", '"trim": {', '"media": {')
add("tokens/generated/armorer.css", "\n  .type-proof {", "\n  .type-prove {")

add("docs/colour.md", "38.3 in light and 42.9", "38.3 in light and 38.3", "42.9 in light and 38.3")
add("docs/colour.md", "down to 0 where", "down to 24 where")
add("docs/colour.md", "24 in light and 0", "0 in light and 0")
add("docs/colour.md", "on one side alone,** where", "on each side,** where")
add("docs/colour.md", " on both its\nsides,**", ",**", " on one\nside,**")

REGISTER = [
    ("line of 100 ms", "line of 20 ms", "line"),
    ('"100 ms line"', '"20 ms line"', '"far server"', '"100 ms"'),
    ('"no idle"', '"after another name"', '"idle"'),
    ('"{word} {unit} to passphrase"', '"{word} {unit} to boot"'),
    ('"{word} {unit} of programs"', '"{word} {unit} for apps"'),
    ('"{word} taken by programs"', '"{word} space for apps"', '"{word} used by programs"'),
    ('"{word} space used by the programs"', '"{word} space for the programs"'),
    ("simulated NVMe and hard disk", "simulated NVMe and a hard disk"),
]
for old, *new in REGISTER:
    add("results/monados.json", old, *new)
for at in range(2):
    add("results/monados.json", "on a simulated line of 20 ms", "on a simulated line of 100 ms", "on a line of 20 ms", at=at)
    add("results/monados.json", '"20 ms line"', '"20 ms"', at=at)
    add("results/monados.json", '"long": "on a simulated line",', '"long": "on a line",', at=at)
    add("results/monados.json", '"simulated line"', '"line"', at=at)
for name in ("Name looked up after 20 s of silence, median", "Upload on the lossy line"):
    add("results/monados.json", f'"{name}": [', f'"{name}s": [')

for page, old, *new in [
    ("cover", "<p>3 runs, 100 ms line, VM", "<p>3 runs, far server, VM", "<p>3 runs, 20 ms line, VM"),
    ("cover", "NixOS, 100 ms line, VM", "NixOS, far server, VM"),
    ("slide", "NixOS, 100 ms line, VM", "NixOS, far server, VM"),
    ("slide", "simulated line of 100 ms", "simulated line"),
    ("sheet", "simulated line of 100 ms", "simulated line"),
    ("sheet", "on a simulated line of 20 ms, ", ""),
    ("sheet", "--finding: 392px", "--finding: 394px", "--finding: 402px", "--finding: 390px"),
    ("sheet", "--finding: 412px", "--finding: 410px", "--finding: 402px"),
    ("sheet", "0.976px", "0.96px", "0.99px", "1.01px"),
    ("sheet", "9.37px", "9.09px", "9.5px"),
]:
    add(f"docs/{page}.html", old, *new)
add("docs/results.md", "simulated line of 100 ms", "simulated line")
add("docs/results.md", '"100 ms line"', '"far server"')

TESTS = {
    "results": ["./results", "-run", "Published|Register|Texts|Titles|EachTable"],
    "docs": ["./docs"],
    "README.md": ["./docs", "./cmd/generate"],
    "tokens": ["./docs", "./tokens"],
}
CAP = ["systemd-run", "--user", "--scope", "-q", "-p", "MemoryMax=4G", "-p", "MemorySwapMax=0", "timeout", "120", "nice"]


def run(*command: str) -> str:
    done = subprocess.run([*CAP, *command], cwd=copy, capture_output=True, text=True, check=False)
    return done.stdout + done.stderr


for index, (name, old, new, at) in enumerate(faults):
    if not first <= index <= last:
        continue
    file = copy / name
    kept = file.read_text()
    texts = copy / "results/generated/texts.md"
    written = texts.read_text()
    parts = kept.split(old)
    if len(parts) < 2 + at:
        print(f"{index} | NOT PLANTED | {name} | {old!r}", flush=True)
        continue
    file.write_text(old.join(parts[: at + 1]) + new + old.join(parts[at + 1 :]))
    try:
        if name == "results/monados.json":
            words = run("go", "run", "./cmd/generate", "results", "generated/texts.md")
            texts.write_text(words if words.startswith("<!--") else written)
        said = run("go", "test", "-timeout", "100s", *TESTS[name.split("/")[0]])
        red = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)))
        if not red and "FAIL" in said:
            red = [said.strip()[:160]]
        print(f"{index} | {name} | {old!r} #{at} | {new!r} | {', '.join(red) or 'NONE'}", flush=True)
    finally:
        file.write_text(kept)
        texts.write_text(written)
