<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The source of the renders

One file holds every value: `src/roles.json`. The pages, the audits and the tokens are made
from it.

1. Copy this folder where the browser may read it, outside the repository, and work there.
2. Put the fonts in `fonts/`, beside `src/`: the files that `src/fonts.css` names, from the
   project tags of the list of fonts on the default branch (Barlow 1.408, Inter 4.1,
   Literata 3.103, JetBrains Mono 2.304). None is kept here.
3. `python3 src/build.py` writes the pages in `out/`.
4. `node src/shoot.mjs jobs/<name>.json <folder> <port>` runs a list of jobs in Chromium
   (159.0.8154.58 here), headless; four ports can run at once, each a few seconds.
   - `audit-default`, `audit-dark`, `audit-200`, `audit-spacing`: then `python3 src/audit.py <folder>`.
   - `audit-seeds`: seven pages, six with a fault put in on purpose.
   - `pages`: the final renders. `choices` into `shots/k`, then `python3 trials/sheets.py
     trials`, then `sheets`: the comparisons.
   - `print`: the PDFs.
   - `accessibility`: what the browser gives a screen reader, one list of roles and names a page.
   - `lines`: the characters in each line of running text.
5. `python3 src/copycheck.py` compares the words of the pages with `src/copy/`.
6. `python3 src/tokens.py tokens <armorer/tokens>` writes the token files, and
   `python3 src/check.py tokens <armorer/tokens> <official schemas>` proves them.
7. `contrast/matrix.go` is a command for a scratch copy of the Go module of Armorer, in
   `cmd/matrix/`, with `roles.json` beside it: `go run ./cmd/matrix matrix` gave
   `contrast/roles.txt`, and `pairs` gave `contrast/pairs.txt`.
8. `python3 trials/widths.py fonts <repository> <commit>` counts the values of the benchmarks
   that are wider than their field.
