# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Writes the labelled sheet of Delete outside its confirmation. Copy it as sheet_step.py beside sheets.py."""

import json

from sheets import T, sheet

STATES = {
    "rest": "At rest",
    "hover": "Under the pointer",
    "pressed": "Pressed",
}
MODES = (
    ("Light", "light"),
    ("Dark", "dark"),
    ("Forced colours, light", "forced"),
    ("Forced colours, dark", "forced-dark"),
)
job = sheet(
    "delete-elsewhere",
    list(STATES.values()),
    [
        (
            "Delete outside its confirmation",
            [
                (label, [f"step/{mode}-{s}" for s in STATES])
                for label, mode in MODES
            ],
        )
    ],
)
(T / "space/trials/step-sheet.json").write_text(json.dumps([job], indent=2))
