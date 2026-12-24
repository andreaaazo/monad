# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

for name, kind in (("constant", "rest"), ("still", "start")):
    file = Path(sys.argv[1]) / f"{name}.tokens.json"
    tokens = json.loads(file.read_text())
    tokens["motion"]["line"][kind]["2"]["$value"] = {"unit": "px", "value": 4}
    file.write_text(json.dumps(tokens))
