# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Try again the faults of the pieces before, on the code and on the tests of now.

older.py <armorer> <an empty folder> <go> <a commit> planted|checks [<part>/<parts>]

It is the script of the fixes of the canvases, with its 212 faults and its 41 checks: one of them has a new
place, since the end of a canvas is read in another order.
"""

import importlib.util
import pathlib

FIXES = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-26-implementation-result-canvas-2/source/faults.py"
)
ABOUT = importlib.util.spec_from_file_location("fixes", FIXES)
LAST = importlib.util.module_from_spec(ABOUT)
ABOUT.loader.exec_module(LAST)
LAST.MOVED_CHECKS["the decimals of a canvas"] = (
    "\t}\n\n\ttext.decimals()\n}",
    "\t}\n}",
)

if __name__ == "__main__":
    LAST.main()
