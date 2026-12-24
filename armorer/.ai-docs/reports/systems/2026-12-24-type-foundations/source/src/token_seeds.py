# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
TOKENS, MAIN, SCHEMAS = (Path(p).resolve() for p in sys.argv[1:4])
KEY = "io.github.andreaaazo.armorer"
SEEDS = {
    "a value changed": (
        "medium/slide",
        lambda d: d["type"]["body"]["$value"].update(lineHeight=1.6),
    ),
    "a value taken away": (
        "type",
        lambda d: d["type"]["body"]["$value"].pop("fontWeight"),
    ),
    "a size in points": (
        "type",
        lambda d: d["type"]["body"]["$value"]["fontSize"].update(unit="pt"),
    ),
    "another weight": (
        "medium/sheet",
        lambda d: d["type"]["label"]["$value"].update(
            fontWeight="{primitive.weight.regular}"
        ),
    ),
    "a role taken away from a medium": (
        "medium/cover",
        lambda d: d["type"].pop("data"),
    ),
    "the extensions taken away": (
        "medium/sheet",
        lambda d: d["type"]["data"].pop("$extensions"),
    ),
    "a member of the extensions changed": (
        "medium/slide",
        lambda d: d["type"]["title"]["$extensions"][KEY].update(
            ink="color.text.primary"
        ),
    ),
    "a member of the extensions added": (
        "medium/narrow",
        lambda d: d["type"]["name"]["$extensions"][KEY].update(wrap="balance"),
    ),
    "a description taken away": (
        "context/product",
        lambda d: d["type"]["title"].pop("$description"),
    ),
    "the description of the theme taken away": (
        "armorer.resolver",
        lambda d: d["modifiers"]["theme"].pop("description"),
    ),
}
taken = 0
for name, (file, change) in SEEDS.items():
    with tempfile.TemporaryDirectory() as folder:
        copy = Path(folder) / "tokens"
        shutil.copytree(TOKENS, copy)
        suffix = ".json" if file.endswith("resolver") else ".tokens.json"
        path = copy / f"{file}{suffix}"
        data = json.loads(path.read_text())
        change(data)
        path.write_text(json.dumps(data))
        ran = subprocess.run(
            [sys.executable, HERE / "check.py", copy, MAIN, SCHEMAS],
            capture_output=True,
            text=True,
            check=False,
        )
    said = [
        line
        for line in (ran.stdout + ran.stderr).splitlines()
        if "takes the official" not in line
    ]
    print("refused" if ran.returncode else "TAKEN", f"{name}: {said[0][:170]}")
    taken += not ran.returncode
sys.exit(taken > 0)
