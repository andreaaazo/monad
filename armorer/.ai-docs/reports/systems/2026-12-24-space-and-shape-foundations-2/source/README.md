<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to make the renders and the checks again

Copy this folder outside the working tree and work in the copy: a run writes `out/`, `v/` and the profiles of the browser beside the sources.

1. Put the fonts in `fonts/`, by the names in `src/fonts.css`. They are not kept here.
2. `python3 src/build.py` writes the pages in `out/`.
3. `node src/shoot.mjs trials/<list>.json v/<list>` makes the renders of a list. It starts `/snap/bin/chromium`.
4. `bash audit.sh wide covers text200 spacing distances natural` runs the audit, sixteen views at once.
5. `python3 src/seeded.py trials/seeds.json v/seeds`, after step 3 on that list, says which planted faults were caught. `python3 src/walked.py v/walk` does the same for keys and clicks, and for `walk-seeds`.
6. `python3 src/relations.py` checks the tokens, with its own planted faults.
7. For the contrast: put `src/lc/main.go` in a package of the Go module of Armorer, build it, then `python3 src/pairs.py <the program>`.

| Folder | What it holds |
| --- | --- |
| `tokens/` | the token files, in the format of the first increment |
| `src/` | the pages, the style sheet, the script of what covers, and the checks |
| `src/groups/` | the groups of each page: what the audit reads |
| `groups-before/` | the same lists as they were before the drawing |
| `trials/` | what to render or check: page, width, state |
| `results/` | what the last run printed |
