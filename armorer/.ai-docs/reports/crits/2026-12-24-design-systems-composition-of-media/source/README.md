<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the trials of the crit

Everything runs in a copy of `../../../systems/2026-12-24-composition-of-media/source/`, with the fonts, colours and artwork that its `README.md` names.

| File | What it is |
| --- | --- |
| `fixes.diff` | the values on their levels, both things named on the covers, a full word space: `patch -p1 < fixes.diff`, then `python3 build.py` |
| `trials.py` | the claim joined to the node, the share compared, the decision raised, the A4 title, the openings and the rival of the tie: `python3 trials.py`, after the patch, then `./shoot.sh <page>` |
| `levels.mjs` | the value of the scale at which each word of a shape stands: `node levels.mjs` |
| `faults.txt` | the eleven faults of critic B, each to put in `faults` of `check.mjs`, on `slide-water` where no piece is named |

The sheets of the openings hold the owner's artwork, so they are outside the repository, in `~/.local/share/armorer/routes/2026-12-24-crit-composition-of-media/2-opening.png`.
