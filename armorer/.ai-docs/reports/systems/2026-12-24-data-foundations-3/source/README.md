<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the data foundations, third round

- `src/`: the contract `result.schema.json`, its one reading `result.mjs`, the drawing `figure.mjs` and `data.css`, the pages `build.mjs` and `guides.mjs`, the tokens in `src/tokens/`, one file for each medium, and the lists of cases `states.json` and `places.json`. `page.css`, `space.css`, `type.css` and `colour.css` come from the space, type and colour foundations.
- What is expected is written apart from what draws: `src/expect.py` reads the raw data by itself, in another language, and never opens `result.mjs`; `src/expected.json` holds, by hand, the sentences and titles.
- `canvas/`: whole slides, covers and sheets, by the engine of the composition of the media, third round, cut to what a result needs, with a new `shape.py`; `pieces.py`, `values.py`, `test_pieces.py` and the tokens of the data are of this work.
- `checks/`: what each check said, whole. `contrast/`: the measure of the pairs of colours, unchanged since the second round.

To make it again: put this folder where a Chromium of snap can read it; put in `fonts/` the six files of `fonts.sha256`, and in `canvas/fonts/` the same with `InterVariable.ttf` and `Barlow-Medium.ttf`; then:

- `./all.sh`: builds the pages and the canvases and runs every check with its planted faults, in about 40 seconds. It stops at the first check that finds a fault.
- `./shots.sh jobs/final-0.json shots` up to `final-5`: the renders. `src/forced.mjs` makes those of the forced colours.
- `python3 src/keep.py shots <folder> <name>...` stores them in at most 256 colours; `python3 src/kept.py shots <folder>` says whether each mark kept its ink.
- `python3 canvas/values.py`: how many values stand over the run they name.

Node 22, Python 3 with `fontTools`, Pillow and NumPy, Chromium 159, Poppler.

`src/cases.json` and `src/every.json` are made by `python3 -I src/extract.py <results of monados> <cases.json> <specimen.json>`: the last two are those of the first round, for the sea ice and the colours. The words of the conditions are in its table `MACHINE`: they are read in the doc that says how each result was measured, never made from the name of a file.
