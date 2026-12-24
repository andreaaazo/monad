# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

file = Path(sys.argv[1]) / "still.tokens.json"
tokens = json.loads(file.read_text())
for name, value in (("1", 8), ("2", 17), ("3", 28)):
    tokens["motion"]["line"]["start"][name]["$value"] = {
        "unit": "px",
        "value": value,
    }
file.write_text(json.dumps(tokens))
