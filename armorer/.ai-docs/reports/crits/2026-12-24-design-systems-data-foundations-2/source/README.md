<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The trials and the probes of the second crit

Each runs in a scratch copy of the `source/` of the design's second round, where a Chromium of snap can read it, once its fonts are placed and `./all.sh` has run. A patch goes on with `patch -p1`, from the root of that copy. Nothing here is code of the project.

| File | What it does | How it runs |
| --- | --- | --- |
| `trials.patch` | the foot of a trend written from its verdicts; "0, lowest first" at the zero of a cover; covers that say what was measured, in `canvas/named.py`, whose short names are the lead's | `python3 named.py` from `canvas/` |
| `value-over-its-run.patch` | on a canvas, the value over the run of its median first | `python3 canvas/pieces.py` |
| `values.py` | counts the values that stand over a run they do not name, on every whole piece | `python3 -I values.py`, from the root of the copy |
| `violet.py` | counts the pixels of the violet in the images it is given | `python3 -I violet.py *.png` |
| `last-lines.js` | lists the paragraphs that end in a line of one word | as the `eval` of a job of `src/shoot.mjs` |
| `critic-b.patch` | critic B: the probes `src/zz*.mjs`, the false pieces `canvas/zz.py`, and twenty planted faults in `src/seeds.mjs` | `node zz.mjs` to `zz5.mjs` from `src/`; `python3 zz.py` from `canvas/`; `node src/checks.mjs seeds`, then `python3 -I src/report.py checks/seeds` |
