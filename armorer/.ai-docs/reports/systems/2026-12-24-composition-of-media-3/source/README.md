<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the composition, third round

The words of the invented pieces are `pieces.json`; those of a real result are written by `phrases.py` from `lib/measures.json`, one phrase for each measure. The data is `lib/`, the results `results.json`, the measures `tokens/`. Every render comes from these. `lib/monados.json` keeps the results of monados as they were at `d2426cb`; a newer record gives other numbers and asks for no new word. A folder that runs needs five things that are not copied here:

- `fonts/`: Barlow 1.408, Medium and SemiBold, and Inter 4.001, variable, as `.ttf` for `measure.py` and `.woff2` for the pages.
- `tokens/medium/<medium>.tokens.json`, `tokens/space/` and `tokens/data/`: the type, the space and the data of each medium, from the sources of the reports of those foundations, 2026-12-24.
- `tokens/armorer.css`: the colours, as the generator of the style sheet writes them.
- `artwork/`: the owner's works and the two fields of the openings. They stay outside the repository, with a whole copy of this folder, in `~/.local/share/armorer/routes/2026-12-24-composition-of-media-3/source/`.
- `lib/apca/`: `apca-w3` 0.1.9, unpacked from npm.

| Command | What it does |
| --- | --- |
| `python3 extract.py <results of monados> > lib/monados.json` | keeps every measure that compares two things |
| `python3 results.py > results.json` | counts the results, each with its statistic, rule, verdict and condition |
| `python3 build.py [piece]...` | writes the pages, or refuses a piece and says why |
| `python3 read.py` | runs the proofs of the sentences read, and lists what only a person reads |
| `python3 refuse.py` | puts in the faults that the build must refuse, with the table of the sentences read and without it |
| `python3 figures.py` | counts every result and every word again, by other code, then puts in its faults |
| `node shoot.mjs piece piece:dark piece@0.325` | renders them, in light, in dark, or at the scale at which they are met |
| `node check.mjs views`, `faults`, `crit` | measures every page against the data, then puts in the faults of `faults.mjs`; `crit` holds those of the second crit |
| `trials/every.sh <new folder>` | builds and judges whole pages of the 77 real results; `every.txt` is its output |
| `trials/ranges.sh <new folder>` | builds the trend on six ranges of days |
| `node pairs.mjs` | measures the contrast of the marks; `pairs.txt` is its output |
| `./audit.sh` | audits the text of every piece at its size of use; `audit.txt` is its output |
| `node pdf.mjs piece` | writes a tagged PDF |
| `python3 sheet.py <out> <columns> <height> <render>...` | lays renders side by side |
| `python3 keep.py <folder> <name>...` | keeps renders in 256 colours, the main ones exact |

A new folder of a trial stands where the browser may read it. `pairs.mjs`, `works.json`, `lib/data.json`, `lib/tool.mjs`, `fields/` and `tokens/medium/*.layout.tokens.json` are those of the second round, unchanged. `trials/words.py` stays with it.
