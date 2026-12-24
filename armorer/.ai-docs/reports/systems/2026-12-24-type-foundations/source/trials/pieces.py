# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import subprocess
import sys
from pathlib import Path

KEPT, SHEETS, *SHOTS = (Path(each) for each in sys.argv[1:])
if not Path("sheets").is_dir():
    raise SystemExit("no sheets/: run trials/crop.py first")
pieces = faults = 0
for sheet in sorted(SHEETS.glob("*.json")):
    for part in json.loads(sheet.read_text()):
        if part["of"] == "page":
            continue
        source = next(
            path
            for folder in (Path("sheets"), *SHOTS)
            if (path := folder / f"{part['of']}.png").exists()
        )
        size = subprocess.run(
            ["magick", "identify", "-format", "%wx%h", source],
            capture_output=True,
            text=True,
            check=True,
        ).stdout
        ran = subprocess.run(
            [
                "magick",
                "compare",
                "-metric",
                "AE",
                source,
                "(",
                KEPT / f"{sheet.stem}.png",
                "-crop",
                f"{size}+{round(part['x'])}+{round(part['y'])}",
                "+repage",
                ")",
                "null:",
            ],
            capture_output=True,
            text=True,
            check=False,
        )
        pieces += 1
        if ran.stderr.split()[0] != "0":
            faults += 1
            print(f"FAULT {sheet.stem} {part['of']}: {ran.stderr}")
print(f"{pieces} pieces, {faults} differ from their source")
sys.exit(faults > 0)
