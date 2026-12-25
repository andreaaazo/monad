<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to make the renders and the checks again

Work in a copy outside the working tree: this folder copied there, `repo/` with a clone of the repository at `a1f75564`, and `space/` with the folder `source/` of `2026-12-24-space-and-shape-foundations-3`. `GO_BIN` and `CHROME_BIN` name the folders of the pinned Go and browser.

1. In `repo/`, `git apply` the four files of `increments/`, in order, and commit. They leave out `tokens/generated/chromatic.tokens.json`: in `repo/armorer`, `bash ../../env.sh go run ./cmd/generate tokens generated/chromatic.tokens.json` writes it, after the second. Each step alone passes `bash ../../env.sh go test ./...`, run there.
2. `rule/compare.py` holds the generated steps to the signed ones. `rule/choose.py 0.62 0.09` (and with 0.62 0.1, 0.66 0.09, 0.66 0.1, a peak each) lists the sets of hues that keep every limit and where the chosen one stands, `rule/sights.py` looks for a set further from the states, `rule/apart.py` says how far apart the four are, `rule/taken.py` how far from the states and the grid in each sight, `rule/inks.py` what three hues give to code, `rule/jobs.py` what each step can do, and `rule/uses.py` and `rule/diff.py` what the palette gives to the roles that wait. They need NumPy.
3. Prepare `space/`, `signs/` and `cases.json` by the steps 3 and 4 of `2026-12-24-chromatic-steps/source/README.md`. Copy `repo/armorer/tokens/generated/armorer.css` to `space/out/after.css`.
4. `python3 draw.py` writes the pages. In `space/`, `node src/shoot.mjs ../<list>.json v/final` renders `final` and `places`; `pdftoppm -r 96 -png v/final/paper.pdf v/final/paper-sheet` turns the sheet of paper into an image. `python3 plates.py` puts them side by side, and compares a pixel of each page with its token: not of the simulated sights, whose colours are not those of a token, nor of Brand and paper, read by hand.
5. `python3 real.py draw`, then the list `trials/real2.json` into `v/real2`, then `python3 real.py compare`: the signed pages with the style sheet of today and with the new one.
6. `python3 faults.py` plants one fault at a time, prints how many lines it changed and which tests failed, and puts the files back. Its first row, with no fault, shows that nothing fails. `results/faults.txt` holds its last run, of about five minutes.

`results/` is what the last run of each printed; `joint.txt` is the first search, on chroma not rounded, which `choose.txt` replaces.
