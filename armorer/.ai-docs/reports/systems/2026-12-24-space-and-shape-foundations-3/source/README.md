<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to make the renders and the checks again

Copy this folder outside the working tree and work in the copy: a run writes `out/`, `v/` and the profiles of the browser beside the sources.

1. Put the fonts in `fonts/`, by the names in `src/fonts.css`. They are not kept here.
2. `python3 src/build.py` writes the pages in `out/`.
3. `node src/shoot.mjs trials/<list>.json v/<list>` makes the renders of a list. It starts `/snap/bin/chromium`; make `v/<list>` first.
4. `bash audit.sh wide covers after text200 spacing distances natural` runs the audit, sixteen views to a browser. On a small machine run a few lists at a time.
5. `bash audit.sh seeds`, then `python3 src/seeded.py trials/seeds.json v/seeds`, says which planted faults were caught, each by the judgment it was planted against, and names a judgment with no planted fault.
6. `python3 src/walked.py v/walk` judges the keys and the clicks, after step 3 on `walk`; `python3 src/walked.py v/walk-seeds trials/walk-seeds.json` does it on their planted faults.
7. `bash forms.sh` compares each control at rest, under the pointer and pressed, with its planted faults.
8. `python3 src/relations.py` checks the tokens, with its own planted faults.
9. For the contrast: put `src/lc/main.go` in a package of the Go module of Armorer, build it, then `python3 src/pairs.py <the program>`.
10. For the images of the report: step 3 on `report`, here and in a copy of the second round, then `bash sheets.sh <views of the second round> <views of this one> <folder>`; step 3 on `states`, then `bash states.sh v/states <folder>`.
11. For the increments: apply `plan/1-reader.patch`, `2-generator.patch` and `3-tokens.patch`, in this order, with `git apply --unidiff-zero`, on a default branch that holds the print and the reader of the type, then run `go test ./...` in `armorer/`.

| Folder | What it holds |
| --- | --- |
| `tokens/` | the token files, in the format of the third increment |
| `src/` | the pages, the style sheet, the script of what covers, and the checks |
| `src/groups/` | the groups of each page: what the audit reads |
| `src/steps.json` | which token stands between two things, and why |
| `src/signed.json`, `src/pairs.json` | the signed values of the tokens, and the signed pairs of ink and ground |
| `groups-before/` | the lists of groups as they were before the drawing of the second round |
| `trials/` | what to render or check: page, width, state |
| `plan/` | the trial of the three first increments in Go: a proof, not the code to ship |
| `results/` | what the last run printed |
