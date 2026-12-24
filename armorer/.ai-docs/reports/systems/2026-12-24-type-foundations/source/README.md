<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The source of the renders

`src/roles.json` holds every value: sizes, lines, tracking and inks. The pages, the audits,
the tokens and the contrast are made from it.

1. Copy this folder where the browser may read it, outside the repository, and work there.
2. Put beside `src/`:
   - `fonts/`, the files that `src/fonts.css` names: Barlow 1.408, Inter 4.1, Literata
     3.103, JetBrains Mono 2.304. None is kept here.
   - `main/`, the folder `tokens/` of the default branch, and `schemas/`, its two official
     schemas (`tokens/testdata/dtcg-2025.10/`).
   - `old/`, for the comparisons: the `src/` of the first round, with its own `fonts/`,
     built by `python3 old/src/build.py old/out`.
3. `python3 src/build.py` writes the pages in `out/`; `python3 src/jobs.py` writes the lists
   of the audits in `jobs/`.
4. `bash run.sh <list> ...` runs lists of `jobs/` at the same time in Chromium (159.0.8154.58
   here), and leaves what each found in `v/<list>/`. The six audits take 12 seconds.
   - `audit-light`, `audit-dark`, `audit-200`, `audit-reader`, `audit-substitute`, and
     `seeds`, 17 pages with a fault put in on purpose: then `python3 src/audit.py v/<list>`,
     which fails when it finds one.
   - `extra`: the trees of accessibility, the copied commands and the PDFs. Then
     `python3 trials/extra.py v/extra`.
5. The words: `python3 src/copycheck.py`, and its seeds, `bash src/seeds.sh`.
   `src/copy/allowed.json` lists each addition with its reason, `src/copy/claims.json` each
   claim with the cell and the facts it rests on.
6. The tokens: `python3 src/tokens.py tokens main`, `python3 src/check.py tokens main
   schemas`, and the seeds, `python3 src/token_seeds.py tokens main schemas`.
7. The contrast: `contrast/matrix.go` is a command for a scratch copy of the Go module of
   Armorer, in `cmd/matrix/`, with `roles.json` beside it. `matrix` gives
   `contrast/roles.txt`, `pairs` gives `contrast/pairs.txt`. Then `python3 seeds.py
   <the built command>` in that module.
8. The kept images, in this order: `bash run.sh keep-a keep-b`; `python3 trials/crop.py
   v/keep-a v/keep-b`; `python3 trials/sheets.py v/keep-a v/keep-b`; `bash run.sh sheets`;
   `bash trials/keep.sh`, into `kept/`. `trials/colours.py` reads one pixel of each surface,
   and `trials/pieces.py` compares each piece with its source; both take `kept v/sheets
   v/keep-a v/keep-b`. `print.png` is made by hand from the PDFs, with Poppler at 96 dpi.
9. `python3 trials/weight.py fonts <folder of Liberation>` gives the measures of the Font
   Weight Test.
