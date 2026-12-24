# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The runner-up of a cover that is not clear: an opening that asks the question."""

import json
import sys
from pathlib import Path

HERE = Path(__file__).parent.parent
sys.path.insert(0, str(HERE))

from build import page

PIECES = json.loads((HERE / "pieces.json").read_text())
asked = ["Does a soil", "controller grow", "a cleaner", "garden?"]
(HERE / "trial-question-cover-open.html").write_text(
    page({**PIECES["cover-open"], "lines": asked, "title": " ".join(asked)})
)
