<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# How to make the renders and the checks again

The bench is that of the first round, `2026-12-25-full-palette/source/README.md`: its folder copied outside the working tree, with `repo/` and `space/` as it says. Then lay this folder over it: `draw.py`, `plates.py`, `faults.py`, `final.json`, `increments/`, and `rule/near.py` and `rule/greys.py` beside the others. `real.py`, `env.sh`, `places.json` and the rest of `rule/` have not changed.

1. In `repo/`, at `4f1d2c39` or after, `git apply` the four files of `increments/`, in order, with a commit after each. They leave out `tokens/generated/chromatic.tokens.json`. The generator prints it: after the second, and again after the fourth, in `repo/armorer`, `bash ../../env.sh go run ./cmd/generate tokens generated/chromatic.tokens.json > ../../out.json`, then copy `out.json` over the file. The first round says that the command writes it; it does not.
2. `python3 draw.py`; in `space/`, `node src/shoot.mjs ../final.json v/final` and the same with `places.json`; `pdftoppm -r 96 -png v/final/paper.pdf v/final/paper-sheet`; `python3 plates.py`. It puts the words of `band-<plate>` above each plate that waits, and stops when their widths differ.
3. `PYTHONPATH=rule python3 rule/near.py` says how far apart the families are, `rule/greys.py` how near two greys can come.
4. `python3 faults.py now|later COPY PART PARTS` plants the faults of the first two increments, or of all four, in a clone with those increments checked out: one part of them, so that three clones share the work. The browser runs for the faults of the style sheet alone. Three clones took about a minute for the first two increments.

`results/` is what the last run of each printed: `faults-two.txt` and `faults-four.txt` join the three parts.
