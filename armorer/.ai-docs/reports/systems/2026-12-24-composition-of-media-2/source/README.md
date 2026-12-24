<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the composition, second round

The words of the pieces are `pieces.json`, their data `lib/`, their verdicts `results.json`, their measures `tokens/`. Every render comes from these. A folder that runs needs five things that are not copied here:

- `fonts/`: Barlow 1.408, Medium and SemiBold, and Inter 4.001, variable, as `.ttf` for `measure.py` and `.woff2` for the pages.
- `tokens/medium/<medium>.tokens.json`, `tokens/space/` and `tokens/data/`: the type, the space and the data of each medium, from the sources of the reports of those foundations, 2026-12-24.
- `tokens/armorer.css`: the colours, as the generator of the style sheet writes them.
- `artwork/`: the owner's works and the two fields of the openings, which `fields/openings.py` draws. They stay outside the repository, with a whole copy of this folder, in `~/.local/share/armorer/routes/2026-12-24-composition-of-media-2/source/`.
- `lib/apca/`: `apca-w3` 0.1.9, unpacked from npm.

| Command | What it does |
| --- | --- |
| `python3 results.py > results.json` | counts the results, each with its statistic, its rule and its verdict |
| `python3 build.py [piece]...` | writes the pages, or refuses a piece and says why |
| `python3 refuse.py` | puts in the faults that the build must refuse |
| `node shoot.mjs piece piece:dark piece@0.325` | renders them, in light, in dark, or at the scale at which they are met |
| `node check.mjs` | measures every piece against the rules and the data, then puts in the faults of `faults.mjs` |
| `python3 figures.py` | compares every figure, word of comparison and sentence with the data, then puts in its faults |
| `node pairs.mjs` | measures the contrast of the marks; `pairs.txt` is its output |
| `./audit.sh` | audits the text of every piece at its size of use; `audit.txt` is its output |
| `node pdf.mjs piece` | writes a tagged PDF |
| `python3 fields/openings.py slide 2` | draws the field of an opening, and measures its colours |
| `python3 trials/every.py <results>`, `node trials/every.mjs` | draws every real result on the three media; `every.txt` is its output |
| `python3 trials/words.py`, `python3 trials/question.py` | the rivals of the space between words and of the cover that is not clear |
| `python3 keep.py <folder> <name>...` | keeps renders in 256 colours, the main ones exact |

`lib/tool.mjs`, `tokens/medium/*.layout.tokens.json` are those of the first round, unchanged.
