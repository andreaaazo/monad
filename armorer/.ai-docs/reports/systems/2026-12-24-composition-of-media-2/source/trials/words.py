# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Two claims with the word space of the type foundations, beside the one drawn here."""

import sys
from pathlib import Path

HERE = Path(__file__).parent.parent
sys.path.insert(0, str(HERE))

for name in ("slide-long", "slide-trend"):
    page = (HERE / f"{name}.html").read_text()
    (HERE / f"trial-word-{name}.html").write_text(
        page.replace("</style>", " .claim { word-spacing: -0.1em; }</style>")
    )
