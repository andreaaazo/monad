<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Source of the data foundations, second round

- `src/`: the contract `result.schema.json`, its one reading `result.mjs`, the drawing `figure.mjs` and `data.css`, the pages `build.mjs`, the lists of cases (`states.json`, `places.json`, `expected.json`), and the checks. `page.css`, `space.css`, `type.css` and `colour.css` come from the space, type and colour foundations.
- `src/expect.py` reads the data by itself, in another language, and never opens `result.mjs`: the checks compare the pages with it.
- `canvas/`: whole slides, covers and sheets, by the engine of the composition of the media, second round, with the two patches of its second crit (`rules.diff`, `words.diff`); `pieces.py` and `tokens/data/` are of this work.
- `checks/`: what each check said, whole.

To make it again: put this folder where a Chromium of snap can read it; put in `fonts/` the six files of `fonts.sha256`, and in `canvas/fonts/` the same with `InterVariable.ttf` and `Barlow-Medium.ttf`; then `./all.sh`, and `./shots.sh jobs/final-0.json shots` up to `final-3`; `python3 src/keep.py shots <folder> <name>...` stores them. Node 22, Python 3 with `fontTools`, Pillow and NumPy, Chromium 159, Poppler.

`src/cases.json` is made by `python3 -I extract.py <results of monados> <cases.json> <specimen.json>`, the last two of the first round.
