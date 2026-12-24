<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the composition

The content of the pieces is `pieces.json`, their measures are `tokens/medium/`, and every render comes from the two. A folder that runs needs four things that are not copied here:

- `fonts/`: Barlow 1.408, Medium and SemiBold, and Inter 4.001, variable, as `.ttf` for `measure.py` and `.woff2` for the pages.
- `tokens/medium/<medium>.tokens.json`: the type of each medium, from the source of the report of the type foundations, 2026-12-23.
- `tokens/armorer.css`: the colours, as the generator of the style sheet writes them.
- `artwork/`: the owner's works, for the opening pieces and the brand works. They stay outside the repository, with a whole copy of this folder, in `~/.local/share/armorer/routes/2026-12-24-composition-of-media/`.

| Command | What it does |
| --- | --- |
| `python3 build.py [piece]...` | writes the pages; refuses a name wider than its place |
| `./shoot.sh piece piece:dark` | renders them, in light or in dark, into `out/` |
| `node sizes.mjs piece scale name` | renders a piece at the scale at which it is met |
| `node check.mjs` | measures every piece against the rules, then puts in the faults |
| `python3 figures.py` | computes every figure of the words again from the data |
| `node pairs.mjs` | measures the contrast of the marks |
| `./audit.sh` | audits the text of every piece at its size of use; `audit.txt` is its output |
| `node pdf.mjs piece` | writes a tagged PDF |
| `node blind.mjs piece` | renders a piece with its words under grey boxes |
| `python3 trials/words.py`, `trials/seam.py`, `trials/sheets.py` | the rivals, and the sheets that compare them |

The contrast is `apca-w3` 0.1.9, unpacked from npm into `lib/apca/`.
